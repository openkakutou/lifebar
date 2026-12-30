// Package view composes a loaded lifebar into a flat draw list: sprites of the
// lifebar's sheet, fighter faces, glyphs of its fonts, built-in text, and clip
// rectangles, in paint order. It draws nothing itself and has no graphics
// dependency, so a native painter, a web painter and a test run the same
// stepping, layering, placement and text layout. What the lifebar shows comes
// in as plain values (State), never as a match: see decision 006.
package view

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// Width and Height are the view the lifebar lands in.
const (
	Width  = 320
	Height = 240
)

// BuiltInGlyphWidth and BuiltInGlyphHeight are the built-in font's cell: a
// built-in text is as wide as its letters times the width, and a lifebar text
// position is a baseline, the height under the text's top.
const (
	BuiltInGlyphWidth  = 6
	BuiltInGlyphHeight = 7
)

// Kind says which fields of an Op are used. Its values are the op codes of
// the web frame's lifebar ops, so they must not be reordered, and a new kind
// is added after the last (see decision 006 for how effects will join).
type Kind uint8

const (
	// OpSprite draws sprite Group, Image of the lifebar's sheet into X, Y, W, H.
	OpSprite Kind = iota
	// OpFace draws portrait Face (see Portrait) into X, Y, W, H.
	OpFace
	// OpGlyph draws the glyph of Rune in bank Bank of lifebar font Font into X, Y, W, H.
	OpGlyph
	// OpText draws List.Texts[Text] in the built-in font, its top left at X, Y.
	OpText
	// OpClip limits the following ops to X, Y, W, H, until the next OpClip or OpNoClip.
	OpClip
	// OpNoClip lifts the clip.
	OpNoClip
	// OpTint applies List.Tints[Effect] to the sprites and glyphs that follow,
	// until OpNoTint: the palette effect of the element or text drawn next.
	OpTint
	// OpNoTint lifts the tint.
	OpNoTint
	// OpBlend mixes the sprites and glyphs that follow with Blend, until OpNoBlend.
	OpBlend
	// OpNoBlend lifts the blend.
	OpNoBlend
	// OpShift draws sprite Group, Image of a bar's shift element into X, Y, W,
	// H, as OpSprite does; it is only meant to be drawn under the OpBlend that
	// precedes it, which is why it has a code of its own: a painter that applies
	// no blend skips it instead of covering the bar with it.
	OpShift
	// OpFill covers X, Y, W, H with Color at opacity Alpha (0 to 255): the
	// round's fade in and fade out.
	OpFill
)

// Op is one thing to draw, in pixels of the 320x240 view; FlipX mirrors a
// sprite or a face. A field added later must read as "nothing special" at its
// zero value, so a list built without it stays right.
type Op struct {
	Kind         Kind
	X, Y, W, H   float32
	FlipX        bool
	Group, Image int
	Face         int
	Font, Bank   int
	Rune         rune
	Text         int
	// ShearTop and ShearBottom slant a sprite or a glyph: the top corners of
	// its box move by ShearTop along x, the bottom ones by ShearBottom. Both 0
	// is the box as it is.
	ShearTop, ShearBottom float32
	// Turn moves each corner x, y of a sprite's box to a*x+c*y+e, b*x+d*y+f,
	// its fields being a, b, c, d, e, f (a canvas's transform): the sprite
	// turned by the angle of its frame. All 0 is a sprite that is not turned.
	Turn [6]float32
	// Effect is the index in List.Tints of an OpTint's effect.
	Effect int
	// Blend is an OpBlend's blend.
	Blend lifebar.Blend
	// Color and Alpha are an OpFill's colour and opacity.
	Color [3]int
	Alpha int
}

// List is a frame's ops in paint order, later on top. Drawing into a List
// empties it first and keeps its capacity, so a list reused every frame stops
// allocating.
type List struct {
	Ops   []Op
	Texts []string
	// Tints are the palette effects of the OpTint ops, by Op.Effect.
	Tints []lifebar.Tint
	// Layers cut Ops into runs, in order and without a gap, each on one layer
	// (-1 to 2) of Ikemen GO's four passes over the fight screen: a host that
	// paints the match's sprites between the layers paints the runs of layer 0,
	// then the match's layer 0, and so on. A host that ignores them paints Ops
	// whole, as before.
	Layers []LayerSpan
	// Owners cut Ops into runs, in order and without a gap, each of one element
	// of the lifebar: the section it belongs to and its side. An editor that finds an op under the
	// pointer finds there the element to drag.
	Owners []OwnerSpan
}

// FirstLayer and LastLayer are the layers of Ikemen GO's four passes over the
// fight screen, -1 under the match's sprites to 2 over all of them.
const (
	FirstLayer = -1
	LastLayer  = 2
)

// Section is a part of the lifebar an op belongs to.
type Section string

