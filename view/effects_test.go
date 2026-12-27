package view

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

// bg0Ops paints the one-on-one fixture at ticks and returns the ops of the
// first player's life background: what comes before its fill clips.
func bg0Ops(v *View, ticks int) *List {
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	paintWithoutFaces(v, &l, ticks, &fr, 50)
	return &l
}

func opsUntilClip(l *List) []Op {
	for i, op := range l.Ops {
		if op.Kind == OpClip {
			return l.Ops[:i]
		}
	}
	return l.Ops
}

// A slanted sprite keeps its box and says how far each of its edges moves
// along x: the lower edge by -xshear times the lifebar scale times the drawn
// height (rxadd, Layout.DrawAnim common.go:1469-1475 and renderSpriteQuad
// render.go:856-858), and the whole sprite by the offset correction that keeps
// the row of its axis in place (common.go:1470). Hand-computed for a 132x12
// sprite with its axis at 0,5, xshear 2 at scale 1: lower edge -2*12, axis
// correction +2*5.
func TestPaint_SlantsASpriteAboutTheRowOfItsAxis(t *testing.T) {
	v := newFixtureView(t)
	v.sheet[spriteID{1, 0}] = spriteBox{Axis: [2]int{0, 5}, Size: [2]int{132, 12}}
	v.lb.Life[0].Bg0.Layout.XShear = 2

	got := opsUntilClip(bg0Ops(v, 0))

	want := Op{Kind: OpSprite, Group: 1, Image: 0, X: 8, Y: 3, W: 132, H: 12, ShearTop: 10, ShearBottom: -14}
	equalOps(t, got[:1], []Op{want})
}

// A sprite drawn upside down (vfacing -1) has the edge that Ikemen GO moves by
// the shear on top: the top moves by +xshear*scale*height and the bottom stays,
// on top of the same axis correction (render.go:856-858 with a negative ys).
func TestPaint_SlantsAnUpsideDownSpriteFromItsBottomEdge(t *testing.T) {
	v := newFixtureView(t)
	v.sheet[spriteID{1, 0}] = spriteBox{Axis: [2]int{0, 5}, Size: [2]int{132, 12}}
	v.lb.Life[0].Bg0.Layout.XShear = 2
	v.lb.Life[0].Bg0.Layout.VFacing = -1

	got := opsUntilClip(bg0Ops(v, 0))

	want := Op{Kind: OpSprite, Group: 1, Image: 0, X: 8, Y: 2, W: 132, H: 12, ShearTop: 34, ShearBottom: 10}
	equalOps(t, got[:1], []Op{want})
}

// The slant is in view pixels: a lifebar of localcoord 1280x720 draws at a
// scale of 1/4, and Ikemen GO multiplies the shear by that scale once more than
// the drawn height already carries it, so xshear 3 on a sprite drawn 7 high
// moves its lower edge by -3 * 0.25 * 7 = -5.25.
func TestPaint_ScalesTheSlantWithTheLifebar(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Localcoord = [2]int{1280, 720}
	v.lb.Life[0].Bg0.Layout = lifebar.Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}, XShear: 3}
	v.sheet[spriteID{1, 0}] = spriteBox{Size: [2]int{28, 28}}

	got := opsUntilClip(bg0Ops(v, 0))

	if len(got) == 0 || got[0].H != 7 || got[0].ShearBottom != -5.25 || got[0].ShearTop != 0 {
		t.Errorf("first op = %+v, want a 7 high sprite whose lower edge moves by -5.25", got)
	}
}

func TestPaint_DoesNotSlantASpriteWithoutXShear(t *testing.T) {
	v := newFixtureView(t)

	got := opsUntilClip(bg0Ops(v, 0))

	if got[0].ShearTop != 0 || got[0].ShearBottom != 0 {
		t.Errorf("op = %+v, want no shear", got[0])
	}
}

func tintedPalFX(add int) lifebar.PalFX {
	return lifebar.PalFX{Time: -1, Add: [3]int{add, 0, 0}, Mul: [3]int{256, 256, 256}, Color: 1}
}

