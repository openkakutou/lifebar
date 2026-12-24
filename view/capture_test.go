package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// captureCase is a picture of the real Ikemen GO to paint the same lifebar
// against: the folder of the lifebar's fight.def, the real program's 1280x720
// capture and the debug dump of the same run (its stdout), the tick of the
// picture, the portrait to put on both sides, and where to write the pictures.
type captureCase struct {
	Name     string `json:"name"`
	Dir      string `json:"dir"`
	Def      string `json:"def"`
	Capture  string `json:"capture"`
	Dump     string `json:"dump"`
	Tick     int    `json:"tick"`
	Offsets  []int  `json:"offsets"`
	Portrait struct {
		Sheet string `json:"sheet"`
		Group int    `json:"group"`
		Image int    `json:"image"`
	} `json:"portrait"`
	Background string `json:"background"`
	Out        string `json:"out"`
	// Zone is the part of the picture compared, x, y, width, height in pixels of
	// the 960x720 picture; the first 140 rows when absent.
	Zone [4]int `json:"zone"`
	// NoHit leaves the fighters' hit state unknown, as a viewer's sliders do (the
	// trailing fill then freezes on a drop in life), where the default gives
	// the dump's move type H as the engine's getHit.
	NoHit bool `json:"noHit"`
}

// dumpLine is the part of Ikemen GO's -debugdump line that the lifebar shows.
type dumpLine struct {
	T  int    `json:"t"`
	Tr int    `json:"tr"`
	Cb [2]int `json:"cb"`
	P  []struct {
		Life int    `json:"life"`
		Pow  int    `json:"pow"`
		Mt   string `json:"mt"`
	} `json:"p"`
}

func readDump(t *testing.T, path string) map[int]dumpLine {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[int]dumpLine{}
	for _, line := range strings.Split(string(data), "\n") {
		raw, ok := strings.CutPrefix(line, "IKEMEN_DUMP:")
		if !ok {
			continue
		}
		var d dumpLine
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			t.Fatal(err)
		}
		out[d.T] = d
	}
	return out
}

func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// stateAt is the state of the match at the dump's tick t: both fighters of
// 1000 life at the dump's life, the power cap of 3000, the seconds the timer
// shows (the ticks left over 60, up).
func stateAt(d dumpLine, giveHit bool) *State {
	st := &State{Seconds: (d.Tr + 59) / 60, Round: 1, WinsNeeded: [2]int{1, 1}}
	for side := range st.Sides {
		st.Sides[side].Fighters[0] = Fighter{
			Name: "Kung Fu Man", Life: d.P[side].Life, LifeMax: 1000, Sheet: side,
			Power: PowerLevel{Value: float64(d.P[side].Pow), Max: DefaultPowerMax},
		}
		if giveHit {
			// getHit is receivedHits != 0 or move type H; the dump has the move type.
			st.Sides[side].Fighters[0].Hit = HitNot
			if d.P[side].Mt == "H" {
				st.Sides[side].Fighters[0].Hit = HitYes
			}
		}
	}
	return st
}

// comboSlide is a side's combo counter as Ikemen GO steps it
// (FightScreenCombo.step, fightscreen.go:2606-2703): it slides in by a share
// of what is left, shows for displaytime ticks after the last change, then
// slides out by hidespeed times the localcoord over 320, times fnt_scale
// (fntScale below: 1 to leave it out, as the game does today).
type comboSlide struct {
	x          float64
	rest       int
	hits, dmg  int
	newCombo   bool
	startLife  int
	started    bool
	comboCount int
	// age is the ticks since the hit count changed, that tick being 1.
	age int
}

func (c *comboSlide) step(co lifebar.Combo, localWidth, fntScale float64, hits, damage int) {
	hidden := float64(co.StartX) * 2
	if c.age > 0 {
		c.age++
	}
	if !c.started {
		c.x, c.started = hidden, true
	}
	if hits < 2 && c.hits >= 2 {
		c.newCombo = true
	}
	switch {
	case c.rest > 0:
		c.x -= c.x / float64(co.ShowSpeed)
		if math.Abs(c.x) < 1 {
			c.x = 0
		}
	case hits < 2:
		c.x -= fntScale * float64(co.HideSpeed) * localWidth / 320
		if c.x < hidden {
			c.x = hidden
		}
	}
	if c.x == 0 {
		c.rest--
	}
	if hits >= 2 && (c.newCombo || c.hits != hits || c.dmg != damage) {
		c.rest = co.DisplayTime
		if c.newCombo || c.hits != hits {
			c.age = 1
		}
		c.hits, c.dmg, c.newCombo = hits, damage, false
	}
}

// stepFrom steps the counter of side with the dump's combo count and the
// damage the other side lost since the combo began.
func (c *comboSlide) stepFrom(d dumpLine, side int, co lifebar.Combo, localWidth, fntScale float64) {
	hits := d.Cb[side]
	if hits == 1 && c.comboCount == 0 {
		c.startLife = d.P[1-side].Life
	}
	c.comboCount = hits
	damage := 0
	if hits > 0 {
		damage = c.startLife - d.P[1-side].Life
	}
	c.step(co, localWidth, fntScale, hits, damage)
}

