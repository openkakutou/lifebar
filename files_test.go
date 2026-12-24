package lifebar

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

const airText = "[Begin Action 7]\n0,0, 0,0, 3\n"

func fileFixture(t *testing.T, name string) *fstest.MapFile {
	t.Helper()
	data, err := os.ReadFile("testdata/files/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: data}
}

func garbage() *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("not a real file \x00\xff\x01")}
}

func onlyError(t *testing.T, errs []FileError) FileError {
	t.Helper()
	if len(errs) != 1 {
		t.Fatalf("errors = %+v, want exactly one", errs)
	}
	return errs[0]
}

func TestLoadFiles_LoadsEveryKindBesideTheDef(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/fight.sff":    fileFixture(t, "tiny.sff"),
		"lb/fight.snd":    fileFixture(t, "tiny.snd"),
		"lb/fx.sff":       fileFixture(t, "tiny.sff"),
		"lb/fx.air":       {Data: []byte(airText)},
		"lb/common.snd":   fileFixture(t, "tiny.snd"),
		"lb/gofx.def":     {Data: []byte("[Def]\n")},
		"lb/font/num.fnt": fileFixture(t, "num1.fnt"),
	}
	files := Files{
		Sprites: "fight.sff", Sounds: "fight.snd",
		FightFxSprites: "fx.sff", FightFxAnimations: "fx.air", FightFxSounds: "common.snd",
		FightFx: [3]string{"gofx.def"},
		Fonts:   map[int]Font{1: {File: "font/num.fnt", Height: 8}},
	}
	res, errs := LoadFiles(fsys, "lb/fight.def", files)
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Sprites.Path != "lb/fight.sff" || len(res.Sprites.Groups) == 0 {
		t.Errorf("Sprites = %q with %d groups", res.Sprites.Path, len(res.Sprites.Groups))
	}
	if res.FightFxSprites.Path != "lb/fx.sff" || len(res.FightFxSprites.Groups) == 0 {
		t.Errorf("FightFxSprites = %q with %d groups", res.FightFxSprites.Path, len(res.FightFxSprites.Groups))
	}
	if res.Sounds.Path != "lb/fight.snd" || res.Sounds.Document.Len() != 1 {
		t.Errorf("Sounds = %q", res.Sounds.Path)
	}
	if res.FightFxSounds.Path != "lb/common.snd" || res.FightFxSounds.Document == nil {
		t.Errorf("FightFxSounds = %q", res.FightFxSounds.Path)
	}
	_, ok := res.FightFxAnimations.Animations[7]
	if res.FightFxAnimations.Path != "lb/fx.air" || !ok {
		t.Errorf("FightFxAnimations = %+v", res.FightFxAnimations)
	}
	if res.FightFx[0] != "lb/gofx.def" || res.FightFx[1] != "" {
		t.Errorf("FightFx = %q", res.FightFx)
	}
	font := res.Fonts[1]
	if font.Path != "lb/font/num.fnt" || font.Height != 8 || font.V1 == nil {
		t.Errorf("Fonts[1] = %+v", font)
	}
}

func TestLoadFiles_SkipsAnEmptyKey(t *testing.T) {
	res, errs := LoadFiles(fstest.MapFS{}, "lb/fight.def", Files{})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Sprites.Path != "" || len(res.Fonts) != 0 {
		t.Errorf("res = %+v", res)
	}
}

func TestLoadFiles_FindsAFileInALaterRoot(t *testing.T) {
	fsys := fstest.MapFS{"data/common.snd": fileFixture(t, "tiny.snd")}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{FightFxSounds: "common.snd"}, "", "data")
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.FightFxSounds.Path != "data/common.snd" {
		t.Errorf("Path = %q", res.FightFxSounds.Path)
	}
}

func TestLoadFiles_PrefersTheDefFolderOverLaterRoots(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/common.snd":   fileFixture(t, "tiny.snd"),
		"common.snd":      fileFixture(t, "tiny.snd"),
		"data/common.snd": fileFixture(t, "tiny.snd"),
	}
	res, _ := LoadFiles(fsys, "lb/fight.def", Files{FightFxSounds: "common.snd"}, "", "data")
	if res.FightFxSounds.Path != "lb/common.snd" {
		t.Errorf("Path = %q", res.FightFxSounds.Path)
	}
	delete(fsys, "lb/common.snd")
	res, _ = LoadFiles(fsys, "lb/fight.def", Files{FightFxSounds: "common.snd"}, "", "data")
	if res.FightFxSounds.Path != "common.snd" {
		t.Errorf("Path = %q, want the second root's", res.FightFxSounds.Path)
	}
}

