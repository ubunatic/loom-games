package main

import (
	"fmt"
	"os"

	"ubunatic.com/loom-games/probes/041/probe-a"
)

func main() {
	path := "/dev/shm/loom_doom_state_041"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	state, err := probea.ReadState(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("seq=%d tic=%d game_state=%d menu=%t has_player=%t health=%d ammo=%d\n",
		state.Sequence, state.Tic, state.GameState, state.MenuActive, state.HasPlayer, state.Health, state.Ammo)
}