// The sections. Their names are the ones of the wire.
const (
	SectionLife     Section = "lifebar"
	SectionPower    Section = "powerbar"
	SectionGuard    Section = "guardbar"
	SectionStun     Section = "stunbar"
	SectionFace     Section = "face"
	SectionName     Section = "name"
	SectionTime     Section = "time"
	SectionWinIcon  Section = "winicon"
	SectionCombo    Section = "combo"
	SectionAction   Section = "action"
	SectionRound    Section = "round"
	SectionWinCount Section = "wincount"
	SectionTimer    Section = "timer"
	SectionScore    Section = "score"
	SectionMatch    Section = "match"
	SectionAILevel  Section = "ailevel"
	SectionPrinted  Section = "printed"
)

// OwnerSpan says that Ops[From:To] belong to the element of Section on Side:
// 0 or 1, or SharedSide for an element both sides share ([Time], [Round]).
type OwnerSpan struct {
	Section  Section
	Side     int
	From, To int
}

// SharedSide is the side of an element both sides share.
const SharedSide = -1

// LayerSpan says that Ops[From:To] are on Layer.
type LayerSpan struct {
	Layer, From, To int
}

func (l *List) reset() {
	l.Layers = l.Layers[:0]
	l.Owners = l.Owners[:0]
	l.Ops = l.Ops[:0]
	l.Texts = l.Texts[:0]
	l.Tints = l.Tints[:0]
}

// PowerLevel is a fighter's power and its power cap.
type PowerLevel struct {
	Value float64 `json:"value"`
	Max   float64 `json:"max"`
}

// Fraction is how full the power bar is, 0 to 1.
func (p PowerLevel) Fraction() float64 {
	if p.Max <= 0 {
		return 0
	}
	return min(max(p.Value/p.Max, 0), 1)
}

// LevelFraction is how full a power bar with levelbars is: the power within the
// level it reached, each 1000 filling the bar again, and the top level (the max
// less 1000) filling it as a bar of one (PowerBar.draw, fightscreen.go:1168-1170).
// Like Ikemen GO's, it is not clamped, so a max under 1000 reads over 1.
func (p PowerLevel) LevelFraction() float32 {
	if p.Max <= 0 {
		return 0
	}
	value := int(min(max(p.Value, 0), p.Max))
	level := float32(value / levelPower)
	return float32(value)/levelPower - min(level, float32(p.Max)/levelPower-1)
}

// levelPower is the power of one level of a power bar.
const levelPower = 1000

// LifeFraction is how full a bar of life h is, for a fighter of life lifeMax.
func LifeFraction(h, lifeMax int) float64 {
	if lifeMax <= 0 {
		return 0
	}
	return float64(min(max(h, 0), lifeMax)) / float64(lifeMax)
}

type spriteID struct{ group, image int }

// spriteBox is a sheet sprite's size and axis, read from its header.
type spriteBox = lifebar.SpriteBox

// View builds the draw list of one lifebar. It keeps the life meters' state
// between frames, and the sheet's sprite sizes and axes read once.
type View struct {
	lb     *lifebar.Lifebar
	sheet  map[spriteID]spriteBox
	path   string
	fonts  map[int]*font
	fr     frame
	health [MaxPlayers]int
	tick   int
	timer  timerClock
	placed []placed
	// live are the stacks of messages, kept to reuse their memory.
	live [2][]liveMessage
	out  *List
	// layer is the layer the ops being added are on (see beginLayer).
	layer int
	// pixels is the size of the picture the view is drawn in, 0 for that of the view (see SetPixels).
	pixels [2]int
}

// ErrNoDef is the error of Open for a fight.def that cannot be read.
var ErrNoDef = errors.New("view: the fight.def cannot be read")

// Open reads the fight.def def in fsys and the files its [Files] names, found
// as lifebar.LoadFiles finds them (roots are the folders searched after def's).
// A file that cannot be loaded is reported, not fatal: the view then draws
// without it, as the lifebar would without that sprite sheet or font.
func Open(fsys fs.FS, def string, roots ...string) (*View, []lifebar.FileError, error) {
	return OpenWith(fsys, def, lifebar.Options{}, roots...)
}

// OpenWith is Open for a lifebar run under the screenpack o describes (see
// lifebar.Options).
func OpenWith(fsys fs.FS, def string, o lifebar.Options, roots ...string) (*View, []lifebar.FileError, error) {
	src, err := fs.ReadFile(fsys, def)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrNoDef, err)
	}
	lb, _ := lifebar.ParseWith(string(src), o)
	res, problems := lifebar.LoadFiles(fsys, def, lb.Files, roots...)
	return New(&lb, res, fsys), problems, nil
}

