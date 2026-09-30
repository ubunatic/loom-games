package doom

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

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
	var sequence []byte
	var sequenceAt time.Time
	for ctx.Err() == nil {
		if len(sequence) > 0 && time.Since(sequenceAt) > 100*time.Millisecond {
			sequence = nil
		}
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
		key := buf[0]
		// Interrupt remains immediate even inside an incomplete escape report.
		if key == 3 {
			cancel()
			return nil
		}
		if len(sequence) > 0 {
			sequenceAt = time.Now()
			sequence = append(sequence, key)
			if len(sequence) == 2 && key != '[' && key != 'O' {
				sequence = nil
			} else {
				if len(sequence) > 2 && key >= 0x40 && key <= 0x7e {
					if string(sequence) == "\x1b[21~" {
						cancel()
						return nil
					}
					sequence = nil
				}
				if len(sequence) > 64 {
					sequence = nil
				}
				continue
			}
		}
		switch key {
		case 0x1b:
			sequence = append(sequence, key)
			sequenceAt = time.Now()
		case 'q', 'Q':
			cancel()
			return nil
		case 'r', 'R', 's', 'S', 'f', 'F', 'm', 'M', 'i', 'I', 'c', 'C':
			// Coalesce excessive key repeats rather than delaying a queued quit.
			select {
			case keys <- buf[0]:
			default:
			}
		}
	}
	return nil
}
