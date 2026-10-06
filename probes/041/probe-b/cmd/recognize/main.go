package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/png"
	"os"

	"ubunatic.com/loom-games/probes/041/probe-b"
)

func main() {
	home, _ := os.UserHomeDir()
	wadPath := flag.String("wad", home+"/.local/share/games/doom/doom1.wad", "IWAD supplying the HUD templates")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: recognize [-wad doom1.wad] frame.png")
		os.Exit(2)
	}
	wad, err := probeb.OpenWAD(*wadPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	matcher, err := probeb.NewMatcher(wad)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	file, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	frame, _, err := image.Decode(file)
	file.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	result := matcher.Recognize(toRGBA(frame))
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func toRGBA(source image.Image) *image.RGBA {
	if rgba, ok := source.(*image.RGBA); ok {
		return rgba
	}
	bounds := source.Bounds()
	destination := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			destination.Set(x, y, source.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return destination
}
