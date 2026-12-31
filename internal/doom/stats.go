package doom

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// GameStats are values the shim reads from the running game, not from pixels.
type GameStats struct {
	// Known is false for binaries the shim cannot inspect, such as stripped ones.
	Known, Playing, Menu, StatusBar bool
	FullView, HasFace, Automap      bool
	HasOverlay                      bool
	Health, Armor, Weapon           int
	Ammo, MaxAmmo                   [4]int // bullets, shells, cells, rockets
	Weapons, Keys                   uint32 // one bit per weapon and key card
}

const (
	statsKnown = 1 << iota
	statsPlaying
	statsMenu
	statsBar
	statsFullView
	statsFace
	statsAutomap
	statsOverlay
)

// parseGameStats decodes the shim's game_stats block.
func parseGameStats(b []byte) GameStats {
	word := func(i int) int { return int(int32(binary.LittleEndian.Uint32(b[4*i:]))) }
	flags := word(0)
	s := GameStats{Known: flags&statsKnown != 0, Playing: flags&statsPlaying != 0,
		Menu: flags&statsMenu != 0, StatusBar: flags&statsBar != 0,
		FullView: flags&statsFullView != 0, HasFace: flags&statsFace != 0,
		Automap: flags&statsAutomap != 0, HasOverlay: flags&statsOverlay != 0,
		Health: word(1), Armor: word(2), Weapon: word(3),
		Weapons: uint32(word(12)), Keys: uint32(word(13))}
	for i := range s.Ammo {
		s.Ammo[i], s.MaxAmmo[i] = word(4+i), word(8+i)
	}
	return s
}

// weaponAmmo maps Doom's weapon numbers to an Ammo index; fist and chainsaw have none.
var weaponAmmo = map[int]int{1: 0, 2: 1, 3: 0, 4: 3, 5: 2, 6: 2, 8: 1}

// line formats the values for the overlay bar.
func (s GameStats) line() string {
	if !s.Playing {
		return " DOOM: not in a level"
	}
	ammo := "-"
	if i, ok := weaponAmmo[s.Weapon]; ok {
		ammo = fmt.Sprint(s.Ammo[i])
	}
	var arms []string
	// Number keys 2 to 7; chainsaw and super shotgun share keys 1 and 3.
	for i, weapon := range []uint32{1 << 1, 1<<2 | 1<<8, 1 << 3, 1 << 4, 1 << 5, 1 << 6} {
		if s.Weapons&weapon != 0 {
			arms = append(arms, fmt.Sprint(i+2))
		}
	}
	line := fmt.Sprintf(" HP %d%%  ARMOR %d%%  AMMO %s | BULL %d/%d  SHEL %d/%d  RCKT %d/%d  CELL %d/%d | ARMS %s",
		s.Health, s.Armor, ammo, s.Ammo[0], s.MaxAmmo[0], s.Ammo[1], s.MaxAmmo[1],
		s.Ammo[3], s.MaxAmmo[3], s.Ammo[2], s.MaxAmmo[2], strings.Join(arms, " "))
	var keys []string
	for i, name := range []string{"blue", "yellow", "red", "blue skull", "yellow skull", "red skull"} {
		if s.Keys&(1<<i) != 0 {
			keys = append(keys, name)
		}
	}
	if len(keys) > 0 {
		line += " | KEYS " + strings.Join(keys, ", ")
	}
	return line
}