// An element with a palette effect is drawn between a tint op and its end:
// the effect of its palfx at the lifebar's tick, kept in the list's Tints.
func TestPaint_BracketsAnElementWithItsPalFXAtTheTick(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Bg0.PalFX = tintedPalFX(51)

	l := bg0Ops(v, 5)

	got := opsUntilClip(l)
	equalOps(t, got[:3], []Op{{Kind: OpTint, Effect: 0}, sprite(1, 0, 8, 8, 132, 12), {Kind: OpNoTint}})
	if len(l.Tints) != 1 || l.Tints[0] != (lifebar.Tint{Add: [3]float32{51.0 / 255, 0, 0}, Mul: [3]float32{1, 1, 1}}) {
		t.Errorf("Tints = %+v, want the add 51 over 255", l.Tints)
	}
}

// Ikemen GO has not stepped a palfx at the first tick, so the element is drawn as it is.
func TestPaint_DrawsAnElementPlainBeforeItsPalFXHasStepped(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Bg0.PalFX = tintedPalFX(51)

	l := bg0Ops(v, 0)

	equalOps(t, opsUntilClip(l)[:1], []Op{sprite(1, 0, 8, 8, 132, 12)})
	if len(l.Tints) != 0 {
		t.Errorf("Tints = %+v, want none", l.Tints)
	}
}

// An effect that leaves the colours as they are adds nothing to the list.
func TestPaint_AddsNoOpForAPalFXThatChangesNothing(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Bg0.PalFX = tintedPalFX(0)

	l := bg0Ops(v, 5)

	equalOps(t, opsUntilClip(l)[:1], []Op{sprite(1, 0, 8, 8, 132, 12)})
}

func TestList_ReusesItsTintsForTheNextFrame(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Bg0.PalFX = tintedPalFX(51)
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	paintWithoutFaces(v, &l, 5, &fr, 50)
	paintWithoutFaces(v, &l, 6, &fr, 50)

	if len(l.Tints) != 1 {
		t.Errorf("%d tints after two frames, want the second frame's 1", len(l.Tints))
	}
}

func frameBlend(token string) air.Animation {
	return air.Animation{Frames: []air.Frame{{Group: 1, Image: 0, Time: -1, Blend: air.BlendMode(token)}}}
}

// A frame with a blend is drawn between a blend op and its end, with the
// alphas Ikemen GO hands its renderer; a frame that is drawn as it is, with
// no blend or an add of 255 over 0, is not.
func TestPaint_BracketsAFrameWithItsBlend(t *testing.T) {
	for _, c := range []struct {
		token string
		want  []Op
	}{
		{"A", []Op{{Kind: OpBlend, Blend: lifebar.Blend{Trans: lifebar.TransAdd, Src: 255, Dst: 255}}, sprite(1, 0, 8, 8, 132, 12), {Kind: OpNoBlend}}},
		{"AS128D64", []Op{{Kind: OpBlend, Blend: lifebar.Blend{Trans: lifebar.TransAdd, Src: 128, Dst: 64}}, sprite(1, 0, 8, 8, 132, 12), {Kind: OpNoBlend}}},
		{"S", []Op{{Kind: OpBlend, Blend: lifebar.Blend{Trans: lifebar.TransSub, Src: 255, Dst: 255}}, sprite(1, 0, 8, 8, 132, 12), {Kind: OpNoBlend}}},
		{"", []Op{sprite(1, 0, 8, 8, 132, 12)}},
		{"AS255D0", []Op{sprite(1, 0, 8, 8, 132, 12)}},
	} {
		t.Run(c.token, func(t *testing.T) {
			v := newFixtureView(t)
			v.lb.Animations = map[int]air.Animation{7: frameBlend(c.token)}
			v.lb.Life[0].Bg0.HasAnim, v.lb.Life[0].Bg0.Anim = true, 7

			got := opsUntilClip(bg0Ops(v, 0))

			equalOps(t, got[:len(c.want)], c.want)
		})
	}
}

// The tint comes first, then the blend: a painter applies the effect to the
// sprite, then mixes the result.
func TestPaint_NestsTheBlendInsideTheTint(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Animations = map[int]air.Animation{7: frameBlend("A")}
	v.lb.Life[0].Bg0.HasAnim, v.lb.Life[0].Bg0.Anim = true, 7
	v.lb.Life[0].Bg0.PalFX = tintedPalFX(51)

	got := opsUntilClip(bg0Ops(v, 5))

	kinds := []Kind{OpTint, OpBlend, OpSprite, OpNoBlend, OpNoTint}
	for i, kind := range kinds {
		if got[i].Kind != kind {
			t.Fatalf("op %d is kind %d, want %d: %+v", i, got[i].Kind, kind, got)
		}
	}
}

