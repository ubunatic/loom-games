package main

import (
	"flag"
	"fmt"
	"os"

	"ubunatic.com/loom-games/probes/041/probe-b"
)

func main() {
	home, _ := os.UserHomeDir()
	defaultWAD := home + "/.local/share/games/doom/doom1.wad"
	wadPath := flag.String("wad", defaultWAD, "Doom IWAD used only to compose stand-in frames")
	outputDir := flag.String("out", "probes/041/probe-b/build/stand-ins", "directory for labelled WAD-composed PNG fixtures")
	flag.Parse()
	measurements, err := probeb.GenerateStandIns(*wadPath, *outputDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("stand-in cases=%d errors=%d error_rate=%.2f%% fixtures=%s\n",
		measurements.Cases, measurements.Errors, measurements.ErrorRate*100, *outputDir)
}
