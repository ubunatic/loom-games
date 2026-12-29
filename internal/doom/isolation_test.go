package doom

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// TestIsolationHelper acts as a fake engine or parent process for isolation tests.
func TestIsolationHelper(t *testing.T) {
	mode := os.Getenv("LOOM_DOOM_ISO_HELPER")
	if mode == "" {
		return
	}
	switch mode {
	case "write-frame":
		framePath := os.Getenv("LOOM_DOOM_FRAME_SHM")
		reportPath := os.Getenv("LOOM_DOOM_ISO_REPORT")
		marker, _ := strconv.Atoi(os.Getenv("LOOM_DOOM_ISO_MARKER"))
		if reportPath != "" {
			_ = os.WriteFile(reportPath, []byte(framePath), 0600)
		}
		if framePath == "" {
			os.Exit(2)
		}
		data := make([]byte, shmSize)
		binary.LittleEndian.PutUint64(data[0:8], 2)
		binary.LittleEndian.PutUint32(data[8:12], FrameWidth)
		binary.LittleEndian.PutUint32(data[12:16], FrameHeight)
		binary.LittleEndian.PutUint32(data[16:20], FrameWidth*4)
		binary.LittleEndian.PutUint32(data[20:24], 2)
		data[shmHeaderSize] = byte(marker)
		data[shmHeaderSize+1] = 0
		data[shmHeaderSize+2] = 0
		data[shmHeaderSize+3] = 255
		if err := os.WriteFile(framePath, data, 0600); err != nil {
			os.Exit(3)
		}
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	case "check-parent-fd":
		fdStr := os.Getenv("LOOM_DOOM_PARENT_FD")
		reportPath := os.Getenv("LOOM_DOOM_ISO_REPORT")
		_ = os.WriteFile(reportPath, []byte(fdStr), 0600)
		if fdStr == "" {
			os.Exit(2)
		}
		fd, err := strconv.Atoi(fdStr)
		if err != nil || fd < 3 {
			os.Exit(3)
		}
		// Block until the parent pipe write end closes (EOF).
		var buf [1]byte
		_, _ = syscall.Read(fd, buf[:])
		os.Exit(0)
	case "parent-spawner":
		childBin := os.Getenv("LOOM_DOOM_ISO_CHILD")
		childPIDFile := os.Getenv("LOOM_DOOM_ISO_CHILD_PID")
		childShim := os.Getenv("LOOM_DOOM_ISO_SHIM")
		childEnv := []string{
			"LOOM_DOOM_ISO_HELPER=check-parent-fd",
			"LOOM_DOOM_ISO_REPORT=" + childPIDFile + ".report",
		}
		r := Runner{
			Binary: childBin,
			Shim:   childShim,
			Mode:   "choco",
			Args:   []string{"-test.run=^TestIsolationHelper$"},
			Env:    childEnv,
		}
		// Write our own readiness before blocking in Runner.Run.
		_ = os.WriteFile(childPIDFile+".parent", []byte(strconv.Itoa(os.Getpid())), 0600)
		_ = r.Run(context.Background())
		os.Exit(0)
	case "goom-watcher":
		fd, err := strconv.Atoi(os.Getenv("LOOM_DOOM_PARENT_FD"))
		if err != nil || fd < 3 {
			os.Exit(2)
		}
		StartParentWatcher(fd)
		if report := os.Getenv("LOOM_DOOM_ISO_REPORT"); report != "" {
			_ = os.WriteFile(report, []byte("ready"), 0600)
		}
		time.Sleep(10 * time.Second)
		os.Exit(3)
	case "goom-fake-engine":
		framePath := os.Getenv("LOOM_DOOM_ISO_FRAME")
		reportPath := os.Getenv("LOOM_DOOM_ISO_REPORT")
		releaseFile := os.Getenv("LOOM_DOOM_ISO_RELEASE")
		lockFD := os.Getenv("LOOM_DOOM_FRAME_LOCK_FD")
		if lockFD != "" {
			if fd, err := strconv.Atoi(lockFD); err == nil && fd >= 3 {
				syscall.CloseOnExec(fd)
			}
		}
		if reportPath != "" {
			_ = os.WriteFile(reportPath, []byte(lockFD), 0600)
		}
		if framePath != "" {
			data := make([]byte, shmSize)
			binary.LittleEndian.PutUint64(data[0:8], 2)
			binary.LittleEndian.PutUint32(data[8:12], FrameWidth)
			binary.LittleEndian.PutUint32(data[12:16], FrameHeight)
			binary.LittleEndian.PutUint32(data[16:20], FrameWidth*4)
			binary.LittleEndian.PutUint32(data[20:24], 2)
			_ = os.WriteFile(framePath, data, 0600)
		}
		if releaseFile != "" {
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				if _, err := os.Stat(releaseFile); err == nil {
					os.Exit(0)
				}
				time.Sleep(10 * time.Millisecond)
			}
			os.Exit(4)
		}
		time.Sleep(250 * time.Millisecond)
		os.Exit(0)
	case "goom-parent-orphan":
		dir := os.Getenv("LOOM_DOOM_ISO_DIR")
		bin := os.Getenv("LOOM_DOOM_ISO_CHILD")
		report := os.Getenv("LOOM_DOOM_ISO_REPORT")
		release := os.Getenv("LOOM_DOOM_ISO_RELEASE")
		lockFile, err := acquireGoomLock(dir, 50*time.Millisecond)
		if err != nil {
			os.Exit(10)
		}
		r := Runner{
			Engine:        EngineGoom,
			Mode:          "terminal",
			Binary:        bin,
			Args:          []string{"-test.run=^TestIsolationHelper$"},
			frameLockFile: lockFile,
			Env: []string{
				"LOOM_DOOM_ISO_HELPER=goom-fake-engine",
				"LOOM_DOOM_ISO_FRAME=" + filepath.Join(dir, "loom_doom_shm"),
				"LOOM_DOOM_ISO_REPORT=" + report,
				"LOOM_DOOM_ISO_RELEASE=" + release,
			},
		}
		_ = r.Run(context.Background())
		_ = lockFile.Close()
		os.Exit(0)
	}
}

