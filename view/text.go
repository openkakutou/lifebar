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

// addText adds text printed as t at pos: glyph ops in its lifebar font, or a
// built-in text when that font did not load.
func (v *View) addText(s lifebar.Screen, t *lifebar.Text, pos [2]int, text string) {
	x, y := textAnchor(s, t, pos)
	scale := s.TextScale() * float64(t.Layout.Scale[0])
	f := v.fonts[t.Font.No]
	if f == nil {
		v.addBuiltInText(t, x, y, text)
		return
	}
	v.placed = f.layout(text, t.Font.Bank, t.Font.Align, x, y, scale, v.placed)
	for _, p := range v.placed {
		v.out.Ops = append(v.out.Ops, Op{
			Kind: OpGlyph, Font: t.Font.No, Bank: t.Font.Bank, Rune: p.r,
			X: float32(p.x), Y: float32(p.y), W: float32(float64(p.glyph.w) * scale), H: float32(float64(p.glyph.h) * scale),
		})
	}
}

func (v *View) addBuiltInText(t *lifebar.Text, x, y float64, text string) {
	y -= BuiltInGlyphHeight
	width := float64(len([]rune(text)) * BuiltInGlyphWidth)
	switch {
	case t.Font.Align < 0:
		x -= width
	case t.Font.Align == 0:
		x -= width / 2
	}
	v.out.Texts = append(v.out.Texts, text)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpText, Text: len(v.out.Texts) - 1, X: float32(x), Y: float32(y)})
}
