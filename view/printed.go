package view

import (
	"math"
	"strings"

	"github.com/openkakutou/lifebar"
)

// NoFont is the Font of a Printed text without one, which the built-in font writes.
const NoFont = -1

// AllLetters is the Shown of a Printed text whose letters all show.
const AllLetters = -1

// Printed is a text the match writes over the screen in a font of the lifebar, as the Text controller of Ikemen GO v1.0.0
// does (TextSprite.draw, font.go:1379-1450). It is drawn over what the lifebar has on its layer.
type Printed struct {
	// Text is broken into lines at its line feeds.
	Text string `json:"text"`
	// Shown is how many of its bytes show, the line breaks not counted.
	Shown int `json:"shown"`
	// Font is the number of a font of the lifebar. One it does not have, or NoFont, is the built-in one.
	// shortcut: the built-in font keeps its own size and its white, whatever Scale, Spacing, XShear, Angle, Color and Tint
	// say; upgrade when a text without a font asks for them.
	Font int `json:"font"`
	Bank int `json:"bank"`
	// Align is 1 for a text that starts at X, 0 for one centred on it, -1 for one that ends there.
	Align int `json:"align"`
	Layer int `json:"layer"`
	// X and Y are in pixels of the 320x240 view, Y the baseline of the first line.
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// Scale is that of the font's pixels, in pixels of the view. On an axis with OverLocalcoord the width of the lifebar's
	// localcoord divides it.
	Scale          [2]float64 `json:"scale"`
	OverLocalcoord [2]bool    `json:"overLocalcoord"`
	// Spacing is added between the letters and between the lines, in the font's pixels.
	// shortcut: not between the letters of a TrueType font; upgrade when a text asks for it.
	Spacing [2]float64 `json:"spacing"`
	XShear  float64    `json:"xshear"`
	// Angle turns the text counterclockwise, in degrees, around the start of its line.
	// shortcut: with XShear too the text is slanted then turned, not checked against Ikemen GO, which applies them in the
	// other order; upgrade when a text asks for both.
	Angle float64 `json:"angle"`
	// Color is its red, green, blue and alpha, 255 as they are, Tint its palette effect.
	Color [4]int       `json:"color"`
	Tint  lifebar.Tint `json:"tint"`
}

// addPrinted adds the texts of the match, each over the rest of its layer.
func (v *View) addPrinted(s *State) {
	previous := v.layer
	for i := range s.Printed {
		p := &s.Printed[i]
		v.beginLayer(p.Layer)
		v.beginOwner(SectionPrinted, SharedSide)
		v.addPrintedLines(p)
	}
	v.beginLayer(previous)
}

func (v *View) addPrintedLines(p *Printed) {
	left := p.Shown
	if left == AllLetters {
		left = len(p.Text)
	}
	font := v.fonts[p.Font]
	scale := v.printedScale(p)
	tint := p.Tint.WithColor(float32(p.Color[0])/255, float32(p.Color[1])/255, float32(p.Color[2])/255)
	tinted := v.beginTint(tint)
	blended := v.beginBlend(fontBlend(p.Color[3]))
	y := p.Y
	rest, more := p.Text, true
	for more && left > 0 {
		var line string
		line, rest, more = strings.Cut(rest, "\n")
		line = line[:min(len(line), left)]
		left -= len(line)
		if font == nil {
			v.addBuiltIn(line, p.Align, p.X, y)
			y += BuiltInGlyphHeight
			continue
		}
		v.addPrintedLine(font, p, line, y, scale)
		y += (float64(font.size[1]+font.spacing[1]) + p.Spacing[1]) * scale[1]
	}
	v.endBlend(blended)
	v.endTint(tinted)
}

// printedScale is the scale of the glyphs in pixels of the view.
func (v *View) printedScale(p *Printed) [2]float64 {
	width := float64(v.lb.Localcoord[0])
	if width <= 0 {
		width = Width
	}
	scale := p.Scale
	for axis, over := range p.OverLocalcoord {
		if over {
			scale[axis] /= width
		}
	}
	return scale
}

func (v *View) addPrintedLine(f *font, p *Printed, line string, y float64, scale [2]float64) {
	spaced := *f
	spaced.spacing[0] += int(math.Round(p.Spacing[0]))
	correction := p.XShear * float64(f.offset[1]) * scale[1]
	v.placed = spaced.layout(line, p.Bank, p.Align, p.X, y, scale[0], scale[1], v.placed)
	for _, g := range v.placed {
		op := Op{
			Kind: OpGlyph, Font: p.Font, Bank: p.Bank, Rune: g.r, X: float32(g.x), Y: float32(g.y),
			W: float32(float64(g.glyph.w) * scale[0]), H: float32(float64(g.glyph.h) * scale[1]),
			ShearTop: float32(correction), ShearBottom: float32(correction - p.XShear*float64(g.glyph.h)*scale[1]),
		}
		if p.Angle != 0 {
			op.turnAround(p.X+float64(f.offset[0])*scale[0], y+float64(f.offset[1]-f.size[1]+1)*scale[1], p.Angle)
			// Ikemen GO counts the font's offset again in a turned text (font.go:649-652).
			op.X += float32(scale[0] * float64(f.offset[0]))
			op.Y += float32(scale[1] * float64(f.offset[1]))
		}
		v.out.Ops = append(v.out.Ops, op)
	}
}

// turnAround turns the box of op by angle degrees counterclockwise around x, y.
func (op *Op) turnAround(x, y, angle float64) {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	op.Turn = [6]float32{float32(cos), float32(-sin), float32(sin), float32(cos), float32(x - cos*x - sin*y), float32(y + sin*x - cos*y)}
}
