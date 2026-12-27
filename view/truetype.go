package view

import (
	"image/color"
	"io/fs"

	"github.com/openkakutou/fnt/ttf"
	"github.com/openkakutou/lifebar"
)

// trueType is a TrueType font as Ikemen GO v1.0.0 draws it (Fnt.DrawTtf,
// font.go:691-732, and Font_GL33.Printf, font_gl33.go:133-311): every glyph is a
// picture made once, at the font's own height, then stretched to the size of
// the text with a smooth filter. (54d4148a makes them again at the size on
// screen: decision 014.)
type trueType struct {
	file   *ttf.Font
	height int
	glyphs map[rune]*glyph
}

// loadTrueType is LoadFntTtf (util_desktop.go:29-58): the .ttf at the height
// [Files] gives, else (none, 0 or -1) the one of the .def. nil when the file cannot be drawn.
func loadTrueType(file lifebar.FontFile, fsys fs.FS) *font {
	data, err := fs.ReadFile(fsys, file.TrueTypePath)
	if err != nil {
		return nil
	}
	parsed, err := ttf.Parse(data)
	if err != nil {
		return nil
	}
	height := file.Height
	if height == 0 || height == -1 {
		height = file.V2.Size.Y
	}
	if height <= 0 {
		return nil
	}
	size := [2]int{file.V2.Size.X, height}
	return &font{
		size: size, spacing: point(file.V2.Spacing), offset: point(file.V2.Offset),
		trueType: &trueType{file: parsed, height: height, glyphs: map[rune]*glyph{}},
	}
}

// glyph is the glyph of r, made the first time it is asked for. pixels is nil for
// one that shows nothing, a space or a character without a picture.
func (t *trueType) glyph(r rune) *glyph {
	g, made := t.glyphs[r]
	if made {
		return g
	}
	src := t.file.Glyph(t.height, r)
	g = &glyph{w: src.W, h: src.H, offX: -src.BearingH, offY: src.H - src.BearingV, advance: src.Advance >> 6}
	if src.Pixels != nil {
		g.detail = detailOf(t.height)
		g.pixels = smoothed(src.Pixels, src.W, src.H, g.detail)
	}
	t.glyphs[r] = g
	return g
}

// width is widthRunes (font_gl33.go:313-355) at scale 1: the sum of the advances.
func (t *trueType) width(text string) int {
	total := 0
	for _, r := range text {
		total += t.glyph(r).advance
	}
	return total
}

// layout appends to dst the glyphs of text with its baseline starting at x, y
// (Printf, font_gl33.go:186-297). The spacing of the .def is not used, nor is its
// offset on y (DrawTtf, font.go:704-706).
func (t *trueType) layout(text string, align int, x, y, scaleX, scaleY float64, dst []placed) []placed {
	dst = dst[:0]
	if scaleX == 0 || scaleY == 0 {
		return dst
	}
	switch {
	case align == 0:
		x -= float64(t.width(text)) * scaleX * 0.5
	case align < 0:
		x -= float64(t.width(text)) * scaleX
	}
	for _, r := range text {
		g := t.glyph(r)
		if g.pixels != nil {
			dst = append(dst, placed{glyph: g, r: r, x: x - float64(g.offX)*scaleX, y: y - float64(g.offY)*scaleY})
		}
		x += float64(g.advance) * scaleX
	}
	return dst
}

// detailOf is how many pixels stand for one of a glyph of a font height pixels
// tall, on each axis: fewer for a tall font, whose pictures are large and
// little stretched.
func detailOf(height int) int {
	switch {
	case height <= 64:
		return 4
	case height <= 128:
		return 2
	}
	return 1
}

// smoothed is the picture px, w by h, with detail times as many pixels on each
// axis, each the value a smooth (linear) filter gives there. Ikemen GO draws the
// letters of a TrueType font through that filter (CreateTextureAtlas with filter
// true, font_gl33.go:566), where a host paints every glyph of a list with the
// nearest pixel: with enough of them the two give the same letters, and the
// host has nothing to do.
func smoothed(px []color.RGBA, w, h, detail int) []color.RGBA {
	if detail <= 1 {
		return px
	}
	alpha := func(x, y int) float64 {
		x, y = min(max(x, 0), w-1), min(max(y, 0), h-1)
		return float64(px[y*w+x].A)
	}
	out := make([]color.RGBA, w*detail*h*detail)
	for row := range h * detail {
		y, partY := filterPlace(row, detail)
		for column := range w * detail {
			x, partX := filterPlace(column, detail)
			top := alpha(x, y)*(1-partX) + alpha(x+1, y)*partX
			bottom := alpha(x, y+1)*(1-partX) + alpha(x+1, y+1)*partX
			value := top*(1-partY) + bottom*partY
			out[row*w*detail+column] = color.RGBA{R: 255, G: 255, B: 255, A: uint8(value + 0.5)}
		}
	}
	return out
}

// filterPlace is where the centre of pixel i of the finer picture falls: the
// pixel of the source before it, -1 for the edge, and how far it is to the next.
func filterPlace(i, detail int) (before int, part float64) {
	place := (float64(i)+0.5)/float64(detail) - 0.5
	if place < 0 {
		return -1, place + 1
	}
	before = int(place)
	return before, place - float64(before)
}
