package probea

import (
	"encoding/binary"
	"strings"
	"testing"
)

func fakeBlock() []byte {
	block := make([]byte, BlockSize)
	binary.LittleEndian.PutUint32(block[0:4], Version)
	binary.LittleEndian.PutUint32(block[4:8], BlockSize)
	binary.LittleEndian.PutUint64(block[8:16], 2)
	binary.LittleEndian.PutUint64(block[16:24], 1234)
	binary.LittleEndian.PutUint32(block[24:28], 0)
	binary.LittleEndian.PutUint32(block[28:32], 1)
	binary.LittleEndian.PutUint32(block[32:36], 1)
	binary.LittleEndian.PutUint32(block[36:40], 87)
	binary.LittleEndian.PutUint32(block[40:44], 26)
	return block
}

func TestReadState(t *testing.T) {
	state, err := ReadState(strings.NewReader(string(fakeBlock())))
	if err != nil {
		t.Fatal(err)
	}
	if state.Sequence != 2 || state.Tic != 1234 || state.MenuActive != true ||
		!state.HasPlayer || state.Health != 87 || state.Ammo != 26 {
		t.Fatalf("unexpected state: %+v", state)
	}
}

func TestReadStateWrongVersion(t *testing.T) {
	block := fakeBlock()
	binary.LittleEndian.PutUint32(block[0:4], Version+1)
	_, err := ReadState(strings.NewReader(string(block)))
	if err == nil || !strings.Contains(err.Error(), "unsupported state block version") {
		t.Fatalf("expected unsupported version error, got %v", err)
	}
}

func TestReadStateShortBlock(t *testing.T) {
	_, err := ReadState(strings.NewReader(string(fakeBlock()[:BlockSize-1])))
	if err == nil || !strings.Contains(err.Error(), "got 63 of 64 bytes") {
		t.Fatalf("expected short block error, got %v", err)
	}
}
