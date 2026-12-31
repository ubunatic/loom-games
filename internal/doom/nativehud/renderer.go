package nativehud

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"

	"ubunatic.com/cati/v1/sextant"
	"ubunatic.com/loom-games/internal/spec"
)

// Cell represents a single terminal cell of the rendered native HUD.
type Cell struct {
	Glyph rune
	FG    color.RGBA
	BG    color.RGBA
	Bold  bool
}

// Grid holds a rows-major matrix of terminal cells.
type Grid struct {
	Width  int
	Height int
	Cells  [][]Cell
}

// State supplies the dynamic Doom values for one HUD render.
type State struct {
	Health  int
	Armor   int
	Weapon  int
	Ammo    [4]int // SHM order: bullets, shells, cells, rockets
	MaxAmmo [4]int // SHM order: bullets, shells, cells, rockets
	Weapons uint32
	Keys    uint32
	// Face holds optional live face cells for the interior region.
	Face [][]Cell
}

type panelSpan struct {
	name   string
	x0, x1 int
}

type parsedCell struct {
	glyph rune
	fg    color.RGBA
	bg    color.RGBA
	bold  bool
}

// Renderer bakes static HUD geometry from spec and renders dynamic states.
type Renderer struct {
	spec       spec.DoomNativeHUDSpec
	cols, rows int
	w, h       int
	panels     map[string]panelSpan
	basePix    []color.RGBA

	frameColor  color.RGBA
	armsOwned   color.RGBA
	armsUnowned color.RGBA
	tableLabel  color.RGBA
	tableBright color.RGBA
	tableDark   color.RGBA
	faceInk     color.RGBA
	faceBg      color.RGBA

	fontBig    map[rune][]string
	fontLabels map[rune][]string
	fontSmall  map[rune][]string

	keysEmpty    [3][3][5]parsedCell
	keysOccupied [3][3][5]parsedCell
	corners      []struct {
		x, y int
		cell parsedCell
	}
}

// New constructs a native HUD renderer from the validated spec.
func New(s spec.DoomNativeHUDSpec) (*Renderer, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	mustRGB := func(hex string) color.RGBA {
		r, g, b, _ := spec.ParseHexRGB(hex)
		return color.RGBA{R: r, G: g, B: b, A: 255}
	}
	parseCell := func(c spec.NativeHUDCell) parsedCell {
		runes := []rune(c.Glyph)
		return parsedCell{
			glyph: runes[0],
			fg:    mustRGB(c.FG),
			bg:    mustRGB(c.BG),
			bold:  c.Bold,
		}
	}
	r := &Renderer{
		spec:        s,
		cols:        s.Size[0],
		rows:        s.Size[1],
		w:           s.Size[0] * 2,
		h:           s.Size[1] * 3,
		panels:      make(map[string]panelSpan),
		frameColor:  mustRGB(s.Big.Frame),
		armsOwned:   mustRGB(s.Arms.Owned),
		armsUnowned: mustRGB(s.Arms.Unowned),
		tableLabel:  mustRGB(s.Table.Label),
		tableBright: mustRGB(s.Table.Bright),
		tableDark:   mustRGB(s.Table.Dark),
		faceInk:     mustRGB(s.Face.Ink),
		faceBg:      mustRGB(s.Face.Background),
		fontBig:     parseFont(s.FontBig),
		fontLabels:  parseFont(s.FontLabels),
		fontSmall:   parseFont(s.FontSmall),
	}

	x := 0
	for _, p := range s.Panels.Order() {
		r.panels[p.Name] = panelSpan{name: p.Name, x0: x, x1: x + p.Width}
		x += p.Width
	}

	for i, k := range s.Keys {
		for row := range k.Empty {
			for col := range k.Empty[row] {
				r.keysEmpty[i][row][col] = parseCell(k.Empty[row][col])
				r.keysOccupied[i][row][col] = parseCell(k.Occupied[row][col])
			}
		}
	}
	for _, c := range s.Corners {
		r.corners = append(r.corners, struct {
			x, y int
			cell parsedCell
		}{x: c.At[0], y: c.At[1], cell: parseCell(c.Cell)})
	}

	r.bakeBase()
	return r, nil
}

