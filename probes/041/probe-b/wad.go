package probeb

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
)

const (
	frameWidth  = 320
	frameHeight = 200
	barTop      = 168
)

type WAD struct {
	data     []byte
	lumps    map[string][]byte
	colors   color.Palette
	palettes []color.Palette
}

type Patch struct {
	pixels     *image.RGBA
	indices    *image.Gray
	leftOffset int
	topOffset  int
}

func OpenWAD(path string) (*WAD, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 12 || string(data[:4]) != "IWAD" && string(data[:4]) != "PWAD" {
		return nil, fmt.Errorf("%s is not a Doom WAD", path)
	}
	count := int(binary.LittleEndian.Uint32(data[4:8]))
	directory := int(binary.LittleEndian.Uint32(data[8:12]))
	if count < 0 || directory < 0 || directory+count*16 > len(data) {
		return nil, fmt.Errorf("invalid WAD directory")
	}
	wad := &WAD{data: data, lumps: make(map[string][]byte)}
	for i := 0; i < count; i++ {
		entry := directory + i*16
		start := int(binary.LittleEndian.Uint32(data[entry : entry+4]))
		size := int(binary.LittleEndian.Uint32(data[entry+4 : entry+8]))
		name := strings.TrimRight(string(data[entry+8:entry+16]), "\x00")
		if start < 0 || size < 0 || start+size > len(data) {
			return nil, fmt.Errorf("invalid WAD lump %q bounds", name)
		}
		wad.lumps[strings.ToUpper(name)] = data[start : start+size]
	}
	palette, ok := wad.lumps["PLAYPAL"]
	if !ok || len(palette) < 768 {
		return nil, fmt.Errorf("WAD has no complete PLAYPAL palette")
	}
	for offset := 0; offset+768 <= len(palette); offset += 768 {
		colors := make(color.Palette, 256)
		for i := range colors {
			colors[i] = color.RGBA{palette[offset+i*3], palette[offset+i*3+1], palette[offset+i*3+2], 255}
		}
		wad.palettes = append(wad.palettes, colors)
	}
	wad.colors = wad.palettes[0]
	return wad, nil
}

func (wad *WAD) patch(name string) (Patch, error) {
	data, ok := wad.lumps[strings.ToUpper(name)]
	if !ok {
		return Patch{}, fmt.Errorf("WAD has no %s lump", name)
	}
	if len(data) < 8 {
		return Patch{}, fmt.Errorf("WAD %s lump is too short", name)
	}
	width := int(int16(binary.LittleEndian.Uint16(data[0:2])))
	height := int(int16(binary.LittleEndian.Uint16(data[2:4])))
	left := int(int16(binary.LittleEndian.Uint16(data[4:6])))
	top := int(int16(binary.LittleEndian.Uint16(data[6:8])))
	if width <= 0 || height <= 0 || width > frameWidth || height > frameHeight || 8+width*4 > len(data) {
		return Patch{}, fmt.Errorf("WAD %s has invalid patch dimensions %dx%d", name, width, height)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	indices := image.NewGray(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		column := int(binary.LittleEndian.Uint32(data[8+x*4 : 12+x*4]))
		if column < 8+width*4 || column >= len(data) {
			return Patch{}, fmt.Errorf("WAD %s has invalid column %d", name, x)
		}
		previousTop := -1
		for offset := column; ; {
			if offset >= len(data) {
				return Patch{}, fmt.Errorf("WAD %s has unterminated column %d", name, x)
			}
			topDelta := int(data[offset])
			if topDelta == 255 {
				break
			}
			if offset+3 >= len(data) {
				return Patch{}, fmt.Errorf("WAD %s has truncated post", name)
			}
			length := int(data[offset+1])
			if offset+length+4 >= len(data) {
				return Patch{}, fmt.Errorf("WAD %s has truncated post pixels", name)
			}
			if topDelta <= previousTop {
				topDelta += previousTop
			}
			previousTop = topDelta
			for y := 0; y < length; y++ {
				if topDelta+y < height {
					index := data[offset+3+y]
					img.Set(x, topDelta+y, wad.colors[index])
					indices.SetGray(x, topDelta+y, color.Gray{Y: index})
				}
			}
			offset += length + 4
		}
	}
	return Patch{pixels: img, indices: indices, leftOffset: left, topOffset: top}, nil
}

func (wad *WAD) requiredPatches(names ...string) (map[string]Patch, error) {
	patches := make(map[string]Patch, len(names))
	for _, name := range names {
		patch, err := wad.patch(name)
		if err != nil {
			return nil, err
		}
		patches[name] = patch
	}
	return patches, nil
}

func drawPatch(dst *image.RGBA, patch Patch, x, y int) {
	imgBounds := patch.pixels.Bounds()
	x -= patch.leftOffset
	y -= patch.topOffset
	for py := imgBounds.Min.Y; py < imgBounds.Max.Y; py++ {
		for px := imgBounds.Min.X; px < imgBounds.Max.X; px++ {
			source := patch.pixels.RGBAAt(px, py)
			if source.A == 0 {
				continue
			}
			dx, dy := x+px, y+py
			if image.Pt(dx, dy).In(dst.Bounds()) {
				dst.SetRGBA(dx, dy, source)
			}
		}
	}
}

func (wad *WAD) composeStatusbar(patches map[string]Patch, health, ammo int, keys [3]bool) *image.RGBA {
	frame := image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight))
	drawPatch(frame, patches["STBAR"], 0, barTop)
	drawNumber := func(value, x, y int) {
		if value < 0 {
			return
		}
		if value == 0 {
			drawPatch(frame, patches["STTNUM0"], x-14, y)
			return
		}
		for place := 0; value > 0 && place < 3; place++ {
			digit := value % 10
			value /= 10
			drawPatch(frame, patches[fmt.Sprintf("STTNUM%d", digit)], x-14*(place+1), y)
		}
	}
	drawNumber(health, 90, 171)
	drawPatch(frame, patches["STTPRCNT"], 90, 171)
	drawNumber(ammo, 44, 171)
	for slot, present := range keys {
		if present {
			drawPatch(frame, patches[fmt.Sprintf("STKEYS%d", slot)], 239, 171+slot*10)
		}
	}
	return frame
}