// Texts take the scale of their layout on each axis: a glyph is as high as
// its font and the vertical scale say (Layout.DrawText passes l.scale[0] and
// l.scale[1], common.go:1500-1503). With doubleres the horizontal scale 1 is a
// glyph of 4.5, the vertical 2 one of 13; the font's own offset below the
// baseline (12 for a 13 high font) is scaled by the vertical factor too.
func TestPaint_ScalesATextAlongEachAxisOfItsLayout(t *testing.T) {
	v := newFixtureView(t)
	v.fonts[1] = numFont(t)
	v.lb.DoubleRes = true
	v.lb.Name[0].Name.Layout.Scale = [2]float32{1, 2}
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	fr.sides[0].bars[0].name = "10"
	paintWithoutFaces(v, &l, 0, &fr, 10)

	var got []Op
	for _, op := range l.Ops {
		if op.Kind == OpGlyph && len(got) < 2 {
			got = append(got, op)
		}
	}
	glyph := func(r rune, x, y float32) Op {
		return Op{Kind: OpGlyph, Font: 1, Rune: r, X: x, Y: y, W: 4.5, H: 13}
	}
	equalOps(t, got, []Op{glyph('1', 8, 30), glyph('0', 13, 30)})
}

func firstGlyphs(l *List, n int) []Op {
	var got []Op
	for _, op := range l.Ops {
		if op.Kind == OpGlyph && len(got) < n {
			got = append(got, op)
		}
	}
	return got
}

// A slanted text slants each glyph by -xshear times its own drawn height, with
// no lifebar scale (Fnt.DrawText passes rxadd as it is, font.go:743), and
// moves them by the font's offset correction (Layout.DrawText, common.go:1496-1498):
// for a font offset of 2 down, xshear 2: +4; for a 13 high glyph: -26 below that.
func TestPaint_SlantsTheGlyphsOfASlantedText(t *testing.T) {
	v := newFixtureView(t)
	v.fonts[1] = numFont(t)
	v.fonts[1].offset = [2]int{0, 2}
	v.lb.Name[0].Name.Layout.XShear = 2
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	fr.sides[0].bars[0].name = "1"
	paintWithoutFaces(v, &l, 0, &fr, 10)

	got := firstGlyphs(&l, 1)

	if len(got) != 1 || got[0].ShearTop != 4 || got[0].ShearBottom != -22 {
		t.Errorf("glyph = %+v, want a top shift of 4 and a lower edge at -22", got)
	}
}

// A text's palfx and its font colour tint its glyphs: the colour is stacked
// on the effect's mul, cut to a whole number of 256ths (image.go:444-461), and
// is the blend's alpha when the font gives one under 255 (Fnt.DrawText,
// font.go:716-731). Names are on the sheet's first player.
func TestPaint_BracketsAGlyphTextWithItsPalFXColourAndAlpha(t *testing.T) {
	v := newFixtureView(t)
	v.fonts[1] = numFont(t)
	text := &v.lb.Name[0].Name
	text.PalFX = tintedPalFX(51)
	text.Font.Color = [3]int{255, 128, 0}
	text.Font.Alpha = 100
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	fr.sides[0].bars[0].name = "1"
	paintWithoutFaces(v, &l, 5, &fr, 10)

	var got []Op
	for i, op := range l.Ops {
		if op.Kind == OpTint && l.Ops[i+2].Kind == OpGlyph {
			got = l.Ops[i : i+5]
			break
		}
	}

	if len(got) != 5 {
		t.Fatalf("no tinted glyph in %+v", l.Ops)
	}
	wantBlend := lifebar.Blend{Trans: lifebar.TransAdd, Src: 100, Dst: 155}
	if got[1] != (Op{Kind: OpBlend, Blend: wantBlend}) || got[2].Kind != OpGlyph || got[3].Kind != OpNoBlend || got[4].Kind != OpNoTint {
		t.Errorf("ops = %+v, want tint, blend 100/155, glyph, no blend, no tint", got)
	}
	wantTint := lifebar.Tint{Add: [3]float32{51.0 / 255, 0, 0}, Mul: [3]float32{1, 128.0 / 256, 0}}
	if l.Tints[got[0].Effect] != wantTint {
		t.Errorf("tint = %+v, want %+v", l.Tints[got[0].Effect], wantTint)
	}
}

