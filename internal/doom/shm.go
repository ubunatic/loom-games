package doom

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
	"ubunatic.com/loom-games/internal/doom/nativehud"
)

const (
	FrameWidth            = 320
	FrameHeight           = 200
	FaceWidth             = 32
	FaceHeight            = 32
	shmHeaderSize         = 64
	shmPixelSize          = FrameWidth * FrameHeight * 4
	shmStatsOffset        = shmHeaderSize + shmPixelSize
	shmSize               = shmStatsOffset + 64
	shmFaceOffset         = shmSize
	shmFaceSize           = FaceWidth * FaceHeight * 4
	shmOverlaySize        = 512
	shmMenuOverlayTag     = 472
	shmMenuOverlayVersion = 1
	shmMenuOverlayMax     = 32 * 1024
	shmFullSize           = shmSize + shmFaceSize + shmOverlaySize
	defaultSHMPath        = "/dev/shm/loom_doom_shm"
	// FrameSHMEnv passes each session's private framebuffer file path to the engine.
	FrameSHMEnv = "LOOM_DOOM_FRAME_SHM"
	// ParentFDEnv passes the read end of a pipe whose write end only the parent holds.
	ParentFDEnv = "LOOM_DOOM_PARENT_FD"
	// FrameLockFDEnv passes the inherited goom lock file descriptor to the engine subprocess.
	FrameLockFDEnv = "LOOM_DOOM_FRAME_LOCK_FD"
	goomLockName   = "loom_doom_shm.lock"
)

// frameSHMDir is the directory for per-session SHM files; tests override it to
// stay out of /dev/shm.
var (
	frameSHMDir           = "/dev/shm"
	goomLockRetryTimeout  = 3 * time.Second
	errGoomAlreadyRunning = errors.New("another loom-doom game with the built-in goom engine is running, close it first or use another engine")
)

// Input IPC is a single-producer/single-consumer queue. Counters are monotonic
// uint32 values; publishing head transfers ownership of a complete SDL2 event.
const inputCapacity = 256
const inputMotionReserve = 32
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

func (q *inputQueue) free() uint32 {
	head := (*uint32)(unsafe.Pointer(&q.mapped[0]))
	tail := (*uint32)(unsafe.Pointer(&q.mapped[4]))
	used := atomic.LoadUint32(head) - atomic.LoadUint32(tail)
	if used >= inputCapacity {
		return 0
	}
	return inputCapacity - used
}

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

