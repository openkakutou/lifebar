package lifebar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeText(t *testing.T, original string, doc Document) string {
	t.Helper()
	out, err := Write([]byte(original), doc)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return string(out)
}

func checkWritten(t *testing.T, original string, doc Document, want string) {
	t.Helper()
	if got := writeText(t, original, doc); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// entryNamed returns the first entry with key in the sections named name.
func entryNamed(t *testing.T, doc Document, name, key string) *DocumentEntry {
	t.Helper()
	for i, s := range doc.Sections {
		if s.Name != name {
			continue
		}
		for j, e := range s.Entries {
			if e.Key == key {
				return &doc.Sections[i].Entries[j]
			}
		}
	}
	t.Fatalf("no entry %s in section %s", key, name)
	return nil
}

func TestWrite_KeepsEveryFixtureByteIdenticalAndReadingTheSame(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "*.def"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			src := string(data)
			// Through JSON, as the WASM glue does: invalid UTF-8 bytes of
			// old fixtures become U+FFFD on the way.
			var doc Document
			if err := json.Unmarshal(mustJSON(t, ReadDocument(src)), &doc); err != nil {
				t.Fatal(err)
			}
			out, err := Write(data, doc)
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			if string(out) != src {
				t.Errorf("output differs from the fixture")
			}
			wantLifebar, wantWarnings := Parse(src)
			gotLifebar, gotWarnings := Parse(string(out))
			if !reflect.DeepEqual(gotLifebar, wantLifebar) || !reflect.DeepEqual(gotWarnings, wantWarnings) {
				t.Errorf("the output reads differently from the fixture")
			}
		})
	}
}

// An edit elsewhere leaves the lines of the actions alone: the Interpolate
// lines, their spelling and the frames' scale and angle.
func TestWrite_KeepsTheLinesOfTheActionsWhenAKeyChanges(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "interpolated-actions.def"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	doc := ReadDocument(src)
	entryNamed(t, doc, "Info", "localcoord").Value = "640,480"

	checkWritten(t, src, doc, strings.Replace(src, "1280,720", "640,480", 1))
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestWrite_KeepsInvalidUTF8ValueOfAnUneditedLineThroughJSON(t *testing.T) {
	original := "[Info]\nname = \x82\xa0\x82\xa2 ; sjis\nauthor = a\n"
	var doc Document
	if err := json.Unmarshal(mustJSON(t, ReadDocument(original)), &doc); err != nil {
		t.Fatal(err)
	}
	entryNamed(t, doc, "Info", "author").Value = "b"
	checkWritten(t, original, doc, "[Info]\nname = \x82\xa0\x82\xa2 ; sjis\nauthor = b\n")
}

func TestWrite_KeepsCommentOnChangedLine(t *testing.T) {
	original := "[Info]\nname = a   ; the name\nother = 1\n"
	doc := ReadDocument(original)
	entryNamed(t, doc, "Info", "name").Value = "longer value"
	checkWritten(t, original, doc, "[Info]\nname = longer value   ; the name\nother = 1\n")
}

func TestWrite_KeepsKeySpellingAndSpacingOnChangedLine(t *testing.T) {
	original := "[Info]\n  Name=a\nx =  b \n"
	doc := ReadDocument(original)
	entryNamed(t, doc, "Info", "Name").Value = "z"
	entryNamed(t, doc, "Info", "x").Value = "y"
	checkWritten(t, original, doc, "[Info]\n  Name=z\nx =  y \n")
}

func TestWrite_FillsAnEmptyValue(t *testing.T) {
	original := "[Info]\nname =   ; c\nother=\n"
	doc := ReadDocument(original)
	entryNamed(t, doc, "Info", "name").Value = "v"
	entryNamed(t, doc, "Info", "other").Value = "w"
	checkWritten(t, original, doc, "[Info]\nname =   v; c\nother=w\n")
}

func TestWrite_AddsEqualsToAKeyLineWithoutOne(t *testing.T) {
	original := "[A]\nfoo bar ; c\nnext = 1\n"
	doc := ReadDocument(original)
	entryNamed(t, doc, "A", "foo").Value = "v"
	checkWritten(t, original, doc, "[A]\nfoo = v ; c\nnext = 1\n")
}

func TestWrite_EditsOnlyTheRequestedLineOfADuplicateKey(t *testing.T) {
	original := "[A]\nk = 1\nk = 2\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries[1].Value = "9"
	checkWritten(t, original, doc, "[A]\nk = 1\nk = 9\n")
}

func TestWrite_InsertsANewEntryAfterTheLastKeyLineOfItsSection(t *testing.T) {
	original := "[A]\na = 1\n; note\n\n[B]\nb = 2\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = append(doc.Sections[0].Entries,
		DocumentEntry{Key: "n1", Value: "x"}, DocumentEntry{Key: "n2", Value: "y"})
	checkWritten(t, original, doc, "[A]\na = 1\nn1 = x\nn2 = y\n; note\n\n[B]\nb = 2\n")
}

