package view

import (
	"image/color"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/fnt/ttf"
	"github.com/openkakutou/lifebar"
	"golang.org/x/image/font/gofont/goregular"
)

const trueTypeDef = "[FNT v2]\nfntversion = 2,00\n[Def]\nType = truetype\nSize = 18,36\nSpacing = 5,3\nOffset = 2,7\nFile = Go.ttf\n"

// trueTypeView is a view whose font 1 is Go Regular at the height given (0 for the
// .def's 36).
func trueTypeView(t *testing.T, height int, files fstest.MapFS) *View {
	t.Helper()
	res, errs := lifebar.LoadFiles(files, "lb/fight.def", lifebar.Files{Fonts: map[int]lifebar.Font{1: {File: "font/name.def", Height: height}}})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	return New(&lifebar.Lifebar{}, res, files)
}

func trueTypeFiles() fstest.MapFS {
	return fstest.MapFS{"lb/font/name.def": {Data: []byte(trueTypeDef)}, "lb/font/go.ttf": {Data: goregular.TTF}}
}

// glyphAt is what the font library makes of r, the reference of the tests.
func glyphAt(t *testing.T, height int, r rune) *ttf.Glyph {
	t.Helper()
	f, err := ttf.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	return f.Glyph(height, r)
}

// Printf (v1.0.0, font_gl33.go:249-296) puts a glyph at x + bearingH and y -
// (height - bearingV), y being the baseline, then goes on by its advance; DrawTtf
// (font.go:704-706) adds the font's offset on x, not the one on y, and no spacing.
func TestTrueTypeFont_IsPlacedFromTheBaselineByItsAdvances(t *testing.T) {
	v := trueTypeView(t, 0, trueTypeFiles())
	a, b := glyphAt(t, 36, 'A'), glyphAt(t, 36, 'g')
	got := v.fonts[1].layout("Ag", 0, 1, 100, 50, 0.5, 0.25, nil)
	if len(got) != 2 {
		t.Fatalf("%d glyphs, want 2", len(got))
	}
	x := 100 + 2*0.5
	if got[0].x != x+float64(a.BearingH)*0.5 || got[0].y != 50-float64(a.H-a.BearingV)*0.25 {
		t.Errorf("A at %v, %v", got[0].x, got[0].y)
	}
	x += float64(a.Advance>>6) * 0.5
	if got[1].x != x+float64(b.BearingH)*0.5 || got[1].y != 50-float64(b.H-b.BearingV)*0.25 {
		t.Errorf("g at %v, %v", got[1].x, got[1].y)
	}
	if got[0].glyph.w != a.W || got[0].glyph.h != a.H {
		t.Errorf("A is %dx%d, want %dx%d", got[0].glyph.w, got[0].glyph.h, a.W, a.H)
	}
}

func TestTrueTypeFont_IsAlignedByTheSumOfItsAdvances(t *testing.T) {
	f := trueTypeView(t, 0, trueTypeFiles()).fonts[1]
	width := float64(f.width("A g", 0)) * 0.5
	want := float64(glyphAt(t, 36, 'A').Advance>>6+glyphAt(t, 36, ' ').Advance>>6+glyphAt(t, 36, 'g').Advance>>6) * 0.5
	if width != want {
		t.Errorf("width = %v, want %v", width, want)
	}
	left := f.layout("A g", 0, 1, 100, 50, 0.5, 0.5, nil)
	if len(left) != 2 {
		t.Fatalf("%d glyphs, want 2: a space draws nothing", len(left))
	}
	at := left[0].x
	if x := f.layout("A g", 0, 0, 100, 50, 0.5, 0.5, nil)[0].x; x != at-width/2 {
		t.Errorf("centred at %v, want %v", x, at-width/2)
	}
	if x := f.layout("A g", 0, -1, 100, 50, 0.5, 0.5, nil)[0].x; x != at-width {
		t.Errorf("right aligned at %v, want %v", x, at-width)
	}
}

// LoadFntTtf (v1.0.0, util_desktop.go:41-46): the height of fontN.height, else the
// one of the .def.
func TestTrueTypeFont_TakesTheHeightOfTheFilesSectionBeforeTheDefs(t *testing.T) {
	v := trueTypeView(t, 20, trueTypeFiles())
	if got, want := v.fonts[1].glyph(0, 'A').h, glyphAt(t, 20, 'A').H; got != want {
		t.Errorf("A is %d tall, want %d", got, want)
	}
	if v.fonts[1].size != [2]int{18, 20} {
		t.Errorf("size = %v, want 18, 20", v.fonts[1].size)
	}
}

// The pixels are those of a smooth filter (CreateTextureAtlas, filter true,
// v1.0.0, font_gl33.go:566), several for each of the glyph's own.
func TestTrueTypeFont_GivesSmoothedPixels(t *testing.T) {
	v := trueTypeView(t, 0, trueTypeFiles())
	a := glyphAt(t, 36, 'A')
	pixels, w, h, ok := v.GlyphPixels(1, 0, 'A')
	if !ok || w != a.W*4 || h != a.H*4 || len(pixels) != w*h {
		t.Fatalf("%dx%d %v, want %dx%d", w, h, ok, a.W*4, a.H*4)
	}
	if _, _, _, ok := v.GlyphPixels(1, 0, ' '); ok {
		t.Error("a space has pixels")
	}
	got := smoothed([]color.RGBA{{255, 255, 255, 0}, {255, 255, 255, 200}}, 2, 1, 2)
	for i, want := range []uint8{0, 50, 150, 200, 0, 50, 150, 200} {
		if got[i] != (color.RGBA{255, 255, 255, want}) {
			t.Errorf("pixel %d = %v, want alpha %d", i, got[i], want)
		}
	}
}

// A page lists and samples the fonts with a cell and banks: a TrueType one has none.
func TestTrueTypeFont_IsNotListedAmongTheBitmapFonts(t *testing.T) {
	v := trueTypeView(t, 0, trueTypeFiles())
	if fonts := v.Fonts(); len(fonts) != 0 {
		t.Errorf("fonts = %+v, want none", fonts)
	}
	if _, _, _, ok := v.FontSample(1, 0, "A"); ok {
		t.Error("a TrueType font has a sample")
	}
}

// Without its .ttf, or with one that does not parse, the texts stay in the
// built-in font.
func TestTrueTypeFont_WithoutAUsableFileIsNotDrawn(t *testing.T) {
	missing := trueTypeFiles()
	delete(missing, "lb/font/go.ttf")
	broken := trueTypeFiles()
	broken["lb/font/go.ttf"] = &fstest.MapFile{Data: []byte("nope")}
	flat := trueTypeFiles()
	flat["lb/font/name.def"] = &fstest.MapFile{Data: []byte("[Def]\nType = truetype\nFile = Go.ttf\n")}
	for name, files := range map[string]fstest.MapFS{"missing": missing, "broken": broken, "no height": flat} {
		if f := trueTypeView(t, 0, files).fonts[1]; f != nil {
			t.Errorf("%s: a font is loaded", name)
		}
	}
}

// A height of -1 is the .def's, like none (LoadFntTtf, v1.0.0, util_desktop.go:44-48).
func TestTrueTypeFont_AHeightOfMinusOneIsTheOneOfItsDef(t *testing.T) {
	f := trueTypeView(t, -1, trueTypeFiles()).fonts[1]
	if f == nil || f.trueType == nil || f.trueType.height != 36 {
		t.Errorf("font = %+v, want the TrueType one, 36 high", f)
	}
}
