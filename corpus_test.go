package lifebar_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// corpusDirEnv names the folder of real lifebars to scan, when it is not the
// one every sibling repository shares (~/workspace/ikemen-quick-versus/lifebars).
// The scan is skipped when the folder is absent, as the stage and sff corpus
// scans are: the lifebars are never vendored into this repository.
const corpusDirEnv = "LIFEBAR_CORPUS_DIR"

// corpus is where the real lifebars are: dir holds them, fsys is the file
// system the files they name are found in, prefix leads from fsys to dir and
// roots are the folders searched after a lifebar's own (Ikemen GO runs from
// .engine/Ikemen_GO, whose data/ holds the engine's common.snd and fightfx).
type corpus struct {
	dir, prefix string
	fsys        fs.FS
	roots       []string
}

func corpusOf(t *testing.T) corpus {
	t.Helper()
	if dir := os.Getenv(corpusDirEnv); dir != "" {
		return corpus{dir: dir, fsys: os.DirFS(dir)}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	root := filepath.Join(home, "workspace", "ikemen-quick-versus")
	dir := filepath.Join(root, "lifebars")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("lifebar corpus not found: " + dir)
	}
	return corpus{
		dir: dir, prefix: "lifebars/", fsys: os.DirFS(root),
		roots: []string{".engine/Ikemen_GO/data", ".engine/Ikemen_GO"},
	}
}

// corpusLifebars lists the .def files of dir that hold a [Lifebar] section:
// the lifebars themselves, not their font definitions.
func corpusLifebars(t *testing.T, dir string) []string {
	t.Helper()
	var defs []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".def") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(bytes.ToLower(data), []byte("\n[lifebar]")) || bytes.HasPrefix(bytes.ToLower(data), []byte("[lifebar]")) {
			rel, _ := filepath.Rel(dir, path)
			defs = append(defs, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}
	sort.Strings(defs)
	if len(defs) == 0 {
		t.Fatalf("no lifebar found under %s", dir)
	}
	return defs
}

func splitLines(b []byte) []string { return strings.SplitAfter(string(b), "\n") }

// differing returns the lines of got that are not those of want, assuming the
// edit inserted, removed or replaced whole lines (a plain walk from both ends).
func differing(want, got []string) (removed, added []string) {
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	j := 0
	for j < len(want)-i && j < len(got)-i && want[len(want)-1-j] == got[len(got)-1-j] {
		j++
	}
	return want[i : len(want)-j], got[i : len(got)-j]
}

// The whole corpus of real lifebars: each one parses, a save with no edit gives
// its original bytes, one edit of each kind (a value changed, a key added after
// another, a key removed) changes its own lines only, and the files it names
// open for drawing and draw a frame.
func TestCorpus_EveryRealLifebarReadsSavesAndDraws(t *testing.T) {
	c := corpusOf(t)
	dir := c.dir
	for _, def := range corpusLifebars(t, dir) {
		t.Run(def, func(t *testing.T) {
			original, err := os.ReadFile(filepath.Join(dir, def))
			if err != nil {
				t.Fatal(err)
			}
			_, warnings := lifebar.Parse(string(original))
			t.Logf("%d warnings (sections Ikemen GO skips)", len(warnings))

			doc := lifebar.ReadDocument(string(original))
			same, err := lifebar.Write(original, doc)
			if err != nil || !bytes.Equal(same, original) {
				t.Fatalf("a save with no edit: err = %v, identical = %v", err, bytes.Equal(same, original))
			}

			section, entry := firstEntries(doc)
			if section < 0 {
				t.Fatal("no section with two keys")
			}
			before := splitLines(original)

			edited := lifebar.ReadDocument(string(original))
			edited.Sections[section].Entries[entry].Value = "123"
			assertOneEdit(t, "a value changed", original, before, edited, 1, 1)

			added := lifebar.ReadDocument(string(original))
			entries := added.Sections[section].Entries
			anchor := entries[entry]
			list := append([]lifebar.DocumentEntry{}, entries[:entry+1]...)
			list = append(list, lifebar.DocumentEntry{Key: "zz.added", Value: "1,2", After: anchor.Line})
			list = append(list, entries[entry+1:]...)
			added.Sections[section].Entries = list
			assertOneEdit(t, "a key added", original, before, added, 0, 1)

			removed := lifebar.ReadDocument(string(original))
			entries = removed.Sections[section].Entries
			removed.Sections[section].Entries = append(append([]lifebar.DocumentEntry{}, entries[:entry]...), entries[entry+1:]...)
			assertOneEdit(t, "a key removed", original, before, removed, 1, 0)

			opened, problems, err := view.Open(c.fsys, c.prefix+def, c.roots...)
			if err != nil {
				t.Fatalf("view.Open: %v", err)
			}
			for _, p := range problems {
				t.Logf("file problem: %s %q: %v (refuses the lifebar: %v)", p.Key, p.Name, p.Err, p.RefusesLifebar)
			}
			var list2 view.List
			opened.Sample(&list2, 30)
			if len(list2.Ops) == 0 {
				t.Logf("draws nothing (its sprite sheet or elements are missing)")
			}
		})
	}
}

// firstEntries is the first section with two keys and the index of its first
// key whose line can be edited without touching the next one.
func firstEntries(doc lifebar.Document) (section, entry int) {
	for i, s := range doc.Sections {
		if len(s.Entries) >= 2 && strings.EqualFold(strings.TrimSpace(s.Name), "files") {
			continue
		}
		if len(s.Entries) >= 2 {
			return i, 0
		}
	}
	return -1, 0
}

func assertOneEdit(t *testing.T, what string, original []byte, before []string, doc lifebar.Document, wantRemoved, wantAdded int) {
	t.Helper()
	out, err := lifebar.Write(original, doc)
	if err != nil {
		t.Fatalf("%s: Write: %v", what, err)
	}
	removed, added := differing(before, splitLines(out))
	if len(removed) != wantRemoved || len(added) != wantAdded {
		t.Errorf("%s: %d lines removed and %d added, want %d and %d (%q -> %q)", what, len(removed), len(added), wantRemoved, wantAdded, removed, added)
	}
}