// New is the view of lb with the files lifebar.LoadFiles loaded from fsys for
// it. Only the sizes and axes of the sheet's sprites are kept, no pixel; a
// font keeps its glyphs.
func New(lb *lifebar.Lifebar, res lifebar.Resources, fsys fs.FS) *View {
	v := &View{lb: lb, sheet: map[spriteID]spriteBox{}, path: res.Sprites.Path, fonts: map[int]*font{}, tick: -1}
	for _, g := range res.Sprites.Groups {
		for _, sp := range g.Sprites {
			if sp.Width == 0 || sp.Height == 0 {
				continue
			}
			v.sheet[spriteID{sp.Group, sp.Image}] = spriteBox{Axis: [2]int{sp.AxisX, sp.AxisY}, Size: [2]int{sp.Width, sp.Height}}
		}
	}
	for n, file := range res.Fonts {
		f := loadFont(file, fsys)
		if f != nil {
			v.fonts[n] = f
		}
	}
	return v
}

// Lifebar is the lifebar the view composes.
func (v *View) Lifebar() *lifebar.Lifebar { return v.lb }

// SheetPath is the path, in the file system given to Open, of the lifebar's
// sprite sheet; "" when it has none. The sprites of a list are in it.
func (v *View) SheetPath() string { return v.path }

// HasCalls reports a lifebar drawing its own round, fight and KO calls.
func (v *View) HasCalls() bool {
	r := &v.lb.Round
	return v.drawable(&r.RoundDefault) || v.drawable(&r.Fight) || v.drawable(&r.Ko)
}

// GlyphPixels is the pixels of the glyph of r in bank of lifebar font font,
// W x H straight-alpha RGBA, the page's way to resolve an OpGlyph: a picture to
// stretch over the op's box, whose size it says nothing of (a TrueType glyph has
// several pixels for each of its own). ok is false for a font that did not load
// or a glyph it lacks.
func (v *View) GlyphPixels(font, bank int, r rune) (pixels []color.RGBA, w, h int, ok bool) {
	f := v.fonts[font]
	if f == nil {
		return nil, 0, 0, false
	}
	g := f.glyph(bank, r)
	if g == nil || g.pixels == nil {
		return nil, 0, 0, false
	}
	w, h = g.pixelSize()
	return g.pixels, w, h, true
}

// SpritePixels is the pixels of sprite group, image of the lifebar's sheet,
// read from fsys, in the sheet's own palette.
func (v *View) SpritePixels(fsys fs.FS, group, image int) (pixels []color.RGBA, w, h int, err error) {
	if v.path == "" {
		return nil, 0, 0, errors.New("the lifebar has no sprite sheet")
	}
	data, err := fs.ReadFile(fsys, v.path)
	if err != nil {
		return nil, 0, 0, err
	}
	return sff.ResolveSpritePixels(bytes.NewReader(data), group, image, nil)
}

// Reset makes the next Draw start the meters and the timer's counters again, as a
// new match does.
func (v *View) Reset() { v.tick = -1 }

// screen is where the lifebar lands in the 320x240 view (Ikemen GO's
// fightscreen scale and offset for that game size).
func (v *View) screen() lifebar.Screen {
	return v.lb.Screen([2]int{Width, Height}, [2]int{Width, Height})
}

// SetPixels tells the size, in pixels, of the picture the 320x240 view is drawn in: the fills of the bars are cut at one
// of its pixels, as Ikemen GO cuts them at one of its window's (calcBarFillRect, v1.0.0, fightscreen.go:419-441). Their
// OpClip is then no whole number of the view. Without it they are cut at a pixel of 320x240.
func (v *View) SetPixels(width, height int) { v.pixels = [2]int{width, height} }

// clips is Bar.Clips in the view's units, cut at the pixels of the picture.
func (v *View) clips(b *lifebar.Bar, top, mid float32) (front, trail lifebar.Rect) {
	if v.pixels[0] <= 0 || v.pixels[1] <= 0 {
		return b.Clips(v.screen(), top, mid)
	}
	front, trail = b.Clips(v.lb.Screen([2]int{Width, Height}, v.pixels), top, mid)
	return v.fromPixels(front), v.fromPixels(trail)
}

// fromPixels is a rectangle of the picture in the view's units.
func (v *View) fromPixels(r lifebar.Rect) lifebar.Rect {
	x, y := Width/float64(v.pixels[0]), Height/float64(v.pixels[1])
	return lifebar.Rect{X: r.X * x, Y: r.Y * y, W: r.W * x, H: r.H * y}
}

// Draw fills l with the lifebar showing s at tick: the bars, the faces, the names
// and the timer, then the win icons, combo counters, [Action] messages and calls
// (FightScreen.draw, v1.0.0, fightscreen.go:5644-5842). The life meters keep their
// state between calls and step once per tick since the last one, with the lives
// s holds for all of them, so a match drawn every tick and a viewer drawn at the
// ticks of its clock both trail the same way; a tick that goes back, or the
// first one, starts the meters full as a new round does. The trailing life
// freezes when a fighter's life drops, as Ikemen GO's does on a hit.
func (v *View) Draw(l *List, s *State, tick int) {
	v.collect(s)
	v.step(tick, &v.fr, s.Seconds)
	l.reset()
	v.out = l
	if !s.BarsHidden {
		v.addBars(s, tick)
	}
	v.addCalls(s)
	v.addPrinted(s)
	v.addFades(s)
	v.out.endLayers()
}