func (c *comboSlide) shown(co lifebar.Combo) Combo {
	visible := c.started && (c.rest > 0 || c.x != float64(co.StartX)*2)
	// The percentage of the damage on 1000 life, as the dump's fighters have.
	return Combo{Shown: visible, Hits: c.hits, Damage: c.dmg, X: c.x, Percent: float64(c.dmg) / 10, Changed: c.age}
}

// v012 is the list a painter of v0.12 draws from l: the effect ops and the
// shifts are skipped, and what follows the first fields of a sprite or glyph
// is ignored.
func v012(l *List) *List {
	out := &List{Texts: l.Texts}
	for _, op := range l.Ops {
		switch op.Kind {
		case OpTint, OpNoTint, OpBlend, OpNoBlend, OpShift:
			continue
		}
		op.ShearTop, op.ShearBottom = 0, 0
		out.Ops = append(out.Ops, op)
	}
	return out
}

// share is the part of the pixels of zone, outside the faces of l, whose three
// channels are within 8/255 between the two pictures. The faces are the
// characters' own sprites, which the lifebar does not draw, and the real program
// gives the first fighter another palette than the one the test has.
func share(a, b image.Image, zone image.Rectangle, faces []image.Rectangle) float64 {
	same, total := 0, 0
	for y := zone.Min.Y; y < zone.Max.Y; y++ {
		for x := zone.Min.X; x < zone.Max.X; x++ {
			if inAny(image.Point{x, y}, faces) {
				continue
			}
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			total++
			if near(ar, br) && near(ag, bg) && near(ab, bb) {
				same++
			}
		}
	}
	return float64(same) / float64(total)
}

func inAny(p image.Point, rects []image.Rectangle) bool {
	for _, r := range rects {
		if p.In(r) {
			return true
		}
	}
	return false
}

// faceBoxes are the boxes of the face ops of l, in picture pixels.
func faceBoxes(l *List, scale int) []image.Rectangle {
	var out []image.Rectangle
	for _, op := range l.Ops {
		if op.Kind == OpFace {
			s := float32(scale)
			out = append(out, image.Rect(int(op.X*s), int(op.Y*s), int((op.X+op.W)*s)+1, int((op.Y+op.H)*s)+1))
		}
	}
	return out
}

func near(a, b uint32) bool {
	return math.Abs(float64(a>>8)-float64(b>>8)) <= 8
}

// TestCapture_ReferencePainterAgainstTheRealProgram paints the lifebar of
// each case with the reference painter, over the real program's picture of the
// same fight without a lifebar (the case's background; black without one), and reports how many pixels of the lifebar's
// rows equal the real picture's. It runs only when LIFEBAR_CAPTURES names a
// JSON list of cases: the real program's pictures are not in the repository.
func TestCapture_ReferencePainterAgainstTheRealProgram(t *testing.T) {
	list := os.Getenv("LIFEBAR_CAPTURES")
	if list == "" {
		t.Skip("LIFEBAR_CAPTURES is not set")
	}
	data, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	var cases []captureCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) { runCapture(t, c) })
	}
}

