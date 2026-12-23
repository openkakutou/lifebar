package view

import (
	"strconv"
	"unicode/utf8"
)

// AppendJSON appends the list as the compact JSON the web painters read:
//
//	{"ops":[[0,group,image,x,y,w,h,flip],...],"texts":["Player 1",...]}
//
// Each op is an array starting with its Kind, positions and sizes in view
// pixels, flip 0 or 1:
//
//	[0,group,image,x,y,w,h,flip]     a sprite of the lifebar's sheet
//	[1,portrait,x,y,w,h,flip]        portrait number portrait (see Portrait)
//	[2,font,bank,codepoint,x,y,w,h]  a glyph of a lifebar font (see View.GlyphPixels)
//	[3,index,x,y]                    "texts"[index] in the built-in font, its top left at x,y
//	[4,x,y,w,h]                      limits the next ops to this rectangle
//	[5]                              lifts the clip
//
// A painter must skip an op code it does not know, and read an op's first
// fields only: a field added to an op later comes last (decision 006).
func (l *List) AppendJSON(b []byte) []byte {
	b = append(b, `{"ops":[`...)
	for i := range l.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendOp(b, &l.Ops[i])
	}
	b = append(b, `],"texts":[`...)
	for i, text := range l.Texts {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendString(b, text)
	}
	return append(b, `]}`...)
}

func appendOp(b []byte, op *Op) []byte {
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(op.Kind), 10)
	switch op.Kind {
	case OpSprite:
		b = appendCount(b, op.Group)
		b = appendCount(b, op.Image)
		b = appendBoxFlip(b, op)
	case OpFace:
		b = appendCount(b, op.Face)
		b = appendBoxFlip(b, op)
	case OpGlyph:
		b = appendCount(b, op.Font)
		b = appendCount(b, op.Bank)
		b = appendCount(b, int(op.Rune))
		b = appendBox(b, op)
	case OpText:
		b = appendCount(b, op.Text)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
	case OpClip:
		b = appendBox(b, op)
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
