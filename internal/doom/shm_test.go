package doom

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"
)

func makeSHM(t *testing.T, seq uint64) *SHMReader {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shm")
	data := make([]byte, shmSize)
	binary.LittleEndian.PutUint64(data[0:8], seq)
	binary.LittleEndian.PutUint32(data[8:12], FrameWidth)
	binary.LittleEndian.PutUint32(data[12:16], FrameHeight)
	binary.LittleEndian.PutUint32(data[16:20], FrameWidth*4)
	binary.LittleEndian.PutUint32(data[20:24], 2)
	binary.LittleEndian.PutUint64(data[24:32], 123456789)
	data[shmHeaderSize], data[shmHeaderSize+1], data[shmHeaderSize+2], data[shmHeaderSize+3] = 10, 20, 30, 255
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := OpenSHMPath(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

func TestReadFrameRejectsChangedSequence(t *testing.T) {
	r := makeSHM(t, 2)
	// Use a second writable mapping to mimic an external producer without a
	// Go data race. Change the sequence exactly during the pixel copy.
	f, err := os.OpenFile(r.file.Name(), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, err := syscall.Mmap(int(f.Fd()), 0, shmSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Munmap(m)
	_, err = r.readFrame(func(p []byte) []byte {
		pixels := bytes.Clone(p)
		atomic.StoreUint64((*uint64)(unsafe.Pointer(&m[0])), 4)
		return pixels
	})
	if !errors.Is(err, ErrTornFrame) {
		t.Fatalf("got %v, want torn frame", err)
	}
}

func TestInvalidateSHMSequenceHidesPreviousRunFrame(t *testing.T) {
	r := makeSHM(t, 2)
	oldFrame, err := r.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	if oldFrame.Sequence != 2 || !bytes.Equal(oldFrame.Pixels[:4], []byte{10, 20, 30, 255}) {
		t.Fatalf("baseline did not expose the old frame: seq=%d rgba=%v", oldFrame.Sequence, oldFrame.Pixels[:4])
	}

	if err := invalidateSHMSequence(r.file.Name()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadFrame(); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("previous-run frame remained readable after invalidation: %v", err)
	}
}

func TestReadFrameRejectsMalformedHeaders(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int64
		value  uint32
	}{
		{"width", 8, 0}, {"height", 12, 201}, {"short pitch", 16, 1},
		{"oversized pitch", 16, 0xffffffff}, {"format", 20, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := makeSHM(t, 2)
			f, err := os.OpenFile(r.file.Name(), os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			data := make([]byte, 4)
			binary.LittleEndian.PutUint32(data, tc.value)
			if _, err := f.WriteAt(data, tc.offset); err != nil {
				t.Fatal(err)
			}
			if _, err := r.ReadFrame(); err == nil {
				t.Fatal("accepted malformed header")
			}
		})
	}
}

func TestFrameCopyAndClose(t *testing.T) {
	r := makeSHM(t, 2)
	a, err := r.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	a.Pixels[0] = 99
	b, err := r.ReadFrame()
	if err != nil || b.Pixels[0] != 10 {
		t.Fatalf("frame aliases mapping: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadFrame(); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("closed reader: %v", err)
	}
}

func TestConsumeUIEventsPreservesCaptureKeyOrder(t *testing.T) {
	queue := &inputQueue{mapped: make([]byte, inputSHMSize)}
	queue.mapped[inputUIEventsOffset] = inputUIHUDHide
	queue.mapped[inputUIEventsOffset+1] = inputUIHUDCycle
	queue.mapped[inputUIEventsOffset+2] = inputUIRenderToggle
	atomic.StoreUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputUIHeadOffset])), 3)
	got := queue.consumeUIEvents()
	want := []uint8{inputUIHUDHide, inputUIHUDCycle, inputUIRenderToggle}
	if !bytes.Equal(got, want) {
		t.Fatalf("UI actions = %v, want %v", got, want)
	}
	if tail := atomic.LoadUint32((*uint32)(unsafe.Pointer(&queue.mapped[inputUITailOffset]))); tail != 3 {
		t.Fatalf("UI action tail = %d, want 3", tail)
	}
}

func TestReadFrameSeqlock(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seq     uint64
		wantErr error
	}{{"stable", 2, nil}, {"uninitialized", 0, ErrUninitialized}, {"writer active", 3, ErrTornFrame}} {
		t.Run(tc.name, func(t *testing.T) {
			frame, err := makeSHM(t, tc.seq).ReadFrame()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (frame.Sequence != 2 || frame.TimestampNS != 123456789 || frame.Pixels[0] != 10 || frame.Pixels[1] != 20 || frame.Pixels[2] != 30) {
				t.Fatalf("unexpected frame: seq=%d timestamp=%d rgba=%v", frame.Sequence, frame.TimestampNS, frame.Pixels[:4])
			}
		})
	}
}

func TestOpenSHMRejectsShortFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "small")
	if err := os.WriteFile(path, []byte{1}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSHMPath(path); err == nil {
		t.Fatal("expected short file error")
	}
}

