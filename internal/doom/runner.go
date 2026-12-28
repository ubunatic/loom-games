package doom

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// EngineGoom selects goom, a pure Go engine that speaks the shim's shared
// memory protocol itself. It runs as this program's EngineCommand subprocess.
const (
	EngineGoom    = "goom"
	EngineCommand = "engine"
)

// Runner configures and supervises the Doom engine.
type Runner struct {
	// Engine is empty for Chocolate Doom, or EngineGoom.
	Engine string
	// Mode selects native, terminal, or hybrid input routing (empty means choco).
	Mode   string
	Binary string
	WAD    string
	Shim   string
	Args   []string
	Env    []string
	Stdout *os.File
	Stderr *os.File
	// Stdin optionally supplies child input; nil disconnects terminal input.
	Stdin io.Reader
}

// Run launches the engine and waits for exit or a termination signal.
func (r Runner) Run(ctx context.Context) error {
	goom := r.Engine == EngineGoom
	bin := r.Binary
	var shim string
	var err error
	switch {
	case goom:
		if r.Mode != "terminal" && r.Mode != "capture" {
			return fmt.Errorf("the goom engine has no window: use --mode terminal or capture")
		}
	default:
		if bin == "" {
			bin = "chocolate-doom"
		}
		if shim, err = EnsureShimPath(r); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil
	}
	args := append([]string(nil), r.Args...)
	if r.WAD != "" {
		if _, err := os.Stat(r.WAD); err != nil {
			return fmt.Errorf("IWAD file: %w", err)
		}
		args = append([]string{"-iwad", r.WAD}, args...)
	}
	if goom && bin == "" {
		if bin, err = os.Executable(); err != nil {
			return fmt.Errorf("find the goom engine: %w", err)
		}
		args = append([]string{EngineCommand}, args...)
	}
	name := filepath.Base(bin)
	if goom {
		name = EngineGoom
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = r.Stdout, r.Stderr
	// Printing over the game view would corrupt it, but goom's last words
	// explain why it failed.
	var goomLog bytes.Buffer
	if goom && r.Stderr == nil {
		cmd.Stderr = &goomLog
	}
	cmd.Stdin = r.Stdin
	cmd.Env = os.Environ()
	if !goom {
		cmd.Env = replaceEnv(cmd.Env, "LD_PRELOAD", shim)
	}
	for _, item := range r.Env {
		key, value, ok := strings.Cut(item, "=")
		if ok && key != "LD_PRELOAD" {
			cmd.Env = replaceEnv(cmd.Env, key, value)
		}
	}
	if r.Mode == "terminal" || r.Mode == "capture" {
		cmd.Env = replaceEnv(cmd.Env, "SDL_VIDEODRIVER", "dummy")
		cmd.Env = replaceEnv(cmd.Env, "SDL_RENDER_DRIVER", "software")
	}
	dummy := slices.Contains(cmd.Env, "SDL_VIDEODRIVER=dummy")
	// The shim's WASD movement keeps each key's letter, which Doom only reads
	// without vanilla keyboard mapping.
	wasd := !slices.Contains(cmd.Env, "LOOM_DOOM_WASD=0") && slices.ContainsFunc(cmd.Env, func(item string) bool {
		path, ok := strings.CutPrefix(item, "LOOM_DOOM_INPUT_SHM=")
		return ok && path != ""
	})
	if !goom && (dummy || wasd) {
		var settings []string
		if dummy {
			settings = append(settings, "aspect_ratio_correct 0", "novert 0")
		}
		if wasd {
			settings = append(settings, "vanilla_keyboard_mapping 0")
		}
		config, err := extraConfig(args, cmd.Env, settings...)
		if err != nil {
			return err
		}
		defer os.Remove(config)
		// Chocolate Doom uses the first occurrence of each size option. Remove
		// conflicting sizes/configs before appending the terminal overrides.
		terminalArgs := make([]string, 0, len(args)+3)
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-geometry", "-width", "-height":
				if !dummy {
					terminalArgs = append(terminalArgs, args[i])
					continue
				}
				i++ // Skip the size value as well as its flag.
			case "-extraconfig":
				i++
			default:
				terminalArgs = append(terminalArgs, args[i])
			}
		}
		cmd.Args = append([]string{bin}, terminalArgs...)
		if dummy {
			cmd.Args = append(cmd.Args, "-geometry", fmt.Sprintf("%dx%d", FrameWidth, FrameHeight), "-nogui")
		}
		cmd.Args = append(cmd.Args, "-extraconfig", config)
	}
	// Pass the read end of a pipe whose write end only this parent process holds.
	// Unlike Pdeathsig (tied to the spawning OS thread in Go), pipe EOF fires
	// reliably when the parent dies for any reason, including SIGKILL.
	parentR, parentW, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("create parent death pipe: %w", err)
	}
	defer parentW.Close()
	cmd.ExtraFiles = []*os.File{parentR}
	cmd.Env = replaceEnv(cmd.Env, ParentFDEnv, "3")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if goom && len(args) > 0 && args[0] == EngineCommand {
		// Upstream goom still opens /dev/shm/loom_doom_shm directly; give its
		// subprocess a private mount namespace so it can bind-mount this
		// session's framebuffer over that path without touching the host file.
		cmd.SysProcAttr.Cloneflags = syscall.CLONE_NEWUSER | syscall.CLONE_NEWNS
		cmd.SysProcAttr.UidMappings = []syscall.SysProcIDMap{{ContainerID: os.Getuid(), HostID: os.Getuid(), Size: 1}}
		cmd.SysProcAttr.GidMappings = []syscall.SysProcIDMap{{ContainerID: os.Getgid(), HostID: os.Getgid(), Size: 1}}
	}
	if err := cmd.Start(); err != nil {
		_ = parentR.Close()
		return fmt.Errorf("start %s: %w", name, err)
	}
	_ = parentR.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s: %w %s", name, err, strings.TrimSpace(goomLog.String()))
		}
		return nil
	case <-ctx.Done():
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	grace := time.NewTimer(2 * time.Second)
	defer grace.Stop()
	select {
	case <-done:
		return nil
	case <-grace.C:
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = <-done
	return nil
}

