package lifebar

import "testing"

// A sprite drawn 40 high at the lifebar scale 1/4 (localcoord 1280x720) with
// xshear 3 and its axis 8 down: the lower edge moves by -3 * 1/4 * 40 = -30,
// and the axis correction 3 * 8 * 1 * (1/4)^2 = 1.5 keeps the axis row where
// it was.
func TestScreenShear_MovesTheLowerEdgeAndKeepsTheAxisRow(t *testing.T) {
	s := view320([2]int{1280, 720})
	lay := Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}, XShear: 3}
	// 160x160 sprite units at 1/4 are 40 view pixels high; its axis is 8 units down.
	p := Placement{Rect: Rect{X: 10, Y: 10, W: 40, H: 40}}

	top, bottom := s.Shear(lay, 8, p)

	approx(t, "top", top, 1.5)
	approx(t, "bottom", bottom, 1.5-30)
	// The axis row is 8 * 1/4 = 2 pixels under the top: top + (bottom-top) * 2/40 = 1.5 - 1.5 = 0.
	approx(t, "shift at the axis row", top+(bottom-top)*2/40, 0)
}

func TestScreenShear_IsZeroWithoutXShear(t *testing.T) {
	s := view320([2]int{1280, 720})
	lay := Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}}

	top, bottom := s.Shear(lay, 8, Placement{Rect: Rect{W: 40, H: 40}})

	if top != 0 || bottom != 0 {
		t.Errorf("Shear = %v, %v, want 0, 0", top, bottom)
	}
}

// The text of Ikemen GO slants by its own drawn height without the lifebar
// scale in the slope (Fnt.DrawText passes rxadd as it is, font.go:743), and
// corrects by the font's offset (Layout.DrawText, common.go:1496-1498).
func TestScreenShearGlyph_SlantsByTheGlyphHeightAndCorrectsByTheFontOffset(t *testing.T) {
	s := view320([2]int{1280, 720})
	lay := Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 2}, XShear: 3}

	top, bottom := s.ShearGlyph(lay, 4, 20)

	// 3 * 4 * 2 * (1/4)^2 = 1.5; the lower edge of a glyph drawn 20 high: -3 * 20.
	approx(t, "top", top, 1.5)
	approx(t, "bottom", bottom, 1.5-60)
}
