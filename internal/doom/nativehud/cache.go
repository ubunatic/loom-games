package nativehud

import (
	"image"
	"image/color"

	"ubunatic.com/cati/v1/sextant"
)

const defaultDigitCacheCap = 64

// RebuildStats reports which HUD blocks were rebuilt during a CachedRenderer.Update call.
type RebuildStats struct {
	BigRebuilt   [3]bool // ammo, health, armor
	BigCacheHit  [3]bool // ammo, health, armor
	ArmsRebuilt  bool
	TableRebuilt bool
	KeysRebuilt  bool
	FaceChanged  bool
}

// AnyHUDChanged reports whether any non-face HUD panel was rebuilt or changed.
func (s RebuildStats) AnyHUDChanged() bool {
	return s.BigRebuilt[0] || s.BigRebuilt[1] || s.BigRebuilt[2] ||
		s.ArmsRebuilt || s.TableRebuilt || s.KeysRebuilt
}

type digitCacheKey struct {
	field string
	text  string
}

type digitCacheEntry struct {
	key   digitCacheKey
	cells [][]Cell // rows x panelCols
}

// CachedRenderer wraps Renderer with persistent panel caches and a bounded
// per-field big-digit cache so unchanged HUD elements are never re-rendered.
type CachedRenderer struct {
	r *Renderer

	valid       bool
	grid        Grid
	bigText     [3]string
	weapons     uint32
	ammo        [4]int
	maxAmmo     [4]int
	keys        uint32
	lastFace    [][]Cell
	hasLastFace bool

	digitCap   int
	digitOrder []digitCacheKey
	digitCache map[digitCacheKey]digitCacheEntry
}

// NewCached returns a CachedRenderer backed by r with a bounded digit cache.
// If digitCacheCap <= 0, defaultDigitCacheCap is used.
func NewCached(r *Renderer, digitCacheCap int) *CachedRenderer {
	if digitCacheCap <= 0 {
		digitCacheCap = defaultDigitCacheCap
	}
	return &CachedRenderer{
		r:          r,
		digitCap:   digitCacheCap,
		digitCache: make(map[digitCacheKey]digitCacheEntry, digitCacheCap),
	}
}

// Renderer returns the underlying stateless Renderer.
func (c *CachedRenderer) Renderer() *Renderer { return c.r }

// Invalidate forces a full rebuild of all panels on the next Update call.
func (c *CachedRenderer) Invalidate() {
	c.valid = false
	c.hasLastFace = false
	c.lastFace = nil
}

// Update refreshes only the HUD panels whose inputs changed since the last call
// and returns the current full 140x9 grid along with rebuild counters.
func (c *CachedRenderer) Update(st State) (Grid, RebuildStats, error) {
	var stats RebuildStats
	if !c.valid {
		c.initGrid()
		c.valid = true
	}

	// 1. Big-digit panels: ammo, health, armor.
	bigNames := [3]string{"ammo", "health", "armor"}
	for i, name := range bigNames {
		text := c.r.formatBigField(name, st)
		if statsForce := c.bigText[i] != text || !c.panelPopulated(i); !statsForce {
			continue
		}
		cells, hit, err := c.getOrRenderBigPanel(name, text)
		if err != nil {
			return Grid{}, stats, err
		}
		c.blitPanel(name, cells)
		c.bigText[i] = text
		if hit {
			stats.BigCacheHit[i] = true
		} else {
			stats.BigRebuilt[i] = true
		}
	}

	// 2. Arms panel (ownership mask only).
	if c.weapons != st.Weapons || !c.armsPopulated() {
		cells, err := c.renderArmsPanel(st.Weapons)
		if err != nil {
			return Grid{}, stats, err
		}
		c.blitPanel("arms", cells)
		c.weapons = st.Weapons
		stats.ArmsRebuilt = true
	}

	// 3. Ammo table panel.
	if c.ammo != st.Ammo || c.maxAmmo != st.MaxAmmo || !c.tablePopulated() {
		cells, err := c.renderTablePanel(st.Ammo, st.MaxAmmo)
		if err != nil {
			return Grid{}, stats, err
		}
		c.blitPanel("table", cells)
		c.ammo = st.Ammo
		c.maxAmmo = st.MaxAmmo
		stats.TableRebuilt = true
	}

	// 4. Keys panel (explicit cells).
	if c.keys != st.Keys || !c.keysPopulated() {
		c.applyKeys(st.Keys)
		c.keys = st.Keys
		stats.KeysRebuilt = true
	}

	// 5. Face interior: compare converted cells, not just stats.
	if c.updateFace(st.Face) {
		stats.FaceChanged = true
	}

	// 6. Re-apply approved corner overrides so panel blits never clobber them.
	c.applyCorners()

	return c.grid, stats, nil
}

