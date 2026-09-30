package doom

import (
	"context"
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

// Runner configures and supervises Chocolate Doom.
type Runner struct {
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

// Run launches Chocolate Doom and waits for exit or a termination signal.
func (r Runner) Run(ctx context.Context) error {
	bin := r.Binary
	if bin == "" {
		bin = "chocolate-doom"
	}
	shim := r.Shim
	if shim == "" {
		shim = "./libloomdoom.so"
	}
	// LD_PRELOAD treats names without a slash as library search names. Resolve
	// the local shim before launching so it works independently of ld.so paths.
	shim, err := filepath.Abs(shim)
	if err != nil {
		return fmt.Errorf("resolve capture shim: %w", err)
	}
	if _, err := os.Stat(shim); err != nil {
		return fmt.Errorf("capture shim (run make doom-shim): %w", err)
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
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = r.Stdout, r.Stderr
	cmd.Stdin = r.Stdin
	cmd.Env = replaceEnv(os.Environ(), "LD_PRELOAD", shim)
	for _, item := range r.Env {
		key, value, ok := strings.Cut(item, "=")
		if ok && key != "LD_PRELOAD" {
			cmd.Env = replaceEnv(cmd.Env, key, value)
		}
	}
	if r.Mode == "terminal" {
		cmd.Env = replaceEnv(cmd.Env, "SDL_VIDEODRIVER", "dummy")
		cmd.Env = replaceEnv(cmd.Env, "SDL_RENDER_DRIVER", "software")
	}
	if slices.Contains(cmd.Env, "SDL_VIDEODRIVER=dummy") {
		// Chocolate Doom uses the first occurrence of each size option. Remove
		// conflicting sizes before appending the native terminal geometry.
		terminalArgs := make([]string, 0, len(args)+3)
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-geometry", "-width", "-height":
				i++ // Skip the size value as well as its flag.
			default:
				terminalArgs = append(terminalArgs, args[i])
			}
		}
		cmd.Args = append([]string{bin}, terminalArgs...)
		cmd.Args = append(cmd.Args, "-geometry", fmt.Sprintf("%dx%d", FrameWidth, FrameHeight), "-nogui")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start chocolate-doom: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("chocolate-doom: %w", err)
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