func TestWrite_InsertsAnEntryInASectionWithoutKeysAfterItsHeader(t *testing.T) {
	original := "[A]\n; only a comment\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = []DocumentEntry{{Key: "k", Value: "v"}}
	checkWritten(t, original, doc, "[A]\nk = v\n; only a comment\n")
}

func TestWrite_RemovesTheLineOfAMissingEntry(t *testing.T) {
	original := "[A]\na = 1 ; one\nb = 2\nc = 3\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = []DocumentEntry{doc.Sections[0].Entries[0], doc.Sections[0].Entries[2]}
	checkWritten(t, original, doc, "[A]\na = 1 ; one\nc = 3\n")
}

func TestWrite_AppendsANewSectionAfterABlankLine(t *testing.T) {
	original := "[A]\na = 1\n"
	doc := ReadDocument(original)
	doc.Sections = append(doc.Sections, DocumentSection{Name: "New", Entries: []DocumentEntry{{Key: "k", Value: "v"}}})
	checkWritten(t, original, doc, "[A]\na = 1\n\n[New]\nk = v\n")
}

func TestWrite_RemovesAMissingSectionUpToTheNextHeader(t *testing.T) {
	original := "[A]\na = 1\n\n; about B\n[B]\nb = 2\n\n[C]\nc = 3\n"
	doc := ReadDocument(original)
	doc.Sections = []DocumentSection{doc.Sections[0], doc.Sections[2]}
	checkWritten(t, original, doc, "[A]\na = 1\n\n; about B\n[C]\nc = 3\n")
}

func TestWrite_BuildsTextFromScratchForAnEmptyOriginal(t *testing.T) {
	doc := Document{Sections: []DocumentSection{
		{Name: "Info", Entries: []DocumentEntry{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}},
		{Name: "Lifebar", Entries: []DocumentEntry{{Key: "c", Value: "3"}}},
	}}
	checkWritten(t, "", doc, "[Info]\na = 1\nb = 2\n\n[Lifebar]\nc = 3\n")
}

func TestWrite_ReturnsNothingForAnEmptyDocumentAndOriginal(t *testing.T) {
	checkWritten(t, "", Document{}, "")
}

func TestWrite_KeepsCRLFAndUsesItForNewLines(t *testing.T) {
	original := "[A]\r\na = 1 ; c\r\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries[0].Value = "2"
	doc.Sections[0].Entries = append(doc.Sections[0].Entries, DocumentEntry{Key: "b", Value: "3"})
	doc.Sections = append(doc.Sections, DocumentSection{Name: "N", Entries: []DocumentEntry{{Key: "k", Value: "v"}}})
	checkWritten(t, original, doc, "[A]\r\na = 2 ; c\r\nb = 3\r\n\r\n[N]\r\nk = v\r\n")
}

func TestWrite_KeepsAMissingFinalNewline(t *testing.T) {
	original := "[A]\na = 1"
	checkWritten(t, original, ReadDocument(original), original)

	doc := ReadDocument(original)
	doc.Sections[0].Entries = append(doc.Sections[0].Entries, DocumentEntry{Key: "b", Value: "2"})
	checkWritten(t, original, doc, "[A]\na = 1\nb = 2")
}

func TestWrite_KeepsTheBOM(t *testing.T) {
	original := "\xef\xbb\xbf[A]\na = 1\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries[0].Value = "2"
	checkWritten(t, original, doc, "\xef\xbb\xbf[A]\na = 2\n")
}

func TestWrite_KeepsAFileStartingWithTwoBOMsAsIkemenGOReadsIt(t *testing.T) {
	original := "\xef\xbb\xbf\xef\xbb\xbf[Lifebar]\nfoo = 1\n[Files]\nsff = a.sff\n"
	checkWritten(t, original, ReadDocument(original), original)
	lifebarBefore, _ := Parse(original)
	out := writeText(t, original, ReadDocument(original))
	lifebarAfter, _ := Parse(out)
	if !reflect.DeepEqual(lifebarBefore, lifebarAfter) {
		t.Errorf("Parse changed: before %+v, after %+v", lifebarBefore, lifebarAfter)
	}
}

func TestWrite_RemovesTheLastEntryAndInsertsANewOneInTheSameSection(t *testing.T) {
	original := "[A]\na = 1\nb = 2\n; note\n[B]\nc = 3\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = []DocumentEntry{doc.Sections[0].Entries[0], {Key: "n", Value: "x"}}
	checkWritten(t, original, doc, "[A]\na = 1\nn = x\n; note\n[B]\nc = 3\n")
}

