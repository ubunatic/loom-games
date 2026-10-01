package probea

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	BlockSize = 64
	Version   = 1
	seqOffset = 8
)

var ErrUnstable = errors.New("state block changed while reading")

// State is the version 1 Chocolate Doom probe snapshot.
type State struct {
	Sequence   uint64
	Tic        uint64
	GameState  int32
	MenuActive bool
	HasPlayer  bool
	Health     int32
	Ammo       int32
}

// ReadState reads a stable snapshot from a POSIX shared memory file or test block.
func ReadState(r io.ReaderAt) (State, error) {
	var seqBytes [8]byte
	for range 3 {
		if _, err := r.ReadAt(seqBytes[:], seqOffset); err != nil {
			return State{}, fmt.Errorf("read state sequence: %w", err)
		}
		before := binary.LittleEndian.Uint64(seqBytes[:])
		if before&1 != 0 {
			continue
		}

		block := make([]byte, BlockSize)
		if n, err := r.ReadAt(block, 0); err != nil {
			if n != BlockSize {
				return State{}, fmt.Errorf("read state block: got %d of %d bytes: %w", n, BlockSize, err)
			}
		} else if n != BlockSize {
			return State{}, fmt.Errorf("read state block: got %d of %d bytes", n, BlockSize)
		}

		version := binary.LittleEndian.Uint32(block[0:4])
		if version != Version {
			return State{}, fmt.Errorf("unsupported state block version %d", version)
		}
		if size := binary.LittleEndian.Uint32(block[4:8]); size != BlockSize {
			return State{}, fmt.Errorf("invalid state block size %d", size)
		}

		if _, err := r.ReadAt(seqBytes[:], seqOffset); err != nil {
			return State{}, fmt.Errorf("recheck state sequence: %w", err)
		}
		after := binary.LittleEndian.Uint64(seqBytes[:])
		if before != after || after&1 != 0 {
			continue
		}

		return State{
			Sequence:   after,
			Tic:        binary.LittleEndian.Uint64(block[16:24]),
			GameState:  int32(binary.LittleEndian.Uint32(block[24:28])),
			MenuActive: binary.LittleEndian.Uint32(block[28:32]) != 0,
			HasPlayer:  binary.LittleEndian.Uint32(block[32:36]) != 0,
			Health:     int32(binary.LittleEndian.Uint32(block[36:40])),
			Ammo:       int32(binary.LittleEndian.Uint32(block[40:44])),
		}, nil
	}
	return State{}, ErrUnstable
}
