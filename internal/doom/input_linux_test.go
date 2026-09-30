package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func testPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { master.Close() })
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { slave.Close() })
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 120, Row: 12}); err != nil {
		t.Fatal(err)
	}
	return master, slave
}

func TestKeyboardRawKeysQuitAndRestore(t *testing.T) {
	for _, quit := range []string{"q", "Q", "\x03", "\x1b[21~"} {
		t.Run(fmt.Sprintf("quit-%q", quit), func(t *testing.T) {
			master, slave := testPTY(t)
			before, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			keys, closeInput, err := openKeyboard(ctx, slave, cancel)
			if err != nil {
				t.Fatal(err)
			}
			defer closeInput()
			if _, err := master.Write([]byte("rRsSfFmMiI")); err != nil {
				t.Fatal(err)
			}
			for _, want := range []byte("rRsSfFmMiI") {
				select {
				case got := <-keys:
					if got != want {
						t.Fatalf("key = %q, want %q", got, want)
					}
				case <-time.After(time.Second):
					t.Fatal("raw key required Enter or blocked")
				}
			}
			if _, err := master.Write([]byte(quit)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				t.Fatal("quit did not cancel")
			}
			if err := closeInput(); err != nil {
				t.Fatal(err)
			}
			after, err := term.GetState(int(slave.Fd()))
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("terminal not restored: %v", err)
			}
		})
	}
}

func TestKeyboardIdleCancellationAndNonterminal(t *testing.T) {
	_, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	start := time.Now()
	if err := closeInput(); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("idle reader blocked teardown")
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("cancellation left input raw: %v", err)
	}
	f, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	keys, closeInput, err := openKeyboard(context.Background(), f, func() {})
	if err != nil || keys != nil {
		t.Fatalf("nonterminal input: %v %v", keys, err)
	}
	if err := closeInput(); err != nil {
		t.Fatal(err)
	}
}

func TestKeyboardInterruptedEscape(t *testing.T) {
	for _, input := range []string{"\x1bq", "\x1b[\x03"} {
		t.Run(fmt.Sprintf("input-%q", input), func(t *testing.T) {
			master, slave := testPTY(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			_, closeInput, err := openKeyboard(ctx, slave, cancel)
			if err != nil {
				t.Fatal(err)
			}
			defer closeInput()
			if _, err := master.Write([]byte(input)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				t.Fatal("escape delayed quit")
			}
		})
	}
}

func TestKeyboardQuitBypassesFullEventQueue(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()
	// Do not consume mode events: quitting must work even when the renderer
	// is busy and the event buffer is full.
	if _, err := master.Write([]byte(strings.Repeat("rIsFm", 128) + "\x1b[21~")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("queued mode/info events delayed quit")
	}
}

func TestKeyboardEscapeReportsAndFragmentedF10(t *testing.T) {
	master, slave := testPTY(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keys, closeInput, err := openKeyboard(ctx, slave, cancel)
	if err != nil {
		t.Fatal(err)
	}
	defer closeInput()
	// Mouse releases end in m, and modified keys can contain hotkey letters.
	if _, err := master.Write([]byte("\x1b[<0;10;20m\x1b[1;2R\x1bOPs")); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-keys:
		if got != 's' {
			t.Fatalf("escape report leaked hotkey %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("key after escape reports missing")
	}
	for _, part := range []string{"\x1b", "[", "2", "1"} {
		if _, err := master.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
		if ctx.Err() != nil {
			t.Fatal("incomplete F10 canceled session")
		}
	}
	if _, err := master.Write([]byte("~")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("fragmented F10 did not quit")
	}
}

func TestSessionStartupErrorRestoresInput(t *testing.T) {
	_, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	runner, _ := testRunner(t)
	runner.Binary = "/loom-doom-missing-binary"
	if err := RunSession(context.Background(), runner, Renderer{In: slave, Out: slave}, 35); err == nil {
		t.Fatal("accepted nonexistent runner")
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("error left input raw: %v", err)
	}
}

func TestSessionQuitReapsChildAndRestoresInput(t *testing.T) {
	master, slave := testPTY(t)
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	runner, path := testRunner(t)
	runner.Env = append(runner.Env, "LOOM_DOOM_TEST_WAIT=1")
	// Keep this test independent of any live or stale default capture mapping.
	// A PTY output left undrained could otherwise fill and block Draw.
	out, err := os.CreateTemp(t.TempDir(), "render-output")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RunSession(ctx, runner, Renderer{In: slave, Out: out}, 35) }()
	var pid int
	for ctx.Err() == nil {
		data, err := os.ReadFile(path)
		if err == nil {
			pid, _ = strconv.Atoi(string(data))
		}
		if pid != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := master.Write([]byte("q")); err != nil {
		t.Error(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		cancel()
		if pid != 0 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
		<-done
		t.Fatal("session did not finish after quit")
	}
	if pid == 0 {
		t.Fatal("child did not start")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still exists: %v", err)
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("session left input raw: %v", err)
	}
}

func TestRendererPTYInfoAndTerminalCleanup(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("error-%v", fail), func(t *testing.T) {
			master, slave := testPTY(t)
			reader := makeSHM(t, 2)
			if fail {
				f, err := os.OpenFile(reader.file.Name(), os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteAt([]byte{0, 0, 0, 0}, 8)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			keys := make(chan byte, 2)
			keys <- 'i'
			keys <- 'm'
			done := make(chan error, 1)
			go func() { done <- (Renderer{Out: slave, Mode: RenderHalf, keys: keys}).Run(ctx.Done(), reader, 35) }()
			var output strings.Builder
			finished := false
			var renderErr error
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				poll := []unix.PollFd{{Fd: int32(master.Fd()), Events: unix.POLLIN}}
				if _, err := unix.Poll(poll, 20); err != nil {
					if errors.Is(err, unix.EINTR) {
						continue
					}
					t.Fatal(err)
				}
				if poll[0].Revents&unix.POLLIN != 0 {
					buf := make([]byte, 65536)
					n, err := unix.Read(int(master.Fd()), buf)
					if err != nil {
						if errors.Is(err, unix.EINTR) {
							continue
						}
						t.Fatal(err)
					}
					output.Write(buf[:n])
				}
				if strings.Contains(output.String(), "FPS") {
					cancel()
				}
				if !finished {
					select {
					case renderErr = <-done:
						finished = true
					default:
					}
				}
				if finished && strings.Contains(output.String(), "\x1b[?25h") {
					break
				}
			}
			cancel()
			if !finished {
				renderErr = <-done
			}
			if (renderErr != nil) != fail {
				t.Fatalf("render error = %v", renderErr)
			}
			got := output.String()
			for _, want := range []string{"\x1b[?25l", "\x1b[?7l", "\x1b[?7h", "\x1b[?25h", "\x1b[?1000l", "\x1b[?1006l"} {
				if !strings.Contains(got, want) {
					t.Errorf("missing terminal state sequence %q", want)
				}
			}
			if !fail && (!strings.Contains(got, "\x1b[?1000h") || !strings.Contains(got, "\x1b[?1006h") || !strings.Contains(got, "FPS") || strings.Contains(got, "\x1b[13;1H")) {
				t.Fatal("info missing or drawing overflowed height")
			}
		})
	}
}