func TestRunnerPassesParentDeathPipe(t *testing.T) {
	dir := t.TempDir()
	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "fd.txt")
	r := Runner{
		Binary: bin,
		Shim:   shim,
		Args:   []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{
			"LOOM_DOOM_ISO_HELPER=check-parent-fd",
			"LOOM_DOOM_ISO_REPORT=" + report,
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- r.Run(ctx)
	}()
	// Wait for the child to write the env var.
	deadline := time.Now().Add(1 * time.Second)
	var fdText string
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(report)
		if err == nil {
			fdText = strings.TrimSpace(string(b))
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if fdText == "" {
		cancel()
		<-done
		t.Fatalf("expected LOOM_DOOM_PARENT_FD to be passed to child, got empty")
	}
	fd, err := strconv.Atoi(fdText)
	if err != nil || fd < 3 {
		cancel()
		<-done
		t.Fatalf("expected LOOM_DOOM_PARENT_FD >= 3, got %q", fdText)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("runner returned error: %v", err)
	}
}

func TestShimFrameSHMAndValidation(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	dir := t.TempDir()
	source := filepath.Join(dir, "frame_test.c")
	program := fmt.Sprintf(shimFrameHarness, filepath.Join(filepath.Dir(file), "../../doom/shim/loomdoom_shim.c"))
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "frame-test")
	if output, err := exec.Command("cc", "-std=c11", "-Wall", "-Wextra", "-Werror", source, "-ldl", "-lrt", "-lpthread", "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("compile frame harness: %v\n%s", err, output)
	}
	framePath := filepath.Join(dir, "custom_frame")
	cmd := exec.Command(bin, "valid", framePath)
	cmd.Env = append(os.Environ(), "LOOM_DOOM_FRAME_SHM="+framePath)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("valid LOOM_DOOM_FRAME_SHM failed: %v\n%s", err, output)
	}
	info, err := os.Stat(framePath)
	if err != nil {
		t.Fatalf("expected shim to create %s: %v", framePath, err)
	}
	if info.Size() != shmSize {
		t.Fatalf("got size %d, want %d", info.Size(), shmSize)
	}

	// Relative path must be rejected (not fall back to SHM_NAME).
	relCmd := exec.Command(bin, "reject", "relative/path")
	relCmd.Env = append(os.Environ(), "LOOM_DOOM_FRAME_SHM=relative/path")
	if output, err := relCmd.CombinedOutput(); err != nil {
		t.Fatalf("relative path harness failed: %v\n%s", err, output)
	}

	// Traversal path must be rejected.
	travCmd := exec.Command(bin, "reject", filepath.Join(dir, "..", "escape"))
	travCmd.Env = append(os.Environ(), "LOOM_DOOM_FRAME_SHM="+dir+"/../escape")
	if output, err := travCmd.CombinedOutput(); err != nil {
		t.Fatalf("traversal path harness failed: %v\n%s", err, output)
	}

	// Symlink path must be rejected.
	target := filepath.Join(dir, "symlink_target")
	link := filepath.Join(dir, "symlink_frame")
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	symCmd := exec.Command(bin, "reject", link)
	symCmd.Env = append(os.Environ(), "LOOM_DOOM_FRAME_SHM="+link)
	if output, err := symCmd.CombinedOutput(); err != nil {
		t.Fatalf("symlink path harness failed: %v\n%s", err, output)
	}
}

