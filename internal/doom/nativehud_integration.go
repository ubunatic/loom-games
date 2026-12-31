package doom

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"

	"ubunatic.com/cati/v1/sextant"
	"ubunatic.com/loom-games/internal/doom/nativehud"
	"ubunatic.com/loom-games/internal/spec"
)

func nativeHUDEnabled() bool {
	return os.Getenv("LOOM_DOOM_NATIVE_HUD") == "1"
}

func newNativeHUDRenderer() (*nativehud.CachedRenderer, error) {
	s, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		return nil, err
	}
	rnd, err := nativehud.New(s)
	if err != nil {
		return nil, err
	}
	return nativehud.NewCached(rnd, 64), nil
}

func newNativeFontRenderer() (*nativehud.FontRenderer, error) {
	fonts, err := spec.LoadDoomNativeFontsSpec()
	if err != nil {
		return nil, err
	}
	hud, err := spec.LoadDoomNativeHUDSpec()
	if err != nil {
		return nil, err
	}
	return nativehud.NewFontRenderer(fonts, hud.Big)
}

func (s renderState) applyNativeFonts(frame *Frame) {
	if s.nativeFonts == nil || !frame.Stats.HasOverlay || len(frame.Pixels) < frame.Width*frame.Height*4 {
		return
	}
	if frame.Overlay.Message != "" {
		s.nativeFonts.DrawSTCFNRGBA(frame.Pixels, frame.Width, frame.Height, 2, 2, frame.Overlay.Message)
	}
	if len(frame.Overlay.MenuLabels) > 0 {
		scale := max(1, frame.Height/200)
		xoff := (frame.Width - 320*scale) / 2
		for i, lbl := range frame.Overlay.MenuLabels {
			if lbl == "" {
				continue
			}
			px := xoff + frame.Overlay.MenuX*scale
			py := (frame.Overlay.MenuY + i*16) * scale
			s.nativeFonts.DrawMenuRGBA(frame.Pixels, frame.Width, frame.Height, px, py, lbl, nativehud.MenuTextTitle)
		}
	}
}

func (s renderState) nativeHUDEligible(frame Frame, v viewport) bool {
	if s.nativeHUD == nil {
		return false
	}
	mode := s.mode
	if mode == "" {
		mode = defaultRenderMode()
	}
	if mode != RenderSix {
		return false
	}
	pal := s.color
	if pal == "" {
		pal = defaultColorMode()
	}
	if pal != ColorTrueColor {
		return false
	}
	st := frame.Stats
	if !st.Known || !st.Playing || st.Menu || st.Automap || !st.FullView {
		return false
	}
	return v.cols >= 140 && v.rows >= 9
}

// facePixelsToCells converts a 32x32 RGBA face patch into a 13x5 sextant cell
// grid (26x15 subpixels), compositing transparent pixels over the face background.
func facePixelsToCells(rgba []byte, bg color.RGBA) [][]nativehud.Cell {
	if len(rgba) < FaceWidth*FaceHeight*4 {
		return nil
	}
	const outW, outH = 26, 15
	img := image.NewNRGBA(image.Rect(0, 0, outW, outH))
	for y := 0; y < outH; y++ {
		sy := y * FaceHeight / outH
		for x := 0; x < outW; x++ {
			sx := x * FaceWidth / outW
			so := (sy*FaceWidth + sx) * 4
			a := rgba[so+3]
			r, g, b := bg.R, bg.G, bg.B
			if a > 0 {
				r, g, b = rgba[so], rgba[so+1], rgba[so+2]
			}
			do := (y*outW + x) * 4
			img.Pix[do] = r
			img.Pix[do+1] = g
			img.Pix[do+2] = b
			img.Pix[do+3] = 255
		}
	}
	cg, err := sextant.RenderToGrid(img, 0, sextant.Options{NoLinePrefix: true})
	if err != nil {
		return nil
	}
	out := make([][]nativehud.Cell, len(cg.Cells))
	for r := range cg.Cells {
		row := make([]nativehud.Cell, len(cg.Cells[r]))
		for c, cc := range cg.Cells[r] {
			row[c] = nativehud.Cell{Glyph: cc.Ch, FG: cc.Fg, BG: cc.Bg}
		}
		out[r] = row
	}
	return out
}