func (q *inputQueue) pushResize(w, h int) error {
	var ev sdlEvent
	binary.LittleEndian.PutUint32(ev[0:4], 0x200) // SDL_WINDOWEVENT
	ev[12] = 5                                    // SDL_WINDOWEVENT_RESIZED
	binary.LittleEndian.PutUint32(ev[16:20], uint32(int32(w)))
	binary.LittleEndian.PutUint32(ev[20:24], uint32(int32(h)))
	return q.push(ev)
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

// Overlay holds optional text/menu overlay metadata exported by goom in FullView mode.
type Overlay struct {
	Message    string
	MenuX      int
	MenuY      int
	MenuItem   int
	MenuSkull  int
	MenuLabels []string
	Native     *nativehud.Menu
}

// Frame is one RGBA framebuffer captured from Chocolate Doom.
type Frame struct {
	Width               int
	Height              int
	Pixels              []byte
	FacePixels          []byte
	Sequence            uint64
	TimestampNS         uint64
	SrcWidth, SrcHeight int
	WinWidth, WinHeight int
	CaptureSource       CaptureSource
	Stats               GameStats
	Overlay             Overlay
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

const (
	frameSHMPrefix = "loom_doom_frame_"
	staleFrameAge  = 10 * time.Second
)

func acquireGoomLock(dir string, timeout time.Duration) (*os.File, error) {
	lockPath := filepath.Join(dir, goomLockName)
	fd, err := syscall.Open(lockPath, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return nil, fmt.Errorf("open goom lock file: %w", err)
	}
	f := os.NewFile(uintptr(fd), lockPath)
	deadline := time.Now().Add(timeout)
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			_ = f.Close()
			return nil, fmt.Errorf("lock goom framebuffer: %w", err)
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			return nil, errGoomAlreadyRunning
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// createFrameBuffer creates a unique mode-0600 framebuffer file in dir and
// holds an exclusive flock on it for the session's lifetime so stale-file
// cleanup never deletes a live session's buffer.
func createFrameBuffer(dir string) (*os.File, error) {
	cleanupStaleFrameBuffers(dir, staleFrameAge)
	f, err := os.CreateTemp(dir, frameSHMPrefix+"*")
	if err != nil {
		return nil, fmt.Errorf("create Doom frame buffer: %w", err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		name := f.Name()
		_ = f.Close()
		_ = os.Remove(name)
		return nil, fmt.Errorf("lock Doom frame buffer: %w", err)
	}
	return f, nil
}

// cleanupStaleFrameBuffers removes dead loom_doom_frame_* files owned by the
// current user that are older than minAge and not locked by any live session.
// It intentionally leaves loom_doom_shm and loom_doom_input_* untouched: older
// loom-doom binaries do not flock input queues, so an unlocked file could still
// belong to a running game.
func cleanupStaleFrameBuffers(dir string, minAge time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	euid := uint32(os.Geteuid())
	now := time.Now()
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, frameSHMPrefix) || !entry.Type().IsRegular() {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != euid {
			continue
		}
		if now.Sub(info.ModTime()) < minAge {
			continue
		}
		fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			continue
		}
		if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
			_ = syscall.Close(fd)
			continue
		}
		var fdStat syscall.Stat_t
		if err := syscall.Fstat(fd, &fdStat); err == nil && fdStat.Ino == stat.Ino && fdStat.Dev == stat.Dev {
			_ = os.Remove(path)
		}
		_ = syscall.Close(fd)
	}
}

// invalidateSHMSequence prevents a prior run's stable frame from being read as
// the first frame of a new session, and wipes any corrupt header bytes left in
// the file. Call before starting the current producer.
func invalidateSHMSequence(path string) error {
	fd, err := syscall.Open(path, syscall.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ENOENT) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open Doom shared memory to invalidate prior frame: %w", err)
	}
	f := os.NewFile(uintptr(fd), path)
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		closeErr := f.Close()
		return errors.Join(fmt.Errorf("stat Doom shared memory to invalidate prior frame: %w", err), closeErr)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		closeErr := f.Close()
		return errors.Join(fmt.Errorf("invalidate Doom shared memory: %s is not a regular file", path), closeErr)
	}
	if int(st.Uid) != os.Geteuid() {
		closeErr := f.Close()
		return errors.Join(fmt.Errorf("invalidate Doom shared memory: %s is owned by uid %d, expected %d", path, st.Uid, os.Geteuid()), closeErr)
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
	if info.Size() < shmHeaderSize+64 {
		f.Close()
		return nil, fmt.Errorf("doom shared memory too small: %d bytes", info.Size())
	}
	mapLen := int(info.Size())
	mapped, err := syscall.Mmap(int(f.Fd()), 0, mapLen, syscall.PROT_READ, syscall.MAP_SHARED)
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
	if r == nil || len(r.mapped) < shmHeaderSize+64 {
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
	if w == 0 || h == 0 || uint64(pitch) != uint64(w)*4 || format != 2 {
		if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
			return Frame{}, ErrTornFrame
		}
		return Frame{}, fmt.Errorf("invalid doom frame header: %dx%d pitch=%d format=%d", w, h, pitch, format)
	}
	pixLen := uint64(w) * uint64(h) * 4
	statsOff := uint64(shmHeaderSize) + pixLen
	statsEnd := statsOff + 64
	faceEnd := statsEnd + uint64(shmFaceSize)
	if statsEnd > uint64(len(r.mapped)) {
		if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
			return Frame{}, ErrTornFrame
		}
		if r.growMapping(statsEnd) {
			return r.readFrame(clone)
		}
		return Frame{}, fmt.Errorf("invalid doom frame header: %dx%d exceeds mapping (%d bytes)", w, h, len(r.mapped))
	}
	frame := Frame{Width: int(w), Height: int(h), Sequence: seq,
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
	frame.Pixels = clone(r.mapped[shmHeaderSize:statsOff])
	frame.Stats = parseGameStats(r.mapped[statsOff:statsEnd])
	if frame.Stats.HasFace && faceEnd <= uint64(len(r.mapped)) {
		frame.FacePixels = clone(r.mapped[statsEnd:faceEnd])
	}
	overlayEnd := faceEnd + uint64(shmOverlaySize)
	if frame.Stats.HasOverlay && overlayEnd <= uint64(len(r.mapped)) {
		raw := r.mapped[faceEnd:overlayEnd]
		frame.Overlay = parseOverlay(raw)
		if raw[shmMenuOverlayTag] == shmMenuOverlayVersion {
			size := uint64(binary.LittleEndian.Uint16(raw[shmMenuOverlayTag+2:]))
			if size >= 10 && size <= shmMenuOverlayMax {
				end := overlayEnd + size
				if end > uint64(len(r.mapped)) && r.growMapping(end) {
					return r.readFrame(clone)
				}
				if end <= uint64(len(r.mapped)) {
					frame.Overlay.Native = parseNativeMenu(r.mapped[overlayEnd:end], clone)
				}
			}
		}
	}
	if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
		return Frame{}, ErrTornFrame
	}
	return frame, nil
}