func (c *CachedRenderer) initGrid() {
	cells := make([][]Cell, c.r.rows)
	for r := 0; r < c.r.rows; r++ {
		cells[r] = make([]Cell, c.r.cols)
	}
	c.grid = Grid{Width: c.r.cols, Height: c.r.rows, Cells: cells}
	c.bigText = [3]string{}
	c.weapons = 0
	c.ammo = [4]int{}
	c.maxAmmo = [4]int{}
	c.keys = 0
	c.hasLastFace = false
	c.lastFace = nil
	c.applyFaceBackground()
}

func (c *CachedRenderer) panelPopulated(bigIdx int) bool {
	bigNames := [3]string{"ammo", "health", "armor"}
	span := c.r.panels[bigNames[bigIdx]]
	return c.grid.Cells[0][span.x0/2].Glyph != 0
}

func (c *CachedRenderer) armsPopulated() bool {
	span := c.r.panels["arms"]
	return c.grid.Cells[0][span.x0/2].Glyph != 0
}

func (c *CachedRenderer) tablePopulated() bool {
	span := c.r.panels["table"]
	return c.grid.Cells[0][span.x0/2].Glyph != 0
}

func (c *CachedRenderer) keysPopulated() bool {
	span := c.r.panels["keys"]
	return c.grid.Cells[0][span.x0/2].Glyph != 0
}

func (c *CachedRenderer) getOrRenderBigPanel(name, text string) ([][]Cell, bool, error) {
	key := digitCacheKey{field: name, text: text}
	if entry, ok := c.digitCache[key]; ok {
		// Move to back (MRU).
		for i, k := range c.digitOrder {
			if k == key {
				c.digitOrder = append(c.digitOrder[:i], c.digitOrder[i+1:]...)
				c.digitOrder = append(c.digitOrder, key)
				break
			}
		}
		return entry.cells, true, nil
	}

	span := c.r.panels[name]
	pix := make([]color.RGBA, len(c.r.basePix))
	copy(pix, c.r.basePix)
	if text != "" {
		right := (span.x1 - c.r.spec.Big.RightInset) &^ 1
		c.r.drawBigDigits(pix, []bigPlacement{{right: right, y: c.r.spec.Big.Y, text: text}})
	}
	cells, err := c.r.pixelsToPanelCells(pix, span)
	if err != nil {
		return nil, false, err
	}

	if len(c.digitOrder) >= c.digitCap {
		evict := c.digitOrder[0]
		c.digitOrder = c.digitOrder[1:]
		delete(c.digitCache, evict)
	}
	c.digitOrder = append(c.digitOrder, key)
	c.digitCache[key] = digitCacheEntry{key: key, cells: cells}
	return cells, false, nil
}

func (c *CachedRenderer) renderArmsPanel(weapons uint32) ([][]Cell, error) {
	span := c.r.panels["arms"]
	pix := make([]color.RGBA, len(c.r.basePix))
	copy(pix, c.r.basePix)
	c.r.drawArms(pix, weapons)
	return c.r.pixelsToPanelCells(pix, span)
}

func (c *CachedRenderer) renderTablePanel(ammo, maxAmmo [4]int) ([][]Cell, error) {
	span := c.r.panels["table"]
	pix := make([]color.RGBA, len(c.r.basePix))
	copy(pix, c.r.basePix)
	c.r.drawTable(pix, ammo, maxAmmo)
	return c.r.pixelsToPanelCells(pix, span)
}

