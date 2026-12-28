package doom

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	FrameWidth     = 320
	FrameHeight    = 200
	shmHeaderSize  = 64
	shmPixelSize   = FrameWidth * FrameHeight * 4
	shmStatsOffset = shmHeaderSize + shmPixelSize
	shmSize        = shmStatsOffset + 64
	defaultSHMPath = "/dev/shm/loom_doom_shm"
)

// Input IPC is a single-producer/single-consumer queue. Counters are monotonic
// uint32 values; publishing head transfers ownership of a complete SDL2 event.
const inputCapacity = 256
const inputEventSize = 56
const inputUIEventCapacity = 56
const inputUIHeadOffset = 64 + inputCapacity*inputEventSize
const inputUITailOffset = inputUIHeadOffset + 4
const inputUIEventsOffset = inputUITailOffset + 4
const inputSHMSize = 64 + inputCapacity*inputEventSize + 64

const (
	inputUIHUDCycle uint8 = iota + 1
	inputUIHUDHide
	inputUIRenderToggle
	inputUIRenderModeCycle
)

const (
	inputStatusOffset    = 8
	inputKeysOffset      = 12
	inputMouseOffset     = 16
	inputRequestOffset   = 20
	inputErrorOffset     = 24
	inputErrorSize       = 36
	inputLastInputOffset = 60
)

const captureRequestRegrab uint32 = 1

const inputStatusHUDToggleShift = 8
const inputStatusHUDToggleMask uint32 = 0x7fffff00

const (
	inputStatusBackendSDL3 uint32 = 1 << 5
	inputStatusBackendSDL2 uint32 = 1 << 6
	inputStatusBackendMask        = inputStatusBackendSDL3 | inputStatusBackendSDL2
)

type inputQueue struct {
	file   *os.File
	mapped []byte
}

func createInputQueue(path string) (*inputQueue, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("create Doom input queue: %w", err)
	}
	if err = f.Truncate(inputSHMSize); err != nil {
		f.Close()
		os.Remove(path)
		return nil, err
	}
	m, err := syscall.Mmap(int(f.Fd()), 0, inputSHMSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		os.Remove(path)
		return nil, err
	}
	return &inputQueue{f, m}, nil
}

var errInputQueueFull = errors.New("Doom input queue full")

func (q *inputQueue) push(event sdlEvent) error {
	head := (*uint32)(unsafe.Pointer(&q.mapped[0]))
	tail := (*uint32)(unsafe.Pointer(&q.mapped[4]))
	h := atomic.LoadUint32(head)
	if h-atomic.LoadUint32(tail) >= inputCapacity {
		return errInputQueueFull
	}
	offset := 64 + int(h%inputCapacity)*inputEventSize
	copy(q.mapped[offset:offset+inputEventSize], event[:])
	atomic.StoreUint32(head, h+1)
	eventType := binary.LittleEndian.Uint32(event[:4])
	if eventType == 0x300 || eventType == 0x301 || eventType >= 0x400 && eventType <= 0x403 {
		var ts unix.Timespec
		if unix.ClockGettime(unix.CLOCK_MONOTONIC, &ts) == nil {
			millis := uint32(ts.Sec*1000 + ts.Nsec/1_000_000)
			atomic.StoreUint32((*uint32)(unsafe.Pointer(&q.mapped[inputLastInputOffset])), millis)
		}
	}
	if eventType == 0x300 || eventType == 0x301 {
		atomic.AddUint32((*uint32)(unsafe.Pointer(&q.mapped[inputKeysOffset])), 1)
	} else if eventType >= 0x400 && eventType <= 0x403 {
		atomic.AddUint32((*uint32)(unsafe.Pointer(&q.mapped[inputMouseOffset])), 1)
	}
	return nil
}

func (q *inputQueue) hudToggleCount() uint32 {
	flags := atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputStatusOffset])))
	return (flags & inputStatusHUDToggleMask) >> inputStatusHUDToggleShift
}

func (q *inputQueue) consumeUIEvents() []uint8 {
	head := atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputUIHeadOffset])))
	tail := atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputUITailOffset])))
	if head-tail > inputUIEventCapacity {
		tail = head - inputUIEventCapacity
	}
	actions := make([]uint8, 0, head-tail)
	for tail != head {
		actions = append(actions, q.mapped[inputUIEventsOffset+int(tail%inputUIEventCapacity)])
		tail++
	}
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&q.mapped[inputUITailOffset])), tail)
	return actions
}

func (q *inputQueue) inputCounters() (uint32, uint32) {
	return atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputKeysOffset]))),
		atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputMouseOffset])))
}

func (q *inputQueue) lastInputTimestamp() uint32 {
	return atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputLastInputOffset])))
}

func (q *inputQueue) lastInputLatencyMS() (float64, bool) {
	stamp := q.lastInputTimestamp()
	if stamp == 0 {
		return 0, false
	}
	var now unix.Timespec
	if unix.ClockGettime(unix.CLOCK_MONOTONIC, &now) != nil {
		return 0, false
	}
	millis := uint32(now.Sec*1000 + now.Nsec/1_000_000)
	return float64(uint32(millis - stamp)), true
}

func (q *inputQueue) captureStatus() (flags, keys, mouse uint32, lastError string) {
	flags = atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputStatusOffset])))
	keys = atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputKeysOffset])))
	mouse = atomic.LoadUint32((*uint32)(unsafe.Pointer(&q.mapped[inputMouseOffset])))
	if flags&16 != 0 {
		lastError = strings.TrimRight(string(q.mapped[inputErrorOffset:inputErrorOffset+inputErrorSize]), "\x00")
	}
	return flags, keys, mouse, lastError
}

