package view

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/lifebar"
)

func standInView(t *testing.T, file string) *View {
	t.Helper()
	fsys := fstest.MapFS{"lb/fight.def": {Data: []byte("")}}
	res, errs := lifebar.LoadFiles(fsys, "lb/fight.def", lifebar.Files{Fonts: map[int]lifebar.Font{1: {File: file}}})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	return New(&lifebar.Lifebar{}, res, fsys)
}

// The game's own default-3x5.def is a 3x5 cell with an advance of one pixel
// more; the library carries a font of its own of that cell, which the preview
// says stands in for it.
func TestStandInFont_HasTheCellOfTheGamesSmallFont(t *testing.T) {
	v := standInView(t, "font/default-3x5.def")
	fonts := v.Fonts()
	if len(fonts) != 1 {
		t.Fatalf("fonts = %+v", fonts)
	}
	f := fonts[0]
	if f.Size != [2]int{3, 5} || f.Spacing != [2]int{1, 1} || f.Offset != [2]int{0, 0} || !f.StandIn {
		t.Errorf("font = %+v, want a 3x5 stand-in with spacing 1,1", f)
	}
	for _, r := range "AZaz09!?.,:-+/()%" {
		g := v.fonts[1].banks[0][r]
		if g == nil || g.h != 5 {
			t.Errorf("glyph %q = %+v, want one 5 pixels tall", r, g)
		}
	}
	if g := v.fonts[1].banks[0]['W']; g.w != 3 {
		t.Errorf("W is %d wide, want 3", g.w)
	}
	if g := v.fonts[1].banks[0]['.']; g.w != 1 {
		t.Errorf(". is %d wide, want 1", g.w)
	}
}

func TestStandInFont_TheBoldOneIsTheCellOfTheGamesDebugFont(t *testing.T) {
	v := standInView(t, "font/default-3x5-bold.def")
	f := v.Fonts()[0]
	if f.Size != [2]int{5, 8} || f.Spacing != [2]int{-1, 0} || f.Offset != [2]int{-1, 0} || !f.StandIn {
		t.Errorf("font = %+v, want a 5x8 stand-in with spacing -1,0", f)
	}
	if g := v.fonts[1].banks[0]['A']; g.w != 5 || g.h != 7 {
		t.Errorf("A is %dx%d, want 5x7", g.w, g.h)
	}
}

// debug.def is a TrueType font: like any, it has no glyph to draw here.
func TestStandInFont_NoneForTheGamesTrueTypeFont(t *testing.T) {
	if fonts := standInView(t, "font/debug.def").Fonts(); len(fonts) != 0 {
		t.Errorf("fonts = %+v, want none", fonts)
	}
}

// A text in the stand-in is laid out and drawn as any bitmap font's.
func TestStandInFont_DrawsAText(t *testing.T) {
	v := standInView(t, "font/default-3x5.def")
	glyphs, width, height, ok := v.FontSample(1, 0, "HI 1")
	if !ok || len(glyphs) != 3 || height != 5 {
		t.Fatalf("sample = %+v %v %v %v", glyphs, width, height, ok)
	}
}