func TestLoadFiles_FindsAFontUnderAFontFolderOfARoot(t *testing.T) {
	fsys := fstest.MapFS{"font/num.fnt": fileFixture(t, "num1.fnt")}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "num.fnt"}}}, "")
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Fonts[1].Path != "font/num.fnt" {
		t.Errorf("Path = %q", res.Fonts[1].Path)
	}
}

func TestLoadFiles_DoesNotDoubleAFontFolderPrefix(t *testing.T) {
	fsys := fstest.MapFS{"lb/font/font/num.fnt": fileFixture(t, "num1.fnt")}
	_, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "font/num.fnt"}}})
	err := onlyError(t, errs)
	if err.Key != "font1" || !errors.Is(err, ErrFileNotFound) {
		t.Errorf("error = %+v", err)
	}
}

func TestLoadFiles_MatchesNamesIgnoringCase(t *testing.T) {
	fsys := fstest.MapFS{"Lb/Sub/Fight.SND": fileFixture(t, "tiny.snd")}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Sounds: "SUB/fight.snd"}, "Lb")
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Sounds.Path != "Lb/Sub/Fight.SND" {
		t.Errorf("Path = %q", res.Sounds.Path)
	}
}

func TestLoadFiles_ReadsBackslashesCommentsAndQuotes(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/sub/a.snd": fileFixture(t, "tiny.snd"),
		"lb/b.snd":     fileFixture(t, "tiny.snd"),
	}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Sounds: `sub\a.snd ; comment`, FightFxSounds: ` "b.snd" `})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Sounds.Path != "lb/sub/a.snd" || res.FightFxSounds.Path != "lb/b.snd" {
		t.Errorf("paths = %q, %q", res.Sounds.Path, res.FightFxSounds.Path)
	}
}

func TestLoadFiles_ReportsAMissingFileByItsWrittenName(t *testing.T) {
	_, errs := LoadFiles(fstest.MapFS{}, "lb/fight.def", Files{Sprites: `Sub\Fight.sff ; x`})
	err := onlyError(t, errs)
	if err.Key != "sff" || err.Name != `Sub\Fight.sff ; x` || !err.RefusesLifebar || !errors.Is(err, ErrFileNotFound) {
		t.Errorf("error = %+v", err)
	}
}

func TestLoadFiles_ReportsAMissingFontWithoutRefusingTheLifebar(t *testing.T) {
	res, errs := LoadFiles(fstest.MapFS{}, "lb/fight.def", Files{Fonts: map[int]Font{2: {File: "x.fnt", Height: 5}}})
	err := onlyError(t, errs)
	if err.Key != "font2" || err.RefusesLifebar {
		t.Errorf("error = %+v", err)
	}
	if res.Fonts[2].Path != "" {
		t.Errorf("Fonts[2] = %+v", res.Fonts[2])
	}
}

func TestLoadFiles_ReportsAMissingFightFxDef(t *testing.T) {
	_, errs := LoadFiles(fstest.MapFS{}, "lb/fight.def", Files{FightFx: [3]string{"", "", "fx3.def"}})
	err := onlyError(t, errs)
	if err.Key != "fx3" || !err.RefusesLifebar {
		t.Errorf("error = %+v", err)
	}
}

func TestLoadFiles_NeverOpensAFileOutsideTheFilesystem(t *testing.T) {
	whole := fstest.MapFS{"secret.snd": fileFixture(t, "tiny.snd"), "lb/other.txt": {Data: []byte("x")}}
	fsys, err := fs.Sub(whole, "lb")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../secret.snd", "../../secret.snd", "/secret.snd", "sub/../../secret.snd"} {
		_, errs := LoadFiles(fsys, "fight.def", Files{Sounds: name}, "..")
		got := onlyError(t, errs)
		if !errors.Is(got, ErrFileNotFound) {
			t.Errorf("%q: error = %+v", name, got)
		}
	}
}

func TestLoadFiles_NeverMatchesADirectory(t *testing.T) {
	fsys := fstest.MapFS{"lb/fight.sff/inner": {Data: []byte("x")}}
	_, errs := LoadFiles(fsys, "lb/fight.def", Files{Sprites: "fight.sff"})
	err := onlyError(t, errs)
	if !errors.Is(err, ErrFileNotFound) {
		t.Errorf("error = %+v", err)
	}
}

