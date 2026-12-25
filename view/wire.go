package view

import (
	"strconv"
	"unicode/utf8"

	"github.com/openkakutou/lifebar"
)

// AppendJSON appends the list as the compact JSON the web painters read:
//
//	{"ops":[[0,group,image,x,y,w,h,flip],...],"texts":["Player 1",...]}
//
// Each op is an array starting with its Kind, positions and sizes in view
// pixels, flip 0 or 1:
//
//	[0,group,image,x,y,w,h,flip(,top,bottom(,a,b,c,d,e,f))]  a sprite of the lifebar's sheet
//	[1,portrait,x,y,w,h,flip]                     portrait number portrait (see Portrait)
//	[2,font,bank,codepoint,x,y,w,h(,top,bottom)]  a glyph of a lifebar font (see View.GlyphPixels)
//	[3,index,x,y]                                 "texts"[index] in the built-in font, its top left at x,y
//	[4,x,y,w,h]                                   limits the next ops to this rectangle
//	[5]                                           lifts the clip
//	[6,hue,invert,gray,addR,addG,addB,mulR,mulG,mulB]  applies a palette effect to the sprites and glyphs that follow
//	[7]                                           lifts the palette effect
//	[8,type,src,dst]                              mixes the sprites and glyphs that follow with the backdrop
//	[9]                                           lifts the blend
//	[10,group,image,x,y,w,h,flip(,top,bottom(,a,b,c,d,e,f))]  a sprite of a bar's shift element, drawn only under a blend
//
// A sprite or glyph is slanted when it ends with top and bottom, the shifts
// along x of its top and bottom corners in view pixels; without them it is
// the box [x,y,w,h]. A sprite is turned when it ends with six more numbers (top
// and bottom are then always written, 0 or not): each point px, py of its slanted box goes to
// a*px+c*py+e, b*px+d*py+f, the order of a canvas's transform; the clip is not turned with
// it. A palette effect is applied to each pixel in this order:
// the hue turned by hue (a share of the colour wheel), the colours inverted
// when invert is 1, mixed with their grey by gray (0 untouched, 1 grey), add
// added, then multiplied by mul. A blend's type is 1 to add the sprite, 2 to
// subtract it, 3 to subtract its grey then add it, with src and dst its
// alphas, 0 to 255 (see lifebar.Blend); a sprite or glyph with none is drawn as it
// is. The effect and the blend hold for the ops between them and their lifting
// op, and the sprite or glyph ops there only: faces and built-in texts are
// drawn outside them. A shift sprite (code 10) is a sprite that only makes
// sense blended, over the bar it belongs to: a painter that applies no blend
// skips it, as it skips any code it does not know.
//
// A list drawn by a View also ends with "layers":[[layer,from,to],...], the
// runs of "ops" (indexes from 0, to excluded) in order and without a gap, each
// on one layer -1 to 2 of Ikemen GO's passes over the fight screen: a host that
// paints the match's sprites between the layers paints the runs of layer 0,
// the match's layer 0, the runs of layer 1, and so on; a painter that does not
// read the key paints "ops" whole, as before.
//
// It also ends with "owners":[[section,side,from,to],...], the runs of
// "ops" in order and without a gap, each belonging to one element of the
// lifebar: section "lifebar", "powerbar", "guardbar", "stunbar", "face", "name", "time",
// "winicon", "combo", "action" (the messages) or "round" (the calls), and the
// side 0 or 1, -1 for an element both sides share ("time", "round"). A painter that does not read it draws
// what it drew.
//
// A painter must skip an op code it does not know, and read an op's first
// fields only: a field added to an op later comes last (decision 006).
func (l *List) AppendJSON(b []byte) []byte {
	b = append(b, `{"ops":[`...)
	for i := range l.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendOp(b, l, &l.Ops[i])
	}
	b = append(b, `],"texts":[`...)
	for i, text := range l.Texts {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendString(b, text)
	}
	b = append(b, ']')
	if len(l.Layers) > 0 {
		b = append(b, `,"layers":[`...)
		for i, span := range l.Layers {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, '[')
			b = strconv.AppendInt(b, int64(span.Layer), 10)
			b = appendCount(b, span.From)
			b = appendCount(b, span.To)
			b = append(b, ']')
		}
		b = append(b, ']')
	}
	if len(l.Owners) > 0 {
		b = append(b, `,"owners":[`...)
		for i, span := range l.Owners {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(b, '[')
			b = appendString(b, string(span.Section))
			b = appendCount(b, span.Side)
			b = appendCount(b, span.From)
			b = appendCount(b, span.To)
			b = append(b, ']')
		}
		b = append(b, ']')
	}
	return append(b, '}')
}

