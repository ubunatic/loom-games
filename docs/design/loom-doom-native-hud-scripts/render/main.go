// render FILE.ansi OUT.png: cells 20x40, blocks/sextants drawn exactly, text with Noto Sans Mono.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

func main() {
	raw, _ := os.ReadFile("/usr/share/fonts/noto/NotoSansMono-Regular.ttf")
	f, err := opentype.Parse(raw)
	if err != nil {
		panic(err)
	}
	face, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: 33.3, DPI: 72})
	data, _ := os.ReadFile(os.Args[1])
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	img := image.NewRGBA(image.Rect(0, 0, 170*20, len(lines)*40))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	var buf sfnt.Buffer
	rawBold, _ := os.ReadFile("/usr/share/fonts/noto/NotoSansMono-Bold.ttf")
	fb, err := opentype.Parse(rawBold)
	if err != nil {
		panic(err)
	}
	boldFace, _ := opentype.NewFace(fb, &opentype.FaceOptions{Size: 33.3, DPI: 72})
	bold := false
	for row, line := range lines {
		fg, bg := color.RGBA{200, 200, 200, 255}, color.RGBA{0, 0, 0, 255}
		col := 0
		for len(line) > 0 {
			if strings.HasPrefix(line, "\x1b[") {
				end := strings.IndexByte(line, 'm')
				var p []int
				for _, s := range strings.Split(line[2:end], ";") {
					n, _ := strconv.Atoi(s)
					p = append(p, n)
				}
				if len(p) == 1 && p[0] == 1 {
					bold = true
				} else if len(p) == 1 && p[0] == 22 {
					bold = false
				} else if len(p) == 1 {
					bold = false
					fg, bg = color.RGBA{200, 200, 200, 255}, color.RGBA{0, 0, 0, 255}
				}
				for len(p) >= 5 {
					c := color.RGBA{uint8(p[2]), uint8(p[3]), uint8(p[4]), 255}
					if p[0] == 38 {
						fg = c
					} else {
						bg = c
					}
					p = p[5:]
				}
				line = line[end+1:]
				continue
			}
			r, n := utf8.DecodeRuneInString(line)
			line = line[n:]
			x, y := col*20, row*40
			col++
			fill := func(x0, y0, x1, y1 int, c color.RGBA) {
				draw.Draw(img, image.Rect(x+x0, y+y0, x+x1, y+y1), image.NewUniform(c), image.Point{}, draw.Src)
			}
			fill(0, 0, 20, 40, bg)
			mask := -1
			switch {
			case r == ' ':
				mask = 0
			case r == '█':
				mask = 63
			case r == '▌':
				mask = 21
			case r == '▐':
				mask = 42
			case r >= 0x1FB00 && r <= 0x1FB3B:
				mask = int(r-0x1FB00) + 1
				if mask >= 21 {
					mask++
				}
				if mask >= 42 {
					mask++
				}
			}
			if mask >= 0 {
				for b := range 6 {
					if mask>>b&1 == 1 {
						i, j := b%2, b/2
						fill(i*10, j*40/3, i*10+10, (j+1)*40/3, fg)
					}
				}
				continue
			}
			if g, _ := f.GlyphIndex(&buf, r); g == 0 {
				fmt.Printf("missing glyph U+%04X\n", r)
			}
			d := font.Drawer{Dst: img, Src: image.NewUniform(fg), Face: face, Dot: fixed.P(x, y+31)}
			if bold {
				d.Face = boldFace
			}
			d.DrawString(string(r))
		}
	}
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	png.Encode(out, img)
}