// addBars adds everything but the calls and the fades.
func (v *View) addBars(s *State, tick int) {
	if !s.Hidden.has(PartBars) {
		v.fr.noTime = s.Hidden.has(PartTime)
		v.paintBars(v.out, tick, &v.fr)
		v.addFaces(tick, &s.Faces)
		v.paintNames(tick, &v.fr, s.Seconds)
		v.addWinIcons(s, tick)
		v.addModeSections(s, tick)
	}
	v.addCombos(s, tick)
	v.addMessages(s, tick)
}

// step advances the life meters and the timer's counter once per simulated tick
// since the last call; a tick going back means a new round, where the meters start
// full and the counters go on.
func (v *View) step(tick int, fr *frame, seconds int) {
	if tick == v.tick {
		return
	}
	steps := 1
	first := v.tick < 0
	if tick < v.tick || first {
		for i := range fr.meters {
			fr.meters[i] = lifebar.NewMeter()
			v.health[i] = fr.healthOf(i)
		}
	} else {
		steps = tick - v.tick
	}
	for range steps {
		v.stepMeters(fr)
	}
	shown, count := shownCounter(&v.lb.Time, seconds), 1+len(v.lb.Time.CounterVariants)
	if first {
		v.timer.start(tick, shown, count)
	} else {
		v.timer.step(steps, shown, count)
	}
	fr.timerAge = v.timer.age()
	v.tick = tick
}

func (v *View) stepMeters(fr *frame) {
	for side := range fr.sides {
		sf := &fr.sides[side]
		for k := range sf.count {
			slot := SlotOf(side, k)
			health := sf.bars[k].health
			// The host's getHit freezes the trailing fill; without one, a drop in
			// life stands in for it.
			hit := sf.bars[k].hit == HitYes
			if sf.bars[k].hit == HitFromLife {
				hit = health < v.health[slot]
			}
			life := &sf.layout.Life[slot]
			mid := &life.Mid
			fr.meters[slot].Step(*life, lifebar.LifeTick{Life: float32(LifeFraction(health, sf.bars[k].lifeMax)), GetHit: hit, HasMid: mid.HasAnim || mid.HasSprite})
			v.health[slot] = health
		}
	}
}

// sampleNames and sampleSeconds are the texts of the sample lifebar.
var sampleNames = [2]string{"Player 1", "Player 2"}

const sampleSeconds = 99

// Sample fills l with the lifebar as a preview shows it: both life bars full,
// the power bars empty, ticks into the animations.
func (v *View) Sample(l *List, ticks int) {
	fr := frame{timerAge: ticks}
	for side := range fr.sides {
		sf := &fr.sides[side]
		sf.layout = v.layoutOf(Team{})
		sf.count = 1
		sf.bars[0] = seat{name: sampleNames[side], health: 1, lifeMax: 1, power: PowerLevel{Max: DefaultPowerMax}}
		fr.meters[side] = lifebar.NewMeter()
		fr.meters[side].Top = 1
	}
	v.paintBars(l, ticks, &fr)
	v.paintNames(ticks, &fr, sampleSeconds)
	l.endLayers()
}

// layoutOf is the layout the lifebar draws a side of team t with.
func (v *View) layoutOf(t Team) lifebar.TeamLayout {
	return v.lb.Layout(t.Mode, t.Size)
}

// paintBars adds the bars in Ikemen GO's order: layer by layer, life then
// power, guard and stun bars, each one's backgrounds, trailing fill, front fill,
// top (FightScreen.draw, fightscreen.go:5757), side by side and slot by slot.
func (v *View) paintBars(l *List, ticks int, fr *frame) {
	l.reset()
	v.out = l
	s := v.screen()
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		for side := range fr.sides {
			v.addLifeBars(s, fr, side, layer, ticks)
		}
		for side := range fr.sides {
			v.addPowerBars(s, fr, side, layer, ticks)
		}
		for side := range fr.sides {
			v.addGaugeBars(s, fr, side, layer, ticks, guardBars)
		}
		for side := range fr.sides {
			v.addGaugeBars(s, fr, side, layer, ticks, stunBars)
		}
	}
}