func TestLoadFiles_ReportsGarbageOfEachKindWithoutPanicking(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/a.sff": garbage(), "lb/a.snd": garbage(), "lb/a.air": garbage(),
		"lb/a.fnt": garbage(),
	}
	files := Files{
		Sprites: "a.sff", Sounds: "a.snd", FightFxAnimations: "a.air",
		Fonts: map[int]Font{1: {File: "a.fnt"}},
	}
	_, errs := LoadFiles(fsys, "lb/fight.def", files)
	byKey := map[string]FileError{}
	for _, e := range errs {
		byKey[e.Key] = e
	}
	for _, key := range []string{"sff", "snd", "font1"} {
		e, ok := byKey[key]
		if !ok || errors.Is(e, ErrFileNotFound) || e.Err == nil {
			t.Errorf("%s: error = %+v", key, e)
		}
	}
	if byKey["sff"].RefusesLifebar != true || byKey["font1"].RefusesLifebar {
		t.Errorf("refusal flags wrong: %+v", byKey)
	}
}

func TestLoadFiles_ReadsGarbageAnimationsLeniently(t *testing.T) {
	fsys := fstest.MapFS{"lb/a.air": {Data: []byte("[Begin Action x]\n\x00\xff,,,\n[Begin Action 1\n")}}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{FightFxAnimations: "a.air"})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.FightFxAnimations.Path != "lb/a.air" {
		t.Errorf("FightFxAnimations = %+v", res.FightFxAnimations)
	}
}

func TestLoadFiles_ReadsGarbageV2FontDefLeniently(t *testing.T) {
	fsys := fstest.MapFS{"lb/a.def": garbage()}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "a.def"}}})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Fonts[1].V2 == nil {
		t.Errorf("Fonts[1] = %+v", res.Fonts[1])
	}
}

func TestLoadFiles_ParsesAV2FontThatNeedsNoSprites(t *testing.T) {
	fsys := fstest.MapFS{"lb/t.def": fileFixture(t, "truetype-font.def")}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "t.def", Height: 9}}})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	font := res.Fonts[1]
	if font.V2 == nil || font.V1 != nil || font.Height != 9 {
		t.Errorf("Fonts[1] = %+v", font)
	}
}

func TestLoadFiles_LoadsTheSpritesOfABitmapV2FontBesideItsDef(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/font/b.def":           fileFixture(t, "bitmap-font.def"),
		"lb/font/bitmap-font.sff": fileFixture(t, "bitmap-font.sff"),
	}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "font/b.def"}}})
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	font := res.Fonts[1]
	if font.V2 == nil || len(font.V2.Banks) == 0 || len(font.V2.Sprites) == 0 {
		t.Errorf("Fonts[1] = %+v", font)
	}
	if font.SpritePath != "lb/font/bitmap-font.sff" {
		t.Errorf("SpritePath = %q, want lb/font/bitmap-font.sff", font.SpritePath)
	}
}

func TestLoadFiles_FindsTheSpritesOfAV2FontInARootFontFolder(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/b.def":                  fileFixture(t, "bitmap-font.def"),
		"data/font/bitmap-font.sff": fileFixture(t, "bitmap-font.sff"),
	}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "b.def"}}}, "data")
	if len(errs) != 0 {
		t.Fatalf("errors = %+v", errs)
	}
	if res.Fonts[1].V2 == nil || len(res.Fonts[1].V2.Banks) == 0 {
		t.Errorf("Fonts[1] = %+v", res.Fonts[1])
	}
	if res.Fonts[1].SpritePath != "data/font/bitmap-font.sff" {
		t.Errorf("SpritePath = %q, want data/font/bitmap-font.sff", res.Fonts[1].SpritePath)
	}
}

func TestLoadFiles_ReportsAMissingV2FontSpriteFileByItsWrittenName(t *testing.T) {
	fsys := fstest.MapFS{"lb/b.def": fileFixture(t, "bitmap-font.def")}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{3: {File: "b.def"}}})
	err := onlyError(t, errs)
	if err.Key != "font3" || err.Name != "bitmap-font.sff" || !err.RefusesLifebar || !errors.Is(err, ErrFileNotFound) {
		t.Errorf("error = %+v", err)
	}
	if len(res.Fonts) != 0 {
		t.Errorf("Fonts = %+v", res.Fonts)
	}
}