// Without all three colours Ikemen GO does not read the font's alpha either
// (readFSText, fightscreen.go:274-276).
func TestPaint_IgnoresTheFontAlphaWithoutAColour(t *testing.T) {
	v := newFixtureView(t)
	v.fonts[1] = numFont(t)
	v.lb.Name[0].Name.Font.Alpha = 100
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	fr.sides[0].bars[0].name = "1"
	paintWithoutFaces(v, &l, 5, &fr, 10)

	for _, op := range l.Ops {
		if op.Kind == OpBlend || op.Kind == OpTint {
			t.Fatalf("got %+v, want glyphs drawn as they are", op)
		}
	}
}

// A built-in text has no palette effect in Ikemen GO (no font to draw it):
// it is not bracketed.
func TestPaint_DoesNotBracketABuiltInText(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Name[0].Name.PalFX = tintedPalFX(51)
	var l List
	fr := oneOnOneFrame(v, [2]int{})
	paintWithoutFaces(v, &l, 5, &fr, 10)

	for _, op := range l.Ops {
		if op.Kind == OpTint {
			t.Fatalf("got %+v, want none", op)
		}
	}
}

// A list that carries tints, blends, slants and a text's effects costs no
// allocation once its capacity is warm, as a plain one does.
func TestDraw_AllocatesNothingWithEffectsOnceWarm(t *testing.T) {
	v := newFixtureView(t)
	v.fonts[1] = numFont(t)
	v.lb.Animations = map[int]air.Animation{7: frameBlend("AS128D64")}
	bg := &v.lb.Life[0].Bg0
	bg.HasAnim, bg.Anim = true, 7
	bg.PalFX = tintedPalFX(51)
	bg.Layout.XShear = 2
	name := &v.lb.Name[0].Name
	name.Font = lifebar.TextFont{No: 1, Align: 1, Color: [3]int{255, 128, 0}, Alpha: 100}
	name.PalFX = tintedPalFX(51)
	name.Layout.XShear = 2
	st := &State{Seconds: 50}
	st.Sides[0].Fighters[0] = Fighter{Name: "10", Life: 1000, LifeMax: 1000}
	st.Sides[1].Fighters[0] = Fighter{Name: "10", Life: 1000, LifeMax: 1000}
	var l List
	tick := 10
	v.Draw(&l, st, tick)
	if len(l.Tints) < 2 {
		t.Fatalf("%d tints, want the element's and the text's", len(l.Tints))
	}

	got := testing.AllocsPerRun(20, func() {
		tick++
		v.Draw(&l, st, tick)
	})

	if got != 0 {
		t.Errorf("%v allocations per Draw, want 0", got)
	}
}

// shiftElement is a shift element that draws sprite 5,0 (104x8).
var shiftElement = lifebar.Element{HasSprite: true, Sprite: lifebar.SpriteRef{Group: 5}, Layout: lifebar.Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}}}

// shiftSprite is the op of the shift element's sprite 5,0: a kind of its own,
// so that a painter that cannot blend skips it instead of covering the bar.
func shiftSprite(x, y, w, h float32) Op {
	op := sprite(5, 0, x, y, w, h)
	op.Kind = OpShift
	return op
}

func shiftBlend(src, dst uint8) Op {
	return Op{Kind: OpBlend, Blend: lifebar.Blend{Trans: lifebar.TransAdd, Src: src, Dst: dst}}
}

