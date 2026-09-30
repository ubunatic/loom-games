package doom

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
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
			if err == nil && (frame.Sequence != 2 || frame.Pixels[0] != 10 || frame.Pixels[1] != 20 || frame.Pixels[2] != 30) {
				t.Fatalf("unexpected frame: seq=%d rgba=%v", frame.Sequence, frame.Pixels[:4])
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
