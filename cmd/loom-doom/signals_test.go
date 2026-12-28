package main

import (
	"bytes"
	"context"
	"os"
	"strconv"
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
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	t.Setenv(doom.ParentFDEnv, strconv.Itoa(int(r.Fd())))
	t.Setenv(doom.FrameLockFDEnv, "998")
	var out bytes.Buffer
	_ = execute([]string{"engine", "-h"}, &out)
	if got := os.Getenv(doom.ParentFDEnv); got != "" {
		t.Errorf("%s still set after engine subcommand: %q", doom.ParentFDEnv, got)
	}
	if got := os.Getenv(doom.FrameLockFDEnv); got != "" {
		t.Errorf("%s still set after engine subcommand: %q", doom.FrameLockFDEnv, got)
	}
}