// paintNames adds the names and the timer, with what is behind and over each: they
// come after the faces, whose plates they are written on.
func (v *View) paintNames(ticks int, fr *frame, seconds int) {
	s := v.screen()
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		for side := range fr.sides {
			v.addNameBgs(s, fr, side, layer, ticks)
		}
		if !fr.noTime {
			v.beginOwner(SectionTime, SharedSide)
			v.addElement(s, &v.lb.Time.Bg, v.lb.Time.Pos, layer, ticks)
		}
	}
	v.addTexts(s, fr, seconds, ticks)
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		for side := range fr.sides {
			sf := &fr.sides[side]
			first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
			for k := first; k != last; k += step {
				if sf.bars[k].hidden.has(PartName) {
					continue
				}
				n := &sf.layout.Name[SlotOf(side, k)]
				v.beginOwner(SectionName, side)
				v.addElement(s, &n.Top, n.Pos, layer, ticks)
			}
		}
		if !fr.noTime {
			v.beginOwner(SectionTime, SharedSide)
			v.addElement(s, &v.lb.Time.Top, v.lb.Time.Pos, layer, ticks)
		}
	}
}

// seatOrder is the order a side's slots are drawn in: the first one first, or
// last when the layout puts the leader on top.
func seatOrder(count int, leaderOnTop bool) (first, last, step int) {
	if leaderOnTop {
		return count - 1, -1, -1
	}
	return 0, count, 1
}

func (v *View) addLifeBars(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Life[side].LeaderOnTop)
	for k := first; k != last; k += step {
		if sf.bars[k].hidden.has(PartLife) {
			continue
		}
		slot := SlotOf(side, k)
		v.beginOwner(SectionLife, side)
		m := &fr.meters[slot]
		life := &sf.layout.Life[slot]
		var bar picked
		bar.atRatio(&life.Bar, lifeRatio(sf.bars[k]))
		f := fills{top: m.Top, mid: m.Mid, scale: life.ScaleFill, shift: &life.Shift, shiftFill: lifeRatio(sf.bars[k]), midShift: life.MidShift}
		if sf.bars[k].redOn {
			f.red = redFill{on: true, life: life, health: sf.bars[k].health, redLife: sf.bars[k].redLife, lifeMax: sf.bars[k].lifeMax}
		}
		v.addBar(s, &bar, layer, ticks, f)
	}
}

// addPowerBars adds side's power bars; a side sharing its power has only its
// first one (fightscreen.go:5785). Each prints its counter and value texts
// between its fills and its top (PowerBar.draw, fightscreen.go:1160-1262).
func (v *View) addPowerBars(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Power[side].LeaderOnTop)
	for k := first; k != last; k += step {
		if (k != 0 && sf.sharedPower) || sf.bars[k].hidden.has(PartPower) {
			continue
		}
		v.beginOwner(SectionPower, side)
		p := sf.bars[k].power
		pb := &sf.layout.Power[SlotOf(side, k)]
		var bar picked
		bar.atPower(&pb.Bar, int(min(p.Value, p.Max)), int(p.Max))
		fill := float32(p.Fraction())
		if pb.LevelBars {
			fill = p.LevelFraction()
		}
		v.addBarBody(s, &bar, layer, ticks, fills{top: fill, mid: fill, scale: pb.ScaleFill, shift: &pb.Shift, shiftFill: fill})
		v.addPowerTexts(s, pb, p, fill, layer, ticks)
		v.addElement(s, &bar.bar.Top, bar.bar.Pos, layer, ticks)
	}
}

// addPowerTexts adds a power bar's counter, the power over its rounding as the
// level reached, and its value, the power over its own rounding or its
// percentage of the max. Each is drawn when the base counter has a font, in the
// text the counter's key picks (fightscreen.go:1229, 1250).
func (v *View) addPowerTexts(s lifebar.Screen, pb *lifebar.PowerBar, p PowerLevel, fill float32, layer, ticks int) {
	if pb.Counter.Font.No < 0 {
		return
	}
	power := int(min(p.Value, p.Max))
	limit := int(p.Max)
	counter := pb.CounterText(power, limit)
	if counter.Layout.LayerNo == layer {
		v.addText(s, &counter, pb.Pos, strings.Replace(counter.Text, "%i", strconv.Itoa(power/pb.CounterRounding), 1), ticks)
	}
	value := pb.ValueText(power, limit)
	if value.Font.No < 0 || value.Layout.LayerNo != layer {
		return
	}
	text := strings.Replace(value.Text, "%d", strconv.Itoa(power/pb.ValueRounding), 1)
	text = strings.Replace(text, "%p", strconv.Itoa(int(math.Round(float64(fill)*100))), 1)
	v.addText(s, &value, pb.Pos, text, ticks)
}

// addNameBgs adds the backgrounds of side's names, and of its Turns
// teammates' names.
func (v *View) addNameBgs(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
	for k := first; k != last; k += step {
		if sf.bars[k].hidden.has(PartName) {
			continue
		}
		n := &sf.layout.Name[SlotOf(side, k)]
		v.beginOwner(SectionName, side)
		if k == 0 {
			mates, count := sf.teammates(n.Teammate.KoHide, n.Teammate.Pos, n.Teammate.Spacing)
			for _, mate := range mates[:count] {
				v.addElement(s, &n.Teammate.Bg, mate.pos, layer, ticks)
			}
		}
		v.addElement(s, &n.Bg, n.Pos, layer, ticks)
	}
}