func TestWrite_KeepsLinesOutsideAnySection(t *testing.T) {
	original := "stray = 1\n[A]\na = 1\n[broken\nb = 2\n[C]\nc = 3\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries[0].Value = "9"
	doc.Sections = doc.Sections[:1]
	checkWritten(t, original, doc, "stray = 1\n[A]\na = 9\n[broken\nb = 2\n")
}

func TestWrite_RefusesAnEditThatWouldNotReadBack(t *testing.T) {
	cases := map[string]func(doc *Document){
		"value with a semicolon":  func(d *Document) { d.Sections[0].Entries[0].Value = "a ; b" },
		"value with a line break": func(d *Document) { d.Sections[0].Entries[0].Value = "a\nb = 1" },
		"value with edge space":   func(d *Document) { d.Sections[0].Entries[0].Value = " a" },
		"key with equals": func(d *Document) {
			d.Sections[0].Entries = append(d.Sections[0].Entries, DocumentEntry{Key: "a=b", Value: "1"})
		},
		"key with space": func(d *Document) {
			d.Sections[0].Entries = append(d.Sections[0].Entries, DocumentEntry{Key: "a b", Value: "1"})
		},
		"empty key":                 func(d *Document) { d.Sections[0].Entries = append(d.Sections[0].Entries, DocumentEntry{Value: "1"}) },
		"section name with bracket": func(d *Document) { d.Sections = append(d.Sections, DocumentSection{Name: "A]B"}) },
		"section name with newline": func(d *Document) { d.Sections = append(d.Sections, DocumentSection{Name: "A\nb"}) },
		"empty section name":        func(d *Document) { d.Sections = append(d.Sections, DocumentSection{Name: ""}) },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			original := "[A]\na = 1\n"
			doc := ReadDocument(original)
			edit(&doc)
			if _, err := Write([]byte(original), doc); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestWrite_NamesTheOffendingKeyInTheError(t *testing.T) {
	original := "[Info]\nname = a\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries[0].Value = "a;b"
	_, err := Write([]byte(original), doc)
	if err == nil || !strings.Contains(err.Error(), `"Info"`) || !strings.Contains(err.Error(), `"name"`) {
		t.Errorf("error %v does not name section Info and key name", err)
	}
}

func TestWrite_RefusesALineNumberThatIsNotAKeyLineOfTheOriginal(t *testing.T) {
	original := "[A]\na = 1\n"
	cases := map[string]func(d *Document){
		"entry line beyond the file": func(d *Document) { d.Sections[0].Entries[0].Line = 9 },
		"entry line of the header":   func(d *Document) { d.Sections[0].Entries[0].Line = 1 },
		"entry with another key":     func(d *Document) { d.Sections[0].Entries[0].Key = "z" },
		"section line not a header":  func(d *Document) { d.Sections[0].Line = 2 },
		"section with another name":  func(d *Document) { d.Sections[0].Name = "Z" },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			doc := ReadDocument(original)
			edit(&doc)
			if _, err := Write([]byte(original), doc); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestWrite_RefusesReorderedEntriesAndSections(t *testing.T) {
	original := "[A]\na = 1\nb = 2\n\n[B]\nc = 3\n"
	entries := ReadDocument(original)
	e := entries.Sections[0].Entries
	e[0], e[1] = e[1], e[0]
	if _, err := Write([]byte(original), entries); err == nil {
		t.Error("reordered entries: want an error")
	}
	sections := ReadDocument(original)
	s := sections.Sections
	s[0], s[1] = s[1], s[0]
	if _, err := Write([]byte(original), sections); err == nil {
		t.Error("reordered sections: want an error")
	}
}

func TestWrite_RefusesANewEntryPlacedBeforeAnOriginalOne(t *testing.T) {
	original := "[A]\na = 1\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = []DocumentEntry{{Key: "n", Value: "0"}, doc.Sections[0].Entries[0]}
	if _, err := Write([]byte(original), doc); err == nil {
		t.Error("want an error")
	}
}

func TestWrite_InsertsANewEntryAfterTheEntryItNames(t *testing.T) {
	original := "[A]\na = 1\n; about b\nb = 2 ; kept\n\nc = 3\n[B]\nb = 9\n"
	doc := ReadDocument(original)
	entries := doc.Sections[0].Entries
	doc.Sections[0].Entries = []DocumentEntry{
		entries[0],
		{Key: "n", Value: "x", After: entries[0].Line},
		entries[1],
		entries[2],
	}
	checkWritten(t, original, doc, "[A]\na = 1\nn = x\n; about b\nb = 2 ; kept\n\nc = 3\n[B]\nb = 9\n")
}

func TestWrite_KeepsTheOrderOfSeveralNewEntriesAfterTheSameEntry(t *testing.T) {
	original := "[A]\na = 1\nb = 2\n"
	doc := ReadDocument(original)
	entries := doc.Sections[0].Entries
	doc.Sections[0].Entries = []DocumentEntry{
		entries[0],
		{Key: "n1", Value: "x", After: entries[0].Line},
		{Key: "n2", Value: "y", After: entries[0].Line},
		entries[1],
	}
	checkWritten(t, original, doc, "[A]\na = 1\nn1 = x\nn2 = y\nb = 2\n")
}

func TestWrite_PlacesANewEntryAfterTheLastOneWhenItNamesIt(t *testing.T) {
	original := "[A]\na = 1\n; note\n"
	doc := ReadDocument(original)
	doc.Sections[0].Entries = append(doc.Sections[0].Entries,
		DocumentEntry{Key: "n", Value: "x", After: doc.Sections[0].Entries[0].Line})
	checkWritten(t, original, doc, "[A]\na = 1\nn = x\n; note\n")
}

func TestWrite_PutsANewEntryThatNamesNoneAfterTheLastKeyLineAsBefore(t *testing.T) {
	original := "[A]\na = 1\nb = 2\n"
	doc := ReadDocument(original)
	entries := doc.Sections[0].Entries
	doc.Sections[0].Entries = []DocumentEntry{entries[0], entries[1], {Key: "n", Value: "x"}}
	checkWritten(t, original, doc, "[A]\na = 1\nb = 2\nn = x\n")
}

func TestWrite_RefusesAnEntryThatFollowsALineThatIsNotAKeyLineOfItsSection(t *testing.T) {
	original := "[A]\na = 1\n; note\n[B]\nb = 2\n"
	doc := ReadDocument(original)
	entries := doc.Sections[0].Entries
	for _, after := range []int{3, 5, 99} {
		doc.Sections[0].Entries = []DocumentEntry{entries[0], {Key: "n", Value: "x", After: after}}
		if _, err := Write([]byte(original), doc); err == nil {
			t.Errorf("after line %d: want an error", after)
		}
	}
}

func TestDocumentEntry_ReadsAfterFromJSONAndLeavesItOutWhenZero(t *testing.T) {
	var e DocumentEntry
	if err := json.Unmarshal([]byte(`{"key":"k","value":"v","line":0,"after":4}`), &e); err != nil || e.After != 4 {
		t.Fatalf("got %+v, %v", e, err)
	}
	out, _ := json.Marshal(DocumentEntry{Key: "k", Value: "v", Line: 2})
	if strings.Contains(string(out), "after") {
		t.Errorf("a read entry carries no after: %s", out)
	}
}

// An action to add is a section whose frames are lines of their own, not "key =
// value" ones: Lines are written as they are after its keys, and read back as
// the frames Ikemen GO reads.
func TestWrite_AppendsASectionWithItsFreeLines(t *testing.T) {
	doc := Document{Sections: []DocumentSection{
		{Name: "Info", Line: 1, Entries: []DocumentEntry{{Key: "localcoord", Value: "320, 240", Line: 2}}},
		{Name: "Begin Action 7", Entries: []DocumentEntry{}, Lines: []string{"1,0, 0,0, 4", "2,0, 0,0, -1"}},
	}}
	got := writeText(t, "[Info]\nlocalcoord = 320, 240\n", doc)
	want := "[Info]\nlocalcoord = 320, 240\n\n[Begin Action 7]\n1,0, 0,0, 4\n2,0, 0,0, -1\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	lb, _ := Parse(got)
	if a := lb.Animations[7]; len(a.Frames) != 2 || a.Frames[0].Time != 4 || a.Frames[1].Time != -1 {
		t.Errorf("action 7 = %+v, want its two frames read back", a)
	}
}

func TestWrite_RefusesAFreeLineThatWouldBeAnotherThing(t *testing.T) {
	for _, line := range []string{"[Round]", "1,0, 0,0, 4\n[Round]", "1,0, 0,0, 4\r"} {
		doc := Document{Sections: []DocumentSection{{Name: "Begin Action 7", Lines: []string{line}}}}
		if _, err := Write(nil, doc); err == nil {
			t.Errorf("line %q accepted, want it refused", line)
		}
	}
	kept := Document{Sections: []DocumentSection{{Name: "Info", Line: 1, Lines: []string{"1,0, 0,0, 4"}}}}
	if _, err := Write([]byte("[Info]\n"), kept); err == nil {
		t.Error("free lines on a section of the original accepted, want them refused")
	}
}