func parseFont(src map[string]string) map[rune][]string {
	out := make(map[rune][]string, len(src))
	for k, v := range src {
		runes := []rune(k)
		if len(runes) == 1 {
			out[runes[0]] = strings.Fields(v)
		}
	}
	return out
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func pyRound(v float64) int {
	return int(math.RoundToEven(v))
}

func (r *Renderer) bakeBase() {
	r.basePix = make([]color.RGBA, r.w*r.h)
	rnd := newMT19937(r.spec.Grain.Seed)
	coarseW := (r.w+r.h/4)/3 + 2
	coarseH := r.h/2 + 2
	coarse := make([][]float64, coarseH)
	cf := float64(r.spec.Grain.Coarse)
	for j := 0; j < coarseH; j++ {
		row := make([]float64, coarseW)
		for i := 0; i < coarseW; i++ {
			row[i] = rnd.uniform(-cf, cf)
		}
		coarse[j] = row
	}
	base := float64(r.spec.Grain.Base)
	ff := float64(r.spec.Grain.Fine)
	for y := 0; y < r.h; y++ {
		for x := 0; x < r.w; x++ {
			v := int(base + coarse[y/2][(x+y/4)/3] + rnd.uniform(-ff, ff))
			g := clampByte(v)
			r.basePix[y*r.w+x] = color.RGBA{R: g, G: g, B: g, A: 255}
		}
	}

	bev := r.spec.Plate.Bevel
	for _, p := range r.spec.Panels.Order() {
		if p.Name == "face" || p.Name == "keys" {
			continue
		}
		span := r.panels[p.Name]
		x0 := span.x0
		w := span.x1 - span.x0
		if x0 != 0 {
			x0++
			w--
		}
		for i := 0; i < w; i++ {
			r.shade(r.basePix, x0+i, 0, bev)
		}
		for j := 1; j < r.h; j++ {
			r.shade(r.basePix, x0, j, bev)
			r.shade(r.basePix, x0+w-1, j, -bev)
		}
	}

	for name, lbl := range r.spec.Labels {
		span := r.panels[name]
		cx := (span.x0 + span.x1) / 2
		r.drawLabel(r.basePix, cx, lbl.Y, lbl.Text)
	}
}

func (r *Renderer) shade(pix []color.RGBA, x, y, d int) {
	if x < 0 || x >= r.w || y < 0 || y >= r.h {
		return
	}
	idx := y*r.w + x
	c := pix[idx]
	pix[idx] = color.RGBA{
		R: clampByte(int(c.R) + d),
		G: clampByte(int(c.G) + d),
		B: clampByte(int(c.B) + d),
		A: 255,
	}
}

func (r *Renderer) drawLabel(pix []color.RGBA, cx, y int, text string) {
	totalW := 0
	for i, ch := range text {
		rows := r.fontLabels[ch]
		if len(rows) > 0 {
			totalW += len(rows[0])
		}
		if i > 0 {
			totalW++
		}
	}
	x := cx - totalW/2
	var pts [][3]int
	fillSeen := make(map[[2]int]struct{})
	shadowSeen := make(map[[2]int]struct{})
	for _, ch := range text {
		rows := r.fontLabels[ch]
		if len(rows) == 0 {
			continue
		}
		for j, row := range rows {
			for i, p := range row {
				if p == '#' {
					pts = append(pts, [3]int{x + i, y + j, j})
					fillSeen[[2]int{x + i, y + j}] = struct{}{}
					shadowSeen[[2]int{x + i + 1, y + j + 1}] = struct{}{}
				}
			}
		}
		x += len(rows[0]) + 1
	}
	for sp := range shadowSeen {
		if _, ok := fillSeen[sp]; !ok {
			r.shade(pix, sp[0], sp[1], -r.spec.LabelShadow)
		}
	}
	for _, pt := range pts {
		tone := clampByte(r.spec.LabelTones[pt[2]])
		r.setPx(pix, pt[0], pt[1], color.RGBA{R: tone, G: tone, B: tone, A: 255})
	}
}

func (r *Renderer) drawSmall(pix []color.RGBA, x, y int, text string, colFn func(j int) color.RGBA) int {
	for _, ch := range text {
		rows := r.fontSmall[ch]
		var pts [][3]int
		shadowSeen := make(map[[2]int]struct{})
		for j, row := range rows {
			for i, p := range row {
				if p == '#' {
					pts = append(pts, [3]int{x + i, y + j, j})
					shadowSeen[[2]int{x + i + 1, y + j + 1}] = struct{}{}
				}
			}
		}
		for sp := range shadowSeen {
			r.shade(pix, sp[0], sp[1], -r.spec.Table.Shadow)
		}
		for _, pt := range pts {
			r.setPx(pix, pt[0], pt[1], colFn(pt[2]))
		}
		x += 4
	}
	return x
}

func (r *Renderer) setPx(pix []color.RGBA, x, y int, c color.RGBA) {
	if x < 0 || x >= r.w || y < 0 || y >= r.h {
		return
	}
	pix[y*r.w+x] = c
}

type point struct{ x, y int }

type bigPlacement struct {
	right int
	y     int
	text  string
}

func readyAmmoIndex(weapon int) (int, bool) {
	switch weapon {
	case 1, 3:
		return 0, true // pistol, chaingun -> bullets
	case 2, 8:
		return 1, true // shotgun, super shotgun -> shells
	case 4:
		return 3, true // rocket launcher -> rockets
	case 5, 6:
		return 2, true // plasma, BFG -> cells
	default:
		return 0, false // fist (0), chainsaw (7), unknown -> blank
	}
}

func (r *Renderer) formatBigField(name string, st State) string {
	field := r.spec.Big.Fields[name]
	switch field.Value {
	case "ready_ammo":
		idx, ok := readyAmmoIndex(st.Weapon)
		if !ok {
			return ""
		}
		return strconv.Itoa(st.Ammo[idx]) + field.Suffix
	case "health":
		return strconv.Itoa(st.Health) + field.Suffix
	case "armor":
		return strconv.Itoa(st.Armor) + field.Suffix
	default:
		return ""
	}
}

func (r *Renderer) drawBigDigits(pix []color.RGBA, placements []bigPlacement) {
	fill := make(map[point][2]int)
	frame := make(map[point]struct{})
	grains := make(map[point]int)
	type origin struct {
		ch   rune
		x, y int
	}
	var origins []origin
	bw := r.spec.Big.Box[0]
	for _, pl := range placements {
		runes := []rune(pl.text)
		for k := 0; k < len(runes); k++ {
			ch := runes[len(runes)-1-k]
			rows := r.fontBig[ch]
			if len(rows) == 0 {
				continue
			}
			x := pl.right - bw*(k+1)
			y := pl.y
			f := make(map[point][2]int)
			var pts []point
			for j, row := range rows {
				for i, c := range row {
					if c == '#' {
						p := point{x + 1 + i, y + 1 + j}
						f[p] = [2]int{i, j}
						fill[p] = [2]int{i, j}
						pts = append(pts, p)
						for a := -1; a <= 1; a++ {
							for b := -1; b <= 1; b++ {
								frame[point{p.x + a, p.y + b}] = struct{}{}
							}
						}
					}
				}
			}
			origins = append(origins, origin{ch: ch, x: x, y: y})
			sort.Slice(pts, func(i, j int) bool {
				if pts[i].x != pts[j].x {
					return pts[i].x < pts[j].x
				}
				return pts[i].y < pts[j].y
			})
			rng := newMT19937(int64(ch))
			for _, p := range pts {
				grains[p] = rng.randint(-r.spec.Big.RedNoise, r.spec.Big.RedNoise)
			}
		}
	}

	if len(fill) == 0 {
		return
	}

	// A cell that holds fill holds nothing else but frame.
	fillKeys := make([]point, 0, len(fill))
	for p := range fill {
		fillKeys = append(fillKeys, p)
	}
	for _, p := range fillKeys {
		cx := (p.x / 2) * 2
		cy := (p.y / 3) * 3
		for a := 0; a < 2; a++ {
			for b := 0; b < 3; b++ {
				frame[point{cx + a, cy + b}] = struct{}{}
			}
		}
	}
	for p := range fill {
		delete(frame, p)
	}
	solid := make(map[point]struct{}, len(fill)+len(frame))
	for p := range fill {
		solid[p] = struct{}{}
	}
	for p := range frame {
		solid[p] = struct{}{}
	}

	shadow := make(map[point]struct{})
	for p := range solid {
		for _, off := range r.spec.Big.ShadowOffsets {
			sp := point{p.x + off, p.y + off}
			if _, ok := solid[sp]; !ok {
				shadow[sp] = struct{}{}
			}
		}
	}
	for _, o := range origins {
		if strings.ContainsRune(r.spec.Big.RoundShadow, o.ch) {
			delete(shadow, point{o.x + 13, o.y + 13})
			delete(shadow, point{o.x + 12, o.y + 13})
			delete(shadow, point{o.x + 13, o.y + 12})
		}
	}

	tone := make(map[point]int, r.w*r.h)
	sCenter := float64(r.spec.Big.ShadowCenter)
	sGrain := r.spec.Big.ShadowGrain
	sLow, sHigh := r.spec.Big.ShadowLow, r.spec.Big.ShadowHigh
	gBase := float64(r.spec.Grain.Base)
	for y := 0; y < r.h; y++ {
		for x := 0; x < r.w; x++ {
			m := float64(pix[y*r.w+x].R)
			t := pyRound(sCenter + (m-gBase)*sGrain)
			if t < sLow {
				t = sLow
			} else if t > sHigh {
				t = sHigh
			}
			tone[point{x, y}] = t
		}
	}

	for cy := 0; cy < r.h; cy += 3 {
		for cx := 0; cx < r.w; cx += 2 {
			var sh, metal []point
			hasFrame := false
			for b := 0; b < 3; b++ {
				for a := 0; a < 2; a++ {
					p := point{cx + a, cy + b}
					if _, ok := shadow[p]; ok {
						sh = append(sh, p)
					} else if _, ok := solid[p]; !ok {
						metal = append(metal, p)
					}
					if _, ok := frame[p]; ok {
						hasFrame = true
					}
				}
			}
			if len(sh) == 0 || len(sh) == 6 {
				continue
			}
			if hasFrame {
				for _, p := range metal {
					shadow[p] = struct{}{}
					sh = append(sh, p)
				}
				metal = nil
			}
			sum := 0
			for _, p := range sh {
				sum += tone[p]
			}
			avg := pyRound(float64(sum) / float64(len(sh)))
			for _, p := range sh {
				tone[p] = avg
			}
			if len(metal) > 0 {
				mSum := 0
				for _, p := range metal {
					mSum += int(pix[p.y*r.w+p.x].R)
				}
				mAvg := pyRound(float64(mSum) / float64(len(metal)))
				if mAvg < r.spec.Big.MetalFloor {
					mAvg = r.spec.Big.MetalFloor
				}
				mb := clampByte(mAvg)
				for _, p := range metal {
					r.setPx(pix, p.x, p.y, color.RGBA{R: mb, G: mb, B: mb, A: 255})
				}
			}
		}
	}

	for p := range shadow {
		tb := clampByte(tone[p])
		r.setPx(pix, p.x, p.y, color.RGBA{R: tb, G: tb, B: tb, A: 255})
	}
	for p := range frame {
		r.setPx(pix, p.x, p.y, r.frameColor)
	}

	rg := make(map[point]int, len(fill))
	for p, ij := range fill {
		_, hasUp := fill[point{p.x, p.y - 1}]
		_, hasLeft := fill[point{p.x - 1, p.y}]
		_, hasDown := fill[point{p.x, p.y + 1}]
		_, hasRight := fill[point{p.x + 1, p.y}]
		v := r.spec.Big.RedBase - r.spec.Big.RedRow*ij[1]
		if !hasUp {
			v += r.spec.Big.RedTop
		} else if !hasLeft {
			v += r.spec.Big.RedLeft
		}
		if !hasDown {
			v -= r.spec.Big.RedBottom
		} else if !hasRight {
			v -= r.spec.Big.RedRight
		}
		v += grains[p]
		if v < r.spec.Big.RedLow {
			v = r.spec.Big.RedLow
		} else if v > r.spec.Big.RedHigh {
			v = r.spec.Big.RedHigh
		}
		rg[p] = v
	}

	for cy := 0; cy < r.h; cy += 3 {
		for cx := 0; cx < r.w; cx += 2 {
			var red []point
			for b := 0; b < 3; b++ {
				for a := 0; a < 2; a++ {
					p := point{cx + a, cy + b}
					if _, ok := rg[p]; ok {
						red = append(red, p)
					}
				}
			}
			if len(red) > 0 && len(red) < 6 {
				sum := 0
				for _, p := range red {
					sum += rg[p]
				}
				avg := pyRound(float64(sum) / float64(len(red)))
				for _, p := range red {
					rg[p] = avg
				}
			}
		}
	}

	for p, v := range rg {
		r.setPx(pix, p.x, p.y, color.RGBA{R: clampByte(v), G: 0, B: 0, A: 255})
	}
}

func (r *Renderer) drawArms(pix []color.RGBA, weapons uint32) {
	span := r.panels["arms"]
	rnd := newMT19937(r.spec.Arms.Seed)
	for _, slot := range r.spec.Arms.Slots {
		bx := span.x0 + slot.At[0]
		by := slot.At[1]
		for y := by; y < by+9; y++ {
			for i := 0; i < 8; i++ {
				v := r.spec.Arms.Base + rnd.randint(-r.spec.Arms.Noise, r.spec.Arms.Noise)
				if y == by+8 {
					v -= r.spec.Arms.Bottom
				}
				g := clampByte(v)
				r.setPx(pix, bx+i, y, color.RGBA{R: g, G: g, B: g, A: 255})
			}
		}
		ink := make(map[point]struct{})
		glyph := []rune(slot.Glyph)[0]
		for j, row := range r.fontSmall[glyph] {
			for i, c := range row {
				if c == '#' {
					ink[point{bx + 3 + i, by + 1 + j}] = struct{}{}
				}
			}
		}
		cellOrigins := make(map[point]struct{})
		for p := range ink {
			cellOrigins[point{(p.x / 2) * 2, (p.y / 3) * 3}] = struct{}{}
		}
		for orig := range cellOrigins {
			var bg []point
			sum := 0
			for i := 0; i < 2; i++ {
				for j := 0; j < 3; j++ {
					p := point{orig.x + i, orig.y + j}
					if _, ok := ink[p]; !ok {
						bg = append(bg, p)
						sum += int(pix[p.y*r.w+p.x].R)
					}
				}
			}
			if len(bg) > 0 {
				avg := clampByte(pyRound(float64(sum) / float64(len(bg))))
				for _, p := range bg {
					r.setPx(pix, p.x, p.y, color.RGBA{R: avg, G: avg, B: avg, A: 255})
				}
			}
		}
		col := r.armsUnowned
		if weapons&slot.Mask != 0 {
			col = r.armsOwned
		}
		for p := range ink {
			r.setPx(pix, p.x, p.y, col)
		}
	}
}

func (r *Renderer) drawTable(pix []color.RGBA, ammo, maxAmmo [4]int) {
	span := r.panels["table"]
	a := span.x0 + r.spec.Table.X
	yellow := func(j int) color.RGBA {
		if j < 2 {
			return r.tableBright
		}
		return r.tableDark
	}
	gray := func(int) color.RGBA { return r.tableLabel }
	for k, row := range r.spec.Table.Rows {
		y := r.spec.Table.Y + k*r.spec.Table.RowStep
		v := strconv.Itoa(ammo[row.Ammo])
		m := strconv.Itoa(maxAmmo[row.Ammo])
		r.drawSmall(pix, a, y, row.Label, gray)
		r.drawSmall(pix, a+r.spec.Table.CountEnd-4*len(v), y, v, yellow)
		r.drawSmall(pix, a+r.spec.Table.CountEnd, y, "/", gray)
		r.drawSmall(pix, a+r.spec.Table.MaximumEnd-4*len(m), y, m, yellow)
	}
}

// renderPixels builds the 280x27 RGBA pixel buffer before Cati sextant conversion.
func (r *Renderer) renderPixels(st State) []color.RGBA {
	pix := make([]color.RGBA, len(r.basePix))
	copy(pix, r.basePix)

	var placements []bigPlacement
	for _, name := range []string{"ammo", "health", "armor"} {
		span := r.panels[name]
		text := r.formatBigField(name, st)
		if text != "" {
			right := (span.x1 - r.spec.Big.RightInset) &^ 1
			placements = append(placements, bigPlacement{right: right, y: r.spec.Big.Y, text: text})
		}
	}
	r.drawBigDigits(pix, placements)
	r.drawArms(pix, st.Weapons)
	r.drawTable(pix, st.Ammo, st.MaxAmmo)
	return pix
}

// Render builds a complete 140x9 cell grid for st using the baked base plate,
// Cati sextant conversion, explicit key/corner cells, and optional face interior.
func (r *Renderer) Render(st State) (Grid, error) {
	pix := r.renderPixels(st)

	img := image.NewNRGBA(image.Rect(0, 0, r.w, r.h))
	for i, c := range pix {
		off := i * 4
		img.Pix[off] = c.R
		img.Pix[off+1] = c.G
		img.Pix[off+2] = c.B
		img.Pix[off+3] = 255
	}
	cg, err := sextant.RenderToGrid(img, 0, sextant.Options{NoLinePrefix: true})
	if err != nil {
		return Grid{}, fmt.Errorf("nativehud: sextant render: %w", err)
	}

	cells := make([][]Cell, r.rows)
	for row := 0; row < r.rows; row++ {
		line := make([]Cell, r.cols)
		for col := 0; col < r.cols; col++ {
			cc := cg.Cells[row][col]
			cell := Cell{
				Glyph: cc.Ch,
				FG:    cc.Fg,
				BG:    cc.Bg,
			}
			canonicalizePolarity(&cell)
			line[col] = cell
		}
		cells[row] = line
	}

	// Keys panel explicit cells.
	keyCol := r.panels["keys"].x0 / 2
	for k, specKey := range r.spec.Keys {
		src := r.keysEmpty[k]
		if st.Keys&specKey.Mask != 0 {
			src = r.keysOccupied[k]
		}
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 5; dx++ {
				pc := src[dy][dx]
				cells[k*3+dy][keyCol+dx] = Cell{
					Glyph: pc.glyph,
					FG:    pc.fg,
					BG:    pc.bg,
					Bold:  pc.bold,
				}
			}
		}
	}

	// Face panel background and optional controlled interior cells.
	faceSpan := r.panels["face"]
	fx0, fx1 := faceSpan.x0/2, faceSpan.x1/2
	for row := 0; row < r.rows; row++ {
		for col := fx0; col < fx1; col++ {
			cells[row][col] = Cell{
				Glyph: ' ',
				FG:    r.faceInk,
				BG:    r.faceBg,
			}
		}
	}
	if len(st.Face) > 0 {
		in := r.spec.Face.Interior
		for dy := 0; dy < in[3]-in[1] && dy < len(st.Face); dy++ {
			for dx := 0; dx < in[2]-in[0] && dx < len(st.Face[dy]); dx++ {
				cells[in[1]+dy][fx0+in[0]+dx] = st.Face[dy][dx]
			}
		}
	}

	// Approved corner cell overrides.
	for _, corner := range r.corners {
		pc := corner.cell
		cells[corner.y][corner.x] = Cell{
			Glyph: pc.glyph,
			FG:    pc.fg,
			BG:    pc.bg,
			Bold:  pc.bold,
		}
	}

	return Grid{Width: r.cols, Height: r.rows, Cells: cells}, nil
}

func sextantMask(ch rune) (int, bool) {
	switch ch {
	case ' ':
		return 0, true
	case '█':
		return 63, true
	case '▌':
		return 21, true
	case '▐':
		return 42, true
	}
	if ch >= 0x1FB00 && ch <= 0x1FB3B {
		m := int(ch-0x1FB00) + 1
		if m >= 21 {
			m++
		}
		if m >= 42 {
			m++
		}
		return m, true
	}
	return 0, false
}

func maskToSextant(m int) rune {
	switch m {
	case 0:
		return ' '
	case 63:
		return '█'
	case 21:
		return '▌'
	case 42:
		return '▐'
	}
	idx := m - 1
	if m > 21 {
		idx--
	}
	if m > 42 {
		idx--
	}
	return rune(0x1FB00 + idx)
}

// canonicalizePolarity matches the approved sheet convention (bottom-right
// subpixel in BG, i.e. sextant mask < 32) by inverting complements >= 32.
func canonicalizePolarity(c *Cell) {
	m, ok := sextantMask(c.Glyph)
	if !ok || m == 0 || m == 63 {
		return
	}
	if m >= 32 {
		c.Glyph = maskToSextant(63 ^ m)
		c.FG, c.BG = c.BG, c.FG
	}
}