func TestShimParentWatcherExitsOnPipeEOF(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	dir := t.TempDir()
	source := filepath.Join(dir, "parent_test.c")
	program := fmt.Sprintf(shimParentHarness, filepath.Join(filepath.Dir(file), "../../doom/shim/loomdoom_shim.c"))
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "parent-test")
	if output, err := exec.Command("cc", "-std=c11", "-Wall", "-Wextra", "-Werror", source, "-ldl", "-lrt", "-lpthread", "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("compile parent harness: %v\n%s", err, output)
	}
	framePath := filepath.Join(dir, "frame")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin)
	cmd.ExtraFiles = []*os.File{r}
	cmd.Env = append(os.Environ(),
		"LOOM_DOOM_FRAME_SHM="+framePath,
		"LOOM_DOOM_PARENT_FD=3",
	)
	if err := cmd.Start(); err != nil {
		r.Close()
		w.Close()
		t.Fatal(err)
	}
	_ = r.Close()
	// Give the watcher thread a moment to start, then close the write end
	// (identical to the kernel closing it on parent SIGKILL).
	time.Sleep(100 * time.Millisecond)
	_ = w.Close()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
		// Exited promptly on EOF.
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("shim process did not exit within 2s after parent pipe closed")
	}
}

func TestTwoSessionsGetDistinctFrameBuffers(t *testing.T) {
	dir := t.TempDir()
	origDir := frameSHMDir
	frameSHMDir = dir
	t.Cleanup(func() { frameSHMDir = origDir })

	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	report1 := filepath.Join(dir, "r1")
	report2 := filepath.Join(dir, "r2")
	var out1, out2 bytes.Buffer
	_ = out1
	_ = out2

	r1 := Runner{Binary: bin, Shim: shim, Mode: "choco", Args: []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{"LOOM_DOOM_ISO_HELPER=write-frame", "LOOM_DOOM_ISO_REPORT=" + report1, "LOOM_DOOM_ISO_MARKER=11"}}
	r2 := Runner{Binary: bin, Shim: shim, Mode: "choco", Args: []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{"LOOM_DOOM_ISO_HELPER=write-frame", "LOOM_DOOM_ISO_REPORT=" + report2, "LOOM_DOOM_ISO_MARKER=22"}}

	in1, err := os.CreateTemp(dir, "in1-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in1.Close()
	in2, err := os.CreateTemp(dir, "in2-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in2.Close()

	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	errCh := make(chan error, 2)
	go func() {
		errCh <- RunSession(context.Background(), r1, Renderer{In: in1, Out: devNull}, 35)
	}()
	go func() {
		errCh <- RunSession(context.Background(), r2, Renderer{In: in2, Out: devNull}, 35)
	}()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatalf("session failed: %v", err)
		}
	}
	b1, err := os.ReadFile(report1)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := os.ReadFile(report2)
	if err != nil {
		t.Fatal(err)
	}
	p1, p2 := strings.TrimSpace(string(b1)), strings.TrimSpace(string(b2))
	if p1 == "" || p2 == "" {
		t.Fatalf("expected non-empty LOOM_DOOM_FRAME_SHM: p1=%q p2=%q", p1, p2)
	}
	if p1 == p2 {
		t.Fatalf("expected distinct frame buffers, both got %q", p1)
	}
	if p1 == defaultSHMPath || p2 == defaultSHMPath {
		t.Fatalf("session must not use defaultSHMPath: p1=%q p2=%q", p1, p2)
	}
	// Normal exit must remove both frame buffers.
	if _, err := os.Stat(p1); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed on normal exit, stat err=%v", p1, err)
	}
	if _, err := os.Stat(p2); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed on normal exit, stat err=%v", p2, err)
	}
}