func (q *inputQueue) requestCaptureRegrab() {
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&q.mapped[inputRequestOffset])), captureRequestRegrab)
}

func (q *inputQueue) close() error {
	path := q.file.Name()
	return errors.Join(syscall.Munmap(q.mapped), q.file.Close(), os.Remove(path))
}

var (
	ErrUninitialized = errors.New("doom shared memory is not initialized")
	ErrTornFrame     = errors.New("doom shared memory frame changed while reading")
)

// Frame is one RGBA framebuffer captured from Chocolate Doom.
type Frame struct {
	Width               int
	Height              int
	Pixels              []byte
	Sequence            uint64
	TimestampNS         uint64
	SrcWidth, SrcHeight int
	WinWidth, WinHeight int
	CaptureSource       CaptureSource
	Stats               GameStats
}

// CaptureSource identifies the SDL capture path used for a frame.
type CaptureSource uint32

const (
	CaptureTexture CaptureSource = iota
	CaptureWindow
	CaptureSurface
	CaptureDummy
)

func (source CaptureSource) String() string {
	switch source {
	case CaptureTexture:
		return "texture"
	case CaptureWindow:
		return "window backpath"
	case CaptureSurface:
		return "surface"
	case CaptureDummy:
		return "dummy"
	default:
		return "unknown"
	}
}

// SHMReader maps and reads the capture shim's shared framebuffer.
type SHMReader struct {
	file   *os.File
	mapped []byte
}

// OpenSHM maps the default capture shim shared-memory object.
func OpenSHM() (*SHMReader, error) { return OpenSHMPath(defaultSHMPath) }

// invalidateSHMSequence prevents a prior run's stable frame from being read as
// the first frame of a new session, and wipes any corrupt header bytes left in
// the file. Call before starting the current producer.
func invalidateSHMSequence(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open Doom shared memory to invalidate prior frame: %w", err)
	}
	n, writeErr := f.WriteAt(make([]byte, shmHeaderSize), 0)
	closeErr := f.Close()
	if writeErr != nil {
		return errors.Join(fmt.Errorf("invalidate prior Doom frame sequence: %w", writeErr), closeErr)
	}
	if n != shmHeaderSize {
		return errors.Join(fmt.Errorf("invalidate prior Doom frame header: wrote %d of %d bytes", n, shmHeaderSize), closeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close Doom shared memory after invalidation: %w", closeErr)
	}
	return nil
}

// OpenSHMPath maps a shared-memory file path, primarily for controlled callers and tests.
func OpenSHMPath(path string) (*SHMReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open doom shared memory: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("stat doom shared memory: %w", err)
	}
	if info.Size() < shmSize {
		f.Close()
		return nil, fmt.Errorf("doom shared memory too small: %d bytes", info.Size())
	}
	mapped, err := syscall.Mmap(int(f.Fd()), 0, shmSize, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("map doom shared memory: %w", err)
	}
	return &SHMReader{file: f, mapped: mapped}, nil
}

// ReadFrame copies one stable, initialized frame from the mapping.
func (r *SHMReader) ReadFrame() (Frame, error) {
	return r.readFrame(bytes.Clone)
}

func (r *SHMReader) readFrame(clone func([]byte) []byte) (Frame, error) {
	if r == nil || len(r.mapped) < shmSize {
		return Frame{}, ErrUninitialized
	}
	seq := atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0])))
	if seq == 0 {
		return Frame{}, ErrUninitialized
	}
	if seq&1 != 0 {
		return Frame{}, ErrTornFrame
	}
	w := binary.LittleEndian.Uint32(r.mapped[8:12])
	h := binary.LittleEndian.Uint32(r.mapped[12:16])
	pitch := binary.LittleEndian.Uint32(r.mapped[16:20])
	format := binary.LittleEndian.Uint32(r.mapped[20:24])
	if w != FrameWidth || h != FrameHeight || pitch != FrameWidth*4 || format != 2 {
		if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
			return Frame{}, ErrTornFrame
		}
		return Frame{}, fmt.Errorf("invalid doom frame header: %dx%d pitch=%d format=%d", w, h, pitch, format)
	}
	frame := Frame{Width: FrameWidth, Height: FrameHeight, Sequence: seq,
		TimestampNS:   binary.LittleEndian.Uint64(r.mapped[24:32]),
		SrcWidth:      int(binary.LittleEndian.Uint32(r.mapped[32:36])),
		SrcHeight:     int(binary.LittleEndian.Uint32(r.mapped[36:40])),
		WinWidth:      int(binary.LittleEndian.Uint32(r.mapped[40:44])),
		WinHeight:     int(binary.LittleEndian.Uint32(r.mapped[44:48])),
		CaptureSource: CaptureSource(binary.LittleEndian.Uint32(r.mapped[48:52])),
	}
	// Older producers and dummy mappings leave the reserved metadata zeroed.
	if frame.SrcWidth == 0 || frame.SrcHeight == 0 {
		frame.SrcWidth, frame.SrcHeight = frame.Width, frame.Height
	}
	frame.Pixels = clone(r.mapped[shmHeaderSize:shmStatsOffset])
	frame.Stats = parseGameStats(r.mapped[shmStatsOffset:shmSize])
	if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
		return Frame{}, ErrTornFrame
	}
	return frame, nil
}

// Close unmaps and closes the shared-memory file.
func (r *SHMReader) Close() error {
	if r == nil {
		return nil
	}
	var err error
	if len(r.mapped) != 0 {
		err = syscall.Munmap(r.mapped)
		r.mapped = nil
	}
	if r.file != nil {
		if e := r.file.Close(); err == nil {
			err = e
		}
		r.file = nil
	}
	return err
}
