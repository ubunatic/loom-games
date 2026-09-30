package doom

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	FrameWidth    = 320
	FrameHeight   = 200
	shmHeaderSize = 64
	shmPixelSize  = FrameWidth * FrameHeight * 4
	shmSize       = shmHeaderSize + shmPixelSize
)

var (
	ErrUninitialized = errors.New("doom shared memory is not initialized")
	ErrTornFrame     = errors.New("doom shared memory frame changed while reading")
)

// Frame is one RGBA framebuffer captured from Chocolate Doom.
type Frame struct {
	Width    int
	Height   int
	Pixels   []byte
	Sequence uint64
}

// SHMReader maps and reads the capture shim's shared framebuffer.
type SHMReader struct {
	file   *os.File
	mapped []byte
}

// OpenSHM maps the default capture shim shared-memory object.
func OpenSHM() (*SHMReader, error) { return OpenSHMPath("/dev/shm/loom_doom_shm") }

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
	pixels := clone(r.mapped[shmHeaderSize:shmSize])
	if atomic.LoadUint64((*uint64)(unsafe.Pointer(&r.mapped[0]))) != seq {
		return Frame{}, ErrTornFrame
	}
	return Frame{Width: FrameWidth, Height: FrameHeight, Pixels: pixels, Sequence: seq}, nil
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