func TestSessionRemovesFrameBufferOnEngineStartFailure(t *testing.T) {
	dir := t.TempDir()
	origDir := frameSHMDir
	frameSHMDir = dir
	t.Cleanup(func() { frameSHMDir = origDir })

	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	in, err := os.CreateTemp(dir, "in-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()

	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	r := Runner{Binary: filepath.Join(dir, "does-not-exist"), Shim: shim, Mode: "choco"}
	err = RunSession(context.Background(), r, Renderer{In: in, Out: devNull}, 35)
	if err == nil {
		t.Fatal("expected start failure")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "loom_doom_frame_*"))
	if len(matches) != 0 {
		t.Fatalf("expected no leftover frame files after start failure, found %v", matches)
	}
}

func TestCaptureParentWatcherDetectsPipeEOF(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	dir := t.TempDir()
	source := filepath.Join(dir, "capture_parent_test.c")
	program := fmt.Sprintf(captureParentHarness, filepath.Join(filepath.Dir(file), "../../doom/capture/loomdoom_capture.c"))
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "capture-parent-test")
	if output, err := exec.Command("cc", "-std=c11", "-Wall", "-Wextra", "-Werror", source, "-ldl", "-lrt", "-lpthread", "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("compile capture parent harness: %v\n%s", err, output)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin)
	cmd.ExtraFiles = []*os.File{r}
	cmd.Env = append(os.Environ(), "LOOM_DOOM_PARENT_FD=3")
	if err := cmd.Start(); err != nil {
		r.Close()
		w.Close()
		t.Fatal(err)
	}
	_ = r.Close()
	time.Sleep(100 * time.Millisecond)
	_ = w.Close()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("capture parent watcher harness failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("capture parent_exited() did not detect pipe EOF within 2s")
	}
}

func TestGoomParentWatcherExitsOnPipeEOF(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "ready")
	cmd := exec.Command(bin, "-test.run=^TestIsolationHelper$")
	cmd.ExtraFiles = []*os.File{r}
	cmd.Env = append(os.Environ(),
		"LOOM_DOOM_ISO_HELPER=goom-watcher",
		"LOOM_DOOM_PARENT_FD=3",
		"LOOM_DOOM_ISO_REPORT="+report,
	)
	if err := cmd.Start(); err != nil {
		r.Close()
		w.Close()
		t.Fatal(err)
	}
	_ = r.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(report); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	_ = w.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("goom StartParentWatcher did not exit within 2s after pipe closed")
	}
}