func TestLoadFiles_ReportsAGarbageV2FontSpriteFile(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/b.def":           fileFixture(t, "bitmap-font.def"),
		"lb/bitmap-font.sff": garbage(),
	}
	_, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "b.def"}}})
	err := onlyError(t, errs)
	if err.Key != "font1" || err.Name != "bitmap-font.sff" || !err.RefusesLifebar || errors.Is(err, ErrFileNotFound) {
		t.Errorf("error = %+v", err)
	}
}

func TestLoadFiles_ResolvesTheFilesOfRealLifebarFolders(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	corpus := filepath.Join(home, "workspace", "ikemen-quick-versus")
	_, err = os.Stat(corpus)
	if err != nil {
		t.Skip("corpus not found: " + corpus)
	}
	fsys := os.DirFS(corpus)
	// Ikemen GO runs from .engine/Ikemen_GO, whose data/ holds the motif.
	roots := []string{".engine/Ikemen_GO/data", ".engine/Ikemen_GO", ".engine/Ikemen_GO/data"}
	for _, def := range []string{".engine/Ikemen_GO/data/fight.def", "lifebars/VHD/fight.def"} {
		data, err := os.ReadFile(filepath.Join(corpus, def))
		if err != nil {
			t.Fatal(err)
		}
		lb, _ := Parse(string(data))
		res, errs := LoadFiles(fsys, def, lb.Files, roots...)
		if len(errs) != 0 {
			t.Errorf("%s: errors = %+v", def, errs)
		}
		for number, font := range res.Fonts {
			if font.V1 == nil && (font.V2 == nil || len(font.V2.Banks) == 0) {
				t.Errorf("%s: font%d has no glyphs: %+v", def, number, font)
			}
		}
		if res.Sprites.Path == "" || len(res.Fonts) != len(lb.Files.Fonts) {
			t.Errorf("%s: Sprites = %q, %d of %d fonts", def, res.Sprites.Path, len(res.Fonts), len(lb.Files.Fonts))
		}
	}
}

func TestLoadFiles_NamesTheFontFileWhenAV2FontWithoutSpritesFails(t *testing.T) {
	// A bitmap font would need its sprites; a truetype one never fails to parse
	// today, so the name chosen on failure is checked through the helper.
	if got := v2FailureName("t.def", "", false); got != "t.def" {
		t.Errorf("name = %q, want the font file", got)
	}
	if got := v2FailureName("b.def", "b.sff", true); got != "b.sff" {
		t.Errorf("name = %q, want the sprite file", got)
	}
}

// Ikemen GO finds font/default-3x5.def, default-3x5-bold.def and debug.def in its
// own folder (LoadFile searches "" and data/ after the lifebar's folders), so a
// lifebar naming one of them is not missing a file: it is told apart from a
// font absent from the folder, and no error is reported.
func TestLoadFiles_AFontTheGameShipsIsNotAMissingFile(t *testing.T) {
	fsys := fstest.MapFS{"lb/fight.def": {Data: []byte("")}}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{
		1: {File: "font/default-3x5-bold.def"},
		2: {File: "Default-3x5.def"},
		3: {File: "font/debug.def"},
		4: {File: "font/mine.def"},
	}})
	if got := onlyError(t, errs); got.Key != "font4" {
		t.Errorf("error = %+v, want only the font the game does not have", got)
	}
	for number, want := range map[int]string{1: "default-3x5-bold.def", 2: "default-3x5.def", 3: "debug.def"} {
		if got := res.Fonts[number].Engine; got != want {
			t.Errorf("font%d engine = %q, want %q", number, got, want)
		}
	}
	if _, ok := res.Fonts[4]; ok {
		t.Error("font4 is loaded, want it left out")
	}
}

// A copy of the font in the lifebar's folder is the one the game loads first.
func TestLoadFiles_AFontCopiedBesideTheLifebarWinsOverTheGamesOwn(t *testing.T) {
	fsys := fstest.MapFS{
		"lb/font/default-3x5.def": {Data: []byte("[FNT v2]\nfntversion = 2,00\n[Def]\nType = truetype\nSize = 0,8\nFile = x.ttf\n")},
	}
	res, errs := LoadFiles(fsys, "lb/fight.def", Files{Fonts: map[int]Font{1: {File: "font/default-3x5.def"}}})
	if res.Fonts[1].Engine != "" || res.Fonts[1].V2 == nil {
		t.Errorf("font1 = %+v (errors %+v), want the copy beside the lifebar", res.Fonts[1], errs)
	}
}
