package lifebar

// Document is the generic text view of a fight.def: its sections and the
// "key = value" lines in each, as written. It is what Write takes to save an
// edited lifebar. Lines outside any section are not in it.
type Document struct {
	Sections []DocumentSection `json:"sections"`
}

// DocumentSection is one "[Name]" header and its key lines.
type DocumentSection struct {
	// Name is the text between the brackets, as written.
	Name string `json:"name"`
	// Line is the 1-based line of the header; 0 marks a section to add.
	Line    int             `json:"line"`
	Entries []DocumentEntry `json:"entries"`
	// Lines are lines of a section to add that are no "key = value": the
	// frames of an action (`1,0, 0,0, 4`), written as they are after the
	// entries. ReadDocument leaves it empty (a frame it reads is an entry whose
	// key is its text up to the first space); a section of the original takes
	// none.
	Lines []string `json:"lines,omitempty"`
}

// DocumentEntry is one key line. A repeated key is one entry per line.
type DocumentEntry struct {
	// Key is the key as written.
	Key string `json:"key"`
	// Value is what follows "=" without the comment, trimmed, as Ikemen GO
	// reads it.
	Value string `json:"value"`
	// Line is the 1-based line of the entry; 0 marks an entry to add.
	Line int `json:"line"`
	// After, on an entry to add, is the line of the entry of the original it
	// is written after (comments and blank lines after that entry stay after
	// the new line); 0 puts it after the last key line of its section. A
	// host keeps the entry in Entries right after the one it names, as the
	// file will read. ReadDocument leaves it 0.
	After int `json:"after,omitempty"`
}

// ReadDocument lists the sections of src and one entry per key line, with the
// same rules as Parse: Ikemen GO's header and key reading (see tokenize).
func ReadDocument(src string) Document {
	return documentOf(tokenize(src))
}

func documentOf(sections []iniSection) Document {
	doc := Document{Sections: make([]DocumentSection, len(sections))}
	for i, s := range sections {
		doc.Sections[i] = DocumentSection{Name: s.inner, Line: s.line, Entries: entriesOf(s)}
	}
	return doc
}

func entriesOf(s iniSection) []DocumentEntry {
	entries := []DocumentEntry{}
	for i, line := range s.lines[1:] {
		key, value, ok := keyLine(line)
		if ok {
			entries = append(entries, DocumentEntry{Key: key, Value: value, Line: s.line + 1 + i})
		}
	}
	return entries
}