func TestReadFrameMetadata(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		metadata                               [5]uint32
		wantSrcW, wantSrcH, wantWinW, wantWinH int
		wantSource                             CaptureSource
	}{
		{"legacy", [5]uint32{}, 320, 200, 0, 0, CaptureTexture},
		{"texture", [5]uint32{320, 200, 1600, 1200, 0}, 320, 200, 1600, 1200, CaptureTexture},
		{"window", [5]uint32{320, 200, 1600, 1200, 1}, 320, 200, 1600, 1200, CaptureWindow},
		{"surface", [5]uint32{640, 400, 0, 0, 2}, 640, 400, 0, 0, CaptureSurface},
		{"partial source", [5]uint32{320, 0, 1600, 0, 99}, 320, 200, 1600, 0, CaptureSource(99)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := makeSHM(t, 2)
			f, err := os.OpenFile(r.file.Name(), os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			data := make([]byte, 20)
			for i, value := range tc.metadata {
				binary.LittleEndian.PutUint32(data[i*4:], value)
			}
			if _, err := f.WriteAt(data, 32); err != nil {
				t.Fatal(err)
			}
			frame, err := r.ReadFrame()
			if err != nil {
				t.Fatal(err)
			}
			if frame.SrcWidth != tc.wantSrcW || frame.SrcHeight != tc.wantSrcH ||
				frame.WinWidth != tc.wantWinW || frame.WinHeight != tc.wantWinH || frame.CaptureSource != tc.wantSource {
				t.Fatalf("metadata = %+v", frame)
			}
		})
	}
}

func TestInvalidateSHMSequenceClearsCorruptHeader(t *testing.T) {
	r := makeSHM(t, 2)
	f, err := os.OpenFile(r.file.Name(), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteAt(bytes.Repeat([]byte(" "), shmHeaderSize), 0); err != nil {
		t.Fatal(err)
	}
	if err := invalidateSHMSequence(r.file.Name()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadFrame(); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("corrupt header survived invalidation: %v", err)
	}
	if !bytes.Equal(r.mapped[:shmHeaderSize], make([]byte, shmHeaderSize)) {
		t.Fatal("header not zeroed")
	}
}

func TestReadFrameDynamicSizeAndFace(t *testing.T) {
	const w, h = 426, 200
	pixLen := w * h * 4
	statsOff := shmHeaderSize + pixLen
	faceOff := statsOff + 64
	data := make([]byte, faceOff+shmFaceSize)
	binary.LittleEndian.PutUint64(data[0:8], 6)
	binary.LittleEndian.PutUint32(data[8:12], w)
	binary.LittleEndian.PutUint32(data[12:16], h)
	binary.LittleEndian.PutUint32(data[16:20], w*4)
	binary.LittleEndian.PutUint32(data[20:24], 2)
	data[shmHeaderSize], data[shmHeaderSize+1], data[shmHeaderSize+2], data[shmHeaderSize+3] = 1, 2, 3, 255
	binary.LittleEndian.PutUint32(data[statsOff:statsOff+4], statsKnown|statsPlaying|statsFullView|statsFace)
	binary.LittleEndian.PutUint32(data[statsOff+4:statsOff+8], 87)
	data[faceOff], data[faceOff+1], data[faceOff+2], data[faceOff+3] = 9, 8, 7, 255

	path := filepath.Join(t.TempDir(), "shm-wide")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := OpenSHMPath(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	frame, err := r.ReadFrame()
	if err != nil {
		t.Fatal(err)
	}
	if frame.Width != w || frame.Height != h || len(frame.Pixels) != pixLen {
		t.Fatalf("got %dx%d (%d px bytes), want %dx%d (%d)", frame.Width, frame.Height, len(frame.Pixels), w, h, pixLen)
	}
	if !frame.Stats.HasFace || !frame.Stats.FullView || frame.Stats.Health != 87 {
		t.Fatalf("unexpected stats: %+v", frame.Stats)
	}
	if !bytes.Equal(frame.FacePixels[:4], []byte{9, 8, 7, 255}) {
		t.Fatalf("unexpected face pixels: %v", frame.FacePixels[:4])
	}
}

func TestRunnerGoomArgs(t *testing.T) {
	r := Runner{Engine: EngineGoom, Scale: 2, Aspect: "160:90", Width: 320, Height: 144, FullView: true}
	got := r.goomArgs([]string{"-nosound"})
	want := []string{"-nosound", "-scale", "2", "-aspect", "160:90", "-width", "320", "-height", "144", "-fullview"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	// Default scale=0/1 and empty aspect/fullview omit flags.
	r2 := Runner{Engine: EngineGoom, Scale: 1}
	if got := r2.goomArgs(nil); len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

func TestPushResizeEvent(t *testing.T) {
	q := &inputQueue{mapped: make([]byte, inputSHMSize)}
	if err := q.pushResize(320, 144); err != nil {
		t.Fatal(err)
	}
	ev := q.mapped[64 : 64+inputEventSize]
	if got := binary.LittleEndian.Uint32(ev[0:4]); got != 0x200 {
		t.Fatalf("event type = %#x, want 0x200", got)
	}
	if ev[12] != 5 {
		t.Fatalf("window event = %d, want 5", ev[12])
	}
	if w, h := binary.LittleEndian.Uint32(ev[16:20]), binary.LittleEndian.Uint32(ev[20:24]); w != 320 || h != 144 {
		t.Fatalf("size = %dx%d, want 320x144", w, h)
	}
}
