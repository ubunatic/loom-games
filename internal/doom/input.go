package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// openKeyboard owns terminal input for the session. Polling bounds shutdown
// latency without closing stdin or leaving a blocked reader behind.
func openKeyboard(ctx context.Context, in *os.File, cancel context.CancelFunc) (<-chan byte, func() error, error) {
	if in == nil {
		in = os.Stdin
	}
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return nil, func() error { return nil }, nil
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, nil, fmt.Errorf("keyboard raw mode: %w", err)
	}
	inputCtx, stop := context.WithCancel(ctx)
	keys := make(chan byte, 32)
	done := make(chan struct{})
	var readErr error
	go func() {
		defer close(done)
		defer close(keys)
		readErr = readKeys(inputCtx, fd, keys, cancel)
		if readErr != nil {
			cancel()
		}
	}()
	var once sync.Once
	var closeErr error
	closeInput := func() error {
		once.Do(func() {
			stop()
			<-done
			closeErr = errors.Join(readErr, term.Restore(fd, state))
		})
		return closeErr
	}
	return keys, closeInput, nil
}

func readKeys(ctx context.Context, fd int, keys chan<- byte, cancel context.CancelFunc) error {
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	var buf [1]byte
	for ctx.Err() == nil {
		n, err := unix.Poll(poll, 20)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("poll keyboard: %w", err)
		}
		if n == 0 {
			continue
		}
		if poll[0].Revents&unix.POLLNVAL != 0 {
			return fmt.Errorf("keyboard descriptor closed")
		}
		if poll[0].Revents&unix.POLLIN == 0 {
			return fmt.Errorf("keyboard disconnected")
		}
		n, err = unix.Read(fd, buf[:])
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read keyboard: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("keyboard reached EOF")
		}
		switch buf[0] {
		case 'q', 'Q', 3:
			cancel()
			return nil
		case 'm', 'M', 'i', 'I':
			// Coalesce excessive key repeats rather than delaying a queued quit.
			select {
			case keys <- buf[0]:
			default:
			}
		}
	}
	return nil
}
