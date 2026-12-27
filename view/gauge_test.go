package view

import (
	"strconv"
	"testing"

	"github.com/openkakutou/lifebar"
)

// solidAt is the element of sprite group, image, at offset, scale 1.
func solidAt(group int, offset [2]float32) lifebar.Element {
	return lifebar.Element{
		HasSprite: true,
		Sprite:    lifebar.SpriteRef{Group: group},
		Layout:    lifebar.Layout{Offset: offset, Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}},
	}
}

// onLayer is e on layer.
func onLayer(layer int, e lifebar.Element) lifebar.Element {
	e.Layout.LayerNo = layer
	return e
}

// shownText is a text in lifebar font 1 (not loaded here, so a built-in text),
// scale 1, left aligned.
func shownText(text string) lifebar.Text {
	return lifebar.Text{
		Font:   lifebar.TextFont{No: 1, Align: 1},
		Text:   text,
		Layout: lifebar.Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}},
	}
}

// gaugeView is the default lifebar with a guard bar and a stun bar for player 1
// laid out as its power bar is (bg0 5,0 and front 4,0 over a range of 100
// pixels from x 10), at y 50 and 70, so a quarter full fills 25 pixels.
func gaugeView(t *testing.T) *View {
	t.Helper()
	v := newFixtureView(t)
	for i, y := range [2]int{50, 70} {
		bar := lifebar.Bar{
			Pos:    [2]int{8, y},
			RangeX: [2]int{2, 101},
			Bg0:    solidAt(5, [2]float32{}),
			Front:  solidAt(4, [2]float32{2, 2}),
		}
		// A text with no font is font -1, as a parsed lifebar has it.
		unset := lifebar.Text{Font: lifebar.TextFont{No: -1}}
		if i == 0 {
			v.lb.Guard[0] = lifebar.GaugeBar{Bar: bar, Value: unset}
		} else {
			v.lb.Stun[0] = lifebar.GaugeBar{Bar: bar, Value: unset}
		}
	}
	return v
}

func gaugeFrame(v *View, guard, stun Gauge) frame {
	fr := oneOnOneFrame(v, [2]int{1000, 1000})
	fr.sides[0].bars[0].guard = guard
	fr.sides[0].bars[0].stun = stun
	for i := range fr.meters {
		fr.meters[i] = lifebar.NewMeter()
	}
	return fr
}

// paintOf is the ops of the bars of fr.
func paintOf(v *View, fr *frame) []Op {
	var l List
	paintWithoutFaces(v, &l, 0, fr, 50)
	return l.Ops
}

// from is the n ops of ops that start at the first one equal to first.
func from(t *testing.T, ops []Op, first Op, n int) []Op {
	t.Helper()
	for i := range ops {
		if ops[i] == first {
			return ops[i:min(i+n, len(ops))]
		}
	}
	t.Fatalf("no op %+v in %+v", first, ops)
	return nil
}

// A fighter with guard points shows its guard bar after the power bars: the
// background, then the front fill clipped to the 25 of 100 points over its
// range, the trailing clip being what lies after it.
func TestPaint_DrawsTheGuardBarOfAFighterThatHasGuardPoints(t *testing.T) {
	v := gaugeView(t)
	fr := gaugeFrame(v, Gauge{On: true, Points: 25, Max: 100}, Gauge{})
	ops := paintOf(v, &fr)
	want := []Op{sprite(5, 0, 8, 50, 104, 8), clip(35, 0), clip(10, 25), sprite(4, 0, 10, 52, 100, 4), {Kind: OpNoClip}}
	equalOps(t, from(t, ops, want[0], len(want)), want)
}

// A stun bar is drawn the same way, after the guard bars.
func TestPaint_DrawsTheStunBarAfterTheGuardBar(t *testing.T) {
	v := gaugeView(t)
	fr := gaugeFrame(v, Gauge{On: true, Points: 25, Max: 100}, Gauge{On: true, Points: 50, Max: 100})
	ops := paintOf(v, &fr)
	guard := []Op{sprite(5, 0, 8, 50, 104, 8), clip(35, 0), clip(10, 25), sprite(4, 0, 10, 52, 100, 4), {Kind: OpNoClip}}
	stun := []Op{sprite(5, 0, 8, 70, 104, 8), clip(60, 0), clip(10, 50), sprite(4, 0, 10, 72, 100, 4), {Kind: OpNoClip}}
	equalOps(t, from(t, ops, guard[0], len(guard)+len(stun)), append(guard, stun...))
}

// A fighter without the points has no bar, whatever the lifebar lays out.
func TestPaint_DrawsNoGaugeBarForAFighterWithoutThePoints(t *testing.T) {
	v := gaugeView(t)
	fr := gaugeFrame(v, Gauge{}, Gauge{Points: 10, Max: 100})
	with := paintOf(v, &fr)
	plain := newFixtureView(t)
	fr = oneOnOneFrame(plain, [2]int{1000, 1000})
	for i := range fr.meters {
		fr.meters[i] = lifebar.NewMeter()
	}
	equalOps(t, with, paintOf(plain, &fr))
}

// invertfill reads the bar from the other end: 25 of 100 points fill 75.
func TestPaint_AnInvertFillGaugeFillsFromTheOtherEnd(t *testing.T) {
	v := gaugeView(t)
	v.lb.Guard[0].InvertFill = true
	fr := gaugeFrame(v, Gauge{On: true, Points: 25, Max: 100}, Gauge{})
	ops := paintOf(v, &fr)
	want := []Op{sprite(5, 0, 8, 50, 104, 8), clip(85, 0), clip(10, 75), sprite(4, 0, 10, 52, 100, 4), {Kind: OpNoClip}}
	equalOps(t, from(t, ops, want[0], len(want)), want)
}

