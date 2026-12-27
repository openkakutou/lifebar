package lifebar

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/fnt"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/snd"
)

// ErrFileNotFound is the cause of a FileError for a file that no searched
// folder holds.
var ErrFileNotFound = errors.New("file not found")

// SpriteFile is a loaded .sff. Path is empty when the key was not set.
type SpriteFile struct {
	Path   string
	Groups []sff.SpriteGroup
}

// SoundFile is a loaded .snd. Path is empty when the key was not set.
type SoundFile struct {
	Path     string
	Document *snd.Document
}

// AnimationFile is a loaded .air. Path is empty when the key was not set.
type AnimationFile struct {
	Path string
	// Animations is keyed by animation number; for a number written twice,
	// the first block is kept, as Lifebar.Animations does.
	Animations map[int]air.Animation
}

// FontFile is a loaded fontN entry. Exactly one of V1 and V2 is set.
type FontFile struct {
	Path   string
	Height int
	// SpritePath is the sprite file of a bitmap v2 font, found as the font's
	// LoadFntSff does; empty for any other font.
	SpritePath string
	// TrueTypePath is the .ttf of a TrueType font, found as the font's LoadFntTtf
	// does; empty for any other font and when no folder holds it. That is no
	// error: Ikemen GO then looks among the fonts of the player's system
	// (util_desktop.go:29-40, v1.0.0), which a file system does not show.
	TrueTypePath string
	// V1 is set for a .fnt file.
	V1 *fnt.Font
	// V2 is set for any other extension, with its sprites for a bitmap font.
	V2 *fnt.FontV2
	// Engine is the file name of one of the fonts Ikemen GO keeps in its own
	// font folder (default-3x5.def, default-3x5-bold.def, debug.def) when the
	// lifebar names it and has no copy: the game finds it, so the file is not
	// missing, but it is not in the file system either. V1, V2 and SpritePath
	// are not set.
	Engine string
}

// engineFonts are the font definitions of Ikemen GO's own font/ folder.
var engineFonts = map[string]bool{
	"default-3x5.def":      true,
	"default-3x5-bold.def": true,
	"debug.def":            true,
}

// engineFontOf is the name of the game's own font a [Files] value names,
// "" for any other: the base name of the value, compared ignoring case, under
// font/ or bare.
func engineFontOf(value string) string {
	name := strings.ToLower(cleanName(value))
	name = strings.TrimPrefix(name, "font/")
	if engineFonts[name] {
		return name
	}
	return ""
}

// Resources is what LoadFiles found. A path is a slash path inside the
// file system given to LoadFiles. FightFx holds the paths of fx1 to fx3
// only: the fightfx .def format is not modelled.
type Resources struct {
	Sprites           SpriteFile
	Sounds            SoundFile
	FightFxSprites    SpriteFile
	FightFxAnimations AnimationFile
	FightFxSounds     SoundFile
	FightFx           [3]string
	Fonts             map[int]FontFile
}

// FileError says why a file [Files] references could not be loaded.
type FileError struct {
	// Key is the [Files] key: "sff", "snd", "fightfx.sff", "fightfx.air",
	// "common.snd", "fx1" to "fx3", or "fontN".
	Key string
	// Name is the value exactly as written in the file.
	Name string
	// Err is ErrFileNotFound, or the read or parse error.
	Err error
	// RefusesLifebar is true when Ikemen GO refuses the whole lifebar for
	// this file: every key but fontN, and the sprite file of a bitmap v2
	// font, whose failure to load panics (LoadFntSff, font.go:454-460). A
	// font file that fails to load is only logged and replaced by an empty
	// font (fightscreen.go:5030-5046).
	RefusesLifebar bool
}

func (e FileError) Error() string {
	return fmt.Sprintf("%s = %q: %v", e.Key, e.Name, e.Err)
}

func (e FileError) Unwrap() error { return e.Err }

