package doom

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestGameStatsLine(t *testing.T) {
	b := make([]byte, 64)
	for i, v := range []int32{statsKnown | statsPlaying | statsBar, 100, 200, 3, 180, 40, 0, 7, 200, 50, 300, 50, 1<<0 | 1<<1 | 1<<3, 1 << 2} {
		binary.LittleEndian.PutUint32(b[4*i:], uint32(v))
	}
	s := parseGameStats(b)
	want := " HP 100%  ARMOR 200%  AMMO 180 | BULL 180/200  SHEL 40/50  RCKT 7/50  CELL 0/300 | ARMS 2 4 | KEYS red"
	if got := s.line(); got != want || !s.StatusBar || s.Menu {
		t.Fatalf("line = %q (bar %v, menu %v), want %q", got, s.StatusBar, s.Menu, want)
	}
	if got := parseGameStats(make([]byte, 64)); got.Known || !strings.Contains(got.line(), "not in a level") {
		t.Fatalf("zeroed block = %+v", got)
	}
}

func TestStatsReserveOneRow(t *testing.T) {
	for _, s := range []renderState{{}, {info: true}} {
		plain := s.statusHeight(300, 40)
		s.stats.Known = true
		if got := s.statusHeight(300, 40); got != plain+1 {
			t.Fatalf("status height = %d, want %d", got, plain+1)
		}
	}
}