func encodeHUDRow(cells []nativehud.Cell) string {
	var b strings.Builder
	var curFG, curBG color.RGBA
	curBold := false
	hasStyle := false
	for _, cell := range cells {
		if !hasStyle || cell.Bold != curBold || cell.FG != curFG || cell.BG != curBG {
			b.WriteString("\x1b[")
			first := true
			add := func(s string) {
				if !first {
					b.WriteByte(';')
				}
				b.WriteString(s)
				first = false
			}
			if !hasStyle || cell.Bold != curBold {
				if cell.Bold {
					add("1")
				} else if hasStyle {
					add("22")
				}
				curBold = cell.Bold
			}
			if !hasStyle || cell.FG != curFG {
				add(fmt.Sprintf("38;2;%d;%d;%d", cell.FG.R, cell.FG.G, cell.FG.B))
				curFG = cell.FG
			}
			if !hasStyle || cell.BG != curBG {
				add(fmt.Sprintf("48;2;%d;%d;%d", cell.BG.R, cell.BG.G, cell.BG.B))
				curBG = cell.BG
			}
			b.WriteByte('m')
			hasStyle = true
		}
		g := cell.Glyph
		if g == 0 {
			g = ' '
		}
		b.WriteRune(g)
	}
	b.WriteString("\x1b[0m")
	return b.String()
}

func activeSGRBefore(row string, offset int) string {
	var active []string
	for i := 0; i < offset; {
		if row[i] == 0x1b && i+1 < len(row) && row[i+1] == '[' {
			j := i + 2
			for j < len(row) && (row[j] < 0x40 || row[j] > 0x7e) {
				j++
			}
			if j < len(row) {
				if row[j] == 'm' {
					params := row[i+2 : j]
					if params == "" || params == "0" {
						active = nil
					} else {
						active = append(active, row[i:j+1])
					}
				}
				i = j + 1
				continue
			}
		}
		i++
	}
	return strings.Join(active, "")
}

// overlayNativeHUD splices the centered 140x9 HUD grid into the bottom 9 rows
// of the active game viewport, preserving live scenery columns on both sides.
func overlayNativeHUD(canvas []string, v viewport, grid nativehud.Grid) []string {
	hudX := v.left + (v.cols-grid.Width)/2
	hudY := v.top + v.rows - grid.Height
	for hr := 0; hr < grid.Height; hr++ {
		rowIdx := hudY + hr
		if rowIdx < 0 || rowIdx >= len(canvas) {
			continue
		}
		line := canvas[rowIdx]
		leftEnd := ansiColumnOffset(line, hudX)
		rightStart := ansiColumnOffset(line, hudX+grid.Width)
		rightSGR := activeSGRBefore(line, rightStart)
		canvas[rowIdx] = line[:leftEnd] + encodeHUDRow(grid.Cells[hr]) + rightSGR + line[rightStart:]
	}
	return canvas
}

func (s renderState) applyNativeHUD(canvas []string, frame Frame, v viewport) []string {
	if !s.nativeHUDEligible(frame, v) {
		return canvas
	}
	faceBG := color.RGBA{R: 20, G: 20, B: 20, A: 255}
	st := nativehud.State{
		Health:  frame.Stats.Health,
		Armor:   frame.Stats.Armor,
		Weapon:  frame.Stats.Weapon,
		Ammo:    frame.Stats.Ammo,
		MaxAmmo: frame.Stats.MaxAmmo,
		Weapons: frame.Stats.Weapons,
		Keys:    frame.Stats.Keys,
		Face:    facePixelsToCells(frame.FacePixels, faceBG),
	}
	grid, _, err := s.nativeHUD.Update(st)
	if err != nil {
		return canvas
	}
	return overlayNativeHUD(canvas, v, grid)
}