func runCapture(t *testing.T, c captureCase) {
	def := c.Def
	if def == "" {
		def = "fight.def"
	}
	fsys := os.DirFS(c.Dir)
	v, problems, err := Open(fsys, def)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Logf("files not loaded: %v", problems)
	}
	dump := readDump(t, c.Dump)
	real := readPNG(t, c.Capture)
	realRect := image.Rect(160, 0, 160+Width*3, Height*3)
	crop := func(img image.Image) image.Image {
		out := image.NewRGBA(image.Rect(0, 0, Width*3, Height*3))
		for y := range Height * 3 {
			for x := range Width * 3 {
				out.Set(x, y, img.At(realRect.Min.X+x, y))
			}
		}
		return out
	}
	realCrop := crop(real)
	var background image.Image
	if c.Background != "" {
		background = crop(readPNG(t, c.Background))
	}
	sheet, port := portraitOf(t, c)
	src := captureSource(v, fsys, sheet)
	offsets := c.Offsets
	if len(offsets) == 0 {
		offsets = []int{0}
	}
	zone := image.Rect(0, 0, Width*3, 140)
	if c.Zone != [4]int{} {
		zone = image.Rect(c.Zone[0], c.Zone[1], c.Zone[0]+c.Zone[2], c.Zone[1]+c.Zone[3])
	}
	fntScale := 1.0
	if v.lb.DoubleRes {
		fntScale = 0.5
	}
	localWidth := float64(v.lb.Localcoord[0])
	// render paints the lifebar as the tick before the picture's, the real
	// program taking its pictures before it steps the tick, the lifebar's own
	// tick being the dump's plus offset, with the combos slid by fntScale of the hide
	// speed; it returns the picture of the list and the one of its v0.12 part.
	var faces []image.Rectangle
	render := func(offset int, slideScale float64) (full, old *image.RGBA) {
		v.Reset()
		var l List
		var slides [2]comboSlide
		for tick := 1; tick < c.Tick; tick++ {
			d := dump[tick]
			st := stateAt(d, !c.NoHit)
			st.Faces[0], st.Faces[1] = port, port
			for side := range slides {
				slides[side].stepFrom(d, side, v.lb.Combo[side], localWidth, slideScale)
				st.Combos[side] = slides[side].shown(v.lb.Combo[side])
			}
			v.Draw(&l, st, tick+offset)
		}
		faces = faceBoxes(&l, 3)
		paint := func(list *List) *image.RGBA {
			p := newPainter(3, src)
			if background != nil {
				draw(p.img, background)
			}
			p.paint(list)
			return p.img
		}
		return paint(&l), paint(v012(&l))
	}
	best, bestOffset := -1.0, 0
	var bestPicture *image.RGBA
	for _, offset := range offsets {
		full, old := render(offset, fntScale)
		got, before := share(full, realCrop, zone, faces), share(old, realCrop, zone, faces)
		t.Logf("%s tick %d offset %+d: zone %v outside the faces equal to the real program's: %.2f%% (a v0.12 painter: %.2f%%)", c.Name, c.Tick, offset, zone, 100*got, 100*before)
		if got > best {
			best, bestOffset, bestPicture = got, offset, full
		}
	}
	_, old := render(bestOffset, fntScale)
	t.Logf("RESULT %s tick %d: best offset %+d, now %.2f%%, before %.2f%%", c.Name, c.Tick, bestOffset, 100*best, 100*share(old, realCrop, zone, faces))
	if fntScale != 1 {
		without, _ := render(bestOffset, 1)
		t.Logf("RESULT %s tick %d: combos slid without fnt_scale: %.2f%%", c.Name, c.Tick, 100*share(without, realCrop, zone, faces))
	}
	if c.Out != "" {
		h := zone.Dy()
		side := image.NewRGBA(image.Rect(0, 0, zone.Dx(), h*3+8))
		draw(side, cropZone(old, zone))
		offsetDraw(side, cropZone(bestPicture, zone), h+4)
		offsetDraw(side, cropZone(realCrop, zone), 2*h+8)
		writePNG(t, filepath.Join(c.Out, fmt.Sprintf("%s-%d.png", c.Name, c.Tick)), side)
	}
}

// captureSource is where the reference painter finds the sprites of the
// view's sheet in fsys and the glyphs of its fonts, and face for every portrait.
func captureSource(v *View, fsys fs.FS, face *bitmap) source {
	sprites := map[spriteID]*bitmap{}
	glyphs := map[[3]int]*bitmap{}
	return source{
		sprite: func(group, image int) *bitmap {
			id := spriteID{group, image}
			if b, ok := sprites[id]; ok {
				return b
			}
			px, w, h, err := v.SpritePixels(fsys, group, image)
			if err != nil {
				sprites[id] = nil
				return nil
			}
			sprites[id] = &bitmap{w: w, h: h, px: px}
			return sprites[id]
		},
		glyph: func(font, bank int, r rune) *bitmap {
			id := [3]int{font, bank, int(r)}
			if b, ok := glyphs[id]; ok {
				return b
			}
			px, w, h, ok := v.GlyphPixels(font, bank, r)
			if !ok {
				glyphs[id] = nil
				return nil
			}
			glyphs[id] = &bitmap{w: w, h: h, px: px}
			return glyphs[id]
		},
		face: func(int) *bitmap { return face },
	}
}

// portraitOf is the face both sides show: sprite group, image of the sprite
// file named in the case, and its Face for the state.
func portraitOf(t *testing.T, c captureCase) (*bitmap, Face) {
	t.Helper()
	if c.Portrait.Sheet == "" {
		return nil, Face{}
	}
	data, err := os.ReadFile(c.Portrait.Sheet)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	face := Face{}
	for _, g := range groups {
		for _, s := range g.Sprites {
			if s.Group == c.Portrait.Group && s.Image == c.Portrait.Image {
				face = Face{Size: [2]int{s.Width, s.Height}, Axis: [2]int{s.AxisX, s.AxisY}}
			}
		}
	}
	px, w, h, err := sff.ResolveSpritePixels(bytes.NewReader(data), c.Portrait.Group, c.Portrait.Image, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &bitmap{w: w, h: h, px: px}, face
}

func draw(dst *image.RGBA, src image.Image) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.Set(x, y, src.At(x, y))
		}
	}
}

// cropZone is the part of img inside zone, moved to the origin.
func cropZone(img image.Image, zone image.Rectangle) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, zone.Dx(), zone.Dy()))
	for y := range zone.Dy() {
		for x := range zone.Dx() {
			out.Set(x, y, img.At(zone.Min.X+x, zone.Min.Y+y))
		}
	}
	return out
}

func offsetDraw(dst *image.RGBA, src image.Image, y0 int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.Set(x, y0+y, src.At(x, y))
		}
	}
}