func TestParentSIGKILLTerminatesChild(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(dir, "shim.so")
	if err := os.WriteFile(shim, nil, 0600); err != nil {
		t.Fatal(err)
	}
	childPrefix := filepath.Join(dir, "child")
	parentCmd := exec.Command(bin, "-test.run=^TestIsolationHelper$")
	parentCmd.Env = append(os.Environ(),
		"LOOM_DOOM_ISO_HELPER=parent-spawner",
		"LOOM_DOOM_ISO_CHILD="+bin,
		"LOOM_DOOM_ISO_CHILD_PID="+childPrefix,
		"LOOM_DOOM_ISO_SHIM="+shim,
	)
	// Reuse Runner's own child-pid writing by reading child's report.
	// Wait until the child has started and written its LOOM_DOOM_PARENT_FD report.
	if err := parentCmd.Start(); err != nil {
		t.Fatal(err)
	}
	childReport := childPrefix + ".report"
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(childReport); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(childReport); err != nil {
		_ = parentCmd.Process.Kill()
		_ = parentCmd.Wait()
		t.Fatalf("child did not start in time: %v", err)
	}
	// Find the child PID under parentCmd before SIGKILLing parentCmd.
	var childPID int
	entries, _ := os.ReadDir("/proc")
	parentPIDStr := strconv.Itoa(parentCmd.Process.Pid)
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == parentCmd.Process.Pid {
			continue
		}
		statBytes, err := os.ReadFile(filepath.Join("/proc", e.Name(), "stat"))
		if err != nil {
			continue
		}
		s := string(statBytes)
		rp := strings.LastIndexByte(s, ')')
		if rp < 0 || rp+2 >= len(s) {
			continue
		}
		fields := strings.Fields(s[rp+2:])
		if len(fields) >= 2 && fields[1] == parentPIDStr {
			childPID = pid
			break
		}
	}
	if childPID == 0 {
		_ = parentCmd.Process.Kill()
		_ = parentCmd.Wait()
		t.Fatal("could not find child PID under parent-spawner")
	}

	// SIGKILL parent without any graceful shutdown.
	if err := parentCmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = parentCmd.Wait()

	// Child must exit on its own within 2 seconds.
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		err := syscall.Kill(childPID, 0)
		if err == syscall.ESRCH {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = syscall.Kill(childPID, syscall.SIGKILL)
	t.Fatalf("child pid %d survived >2s after parent SIGKILL", childPID)
}

