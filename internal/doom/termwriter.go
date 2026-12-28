package doom

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// ErrTerminalStalled reports that the terminal did not take a write in time.
// Callers must not print further messages to it: those could block for ever.
var ErrTerminalStalled = errors.New("timed out writing to terminal")

// errStopped reports that the session ended while a write was still waiting.
var errStopped = errors.New("session stopped during a terminal write")

// terminalWriter performs a session's terminal writes away from its control
// flow, so that a dead link cannot keep the session from seeing a cancel.
// Writes reach the terminal one at a time, in the order they were queued, even
// after their caller stopped waiting. Only one goroutine may queue writes.
type terminalWriter struct {
	out     *os.File
	last    chan struct{} // closed when the latest queued write has returned
	stalled bool          // a bounded write has timed out
}

func (w *terminalWriter) queue(s string) <-chan error {
	previous, done := w.last, make(chan struct{})
	w.last = done
	result := make(chan error, 1)
	go func() {
		defer close(done)
		if previous != nil {
			<-previous
		}
		_, err := w.out.WriteString(s)
		result <- err
	}()
	return result
}

// write waits until s is written or stop is closed.
func (w *terminalWriter) write(stop <-chan struct{}, s string) error {
	select {
	case err := <-w.queue(s):
		return err
	case <-stop:
		return errStopped
	}
}

// writeBounded waits at most timeout for s and everything queued before it.
// Once that has failed, later calls do not wait again while the terminal is
// still stalled, so a session's exit writes share one timeout.
func (w *terminalWriter) writeBounded(s string, timeout time.Duration) error {
	if w.stalled {
		select {
		case <-w.last:
			w.stalled = false
		default:
			timeout = 0
		}
	}
	result := w.queue(s)
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-result:
		return err
	case <-timer.C:
		w.stalled = true
		return fmt.Errorf("%w", ErrTerminalStalled)
	}
}