func (r *Renderer) pixelsToPanelCells(pix []color.RGBA, span panelSpan) ([][]Cell, error) {
	pw := span.x1 - span.x0
	img := image.NewNRGBA(image.Rect(0, 0, pw, r.h))
	for y := 0; y < r.h; y++ {
		for x := 0; x < pw; x++ {
			col := pix[y*r.w+span.x0+x]
			off := (y*pw + x) * 4
			img.Pix[off] = col.R
			img.Pix[off+1] = col.G
			img.Pix[off+2] = col.B
			img.Pix[off+3] = 255
		}
	}
	cg, err := sextant.RenderToGrid(img, 0, sextant.Options{NoLinePrefix: true})
	if err != nil {
		return nil, err
	}
	pcols := pw / 2
	out := make([][]Cell, r.rows)
	for row := 0; row < r.rows; row++ {
		line := make([]Cell, pcols)
		for col := 0; col < pcols; col++ {
			cc := cg.Cells[row][col]
			cell := Cell{Glyph: cc.Ch, FG: cc.Fg, BG: cc.Bg}
			canonicalizePolarity(&cell)
			line[col] = cell
		}
		out[row] = line
	}
	return out, nil
}

func (c *CachedRenderer) blitPanel(name string, src [][]Cell) {
	span := c.r.panels[name]
	x0 := span.x0 / 2
	for r := 0; r < c.r.rows && r < len(src); r++ {
		copy(c.grid.Cells[r][x0:], src[r])
	}
}

func (c *CachedRenderer) applyKeys(keys uint32) {
	keyCol := c.r.panels["keys"].x0 / 2
	for k, specKey := range c.r.spec.Keys {
		src := c.r.keysEmpty[k]
		if keys&specKey.Mask != 0 {
			src = c.r.keysOccupied[k]
		}
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 5; dx++ {
				pc := src[dy][dx]
				c.grid.Cells[k*3+dy][keyCol+dx] = Cell{
					Glyph: pc.glyph,
					FG:    pc.fg,
					BG:    pc.bg,
					Bold:  pc.bold,
				}
			}
		}
	}
}

func (c *CachedRenderer) applyFaceBackground() {
	faceSpan := c.r.panels["face"]
	fx0, fx1 := faceSpan.x0/2, faceSpan.x1/2
	for row := 0; row < c.r.rows; row++ {
		for col := fx0; col < fx1; col++ {
			c.grid.Cells[row][col] = Cell{
				Glyph: ' ',
				FG:    c.r.faceInk,
				BG:    c.r.faceBg,
			}
		}
	}
}

func (c *CachedRenderer) updateFace(face [][]Cell) bool {
	in := c.r.spec.Face.Interior
	fh, fw := in[3]-in[1], in[2]-in[0]
	faceSpan := c.r.panels["face"]
	fx0 := faceSpan.x0 / 2

	next := make([][]Cell, fh)
	for dy := 0; dy < fh; dy++ {
		row := make([]Cell, fw)
		for dx := 0; dx < fw; dx++ {
			if dy < len(face) && dx < len(face[dy]) {
				row[dx] = face[dy][dx]
			} else {
				row[dx] = Cell{Glyph: ' ', FG: c.r.faceInk, BG: c.r.faceBg}
			}
		}
		next[dy] = row
	}

	changed := !c.hasLastFace || len(c.lastFace) != fh
	if !changed {
		for dy := 0; dy < fh && !changed; dy++ {
			for dx := 0; dx < fw; dx++ {
				if c.lastFace[dy][dx] != next[dy][dx] {
					changed = true
					break
				}
			}
		}
	}
	if !changed {
		return false
	}
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			c.grid.Cells[in[1]+dy][fx0+in[0]+dx] = next[dy][dx]
		}
	}
	c.lastFace = next
	c.hasLastFace = true
	return true
}

func (c *CachedRenderer) applyCorners() {
	for _, corner := range c.r.corners {
		pc := corner.cell
		c.grid.Cells[corner.y][corner.x] = Cell{
			Glyph: pc.glyph,
			FG:    pc.fg,
			BG:    pc.bg,
			Bold:  pc.bold,
		}
	}
}
