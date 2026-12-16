package lifebar

import (
	"reflect"
	"testing"
)

func TestReadDocument_ListsSectionsAndEntriesAsWritten(t *testing.T) {
	src := "; header comment\n[Info]\nName = \"x\" ; why\nAuthor=me\n\n[Lifebar Foo]\nPos = 1, 2\n"
	want := Document{Sections: []DocumentSection{
		{Name: "Info", Line: 2, Entries: []DocumentEntry{
			{Key: "Name", Value: `"x"`, Line: 3},
			{Key: "Author", Value: "me", Line: 4},
		}},
		{Name: "Lifebar Foo", Line: 6, Entries: []DocumentEntry{
			{Key: "Pos", Value: "1, 2", Line: 7},
		}},
	}}
	if got := ReadDocument(src); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadDocument_ListsEveryLineOfADuplicateKey(t *testing.T) {
	got := ReadDocument("[A]\nk = 1\nk = 2\n")
	want := []DocumentEntry{{Key: "k", Value: "1", Line: 2}, {Key: "k", Value: "2", Line: 3}}
	if !reflect.DeepEqual(got.Sections[0].Entries, want) {
		t.Errorf("got %+v, want %+v", got.Sections[0].Entries, want)
	}
}

func TestReadDocument_ReadsAKeyWithoutEqualsAsEmpty(t *testing.T) {
	got := ReadDocument("[A]\nfoo bar\nlonely\n")
	want := []DocumentEntry{{Key: "foo", Value: "", Line: 2}}
	if !reflect.DeepEqual(got.Sections[0].Entries, want) {
		t.Errorf("got %+v, want %+v", got.Sections[0].Entries, want)
	}
}

func TestReadDocument_LeavesOutLinesOutsideASection(t *testing.T) {
	src := "stray = 1\n[A]\na = 1\n[broken\nb = 2\n[C]\nc = 3\n"
	want := Document{Sections: []DocumentSection{
		{Name: "A", Line: 2, Entries: []DocumentEntry{{Key: "a", Value: "1", Line: 3}}},
		{Name: "C", Line: 6, Entries: []DocumentEntry{{Key: "c", Value: "3", Line: 7}}},
	}}
	if got := ReadDocument(src); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadDocument_IgnoresBOMAndCarriageReturns(t *testing.T) {
	got := ReadDocument("\xef\xbb\xbf[A]\r\na = 1\r\n")
	want := Document{Sections: []DocumentSection{
		{Name: "A", Line: 1, Entries: []DocumentEntry{{Key: "a", Value: "1", Line: 2}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadDocument_ReturnsNoSectionsForEmptyText(t *testing.T) {
	if got := ReadDocument(""); len(got.Sections) != 0 {
		t.Errorf("got %+v, want no sections", got)
	}
}