// The value text prints the points for %d and the percentage for %p, in the
// text the fill reaches; the warning shows only within warn.range (as
// percentages, upper bound first) and the top comes last.
func TestPaint_PrintsAGaugesValueAndShowsItsWarningWithinTheRange(t *testing.T) {
	v := gaugeView(t)
	v.lb.Guard[0].Value = shownText("%d of %p")
	v.lb.Guard[0].WarnRange = [2]int{30, 10}
	v.lb.Guard[0].Warn = solidAt(2, [2]float32{})
	v.lb.Guard[0].Top = solidAt(3, [2]float32{})
	for _, c := range []struct {
		name   string
		points int
		warn   bool
	}{
		{"inside the range", 25, true},
		{"above it", 50, false},
		{"below it", 5, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			fr := gaugeFrame(v, Gauge{On: true, Points: c.points, Max: 100}, Gauge{})
			var l List
			paintWithoutFaces(v, &l, 0, &fr, 50)
			if got := l.Texts[0]; got != itoa(c.points)+" of "+itoa(c.points) {
				t.Errorf("value text = %q", got)
			}
			warns := 0
			for _, op := range l.Ops {
				if op.Kind == OpSprite && op.Group == 2 && op.Y == 50 {
					warns++
				}
			}
			if (warns == 1) != c.warn {
				t.Errorf("warning drawn %d times, want %v", warns, c.warn)
			}
			last := ofKind(l.Ops, OpSprite)
			var tops []Op
			for _, op := range last {
				if op.Group == 3 && op.Y == 50 {
					tops = append(tops, op)
				}
			}
			if len(tops) != 1 {
				t.Errorf("top drawn %d times, want 1", len(tops))
			}
		})
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// A gauge of a lifebar that has the bar for another team layout: a Simul side
// draws the guard bar of each member at its own slot's position.
func TestPaint_ASimulSidesGaugesUseTheirSlotsLayout(t *testing.T) {
	v := fullView(t)
	for slot, y := range [2]int{50, 90} {
		v.lb.Simul.Guard[slot*2] = lifebar.GaugeBar{Bar: lifebar.Bar{Pos: [2]int{8, y}, RangeX: [2]int{2, 101}, Bg0: solidAt(5, [2]float32{})}}
	}
	st := teamState([2]Team{simul2, {}})
	st.Sides[0].Fighters[0].Guard = Gauge{On: true, Points: 1, Max: 2}
	st.Sides[0].Fighters[1].Guard = Gauge{On: true, Points: 1, Max: 2}
	var l List
	v.Draw(&l, st, 0)
	var ys []float32
	for _, op := range ofKind(l.Ops, OpSprite) {
		if op.Group == 5 && op.Y > 45 {
			ys = append(ys, op.Y)
		}
	}
	if len(ys) != 2 || ys[0] != 50 || ys[1] != 90 {
		t.Errorf("guard backgrounds at y %v, want [50 90]", ys)
	}
}

// red life draws behind the front fill: at 500 of 1000 life with a red life of
// 750, the red element is clipped to the 32 pixels between the front fill
// (64 from x 74) and the red life (96 in all), before the trailing fill.
func TestPaint_DrawsTheRedLifeBetweenTheFrontFillAndTheRedLife(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Red = solidAt(3, [2]float32{2, 2})
	fr := oneOnOneFrame(v, [2]int{500, 1000})
	fr.sides[0].bars[0].redLife, fr.sides[0].bars[0].redOn = 750, true
	fr.meters[0], fr.meters[1] = lifebar.Meter{Top: 0.5, Mid: 1}, lifebar.Meter{Top: 1, Mid: 1}
	var l List
	paintWithoutFaces(v, &l, 0, &fr, 50)
	equalOps(t, l.Ops[:8], []Op{
		sprite(1, 0, 8, 8, 132, 12),
		clip(42, 32), sprite(3, 0, 10, 10, 128, 8),
		clip(10, 64), sprite(3, 0, 10, 10, 128, 8),
		clip(74, 64), sprite(2, 0, 10, 10, 128, 8), {Kind: OpNoClip},
	})
}

// Without red life (not enabled for the fighter) the bar is the plain one.
func TestPaint_DrawsNoRedLifeUnlessTheFighterHasIt(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Red = solidAt(3, [2]float32{2, 2})
	fr := oneOnOneFrame(v, [2]int{500, 1000})
	fr.sides[0].bars[0].redLife = 750
	fr.meters[0], fr.meters[1] = lifebar.Meter{Top: 0.5, Mid: 1}, lifebar.Meter{Top: 1, Mid: 1}
	var l List
	paintWithoutFaces(v, &l, 0, &fr, 50)
	equalOps(t, l.Ops[:6], []Op{
		sprite(1, 0, 8, 8, 132, 12),
		clip(10, 64), sprite(3, 0, 10, 10, 128, 8),
		clip(74, 64), sprite(2, 0, 10, 10, 128, 8), {Kind: OpNoClip},
	})
}

// The red life's value prints %d the red life and %p its percentage of the life
// max, from the red value text.
func TestPaint_PrintsTheRedLifeValue(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].Red = solidAt(3, [2]float32{2, 2})
	v.lb.Life[0].RedValue = shownText("%d/%p")
	fr := oneOnOneFrame(v, [2]int{500, 1000})
	fr.sides[0].bars[0].redLife, fr.sides[0].bars[0].redOn = 750, true
	fr.meters[0], fr.meters[1] = lifebar.Meter{Top: 0.5, Mid: 1}, lifebar.Meter{Top: 1, Mid: 1}
	var l List
	paintWithoutFaces(v, &l, 0, &fr, 50)
	if l.Texts[0] != "750/75" {
		t.Errorf("red value = %q, want 750/75", l.Texts[0])
	}
}
