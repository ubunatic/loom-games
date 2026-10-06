package probeb

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"ubunatic.com/loom-games/internal/doom"
)

// CopyCurrentFrame writes one currently published 320x200 RGBA frame as PNG.
// It only reads the frame SHM; it never starts or controls the game.
func CopyCurrentFrame(shmPath, outputPath string) error {
	reader, err := doom.OpenSHMPath(shmPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	frame, err := reader.ReadFrame()
	if err != nil {
		return err
	}
	imageFrame := &image.RGBA{
		Pix:    frame.Pixels,
		Stride: frame.Width * 4,
		Rect:   image.Rect(0, 0, frame.Width, frame.Height),
	}
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create frame PNG: %w", err)
	}
	if err := png.Encode(file, imageFrame); err != nil {
		file.Close()
		return fmt.Errorf("encode frame PNG: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close frame PNG: %w", err)
	}
	return nil
}