// LoadFiles resolves and loads the files files references, as Ikemen GO's
// fight screen loader does (fightscreen.go:4931-5050, commit 54d4148a).
//
// def is the slash path of the fight.def inside fsys: its folder is the
// first place searched. roots are the next folders, in order, each a slash
// path inside fsys ("" or "." is the root of fsys). Ikemen GO searches the
// def's folder, the motif's folder, the working folder and data/
// (fightscreen.go:4931); the caller passes what stands for the last three.
//
// A name is searched in each folder in turn, then under font/ in that
// folder for a font, then as written (SearchFile, common.go:646-757): a
// comment after ";" and the quotes around the name are dropped and "\"
// reads as "/" (LoadFile, common.go:758-776). A name matches ignoring case
// (common.go:555-645), never matches a folder, and never leaves fsys.
// An empty name is skipped (common.go:1093-1100).
//
// A file that is missing or does not parse gives a FileError and is left
// out of the Resources; the others are still loaded. A font in a .fnt file
// is v1, any other is v2 (font.go:176-182). The sprite file of a bitmap v2
// font is searched in the font .def's folder, then in roots, under font/
// (LoadFntSff, font.go:455); the lifebar's own folder is not searched. A
// missing or unparseable sprite file is a FileError of the font, named by
// the File value written in the font .def, that refuses the lifebar because
// Ikemen GO panics on it (font.go:454-460).
func LoadFiles(fsys fs.FS, def string, files Files, roots ...string) (Resources, []FileError) {
	loader := fileLoader{fsys: fsys, defFolder: path.Dir(def), roots: roots}
	res := Resources{Fonts: map[int]FontFile{}}

	res.Sprites = loader.sprites("sff", files.Sprites)
	res.Sounds = loader.sounds("snd", files.Sounds)
	res.FightFxSprites = loader.sprites("fightfx.sff", files.FightFxSprites)
	res.FightFxAnimations = loader.animations("fightfx.air", files.FightFxAnimations)
	res.FightFxSounds = loader.sounds("common.snd", files.FightFxSounds)
	for i, name := range files.FightFx {
		res.FightFx[i] = loader.pathOnly(fmt.Sprintf("fx%d", i+1), name)
	}

	numbers := make([]int, 0, len(files.Fonts))
	for number := range files.Fonts {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	for _, number := range numbers {
		font, ok := loader.font(number, files.Fonts[number])
		if ok {
			res.Fonts[number] = font
		}
	}
	return res, loader.errs
}

type fileLoader struct {
	fsys      fs.FS
	defFolder string
	roots     []string
	errs      []FileError
}

// folders are the places searched for a file of [Files]: the def's folder,
// then the caller's roots.
func (l *fileLoader) folders() []string {
	return append([]string{l.defFolder}, l.roots...)
}

func (l *fileLoader) fail(key, name string, err error, refuses bool) {
	l.errs = append(l.errs, FileError{Key: key, Name: name, Err: err, RefusesLifebar: refuses})
}

// read finds a file and returns its path and bytes. An empty name gives
// ok false without an error.
func (l *fileLoader) read(key, name, defaultFolder string, refuses bool) (found string, data []byte, ok bool) {
	found, data, ok = l.readFrom(key, name, defaultFolder, l.folders(), refuses)
	return found, data, ok
}

func (l *fileLoader) readFrom(key, name, defaultFolder string, folders []string, refuses bool) (found string, data []byte, ok bool) {
	file := cleanName(name)
	if file == "" {
		return "", nil, false
	}
	found, ok = l.search(file, defaultFolder, folders)
	if !ok {
		l.fail(key, name, ErrFileNotFound, refuses)
		return "", nil, false
	}
	data, err := fs.ReadFile(l.fsys, found)
	if err != nil {
		l.fail(key, name, err, refuses)
		return "", nil, false
	}
	return found, data, true
}

func (l *fileLoader) pathOnly(key, name string) string {
	file := cleanName(name)
	if file == "" {
		return ""
	}
	found, ok := l.search(file, "", l.folders())
	if !ok {
		l.fail(key, name, ErrFileNotFound, true)
		return ""
	}
	return found
}

func (l *fileLoader) sprites(key, name string) SpriteFile {
	found, data, ok := l.read(key, name, "", true)
	if !ok {
		return SpriteFile{}
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		l.fail(key, name, fmt.Errorf("parsing %s: %w", found, err), true)
		return SpriteFile{}
	}
	return SpriteFile{Path: found, Groups: groups}
}

func (l *fileLoader) sounds(key, name string) SoundFile {
	found, data, ok := l.read(key, name, "", true)
	if !ok {
		return SoundFile{}
	}
	document, err := snd.ParseDocument(data)
	if err != nil {
		l.fail(key, name, fmt.Errorf("parsing %s: %w", found, err), true)
		return SoundFile{}
	}
	return SoundFile{Path: found, Document: document}
}

func (l *fileLoader) animations(key, name string) AnimationFile {
	found, data, ok := l.read(key, name, "", true)
	if !ok {
		return AnimationFile{}
	}
	parsed, err := air.Parse(bytes.NewReader(data))
	if err != nil {
		l.fail(key, name, fmt.Errorf("parsing %s: %w", found, err), true)
		return AnimationFile{}
	}
	animations := map[int]air.Animation{}
	for _, animation := range parsed {
		_, taken := animations[animation.Number]
		if !taken {
			animations[animation.Number] = animation
		}
	}
	return AnimationFile{Path: found, Animations: animations}
}

func (l *fileLoader) font(number int, entry Font) (FontFile, bool) {
	key := fmt.Sprintf("font%d", number)
	if engine := engineFontOf(entry.File); engine != "" {
		if _, found := l.search(cleanName(entry.File), "font", l.folders()); !found {
			return FontFile{Path: "font/" + engine, Height: entry.Height, Engine: engine}, true
		}
	}
	found, data, ok := l.read(key, entry.File, "font", false)
	if !ok {
		return FontFile{}, false
	}
	font := FontFile{Path: found, Height: entry.Height}
	if strings.EqualFold(path.Ext(found), ".fnt") {
		v1, err := fnt.Parse(data)
		if err != nil {
			l.fail(key, entry.File, fmt.Errorf("parsing %s: %w", found, err), false)
			return FontFile{}, false
		}
		font.V1 = v1
		return font, true
	}
	spriteName, needed := fnt.V2SpriteFile(data)
	var sprites io.ReaderAt
	if needed {
		var spriteData []byte
		folders := append([]string{path.Dir(found)}, l.roots...)
		font.SpritePath, spriteData, ok = l.readFrom(key, spriteName, "font", folders, true)
		if !ok {
			return FontFile{}, false
		}
		sprites = bytes.NewReader(spriteData)
	}
	v2, err := fnt.ParseV2(data, sprites)
	if err != nil {
		l.fail(key, v2FailureName(entry.File, spriteName, needed), fmt.Errorf("parsing %s: %w", found, err), needed)
		return FontFile{}, false
	}
	font.V2 = v2
	if v2.Type == "truetype" {
		folders := append([]string{path.Dir(found)}, l.roots...)
		font.TrueTypePath, _ = l.search(cleanName(v2.File), "font", folders)
	}
	return font, true
}

// v2FailureName is the name a failed v2 font is reported under: its sprite
// file when it needed one, else the font file as written in [Files].
func v2FailureName(fontFile, spriteFile string, needsSprites bool) string {
	if needsSprites {
		return spriteFile
	}
	return fontFile
}

// cleanName turns a [Files] value into the name searched: trimmed, one pair
// of quotes dropped, the comment removed, "\" read as "/".
func cleanName(name string) string {
	name = strings.TrimSpace(name)
	name = unquote(name)
	before, _, _ := strings.Cut(name, ";")
	name = strings.TrimSpace(before)
	return strings.ReplaceAll(name, `\`, "/")
}

func unquote(name string) string {
	if len(name) < 2 {
		return name
	}
	first, last := name[0], name[len(name)-1]
	if first == last && (first == '"' || first == '\'') {
		return name[1 : len(name)-1]
	}
	return name
}

// search tries file in each folder, then under defaultFolder in that folder
// unless file already starts with it, then as written.
func (l *fileLoader) search(file, defaultFolder string, folders []string) (string, bool) {
	if strings.HasPrefix(file, "/") {
		return "", false
	}
	for _, folder := range folders {
		found, ok := findFile(l.fsys, path.Join(folder, file))
		if ok {
			return found, true
		}
		if defaultFolder == "" || hasFolderPrefix(file, defaultFolder) {
			continue
		}
		found, ok = findFile(l.fsys, path.Join(folder, defaultFolder, file))
		if ok {
			return found, true
		}
	}
	return findFile(l.fsys, path.Clean(file))
}

func hasFolderPrefix(file, folder string) bool {
	prefix := folder + "/"
	return len(file) >= len(prefix) && strings.EqualFold(file[:len(prefix)], prefix)
}

// findFile returns the path of the file p names in fsys, matching each
// component exactly or else ignoring case. A folder never matches.
func findFile(fsys fs.FS, p string) (string, bool) {
	if !fs.ValidPath(p) {
		return "", false
	}
	info, err := fs.Stat(fsys, p)
	if err == nil && !info.IsDir() {
		return p, true
	}
	parts := strings.Split(p, "/")
	current := "."
	for i, part := range parts {
		wantFolder := i < len(parts)-1
		name, ok := matchEntry(fsys, current, part, wantFolder)
		if !ok {
			return "", false
		}
		current = path.Join(current, name)
	}
	return current, true
}

// matchEntry names the entry of dir called name, exactly or else ignoring
// case, that is a folder when wantFolder is true and a file otherwise.
func matchEntry(fsys fs.FS, dir, name string, wantFolder bool) (string, bool) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return "", false
	}
	folded := ""
	for _, entry := range entries {
		if entry.IsDir() != wantFolder {
			continue
		}
		if entry.Name() == name {
			return name, true
		}
		if folded == "" && strings.EqualFold(entry.Name(), name) {
			folded = entry.Name()
		}
	}
	return folded, folded != ""
}
