package view

import (
	"image/color"
	"math"
	"testing"

	"github.com/openkakutou/lifebar"
)

// turnView is a view whose sheet holds 1,0, a 40x20 sprite with its axis at
// 10,5, and whose action 9 is action.
func turnView(t *testing.T, action string) *View {
	t.Helper()
	lb, warnings := lifebar.Parse("[Begin Action 9]\n" + action)
	if len(warnings) != 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	v := New(&lb, lifebar.Resources{}, nil)
	v.sheet[spriteID{1, 0}] = spriteBox{Axis: [2]int{10, 5}, Size: [2]int{40, 20}}
	v.out = &List{}
	return v
}

func elementOf9() lifebar.Element {
	return lifebar.Element{HasAnim: true, Anim: 9, Layout: lifebar.Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}}}
}

// opsAt are the ops of e at 100,100 in the tick.
func opsAt(v *View, e lifebar.Element, tick int) []Op {
	v.out = &List{}
	v.addElement(v.screen(), &e, [2]int{100, 100}, 0, tick)
	return v.out.Ops
}

// corner is where a turned op puts the point x, y of its box.
func corner(op Op, x, y float32) [2]float64 {
	a, b, c, d, e, f := op.Turn[0], op.Turn[1], op.Turn[2], op.Turn[3], op.Turn[4], op.Turn[5]
	return [2]float64{math.Round(float64(a*x+c*y+e)*100) / 100, math.Round(float64(b*x+d*y+f)*100) / 100}
}

// A quarter turn counterclockwise around the axis, at 100,100 in the view: the
// sprite's top left, 10 left of and 5 above it, goes 5 left and 10 under;
// the bottom right, 30 right and 15 under, goes 15 right and 30 above.
func TestAddElement_TurnsTheSpriteAroundItsAxis(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 10, , , , , 90\n")

	ops := opsAt(v, elementOf9(), 0)

	if len(ops) != 1 || !ops[0].Turned() {
		t.Fatalf("ops = %+v, want one turned sprite", ops)
	}
	op := ops[0]
	if op.X != 90 || op.Y != 95 || op.W != 40 || op.H != 20 {
		t.Errorf("box = %v,%v %vx%v, want the upright one, 90,95 40x20", op.X, op.Y, op.W, op.H)
	}
	if got := corner(op, op.X, op.Y); got != [2]float64{95, 110} {
		t.Errorf("top left goes to %v, want 95,110", got)
	}
	if got := corner(op, op.X+op.W, op.Y+op.H); got != [2]float64{115, 70} {
		t.Errorf("bottom right goes to %v, want 115,70", got)
	}
}

// Ikemen GO turns a mirrored sprite the same way as an upright one: the angle
// takes no sign from the flip (drawSub1, anim.go:1045-1055).
func TestAddElement_TurnsAMirroredSpriteTheSameWay(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 10, H, , , , 90\n")

	op := opsAt(v, elementOf9(), 0)[0]

	// Mirrored, the box spans 70 to 110: its top left, 30 left and 5 above.
	if !op.FlipX || op.X != 70 {
		t.Fatalf("op = %+v, want mirrored at 70", op)
	}
	if got := corner(op, op.X, op.Y); got != [2]float64{95, 130} {
		t.Errorf("top left goes to %v, want 95,130", got)
	}
}

// VHD's round call: turned, scaled and faded in one frame, moving to the next.
func TestAddElement_ScalesTurnsAndBlendsBetweenTwoFrames(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 60, , AS0D256, 1.5,1.5, 270\nInterpolate Blend\nInterpolate Scale\nInterpolate Angle\n1,0, 0,0, 3, , AS256D0, 1,1, 0\n")

	ops := opsAt(v, elementOf9(), 30)

	if len(ops) != 3 || ops[0].Kind != OpBlend || ops[2].Kind != OpNoBlend {
		t.Fatalf("ops = %+v, want a blend, the sprite and its end", ops)
	}
	if want := (lifebar.Blend{Trans: lifebar.TransAdd, Src: 127, Dst: 127}); ops[0].Blend != want {
		t.Errorf("blend = %+v, want %+v", ops[0].Blend, want)
	}
	if ops[1].W != 50 || ops[1].H != 25 || ops[1].X != 87.5 || ops[1].Y != 93.75 {
		t.Errorf("box = %+v, want 50x25 at 87.5,93.75", ops[1])
	}
	want := float32(math.Cos(135 * math.Pi / 180))
	if got := ops[1].Turn[0]; math.Abs(float64(got-want)) > 1e-6 {
		t.Errorf("turn a = %v, want the cosine of 135 degrees, %v", got, want)
	}
}

func TestAddElement_DrawsNothingAtAScaleOfZero(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 10, , , 0, 1\n")

	if ops := opsAt(v, elementOf9(), 0); len(ops) != 0 {
		t.Errorf("ops = %+v, want none", ops)
	}
}

// An offset between two whole ones is drawn there, not at the nearest.
func TestAddElement_MovesByLessThanAUnit(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 4\nInterpolate Offset\n1,0, 1,0, 4\n")

	if op := opsAt(v, elementOf9(), 1)[0]; op.X != 90.25 {
		t.Errorf("x = %v, want 90.25", op.X)
	}
}

// Ikemen GO slants a turned sprite after it is turned, the other way round:
// xshear 1 moves a point one pixel higher by -1 (applyShear, render.go:474-486), and the
// whole by the height, -20, after the shift that keeps the axis row, 5.
func TestAddElement_SlantsATurnedSpriteAfterItIsTurned(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 10, , , , , 180\n")
	e := elementOf9()
	e.Layout.XShear = 1

	op := opsAt(v, e, 0)[0]

	if op.ShearTop != 0 || op.ShearBottom != 0 {
		t.Errorf("shear = %v, %v, want it in the turn", op.ShearTop, op.ShearBottom)
	}
	// Around 105,100, the top left (-10, 5 above) goes to (10, 5 under), then
	// by 5 for its height and -20: 100,105.
	if got := corner(op, op.X, op.Y); got != [2]float64{100, 105} {
		t.Errorf("top left goes to %v, want 100,105", got)
	}
}

// What an old painter does with the first fields must stay what it was, so an
// angle of 0 writes no turn, whatever the frame writes.
func TestAddElement_AnAngleOfZeroIsNoTurn(t *testing.T) {
	v := turnView(t, "1,0, 0,0, 10, , , 1,1, 0\n")

	if op := opsAt(v, elementOf9(), 0)[0]; op.Turned() {
		t.Errorf("op = %+v, want it upright", op)
	}
}

// The reference painter draws a quarter turn: a 4x2 sprite whose left half is
// red and right half green, turned 90 degrees around its centre, is 2 wide and
// 4 high, green on top.
func TestPainter_TurnsASprite(t *testing.T) {
	red, green := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}
	bm := &bitmap{w: 4, h: 2, px: []color.RGBA{red, red, green, green, red, red, green, green}}
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: bm}))
	op := sprite(1, 0, 10, 10, 4, 2)
	op.turn(lifebar.Placement{Rect: lifebar.Rect{X: 10, Y: 10, W: 4, H: 2}, AnchorX: 12, AnchorY: 11}, 90, 0, 0)

	p.paint(&List{Ops: []Op{op}})

	for at11, want := range map[[2]int]color.RGBA{{11, 9}: green, {12, 10}: green, {11, 11}: red, {12, 12}: red, {10, 10}: {A: 255}, {13, 11}: {A: 255}} {
		if got := at(p, at11[0], at11[1]); got != want {
			t.Errorf("pixel %v = %v, want %v", at11, got, want)
		}
	}
}
