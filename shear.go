package lifebar

// Shear is the shift along x of the top and of the bottom edge of a sprite
// slanted by lay.XShear, in view pixels, from the box p that Place gave it:
// the edge Ikemen GO's renderer moves by rxadd times the drawn height
// (renderSpriteQuad, render.go:856-858), -XShear times the lifebar scale
// (Animation.Draw, anim.go:1178), and the shift of the whole sprite that keeps
// the row of its axis where it was (Layout.DrawAnim, common.go:1468-1475),
// axisY being the sprite's axis row. A sprite drawn upside down (p.FlipY) has
// the moved edge on top. The sprite's box stays what Place says; a painter
// moves its top corners by top and its bottom corners by bottom.
func (s Screen) Shear(lay Layout, axisY int, p Placement) (top, bottom float64) {
	if lay.XShear == 0 {
		return 0, 0
	}
	shear := float64(lay.XShear)
	correction := shear * float64(axisY) * float64(lay.Scale[1]) * s.Scale * s.Scale * s.axis(0).screen
	slant := -shear * s.Scale * p.H
	if p.FlipY {
		return correction - slant, correction
	}
	return correction, correction + slant
}

// ShearGlyph is Shear for a glyph of a bitmap font drawn height pixels high
// (Fnt.DrawText, font.go:743): Ikemen GO passes the slant to the glyph as it
// is, without the lifebar scale, and the correction is the one of the font's
// offset on y, fontOffsetY (Layout.DrawText, common.go:1496-1498).
// shortcut: a text with a negative vertical scale is slanted as a positive
// one, as its glyphs are placed as one.
func (s Screen) ShearGlyph(lay Layout, fontOffsetY int, height float64) (top, bottom float64) {
	if lay.XShear == 0 {
		return 0, 0
	}
	shear := float64(lay.XShear)
	correction := shear * float64(fontOffsetY) * float64(lay.Scale[1]) * s.Scale * s.Scale * s.axis(0).screen
	return correction, correction - shear*height
}