// lifeRatio is s's life over its max life, in float32 as Ikemen GO computes
// it for the bar variants (fightscreen.go:556); 0 without a max life.
func lifeRatio(s seat) float32 {
	if s.lifeMax <= 0 {
		return 0
	}
	return float32(s.health) / float32(s.lifeMax)
}

func (v *View) addClip(r lifebar.Rect) {
	v.out.Ops = append(v.out.Ops, Op{Kind: OpClip, X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)})
}

func (v *View) addBar(s lifebar.Screen, b *picked, layer, ticks int, f fills) {
	v.addBarBody(s, b, layer, ticks, f)
	v.addElement(s, &b.bar.Top, b.bar.Pos, layer, ticks)
}

// fills is how full a bar's front fill (top) and trailing fill (mid) are, 0 to
// 1, and whether the bar shows them by scaling its sprites (scalefill) instead
// of clipping them. red is the red life a life bar shows with them, if any.
type fills struct {
	top, mid float32
	scale    bool
	red      redFill
	// shift is the bar's shift element, drawn over the front fill at the bar's
	// level, shiftFill, and over the trailing fill too when midShift (nil: none).
	shift     *lifebar.Element
	shiftFill float32
	midShift  bool
}

// addBarBody adds a bar's backgrounds and fills, all but its top.
func (v *View) addBarBody(s lifebar.Screen, b *picked, layer, ticks int, f fills) {
	v.addElement(s, b.bg0(), b.bar.Pos, layer, ticks)
	v.addElement(s, b.bg1(), b.bar.Pos, layer, ticks)
	v.addElement(s, b.bg2(), b.bar.Pos, layer, ticks)
	if b.bar.Mid.Layout.LayerNo == layer || b.front().Layout.LayerNo == layer || (f.red.on && f.red.layer() == layer) {
		v.addFills(s, b, layer, ticks, f)
	}
}

// addFills adds the red life, then the trailing fill clipped to mid, then the
// front fill clipped to top. With scalefill all are clipped to the full range
// and their sprites scaled along it by their fill (LifeBar.draw, fightscreen.go:
// 721, 748-753).
func (v *View) addFills(s lifebar.Screen, b *picked, layer, ticks int, f fills) {
	front, trail := v.clips(b.bar, f.top, f.mid)
	mid, top := &b.bar.Mid, b.front()
	var scaledMid, scaledTop lifebar.Element
	if f.scale {
		front, _ = v.clips(b.bar, 1, 1)
		trail = front
		scaledMid, scaledTop = scaledAlong(b.bar, mid, f.mid), scaledAlong(b.bar, top, f.top)
		mid, top = &scaledMid, &scaledTop
	}
	if f.red.on {
		v.addRed(s, b, f, layer, ticks)
	}
	v.addClip(trail)
	v.addElement(s, mid, b.bar.Pos, layer, ticks)
	if f.shift != nil && f.midShift {
		shift := scaledIf(f.scale, b.bar, f.shift, f.mid)
		v.addShift(s, &shift, b.bar.Pos, layer, ticks, f.shiftFill)
	}
	v.addClip(front)
	v.addElement(s, top, b.bar.Pos, layer, ticks)
	if f.shift != nil {
		shift := scaledIf(f.scale, b.bar, f.shift, f.top)
		v.addShift(s, &shift, b.bar.Pos, layer, ticks, f.shiftFill)
	}
	v.out.Ops = append(v.out.Ops, Op{Kind: OpNoClip})
}

// scaledIf is e scaled along b by fill when scale, else e.
func scaledIf(scale bool, b *lifebar.Bar, e *lifebar.Element, fill float32) lifebar.Element {
	if scale {
		return scaledAlong(b, e, fill)
	}
	return *e
}

// scaledAlong is e with its sprite scaled by fill along b's range: its height
// for a range on y, its width otherwise. Drawn at fill 0 it would be nothing.
func scaledAlong(b *lifebar.Bar, e *lifebar.Element, fill float32) lifebar.Element {
	axis := 0
	if b.RangeY != [2]int{} {
		axis = 1
	}
	scaled := *e
	scaled.Layout.Scale[axis] *= fill
	return scaled
}

func (v *View) addElement(s lifebar.Screen, e *lifebar.Element, pos [2]int, layer, ticks int) {
	v.addSprite(s, e, pos, layer, ticks, ticks, OpSprite, nil)
}

