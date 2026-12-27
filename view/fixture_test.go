package view

import (
	"bytes"
	"os"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/fnt"
	"github.com/openkakutou/sff"
)

// spec is a solid sprite of the fixture sheet.
type spec struct {
	group, w, h  int
	border, fill byte
}

// sheetOf is a sprite sheet of the solid sprites of specs, colour index 0
// transparent, every axis at 0,0.
func sheetOf(t *testing.T, specs []spec) []byte {
	t.Helper()
	rect := func(w, h int, border, fill byte) []byte {
		px := make([]byte, w*h)
		for y := range h {
			for x := range w {
				px[y*w+x] = fill
				if x == 0 || y == 0 || x == w-1 || y == h-1 {
					px[y*w+x] = border
				}
			}
		}
		return px
	}
	var sprites []sff.V2WriteSprite
	for _, s := range specs {
		sprites = append(sprites, sff.V2WriteSprite{Group: s.group, Width: s.w, Height: s.h,
			Format: sff.V2FormatRaw, ColorDepth: 8, PixelData: rect(s.w, s.h, s.border, s.fill)})
	}
	colors := make([]byte, 256*4)
	for i, c := range [][4]byte{{0, 0, 0, 0}, {10, 10, 16, 255}, {50, 54, 70, 255}, {200, 40, 40, 255}, {250, 210, 60, 255}, {70, 140, 240, 255}} {
		copy(colors[i*4:], c[:])
	}
	palettes := []sff.V2WritePalette{{Group: 1, Number: 1, ColorCount: 256, ColorData: colors}}
	var buf bytes.Buffer
	if err := sff.SerializeV2(&buf, [4]byte{0, 1, 0, 2}, sprites, palettes); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// barSprites are the bars' sprites, 1,0 the life background (132x12), 2,0 and
// 3,0 its fills (128x8), 4,0 the power fill (100x4) and 5,0 its background (104x8).
var barSprites = []spec{{1, 132, 12, 1, 2}, {2, 128, 8, 4, 4}, {3, 128, 8, 3, 3}, {4, 100, 4, 5, 5}, {5, 104, 8, 1, 2}}

// extraSprites are the sprites the full lifebar adds: 6,0 a KO face layer
// (16x16), 7,0 a win icon background (12x12), 8,0 and 9,0 the normal and
// special win icons (10x10), 10,0 the perfect icon (14x14), 11,0 a combo
// background (60x20), 12,0 the round call (80x30).
var extraSprites = []spec{{6, 16, 16, 3, 3}, {7, 12, 12, 1, 2}, {8, 10, 10, 4, 4}, {9, 10, 10, 5, 5}, {10, 14, 14, 3, 4}, {11, 60, 20, 1, 2}, {12, 80, 30, 3, 4}}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// defaultFS is the files of a lifebar of 320x240 with solid bars: its
// [Files] names no font.
func defaultFS(t *testing.T) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		"fight.def": {Data: readTestdata(t, "../testdata/game-default-fight.def")},
		"fight.sff": {Data: sheetOf(t, barSprites)},
	}
}

// fullFS is the files of a lifebar with every element kind (testdata/
// full-fight.def): font 1 is num1.fnt, and font 2 is not defined, so its texts
// are built-in ones. The sheet holds the bars and the extra sprites.
func fullFS(t *testing.T) fstest.MapFS {
	t.Helper()
	all := append(barSprites[:len(barSprites):len(barSprites)], extraSprites...)
	return fstest.MapFS{
		"fight.def": {Data: readTestdata(t, "testdata/full-fight.def")},
		"fight.sff": {Data: sheetOf(t, all)},
		"num1.fnt":  {Data: readTestdata(t, "../testdata/files/num1.fnt")},
	}
}

func openFS(t *testing.T, fsys fstest.MapFS) *View {
	t.Helper()
	v, problems, err := Open(fsys, "fight.def")
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("files not loaded: %v", problems)
	}
	v.out = &List{}
	return v
}

// newFixtureView is the view of the default lifebar: a 320x240 lifebar whose
// sheet holds 1,0 (132x12), 2,0 and 3,0 (128x8), 4,0 (100x4), 5,0 (104x8),
// all with their axis at 0,0, and whose [Files] names no font.
func newFixtureView(t *testing.T) *View {
	t.Helper()
	return openFS(t, defaultFS(t))
}

// fullView is a view of the full lifebar, which carries [Face], [WinIcon],
// [Combo] and [Round] elements at scale 1 in 320x240.
func fullView(t *testing.T) *View {
	t.Helper()
	return openFS(t, fullFS(t))
}

// numFont is num1.fnt, 9x13 glyphs (its o 14 wide).
func numFont(t *testing.T) *font {
	t.Helper()
	f := loadFontFile(t, "../testdata/files/num1.fnt")
	return f
}

func loadFontFile(t *testing.T, name string) *font {
	t.Helper()
	src, err := fnt.Parse(readTestdata(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return fontV1(src)
}

// portrait is a 57x103 face with its axis at 25,99.
var portrait = Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}}

// paintWithoutFaces fills l with the bars, the names and the timer of fr.
func paintWithoutFaces(v *View, l *List, ticks int, fr *frame, seconds int) {
	v.paintBars(l, ticks, fr)
	v.paintNames(ticks, fr, seconds)
}
