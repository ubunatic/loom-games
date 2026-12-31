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

func (s renderState) applyNativeOverlays(canvas []string, scene *image.RGBA, frame Frame, v viewport) []string {
	f, ov := s.nativeFonts, frame.Overlay
	if f == nil || scene == nil || !frame.Stats.HasOverlay || len(canvas) == 0 {
		return canvas
	}
	mode := s.mode
	if mode == "" {
		mode = defaultRenderMode()
	}
	cw, ch := CellSubpixels(mode)
	overlay := nativehud.NewOverlay(image.Rect(0, 0, v.width, v.height), cw, ch)
	if ov.Message != "" {
		f.DrawMessage(overlay, ov.Message)
	}
	if ov.Native != nil {
		f.DrawSceneText(overlay, ov.Native)
	}
	// Native pages replace the legacy labels, never both.
	nativePage := ov.Native != nil && f.DrawPage(overlay, ov.Native)
	if !nativePage && len(ov.MenuLabels) > 0 {
		// Old writers and menu pages still using the virtual Doom coordinates.
		scale := max(1, frame.Height/FrameHeight)
		xoff := (frame.Width - FrameWidth*scale) / 2
		for i, lbl := range ov.MenuLabels {
			if lbl == "" {
				continue
			}
			px := (xoff + ov.MenuX*scale) * v.width / frame.Width
			py := (ov.MenuY + i*f.LegacyItemStep()) * scale * v.height / frame.Height
			f.DrawMenu(overlay, px, py, lbl, nativehud.MenuTextTitle, false)
		}
	}
	spans := overlay.Compose(scene)
	// Right-to-left per row: offsets into the original ANSI scene stay valid.
	for i := len(spans) - 1; i >= 0; i-- {
		sp := spans[i]
		if s.color != "" && s.color != ColorTrueColor {
			for j := range sp.Cells {
				c := &sp.Cells[j]
				x, y := (sp.Col+j)*cw, sp.Row*ch
				c.FG.R, c.FG.G, c.FG.B = paletteRGB(c.FG.R, c.FG.G, c.FG.B, s.color, x, y)
				c.BG.R, c.BG.G, c.BG.B = paletteRGB(c.BG.R, c.BG.G, c.BG.B, s.color, x, y)
			}
		}
		y := v.top + sp.Row
		canvas[y] = spliceNativeCells(canvas[y], v.left+sp.Col, sp.Cells)
	}
	return canvas
}

func spliceNativeCells(line string, col int, cells []nativehud.Cell) string {
	left := ansiColumnOffset(line, col)
	right := ansiColumnOffset(line, col+len(cells))
	return line[:left] + encodeHUDRow(cells) + activeSGRBefore(line, right) + line[right:]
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
						active = active[:0]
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
		canvas[rowIdx] = spliceNativeCells(canvas[rowIdx], hudX, grid.Cells[hr])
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