// growMapping refreshes a reader opened before a dynamic frame resize.
func (r *SHMReader) growMapping(need uint64) bool {
	if r.file == nil {
		return false
	}
	info, err := r.file.Stat()
	if err != nil || uint64(info.Size()) < need {
		return false
	}
	remapped, err := syscall.Mmap(int(r.file.Fd()), 0, int(info.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return false
	}
	_ = syscall.Munmap(r.mapped)
	r.mapped = remapped
	return true
}

func parseNativeMenu(b []byte, clone func([]byte) []byte) *nativehud.Menu {
	if len(b) < 10 {
		return nil
	}
	n := int(binary.LittleEndian.Uint16(b))
	if n == 0 || n > len(b)-10 {
		return nil
	}
	var m nativehud.Menu
	if json.Unmarshal(b[2:2+n], &m) != nil {
		return nil
	}
	b = b[2+n:]
	read := func() (*image.RGBA, bool) {
		if len(b) < 4 {
			return nil, false
		}
		w, h := int(binary.LittleEndian.Uint16(b)), int(binary.LittleEndian.Uint16(b[2:]))
		b = b[4:]
		if w == 0 && h == 0 {
			return nil, true
		}
		if w == 0 || h == 0 || w > len(b)/4/h {
			return nil, false
		}
		n := w * h * 4
		p := &image.RGBA{Pix: clone(b[:n]), Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
		b = b[n:]
		return p, true
	}
	var ok bool
	if m.Logo, ok = read(); !ok {
		return nil
	}
	if m.Cursor, ok = read(); !ok {
		return nil
	}
	switch m.Page {
	case "main":
		if m.Logo == nil || m.Cursor == nil {
			return nil
		}
	case "episode", "skill", "options", "sound":
		if m.Cursor == nil || len(m.Items) == 0 {
			return nil
		}
	case "load", "save":
		if m.Cursor == nil || len(m.Items) == 0 || len(m.Titles) != 1 {
			return nil
		}
		for i := range m.SlotTiles {
			if m.SlotTiles[i], ok = read(); !ok || m.SlotTiles[i] == nil || m.SlotTiles[i].Rect.Dy() != m.SlotTiles[0].Rect.Dy() {
				return nil
			}
		}
	case "prompt":
		if m.Prompt == "" {
			return nil
		}
	}
	if len(b) != 0 {
		return nil
	}
	return &m
}

func parseOverlay(b []byte) Overlay {
	var ov Overlay
	ov.MenuItem = -1
	if len(b) < shmOverlaySize {
		return ov
	}
	msgLen := int(b[0])
	if msgLen > 80 {
		msgLen = 80
	}
	if msgLen > 0 {
		ov.Message = string(b[8 : 8+msgLen])
	}
	menuCount := int(b[2])
	if menuCount > 0 {
		if menuCount > 16 {
			menuCount = 16
		}
		if b[1] != 0xff && int(b[1]) < menuCount {
			ov.MenuItem = int(b[1])
		}
		ov.MenuSkull = int(b[3] & 1)
		ov.MenuX = int(binary.LittleEndian.Uint16(b[4:6]))
		ov.MenuY = int(binary.LittleEndian.Uint16(b[6:8]))
		raw := string(bytes.TrimRight(b[88:472], "\x00"))
		if raw != "" {
			parts := strings.Split(raw, "\n")
			if len(parts) > menuCount {
				parts = parts[:menuCount]
			}
			ov.MenuLabels = parts
		}
	}
	return ov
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