// addShift adds the shift element e of a bar filled to fill, in the blend the
// fill gives it instead of its frame's (LifeBar.step, fightscreen.go:566-568).
// A fill that gives it nothing to add draws nothing.
func (v *View) addShift(s lifebar.Screen, e *lifebar.Element, pos [2]int, layer, ticks int, fill float32) {
	blend := lifebar.ShiftBlend(fill)
	if blend.Src == 0 && blend.Dst == 255 {
		return
	}
	v.addSprite(s, e, pos, layer, ticks, ticks, OpShift, &blend)
}

// addSprite adds the sprite e shows at ticks, of kind (OpSprite or OpShift),
// slanted, between the op of its palette effect, stepped age times, and the one
// of its blend: the frame's, or forced when one is given.
func (v *View) addSprite(s lifebar.Screen, e *lifebar.Element, pos [2]int, layer, ticks, age int, kind Kind, forced *lifebar.Blend) {
	if e.Layout.LayerNo != layer {
		return
	}
	pose, ok := v.lb.PoseAt(*e, ticks)
	if !ok {
		return
	}
	box, ok := v.sheet[spriteID{pose.Group, pose.Image}]
	if !ok {
		return
	}
	p := s.PlacePose(*e, pose, box, pos)
	op := Op{Kind: kind, Group: pose.Group, Image: pose.Image, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX}
	top, bottom := s.Shear(e.Layout, box.Axis[1], p)
	op.ShearTop, op.ShearBottom = float32(top), float32(bottom)
	if pose.Angle != 0 {
		op.turn(p, float64(pose.Angle), top, bottom)
	}
	blend := pose.Blend
	if forced != nil {
		blend = *forced
	}
	tinted := v.beginTint(e.PalFX.Tint(age))
	blended := v.beginBlend(blend)
	v.out.Ops = append(v.out.Ops, op)
	v.endBlend(blended)
	v.endTint(tinted)
}

// beginTint adds the op that applies t to what follows, unless t leaves the
// colours as they are, and reports whether it did.
func (v *View) beginTint(t lifebar.Tint) bool {
	if t.Neutral() {
		return false
	}
	v.out.Tints = append(v.out.Tints, t)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpTint, Effect: len(v.out.Tints) - 1})
	return true
}

func (v *View) endTint(begun bool) {
	if begun {
		v.out.Ops = append(v.out.Ops, Op{Kind: OpNoTint})
	}
}

// beginBlend adds the op that mixes what follows with b, unless b draws it as
// it is, and reports whether it did.
func (v *View) beginBlend(b lifebar.Blend) bool {
	if b.Plain() {
		return false
	}
	v.out.Ops = append(v.out.Ops, Op{Kind: OpBlend, Blend: b})
	return true
}

func (v *View) endBlend(begun bool) {
	if begun {
		v.out.Ops = append(v.out.Ops, Op{Kind: OpNoBlend})
	}
}

// addTexts adds the names and the timer where the lifebar places them, in the
// lifebar's own font, else the built-in one.
func (v *View) addTexts(s lifebar.Screen, fr *frame, seconds, ticks int) {
	for side := range fr.sides {
		sf := &fr.sides[side]
		first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
		for k := first; k != last; k += step {
			if sf.bars[k].hidden.has(PartName) {
				continue
			}
			n := &sf.layout.Name[SlotOf(side, k)]
			v.beginOwner(SectionName, side)
			if k == 0 && n.Teammate.Name.Font.No >= 0 {
				mates, count := sf.teammates(n.Teammate.KoHide, n.Teammate.Pos, n.Teammate.Spacing)
				for _, mate := range mates[:count] {
					v.addText(s, &n.Teammate.Name, mate.pos, sf.members[mate.member].name, ticks)
				}
			}
			if n.Name.Font.No >= 0 {
				v.addText(s, &n.Name, n.Pos, sf.bars[k].name, ticks)
			}
		}
	}
	if !fr.noTime {
		v.addTimer(s, seconds, fr.timerAge)
	}
}

// beginLayer says that the ops added from now on are on layer, until the next
// call. A run that follows one of the same layer is joined to it, and an empty
// one is taken over.
func (v *View) beginLayer(layer int) {
	v.layer = layer
	l := v.out
	if n := len(l.Layers); n > 0 {
		last := &l.Layers[n-1]
		last.To = len(l.Ops)
		if last.Layer == layer {
			return
		}
		if last.From == last.To {
			l.Layers = l.Layers[:n-1]
			if n > 1 && l.Layers[n-2].Layer == layer {
				l.Layers[n-2].To = len(l.Ops)
				return
			}
		}
	}
	l.Layers = append(l.Layers, LayerSpan{Layer: layer, From: len(l.Ops), To: len(l.Ops)})
}

