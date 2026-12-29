package view

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

// textAnchor is where the lifebar places a text at pos: the origin of a
// zero-size sprite there.
func textAnchor(s lifebar.Screen, t *lifebar.Text, pos [2]int) (x, y float64) {
	p := s.Place(lifebar.Element{Layout: t.Layout}, air.Frame{}, lifebar.SpriteBox{}, pos)
	return p.X, p.Y
}

// addText adds text printed as t at pos, age ticks into the lifebar: glyph ops
// in its lifebar font, or a built-in text when that font did not load. The
// glyphs take the horizontal and vertical scale of the text's layout each on
// its axis (Layout.DrawText, common.go:1500-1503), are slanted by its xshear,
// and are bracketed by the text's palette effect and font colour and alpha.
func (v *View) addText(s lifebar.Screen, t *lifebar.Text, pos [2]int, text string, age int) {
	previous := v.layer
	v.beginLayer(t.Layout.LayerNo)
	defer v.beginLayer(previous)
	x, y := textAnchor(s, t, pos)
	f := v.fonts[t.Font.No]
	if f == nil {
		v.addBuiltInText(t, x, y, text)
		return
	}
	scaleX := s.TextScale() * float64(t.Layout.Scale[0])
	scaleY := s.TextScale() * float64(t.Layout.Scale[1])
	v.placed = f.layout(text, t.Font.Bank, t.Font.Align, x, y, scaleX, scaleY, v.placed)
	if len(v.placed) == 0 {
		return
	}
	tinted := v.beginTint(textTint(t, age))
	blended := v.beginBlend(textBlend(t))
	for _, p := range v.placed {
		height := float64(p.glyph.h) * scaleY
		top, bottom := s.ShearGlyph(t.Layout, f.offset[1], height)
		v.out.Ops = append(v.out.Ops, Op{
			Kind: OpGlyph, Font: t.Font.No, Bank: t.Font.Bank, Rune: p.r,
			X: float32(p.x), Y: float32(p.y), W: float32(float64(p.glyph.w) * scaleX), H: float32(height),
			ShearTop: float32(top), ShearBottom: float32(bottom),
		})
	}
	v.endBlend(blended)
	v.endTint(tinted)
}

// fontColored reports a text whose font key gave the three colour channels,
// the only case Ikemen GO reads a font colour and alpha (readFSText,
// fightscreen.go:274-276).
func fontColored(t *lifebar.Text) bool {
	c := t.Font.Color
	return c[0] >= 0 && c[1] >= 0 && c[2] >= 0
}

// textTint is the effect a text's glyphs take: its palfx age ticks in, with
// the font's colour stacked on its mul (Fnt.DrawText, font.go:716).
func textTint(t *lifebar.Text, age int) lifebar.Tint {
	tint := t.PalFX.Tint(age)
	if !fontColored(t) {
		return tint
	}
	c := t.Font.Color
	return tint.WithColor(float32(c[0])/255, float32(c[1])/255, float32(c[2])/255)
}

// textBlend is the blend of a text's glyphs: an add of the font's alpha over
// its complement when the alpha is under 255, a plain draw otherwise
// (Fnt.DrawText, font.go:700-707).
func textBlend(t *lifebar.Text) lifebar.Blend {
	if !fontColored(t) {
		return fontBlend(255)
	}
	return fontBlend(t.Font.Alpha)
}

// fontBlend is the blend of glyphs of that alpha, 255 as they are.
func fontBlend(fontAlpha int) lifebar.Blend {
	alpha := float32(fontAlpha) / 255
	if alpha >= 1 {
		return lifebar.Blend{Trans: lifebar.TransNone, Src: 255}
	}
	src := min(max(int(float32(255)*alpha), 0), 255)
	return lifebar.Blend{Trans: lifebar.TransAdd, Src: uint8(src), Dst: uint8(255 - src)}
}

func (v *View) addBuiltInText(t *lifebar.Text, x, y float64, text string) {
	v.addBuiltIn(text, t.Font.Align, x, y)
}

// addBuiltIn adds text in the built-in font, its baseline at y.
func (v *View) addBuiltIn(text string, align int, x, y float64) {
	y -= BuiltInGlyphHeight
	width := float64(len([]rune(text)) * BuiltInGlyphWidth)
	switch {
	case align < 0:
		x -= width
	case align == 0:
		x -= width / 2
	}
	v.out.Texts = append(v.out.Texts, text)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpText, Text: len(v.out.Texts) - 1, X: float32(x), Y: float32(y)})
}