func TestGoomLockRefusesSecondSession(t *testing.T) {
	dir := t.TempDir()
	origDir, origTimeout := frameSHMDir, goomLockRetryTimeout
	frameSHMDir = dir
	goomLockRetryTimeout = 150 * time.Millisecond
	t.Cleanup(func() {
		frameSHMDir = origDir
		goomLockRetryTimeout = origTimeout
	})

	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "ready")
	release := filepath.Join(dir, "release")
	in1, err := os.CreateTemp(dir, "in1-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in1.Close()
	in2, err := os.CreateTemp(dir, "in2-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in2.Close()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	r1 := Runner{
		Engine: EngineGoom,
		Mode:   "terminal",
		Binary: bin,
		Args:   []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{
			"LOOM_DOOM_ISO_HELPER=goom-fake-engine",
			"LOOM_DOOM_ISO_FRAME=" + filepath.Join(dir, "loom_doom_shm"),
			"LOOM_DOOM_ISO_REPORT=" + report,
			"LOOM_DOOM_ISO_RELEASE=" + release,
		},
	}
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	done1 := make(chan error, 1)
	go func() { done1 <- RunSession(ctx1, r1, Renderer{In: in1, Out: devNull}, 35) }()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(report); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(report); err != nil {
		cancel1()
		<-done1
		t.Fatalf("first goom session did not start: %v", err)
	}

	r2 := Runner{Engine: EngineGoom, Mode: "terminal", Binary: bin, Args: []string{"-test.run=^TestIsolationHelper$"}}
	err2 := RunSession(context.Background(), r2, Renderer{In: in2, Out: devNull}, 35)
	want := "another loom-doom game with the built-in goom engine is running, close it first or use another engine"
	if err2 == nil || err2.Error() != want {
		t.Fatalf("second goom session err = %v, want %q", err2, want)
	}

	// Release first session and verify it exits cleanly.
	if err := os.WriteFile(release, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	cancel1()
	if err := <-done1; err != nil {
		t.Fatalf("first goom session failed: %v", err)
	}
}

func TestGoomLockReleasedOnNormalEndAndStartError(t *testing.T) {
	dir := t.TempDir()
	origDir, origTimeout := frameSHMDir, goomLockRetryTimeout
	frameSHMDir = dir
	goomLockRetryTimeout = 100 * time.Millisecond
	t.Cleanup(func() {
		frameSHMDir = origDir
		goomLockRetryTimeout = origTimeout
	})

	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.CreateTemp(dir, "in-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	// Normal end on a fresh directory (missing loom_doom_shm and lock).
	r := Runner{
		Engine: EngineGoom,
		Mode:   "terminal",
		Binary: bin,
		Args:   []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{
			"LOOM_DOOM_ISO_HELPER=goom-fake-engine",
			"LOOM_DOOM_ISO_FRAME=" + filepath.Join(dir, "loom_doom_shm"),
		},
	}
	if err := RunSession(context.Background(), r, Renderer{In: in, Out: devNull}, 35); err != nil {
		t.Fatalf("fresh goom session failed: %v", err)
	}
	lockPath := filepath.Join(dir, goomLockName)
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("lock file must never be deleted, stat err=%v", err)
	}
	f, err := acquireGoomLock(dir, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("lock not released after normal end: %v", err)
	}
	_ = f.Close()

	// Start failure must also release the lock without deleting the lock file.
	bad := Runner{Engine: EngineGoom, Mode: "terminal", Binary: filepath.Join(dir, "missing-goom")}
	if err := RunSession(context.Background(), bad, Renderer{In: in, Out: devNull}, 35); err == nil {
		t.Fatal("expected start failure")
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("lock file deleted on start error: %v", err)
	}
	f, err = acquireGoomLock(dir, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("lock not released after start error: %v", err)
	}
	_ = f.Close()
}

func TestGoomLockHeldByOrphanAfterParentSIGKILL(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "lockfd")
	release := filepath.Join(dir, "release")
	parent := exec.Command(bin, "-test.run=^TestIsolationHelper$")
	parent.Env = append(os.Environ(),
		"LOOM_DOOM_ISO_HELPER=goom-parent-orphan",
		"LOOM_DOOM_ISO_DIR="+dir,
		"LOOM_DOOM_ISO_CHILD="+bin,
		"LOOM_DOOM_ISO_REPORT="+report,
		"LOOM_DOOM_ISO_RELEASE="+release,
	)
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(report); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(report); err != nil {
		_ = parent.Process.Kill()
		_ = parent.Wait()
		t.Fatalf("orphan engine did not start: %v", err)
	}
	b, _ := os.ReadFile(report)
	if got := strings.TrimSpace(string(b)); got != "4" {
		_ = os.WriteFile(release, []byte("go"), 0600)
		_ = parent.Process.Kill()
		_ = parent.Wait()
		t.Fatalf("expected LOOM_DOOM_FRAME_LOCK_FD=4 in goom engine, got %q", got)
	}

	// Kill parent with SIGKILL while orphan child is still alive.
	if err := parent.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()

	// Lock MUST still be held by the orphan child.
	if f, err := acquireGoomLock(dir, 100*time.Millisecond); err == nil {
		_ = f.Close()
		_ = os.WriteFile(release, []byte("go"), 0600)
		t.Fatal("lock was released while orphan goom engine is still alive")
	}

	// Release the orphan child; lock must become available promptly.
	if err := os.WriteFile(release, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := acquireGoomLock(dir, 2*time.Second)
	if err != nil {
		t.Fatalf("lock not released after orphan goom engine exited: %v", err)
	}
	_ = f.Close()
}

func TestGoomMissingSharedFileWorks(t *testing.T) {
	dir := t.TempDir()
	origDir, origTimeout := frameSHMDir, goomLockRetryTimeout
	frameSHMDir = dir
	goomLockRetryTimeout = 100 * time.Millisecond
	t.Cleanup(func() {
		frameSHMDir = origDir
		goomLockRetryTimeout = origTimeout
	})

	framePath := filepath.Join(dir, "loom_doom_shm")
	if _, err := os.Stat(framePath); !os.IsNotExist(err) {
		t.Fatalf("expected fresh directory without %s", framePath)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.CreateTemp(dir, "in-*")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	r := Runner{
		Engine: EngineGoom,
		Mode:   "terminal",
		Binary: bin,
		Args:   []string{"-test.run=^TestIsolationHelper$"},
		Env: []string{
			"LOOM_DOOM_ISO_HELPER=goom-fake-engine",
			"LOOM_DOOM_ISO_FRAME=" + framePath,
		},
	}
	if err := RunSession(context.Background(), r, Renderer{In: in, Out: devNull}, 35); err != nil {
		t.Fatalf("goom session failed on fresh directory: %v", err)
	}
	if _, err := os.Stat(framePath); err != nil {
		t.Fatalf("expected fake goom engine to create %s: %v", framePath, err)
	}
}

func TestCleanupStaleFrameBuffers(t *testing.T) {
	dir := t.TempDir()
	oldTime := time.Now().Add(-time.Minute)

	// 1. Old unlocked frame file -> MUST be removed.
	stale := filepath.Join(dir, "loom_doom_frame_stale")
	if err := os.WriteFile(stale, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(stale, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	// 2. Old locked frame file -> MUST be kept.
	locked := filepath.Join(dir, "loom_doom_frame_locked")
	lf, err := os.OpenFile(locked, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer lf.Close()
	if err := unix.Flock(int(lf.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(locked, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	// 3. Young unlocked frame file -> MUST be kept.
	young := filepath.Join(dir, "loom_doom_frame_young")
	if err := os.WriteFile(young, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	// 4. Old input ring file -> MUST be kept (older binaries do not flock it).
	input := filepath.Join(dir, "loom_doom_input_1234")
	if err := os.WriteFile(input, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(input, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	// 5. Old legacy loom_doom_shm -> MUST be kept.
	legacy := filepath.Join(dir, "loom_doom_shm")
	if err := os.WriteFile(legacy, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(legacy, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	cleanupStaleFrameBuffers(dir, 10*time.Second)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("expected stale frame file %s to be removed, err=%v", stale, err)
	}
	for _, keep := range []string{locked, young, input, legacy} {
		if _, err := os.Stat(keep); err != nil {
			t.Errorf("expected %s to be preserved, err=%v", keep, err)
		}
	}
}

const captureParentHarness = `
#define _GNU_SOURCE
#include <assert.h>
#include <unistd.h>
#define main capture_real_main
#include %q
#undef main
int main(void) {
    init_parent_fd();
    assert(g_parent_fd >= 3);
    assert(parent_exited() == 0);
    for (int i = 0; i < 100; ++i) {
        if (parent_exited()) {
            close_parent_fd();
            return 0;
        }
        usleep(10000);
    }
    close_parent_fd();
    return 1;
}
`

const shimFrameHarness = `
#define _GNU_SOURCE
#include <assert.h>
#include <stdio.h>
#include <string.h>
#include <sys/types.h>
#define constructor unused
#define destructor unused
static int blocked_shm_open(const char *name, int oflag, mode_t mode) {
    (void)name; (void)oflag; (void)mode;
    return -1; /* Never touch host /dev/shm/loom_doom_shm in tests. */
}
#define shm_open blocked_shm_open
#include %q
#undef shm_open
int main(int argc, char **argv) {
    assert(argc == 3);
    initialize();
    if (strcmp(argv[1], "valid") == 0) {
        assert(shm_fd >= 0);
        assert(shm_map != NULL);
    } else {
        assert(shm_fd < 0);
        assert(shm_map == NULL);
    }
    cleanup();
    return 0;
}
`

const shimParentHarness = `
#define _GNU_SOURCE
#include <sys/types.h>
#include <unistd.h>
#define constructor unused
#define destructor unused
static int blocked_shm_open(const char *name, int oflag, mode_t mode) {
    (void)name; (void)oflag; (void)mode;
    return -1;
}
#define shm_open blocked_shm_open
#include %q
#undef shm_open
int main(void) {
    initialize();
    sleep(10);
    return 0;
}
`
