package main

import (
	"fmt"
	"os"

	"ubunatic.com/loom-games/probes/041/probe-b"
)

func main() {
	output := "frame.png"
	if len(os.Args) > 1 {
		output = os.Args[1]
	}
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: frame-dump [output.png]")
		os.Exit(2)
	}
	if err := probeb.CopyCurrentFrame("/dev/shm/loom_doom_shm", output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("copied current frame to %s\n", output)
}