// endLayers closes the last run of layers and of owners at the end of the ops,
// and drops it when it is empty.
func (l *List) endLayers() {
	if n := len(l.Layers); n > 0 {
		l.Layers[n-1].To = len(l.Ops)
		if l.Layers[n-1].From == l.Layers[n-1].To {
			l.Layers = l.Layers[:n-1]
		}
	}
	if n := len(l.Owners); n > 0 {
		l.Owners[n-1].To = len(l.Ops)
		if l.Owners[n-1].From == l.Owners[n-1].To {
			l.Owners = l.Owners[:n-1]
		}
	}
}

// beginOwner says that the ops added from now on belong to the element of
// section and side, until the next call. A run that follows one of the
// same owner is joined to it, and an empty one is taken over.
func (v *View) beginOwner(section Section, side int) {
	l := v.out
	owner := OwnerSpan{Section: section, Side: side, From: len(l.Ops), To: len(l.Ops)}
	if n := len(l.Owners); n > 0 {
		last := &l.Owners[n-1]
		last.To = len(l.Ops)
		if last.Section == section && last.Side == side {
			return
		}
		if last.From == last.To {
			l.Owners = l.Owners[:n-1]
			if n > 1 && l.Owners[n-2].Section == section && l.Owners[n-2].Side == side {
				l.Owners[n-2].To = len(l.Ops)
				return
			}
		}
	}
	l.Owners = append(l.Owners, owner)
}

// Versions are [Info] mugenversion and ikemenversion of the lifebar as written.
func (v *View) Versions() (mugen, ikemen string) {
	return v.lb.MugenVersion, v.lb.IkemenVersion
}

// FinishCallDelay is the ticks a host adds to the start of the KO, double KO
// and time over calls for this lifebar (see lifebar.Lifebar.FinishCallDelay).
func (v *View) FinishCallDelay() int { return v.lb.FinishCallDelay() }

// FontInfo describes a font of the lifebar that has glyphs to draw.
type FontInfo struct {
	// Number is N of the fontN entry.
	Number int `json:"number"`
	// Size, Spacing and Offset are the font's own, in glyph pixels.
	Size    [2]int `json:"size"`
	Spacing [2]int `json:"spacing"`
	Offset  [2]int `json:"offset"`
	// Banks is how many banks the font holds (palettes, or sprite groups).
	Banks int `json:"banks"`
	// SpriteBanks is true when a bank is a sprite group rather than a palette.
	SpriteBanks bool `json:"spriteBanks"`
	// Glyphs is how many characters bank 0 draws.
	Glyphs int `json:"glyphs"`
	// StandIn is true for a font the library draws in place of one of the
	// game's own (default-3x5.def, default-3x5-bold.def): the cell and the
	// advance are the game's, the glyphs are not.
	StandIn bool `json:"standIn"`
}

// Fonts lists the bitmap fonts the view can draw, in order of number. A font that
// failed to load is not in it, nor is a TrueType font, which has no cell and no
// banks to show (see decision 014).
func (v *View) Fonts() []FontInfo {
	out := make([]FontInfo, 0, len(v.fonts))
	for number, f := range v.fonts {
		if f == nil || f.trueType != nil {
			continue
		}
		out = append(out, FontInfo{
			Number: number, Size: f.size, Spacing: f.spacing, Offset: f.offset,
			Banks: len(f.banks), SpriteBanks: f.spriteBanks, Glyphs: len(f.banks[0]), StandIn: f.standIn,
		})
	}
	slices.SortFunc(out, func(a, b FontInfo) int { return a.Number - b.Number })
	return out
}

// SampleGlyph is one glyph of a FontSample: the character and the top-left corner
// of its pixels, in glyph pixels from the sample's top-left corner.
type SampleGlyph struct {
	R rune    `json:"r"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// FontSample lays text out in bank of font font as the lifebar prints it (one
// line, left aligned, scale 1) and answers where each glyph goes and the size
// of the whole. A character the font lacks is a space. ok is false for a font
// that is not drawn, and for a TrueType font.
func (v *View) FontSample(font, bank int, text string) (glyphs []SampleGlyph, width, height int, ok bool) {
	f := v.fonts[font]
	if f == nil || f.trueType != nil {
		return nil, 0, 0, false
	}
	placed := f.layout(text, bank, 1, 0, 0, 1, 1, nil)
	if len(placed) == 0 {
		return []SampleGlyph{}, 0, 0, true
	}
	minX, minY := placed[0].x, placed[0].y
	maxX, maxY := minX, minY
	for _, p := range placed {
		minX, minY = min(minX, p.x), min(minY, p.y)
		maxX, maxY = max(maxX, p.x+float64(p.glyph.w)), max(maxY, p.y+float64(p.glyph.h))
	}
	glyphs = make([]SampleGlyph, len(placed))
	for i, p := range placed {
		glyphs[i] = SampleGlyph{R: p.r, X: p.x - minX, Y: p.y - minY}
	}
	return glyphs, int(math.Ceil(maxX - minX)), int(math.Ceil(maxY - minY)), true
}