// A bar's shift element is drawn in the front fill's clip, right after the
// front fill, added at the alphas the fill gives (LifeBar.draw, fightscreen.go:
// 826-827): 255*(1-0.5) and 255*0.5 cut to 127 and 127. At an empty fill the
// alphas are 255 and 0, which draws it as it is. The first life bar's ops are
// its background, the two clips with the trailing and front fills, then the shift.
func TestPaint_DrawsTheShiftOfALifeBarAfterTheFrontFillBlendedByTheLife(t *testing.T) {
	for _, c := range []struct {
		name   string
		health int
		want   []Op
	}{
		{"half life", 500, []Op{shiftBlend(127, 127), shiftSprite(8, 8, 104, 8), {Kind: OpNoBlend}, {Kind: OpNoClip}}},
		{"no life", 0, []Op{shiftSprite(8, 8, 104, 8), {Kind: OpNoClip}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := newFixtureView(t)
			v.lb.Life[0].Shift = shiftElement
			var l List
			fr := oneOnOneFrame(v, [2]int{c.health, 1000})
			fr.meters[0] = lifebar.Meter{Top: float32(c.health) / 1000, Mid: float32(c.health) / 1000}
			paintWithoutFaces(v, &l, 0, &fr, 50)

			if l.Ops[4].Kind != OpSprite || l.Ops[4].Group != 2 {
				t.Fatalf("op 4 = %+v, want the front fill", l.Ops[4])
			}
			equalOps(t, l.Ops[5:5+len(c.want)], c.want)
		})
	}
}

// With mid.shift the shift is also drawn over the trailing fill, in its clip
// and at its fill (LifeBar.draw, fightscreen.go:811-814).
func TestPaint_DrawsTheShiftOverTheTrailingFillWithMidShift(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Shift = shiftElement
	v.lb.Life[0].MidShift = true
	var l List
	fr := oneOnOneFrame(v, [2]int{500, 1000})
	fr.meters[0] = lifebar.Meter{Top: 0.5, Mid: 0.75}
	paintWithoutFaces(v, &l, 0, &fr, 50)

	// background, trailing clip, trailing fill, then its shift at the life's alphas, then the front clip.
	equalOps(t, l.Ops[2:6], []Op{sprite(3, 0, 10, 10, 128, 8), shiftBlend(127, 127), shiftSprite(8, 8, 104, 8), {Kind: OpNoBlend}})
}

func TestPaint_DrawsTheShiftOfAPowerBarByItsPower(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Power[0].Shift = shiftElement
	var l List
	fr := oneOnOneFrame(v, [2]int{1000, 1000})
	fr.sides[0].bars[0].power = PowerLevel{Value: 1250, Max: 5000}
	paintWithoutFaces(v, &l, 0, &fr, 50)

	// Power 0.25: 255*0.75 = 191.25 and 255*0.25 = 63.75, cut.
	var got []Op
	for i, op := range l.Ops {
		if op.Kind == OpBlend {
			got = l.Ops[i-1 : i+3]
			break
		}
	}
	if len(got) == 0 {
		t.Fatalf("no blend in %+v", l.Ops)
	}
	equalOps(t, got, []Op{sprite(4, 0, 10, 24, 100, 4), shiftBlend(191, 63), shiftSprite(8, 22, 104, 8), {Kind: OpNoBlend}})
}

func TestPaint_DrawsTheShiftOfAGuardBarByItsPoints(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Guard[0].Shift = shiftElement
	var l List
	fr := oneOnOneFrame(v, [2]int{1000, 1000})
	fr.sides[0].bars[0].guard = Gauge{On: true, Points: 100, Max: 400}
	paintWithoutFaces(v, &l, 0, &fr, 50)

	var got []Op
	for _, op := range l.Ops {
		if op.Kind == OpBlend {
			got = append(got, op)
		}
	}
	// Points 0.25.
	equalOps(t, got, []Op{shiftBlend(191, 63)})
}

// A full bar adds nothing of its shift (source alpha 0, destination 255), so
// the list does not carry it.
func TestPaint_DrawsNoShiftOfAFullBar(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Shift = shiftElement
	var l List
	fr := oneOnOneFrame(v, [2]int{1000, 1000})
	fr.meters[0] = lifebar.Meter{Top: 1, Mid: 1}
	paintWithoutFaces(v, &l, 0, &fr, 50)

	for _, op := range l.Ops {
		if op.Kind == OpShift || op.Kind == OpBlend {
			t.Fatalf("got %+v, want no shift of a full bar", op)
		}
	}
}
