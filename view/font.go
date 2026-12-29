package view

import (
	"bytes"
	"image/color"
	"io/fs"
	"math"
	"unicode/utf8"

	"github.com/openkakutou/fnt"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// glyph is one character in one bank: W x H colored pixels, transparent
// where the font is, and the sprite axis subtracted when drawing.
type glyph struct {
	pixels     []color.RGBA
	w, h       int
	offX, offY int
	// advance is how far the next glyph of a TrueType font is; a bitmap font
	// advances by w.
	advance int
	// detail is how many rows and columns of pixels stand for one of w and h
	// (0 counts as 1): see smoothed.
	detail int
}

// pixelSize is the width and height of pixels.
func (g *glyph) pixelSize() (w, h int) {
	detail := max(g.detail, 1)
	return g.w * detail, g.h * detail
}

// font is a loaded bitmap font laid out as Ikemen GO's Fnt.DrawText does
// (src/font.go @ 54d4148a), or a TrueType font, laid out as DrawTtf does (see
// trueType).
type font struct {
	size, spacing, offset [2]int
	// banks[b][r] is the glyph of r in bank b; bank 0 always exists.
	banks []map[rune]*glyph
	// spriteBanks is a v2 font whose banks are sprite groups (BankType
	// sprite): a bank it lacks has no glyph, and a text is aligned by its
	// widths in bank 0.
	spriteBanks bool
	// standIn is a font of the library's own that draws for one of the game's
	// (see standin.go).
	standIn bool
	// trueType draws the font when it is a TrueType one, which has no banks.
	trueType *trueType
}

// placed is one glyph to draw: its top-left corner, before scaling the
// glyph by the layout's scale.
type placed struct {
	glyph *glyph
	r     rune
	x, y  float64
}

func point(p fnt.Point) [2]int { return [2]int{p.X, p.Y} }

// loadFont builds the font a [Files] entry loaded, nil when it has no glyph to
// draw (a TrueType font whose file is not there, or a bitmap font without palette
// bank). fsys gives the sprite or .ttf file of a v2 font, found by
// lifebar.LoadFiles.
func loadFont(file lifebar.FontFile, fsys fs.FS) *font {
	if file.Engine != "" {
		return standIn(file.Engine)
	}
	if file.V1 != nil {
		return fontV1(file.V1)
	}
	if file.TrueTypePath != "" {
		return loadTrueType(file, fsys)
	}
	if file.V2 == nil || file.SpritePath == "" {
		return nil
	}
	data, err := fs.ReadFile(fsys, file.SpritePath)
	if err != nil {
		return nil
	}
	return fontV2(file.V2, data)
}

// fontV1 builds a glyph map per palette bank, as loadFntV1: with
// c = min(255, ceil(colors/16)*16), bank i keeps the first 256-c colors and
// takes its last c colors from the c-color block i places from the end.
func fontV1(src *fnt.Font) *font {
	f := &font{size: point(src.Size), spacing: point(src.Spacing), offset: point(src.Offset)}
	c := min(255, int(math.Ceil(float64(src.Colors)/16))*16)
	img := src.Image
	for i := 0; i < 255/c; i++ {
		var pal [256]fnt.RGB
		copy(pal[:256-c], img.Palette[:256-c])
		copy(pal[256-c:], img.Palette[256-c*(i+1):256-c*i])
		bank := map[rune]*glyph{}
		for r, g := range src.Glyphs {
			bank[r] = cutV1(img, pal, g)
		}
		f.banks = append(f.banks, bank)
	}
	if len(f.banks) == 0 {
		return nil
	}
	return f
}

func cutV1(img fnt.Image, pal [256]fnt.RGB, g fnt.Glyph) *glyph {
	out := &glyph{w: g.Width, h: img.Height, pixels: make([]color.RGBA, g.Width*img.Height)}
	for y := 0; y < img.Height; y++ {
		for x := 0; x < g.Width && g.X+x < img.Width; x++ {
			idx := img.Pixels[y*img.Width+g.X+x]
			if idx == 0 {
				continue // index 0 is transparent
			}
			p := pal[idx]
			out.pixels[y*g.Width+x] = color.RGBA{R: p.R, G: p.G, B: p.B, A: 255}
		}
	}
	return out
}

// fontV2 reads the sprites of the .def's File as LoadFntSff: group 0 holds the
// glyphs (every group with BankType sprite, the bank then being the group), and
// with BankType palette bank i draws with the sff palette 0,i.
func fontV2(src *fnt.FontV2, sffData []byte) *font {
	r := bytes.NewReader(sffData)
	f := &font{size: point(src.Size), spacing: point(src.Spacing), offset: point(src.Offset), spriteBanks: src.BankType == "sprite"}
	if f.spriteBanks {
		maxBank := 0
		for b := range src.Banks {
			maxBank = max(maxBank, b)
		}
		f.banks = make([]map[rune]*glyph, maxBank+1)
		for b, glyphs := range src.Banks {
			f.banks[b] = cutV2(r, glyphs, src, nil)
		}
		if f.banks[0] == nil {
			f.banks[0] = map[rune]*glyph{}
		}
		return f
	}
	glyphs := src.Banks[0]
	pals := v2Palettes(sffData)
	if len(pals) == 0 {
		f.banks = []map[rune]*glyph{cutV2(r, glyphs, src, nil)}
		return f
	}
	for i := range pals {
		f.banks = append(f.banks, cutV2(r, glyphs, src, &pals[i]))
	}
	return f
}

// v2Palettes returns the palettes 0,0, 0,1, ... of an sff v2, in order,
// stopping at the first missing one; nil for an sff v1.
func v2Palettes(data []byte) []sff.Palette {
	r := bytes.NewReader(data)
	table, err := sff.ParseV2(r)
	if err != nil {
		return nil
	}
	var out []sff.Palette
	for n := 0; ; n++ {
		idx := -1
		for i, p := range table.Palettes {
			if p.Group == 0 && p.Number == n {
				idx = i
			}
		}
		if idx < 0 {
			return out
		}
		pal, err := sff.ResolveV2Palette(table, r, idx, nil)
		if err != nil {
			return out
		}
		out = append(out, pal)
	}
}

func cutV2(r *bytes.Reader, glyphs map[rune]fnt.GlyphV2, src *fnt.FontV2, pal *sff.Palette) map[rune]*glyph {
	out := map[rune]*glyph{}
	axisY := map[[2]int]int{}
	for _, g := range src.Sprites {
		for _, s := range g.Sprites {
			axisY[[2]int{s.Group, s.Image}] = s.AxisY
		}
	}
	for ch, g := range glyphs {
		px, w, h, err := sff.ResolveSpritePixels(r, g.Group, g.Image, pal)
		if err != nil || w == 0 || h == 0 {
			continue
		}
		out[ch] = &glyph{pixels: px, w: w, h: h, offX: g.AxisX, offY: axisY[[2]int{g.Group, g.Image}]}
	}
	return out
}

// noGlyphs is the bank of a sprite group the font lacks; never written.
var noGlyphs = map[rune]*glyph{}

// bank returns bank b's glyphs. A bank the font lacks has the glyphs of bank 0
// with palette banks (font.go:666-668 @ 54d4148a) and none with sprite banks,
// a group with no sprites having no images (font.go:463-468, 662-665): every
// character is a space.
func (f *font) bank(b int) map[rune]*glyph {
	if b < 0 || b >= len(f.banks) || f.banks[b] == nil {
		if f.spriteBanks && b != 0 {
			return noGlyphs
		}
		return f.banks[0]
	}
	return f.banks[b]
}

// charWidth is CharWidth: a space is Size wide, an unknown character 0.
func (f *font) charWidth(glyphs map[rune]*glyph, r rune) int {
	if r == ' ' {
		return f.size[0]
	}
	g := glyphs[r]
	if g != nil {
		return g.w
	}
	return 0
}

// measure is Fnt.TextWidth (font.go:529-558 @ 54d4148a): a character the font
// lacks is 0 wide, and a glyph that is, with the spacing, 0 or less wide is
// skipped. With known, a character that is not in it counts as a space, as
// DrawText turns it into one.
func (f *font) measure(text string, widths, known map[rune]*glyph) int {
	last := utf8.RuneCountInString(text) - 1
	w, i := 0, 0
	for _, r := range text {
		if known != nil && known[r] == nil {
			r = ' '
		}
		cw := f.charWidth(widths, r)
		if cw+f.spacing[0] > 0 {
			w += cw
			if i < last {
				w += f.spacing[0]
			}
		}
		i++
	}
	return w
}

// layout appends to dst the glyphs of text printed at (x, y) in bank b, align
// 1 left, 0 centered, -1 right, at scaleX and scaleY, as DrawText places them
// (font.go:654-762): the line starts at the font's offset, y being the
// baseline, the glyphs' top being Size.y-1 above it; unknown characters are
// spaces. The vertical scale is the one of y and of the glyphs' heights. A negative
// scale turns each glyph over at its place: they stay in reading order
// (font.go:639-645, initRenderSpriteQuad, render.go:654-662).
func (f *font) layout(text string, b, align int, x, y, scaleX, scaleY float64, dst []placed) []placed {
	if f.trueType != nil {
		return f.trueType.layout(text, align, x+float64(f.offset[0])*scaleX, y, scaleX, scaleY, dst)
	}
	x += float64(f.offset[0]) * scaleX
	y += float64(f.offset[1]-f.size[1]+1) * scaleY
	dst = dst[:0]
	if text == "" || scaleX == 0 || scaleY == 0 {
		return dst
	}
	scaleX, scaleY = math.Abs(scaleX), math.Abs(scaleY)
	glyphs := f.bank(b)
	widths := glyphs
	if f.spriteBanks {
		widths = f.banks[0]
	}
	switch {
	case align == 0:
		x -= float64(f.measure(text, widths, glyphs)) * scaleX * 0.5
	case align < 0:
		x -= float64(f.measure(text, widths, glyphs)) * scaleX
	}
	for _, r := range text {
		g := glyphs[r]
		advance := float64(f.size[0])
		if g != nil {
			dst = append(dst, placed{glyph: g, r: r, x: x - float64(g.offX)*scaleX, y: y - float64(g.offY)*scaleY})
			advance = float64(g.w)
		}
		x += advance*scaleX + scaleX*float64(f.spacing[0])
	}
	return dst
}

// width is Fnt.TextWidth of text in bank b, in glyph pixels (a sprite-bank font
// measures in bank 0).
func (f *font) width(text string, b int) int {
	if f.trueType != nil {
		return f.trueType.width(text)
	}
	widths := f.bank(b)
	if f.spriteBanks {
		widths = f.banks[0]
	}
	return f.measure(text, widths, nil)
}

// glyph is the glyph of r in bank b, nil when the font has none.
func (f *font) glyph(b int, r rune) *glyph {
	if f.trueType != nil {
		return f.trueType.glyph(r)
	}
	return f.bank(b)[r]
}
