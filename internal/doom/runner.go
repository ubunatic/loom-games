package doom

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// Runner configures and supervises Chocolate Doom.
type Runner struct {
	Binary string
	WAD    string
	Shim   string
	Args   []string
	Stdout *os.File
	Stderr *os.File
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
	args := append([]string(nil), r.Args...)
	if r.WAD != "" {
		args = append([]string{"-iwad", r.WAD}, args...)
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = r.Stdout, r.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = replaceEnv(os.Environ(), "LD_PRELOAD", filepath.Clean(shim))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start chocolate-doom: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("chocolate-doom: %w", err)
		}
		return nil
	case <-sig:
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