func appendOp(b []byte, l *List, op *Op) []byte {
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(op.Kind), 10)
	switch op.Kind {
	case OpSprite, OpShift:
		b = appendCount(b, op.Group)
		b = appendCount(b, op.Image)
		b = appendBoxFlip(b, op)
		if op.Turned() {
			b = appendTurn(b, op)
			break
		}
		b = appendShear(b, op)
	case OpFace:
		b = appendCount(b, op.Face)
		b = appendBoxFlip(b, op)
	case OpGlyph:
		b = appendCount(b, op.Font)
		b = appendCount(b, op.Bank)
		b = appendCount(b, int(op.Rune))
		b = appendBox(b, op)
		b = appendShear(b, op)
	case OpText:
		b = appendCount(b, op.Text)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
	case OpClip:
		b = appendBox(b, op)
	case OpTint:
		b = appendTint(b, l.tint(op.Effect))
	case OpFill:
		b = appendBox(b, op)
		b = appendCount(b, op.Color[0])
		b = appendCount(b, op.Color[1])
		b = appendCount(b, op.Color[2])
		b = appendCount(b, op.Alpha)
	case OpBlend:
		b = appendCount(b, int(op.Blend.Trans))
		b = appendCount(b, int(op.Blend.Src))
		b = appendCount(b, int(op.Blend.Dst))
	}
	return append(b, ']')
}

// appendBox writes `,x,y,w,h`.
func appendBox(b []byte, op *Op) []byte {
	b = appendNum(b, op.X)
	b = appendNum(b, op.Y)
	b = appendNum(b, op.W)
	return appendNum(b, op.H)
}

// tint is List.Tints[effect], or the effect that changes nothing for an index
// the list does not have, so that a list built by hand cannot break the page.
func (l *List) tint(effect int) lifebar.Tint {
	if effect < 0 || effect >= len(l.Tints) {
		return lifebar.Tint{Mul: [3]float32{1, 1, 1}}
	}
	return l.Tints[effect]
}

// appendShear writes `,top,bottom` when the op is slanted.
func appendShear(b []byte, op *Op) []byte {
	if op.ShearTop == 0 && op.ShearBottom == 0 {
		return b
	}
	b = appendNum(b, op.ShearTop)
	return appendNum(b, op.ShearBottom)
}

// appendTurn writes `,top,bottom,a,b,c,d,e,f`.
func appendTurn(b []byte, op *Op) []byte {
	b = appendNum(b, op.ShearTop)
	b = appendNum(b, op.ShearBottom)
	for _, v := range op.Turn {
		b = appendNum(b, v)
	}
	return b
}

// appendTint writes `,hue,invert,gray,addR,addG,addB,mulR,mulG,mulB`.
func appendTint(b []byte, t lifebar.Tint) []byte {
	invert := 0
	if t.Invert {
		invert = 1
	}
	b = appendNum(b, t.Hue)
	b = appendCount(b, invert)
	b = appendNum(b, t.Gray)
	for _, v := range t.Add {
		b = appendNum(b, v)
	}
	for _, v := range t.Mul {
		b = appendNum(b, v)
	}
	return b
}

// appendBoxFlip writes `,x,y,w,h,flip`.
func appendBoxFlip(b []byte, op *Op) []byte {
	b = appendBox(b, op)
	flip := 0
	if op.FlipX {
		flip = 1
	}
	return appendCount(b, flip)
}

// appendNum writes `,v` with the digits a float32 has; a non-finite value is
// written as 0, which JSON can carry.
func appendNum(b []byte, v float32) []byte {
	if v != v || v > 3.4e38 || v < -3.4e38 {
		v = 0
	}
	b = append(b, ',')
	if whole := int32(v); float32(whole) == v {
		return strconv.AppendInt(b, int64(whole), 10)
	}
	return strconv.AppendFloat(b, float64(v), 'f', -1, 32)
}

// appendCount writes `,n`.
func appendCount(b []byte, n int) []byte {
	b = append(b, ',')
	return strconv.AppendInt(b, int64(n), 10)
}

// appendString writes s as a JSON string; invalid UTF-8 becomes U+FFFD.
func appendString(b []byte, s string) []byte {
	const hex = "0123456789abcdef"
	b = append(b, '"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b = append(b, '\\', byte(r))
		case r < 0x20:
			b = append(b, '\\', 'u', '0', '0', hex[r>>4], hex[r&15])
		case r == utf8.RuneError:
			b = append(b, "\\ufffd"...)
		default:
			b = utf8.AppendRune(b, r)
		}
	}
	return append(b, '"')
}
