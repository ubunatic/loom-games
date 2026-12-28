package main

import (
	"bytes"
	"context"
	"os"
	"syscall"
	"testing"
	"time"

	"ubunatic.com/loom-games/internal/doom"
)

func TestSessionSignalContextIncludesSIGHUP(t *testing.T) {
	ctx, stop := sessionSignalContext(context.Background())
	defer stop()
	if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatalf("send SIGHUP: %v", err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("sessionSignalContext did not cancel on SIGHUP")
	}
}

func TestGoomEngineSubcommandUnsetsParentAndLockEnv(t *testing.T) {
	// Use fd=2 (< 3) so StartParentWatcher is not spawned in-process and cannot
	// SIGTERM the go test runner when a pipe closes; Unsetenv still runs.
	t.Setenv(doom.ParentFDEnv, "2")
	t.Setenv(doom.FrameLockFDEnv, "2")
	var out bytes.Buffer
	_ = execute([]string{"engine", "-h"}, &out)
	if got := os.Getenv(doom.ParentFDEnv); got != "" {
		t.Errorf("%s still set after engine subcommand: %q", doom.ParentFDEnv, got)
	}
	if got := os.Getenv(doom.FrameLockFDEnv); got != "" {
		t.Errorf("%s still set after engine subcommand: %q", doom.FrameLockFDEnv, got)
	}
}