// extraConfig applies settings ("name value") on top of the user's extra
// config. It preserves extra settings in a private file: Chocolate Doom
// saves its configuration on exit, so never point it at the user's original.
func extraConfig(args, env []string, settings ...string) (string, error) {
	var dataHome, home string
	for _, item := range env {
		key, value, _ := strings.Cut(item, "=")
		switch key {
		case "XDG_DATA_HOME":
			dataHome = value
		case "HOME":
			home = value
		}
	}
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	source := filepath.Join(dataHome, "chocolate-doom", "chocolate-doom.cfg")
	explicit := false
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-extraconfig" {
			source, explicit = args[i+1], true
			break // Chocolate Doom uses the first occurrence.
		}
	}
	data, err := os.ReadFile(source)
	if err != nil && (explicit || !os.IsNotExist(err)) {
		return "", fmt.Errorf("read Doom extra config: %w", err)
	}
	var config strings.Builder
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && slices.ContainsFunc(settings, func(setting string) bool {
			name, _, _ := strings.Cut(setting, " ")
			return name == fields[0]
		}) {
			continue
		}
		config.WriteString(line + "\n")
	}
	for _, setting := range settings {
		config.WriteString(setting + "\n")
	}
	f, err := os.CreateTemp("", "loom-doom-*.cfg")
	if err != nil {
		return "", fmt.Errorf("create Doom config: %w", err)
	}
	_, writeErr := f.WriteString(config.String())
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("write Doom config: %w", errors.Join(writeErr, closeErr))
	}
	return f.Name(), nil
}

func replaceEnv(env []string, key, value string) []string {
	out := make([]string, 0, len(env)+1)
	found := false
	for _, item := range env {
		if len(item) > len(key) && item[:len(key)+1] == key+"=" {
			if !found {
				out = append(out, key+"="+value)
				found = true
			}
			continue
		}
		out = append(out, item)
	}
	if !found {
		out = append(out, key+"="+value)
	}
	return out
}

// StartParentWatcher watches the parent-death pipe fd. When the parent process
// exits for any reason (including SIGKILL), the kernel closes the write end,
// Read returns EOF, and this process terminates cleanly (or exits after a short
// grace period).
func StartParentWatcher(fd int) {
	if fd < 3 {
		return
	}
	syscall.CloseOnExec(fd)
	go func() {
		var buf [1]byte
		for {
			n, err := syscall.Read(fd, buf[:])
			if err == syscall.EINTR {
				continue
			}
			if n <= 0 {
				break
			}
		}
		_ = syscall.Close(fd)
		_ = syscall.Kill(os.Getpid(), syscall.SIGTERM)
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	}()
}

// BindGoomFrameSHM bind-mounts framePath over defaultSHMPath inside the
// subprocess's private mount namespace so upstream goom writes to this
// session's private framebuffer without touching the host file.
func BindGoomFrameSHM(framePath string) error {
	if framePath == "" {
		return nil
	}
	if !strings.HasPrefix(framePath, "/") || strings.Contains(framePath, "/../") || strings.HasSuffix(framePath, "/..") {
		return fmt.Errorf("invalid %s path: %q", FrameSHMEnv, framePath)
	}
	if err := syscall.Mount(framePath, defaultSHMPath, "", syscall.MS_BIND, ""); err != nil {
		return fmt.Errorf("bind-mount session framebuffer onto %s: %w", defaultSHMPath, err)
	}
	return nil
}
