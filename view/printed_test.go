package view

import (
	"testing"

	"github.com/openkakutou/lifebar"
)

// printedOps are the ops of the text p that the match writes over a full lifebar, and their layer.
func printedOps(t *testing.T, change func(p *Printed)) (ops []Op, layer int) {
	t.Helper()
	v := fullView(t)
	p := Printed{Text: "12", Shown: AllLetters, Font: 1, Align: 1, X: 100, Y: 50, Scale: [2]float64{1, 1}, Color: [4]int{255, 255, 255, 255}, Tint: lifebar.Tint{Mul: [3]float32{1, 1, 1}}}
	change(&p)
	var l List
	v.Draw(&l, &State{RoundTicks: 100, FadeOutTicks: NoClock, Printed: []Printed{p}}, 0)
	for _, owner := range l.Owners {
		if owner.Section == SectionPrinted {
			ops = append(ops, l.Ops[owner.From:owner.To]...)
			for _, span := range l.Layers {
				if span.From <= owner.From && owner.From < span.To {
					layer = span.Layer
				}
			}
		}
	}
	return ops, layer
}

func printedGlyphs(ops []Op) (glyphs []Op) {
	for _, op := range ops {
		if op.Kind == OpGlyph {
			glyphs = append(glyphs, op)
		}
	}
	return glyphs
}

// TextSprite.draw and Fnt.DrawText (v1.0.0, font.go:1379-1450, 612-717), with num1.fnt: digits 9x13, a baseline of 12.
func TestDraw_PrintedStartsAtItsPlaceOnItsLayer(t *testing.T) {
	ops, layer := printedOps(t, func(p *Printed) { p.Layer = 2 })
	glyphs := printedGlyphs(ops)
	if layer != 2 || len(glyphs) != 2 {
		t.Fatalf("%d glyphs on layer %d, want 2 on 2", len(glyphs), layer)
	}
	if first := glyphs[0]; first.X != 100 || first.Rune != '1' || first.W != 9 || first.H != 13 {
		t.Errorf("first glyph %+v", first)
	}
	if glyphs[1].X <= glyphs[0].X {
		t.Errorf("the second glyph is at %v, not after the first", glyphs[1].X)
	}
}

func TestDraw_PrintedDividesItsScaleByTheLocalcoord(t *testing.T) {
	plain, _ := printedOps(t, func(*Printed) {})
	ops, _ := printedOps(t, func(p *Printed) { p.Scale, p.OverLocalcoord = [2]float64{640, 1}, [2]bool{true, false} })
	if got, want := printedGlyphs(ops)[0], printedGlyphs(plain)[0]; got.W != 2*want.W || got.H != want.H {
		t.Errorf("glyph %vx%v, want twice as wide as %vx%v", got.W, got.H, want.W, want.H)
	}
}

func TestDraw_PrintedAlignsTheLettersShown(t *testing.T) {
	ops, _ := printedOps(t, func(p *Printed) { p.Align, p.Shown = -1, 1 })
	glyphs := printedGlyphs(ops)
	if len(glyphs) != 1 || glyphs[0].X+glyphs[0].W != 100 {
		t.Errorf("glyphs %+v, want one that ends at 100", glyphs)
	}
}

func TestDraw_PrintedBreaksItsLines(t *testing.T) {
	ops, _ := printedOps(t, func(p *Printed) { p.Text, p.Shown, p.Spacing = "12\n3", 3, [2]float64{2, 4} })
	glyphs := printedGlyphs(ops)
	if len(glyphs) != 3 || glyphs[2].X != glyphs[0].X || glyphs[2].Y <= glyphs[0].Y+13 {
		t.Fatalf("glyphs %+v, want the third at the start of a second line", glyphs)
	}
	plain, _ := printedOps(t, func(*Printed) {})
	if got, want := glyphs[1].X, printedGlyphs(plain)[1].X+2; got != want {
		t.Errorf("spaced glyph at %v, want %v", got, want)
	}
}

func TestDraw_PrintedTakesItsColour(t *testing.T) {
	ops, _ := printedOps(t, func(p *Printed) { p.Color = [4]int{255, 0, 0, 128} })
	kinds := map[Kind]int{}
	for _, op := range ops {
		kinds[op.Kind]++
	}
	if kinds[OpTint] != 1 || kinds[OpBlend] != 1 || kinds[OpNoTint] != 1 || kinds[OpNoBlend] != 1 {
		t.Errorf("ops %v, want one tint and one blend, lifted", kinds)
	}
}

func TestDraw_PrintedTurnsAroundItsStart(t *testing.T) {
	ops, _ := printedOps(t, func(p *Printed) { p.Angle = 90 })
	op := printedGlyphs(ops)[1]
	x, y := op.Turn[0]*op.X+op.Turn[2]*op.Y+op.Turn[4], op.Turn[1]*op.X+op.Turn[3]*op.Y+op.Turn[5]
	first := printedGlyphs(ops)[0]
	x0, y0 := first.Turn[0]*first.X+first.Turn[2]*first.Y+first.Turn[4], first.Turn[1]*first.X+first.Turn[3]*first.Y+first.Turn[5]
	if x-x0 > 0.01 || x0-x > 0.01 || y >= y0 {
		t.Errorf("the second glyph turned is at %v %v, want above the first at %v %v", x, y, x0, y0)
	}
}

func TestDraw_PrintedWithoutAFontIsBuiltIn(t *testing.T) {
	ops, _ := printedOps(t, func(p *Printed) { p.Font = NoFont })
	if len(ops) != 1 || ops[0].Kind != OpText {
		t.Errorf("ops %+v, want one built-in text", ops)
	}
}

// Each letter is turned over at its place (DrawText, font.go:639-645).
func TestDraw_PrintedWithANegativeScaleKeepsItsOrder(t *testing.T) {
	plain, _ := printedOps(t, func(*Printed) {})
	ops, _ := printedOps(t, func(p *Printed) { p.Scale[0] = -1 })
	for i, got := range printedGlyphs(ops) {
		if want := printedGlyphs(plain)[i]; got.X != want.X || got.W != -want.W {
			t.Errorf("glyph %d at %v, %v wide, want at %v, %v wide", i, got.X, got.W, want.X, -want.W)
		}
	}
}

func TestDraw_PrintedAllocatesNothing(t *testing.T) {
	v := fullView(t)
	st := State{RoundTicks: 100, FadeOutTicks: NoClock, Printed: []Printed{{Text: "12\n3", Shown: AllLetters, Font: 1, Scale: [2]float64{1, 1}}}}
	var l List
	v.Draw(&l, &st, 0)
	if got := testing.AllocsPerRun(20, func() { v.Draw(&l, &st, 0) }); got != 0 {
		t.Errorf("%v allocations a frame, want none", got)
	}
}
