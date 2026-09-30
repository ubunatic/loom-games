package doom

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunnerHelper(t *testing.T) {
	path := os.Getenv("LOOM_DOOM_TEST_OUTPUT")
	if path == "" {
		return
	}
	if os.Getenv("LOOM_DOOM_TEST_WAIT") == "1" {
		signal.Ignore(syscall.SIGTERM)
		if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(3)
		}
		for {
			time.Sleep(time.Hour)
		}
	}
	data := os.Getenv("LD_PRELOAD") + "\n" + strings.Join(os.Args, "\n")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		os.Exit(3)
	}
	os.Exit(0)
}

func testRunner(t *testing.T) (Runner, string) {
	t.Helper()
	dir := t.TempDir()
	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "output")
	return Runner{Binary: bin, Shim: shim, Args: []string{"-test.run=^TestRunnerHelper$", "--"}, Env: []string{"LOOM_DOOM_TEST_OUTPUT=" + out}}, out
}

func TestRunnerPreloadAndWAD(t *testing.T) {
	r, path := testRunner(t)
	// The Go test helper accepts unknown Doom flags after its -- delimiter.
	r.Args = append(r.Args, "-iwad", "test.wad")
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), r.Shim+"\n") || !strings.Contains(string(b), "-iwad\ntest.wad") {
		t.Fatalf("child environment/args: %q", b)
	}
}

func TestRunnerCancellationReapsStubbornChild(t *testing.T) {
	r, path := testRunner(t)
	r.Env = append(r.Env, "LOOM_DOOM_TEST_WAIT=1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	var pid int
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(path)
		if err == nil {
			pid, _ = strconv.Atoi(string(b))
			if pid != 0 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		if pid != 0 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
		<-done
		t.Fatal("runner did not reap child")
	}
	if pid == 0 {
		t.Fatal("helper never started")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still exists: %v", err)
	}
}

func TestRunnerErrors(t *testing.T) {
	r, _ := testRunner(t)
	r.WAD = filepath.Join(t.TempDir(), "missing.wad")
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing IWAD")
	}
	r.WAD = ""
	r.Binary = filepath.Join(t.TempDir(), "missing")
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing executable")
	}
	r.Shim = "missing-shim.so"
	if err := r.Run(context.Background()); err == nil {
		t.Fatal("accepted missing shim")
	}
}

func TestRunnerAlreadyCanceledIsCleanExit(t *testing.T) {
	r, path := testRunner(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.Run(ctx); err != nil {
		t.Fatalf("cancellation reported as failure: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled runner started child: %v", err)
	}
}

func TestReplaceEnv(t *testing.T) {
	got := replaceEnv([]string{"A=1", "LD_PRELOAD=old", "LD_PRELOAD=duplicate", "B=2"}, "LD_PRELOAD", "new")
	if strings.Join(got, ",") != "A=1,LD_PRELOAD=new,B=2" {
		t.Fatalf("environment: %v", got)
	}
}
