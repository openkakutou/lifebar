package lifebar

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Write returns original with the changes doc holds, keeping every other
// byte: comments, spacing, key order, unknown keys, line endings and the
// BOM. original is the file doc was read from with ReadDocument, or empty.
//
//   - An entry whose value differs has its value replaced on its line; a key
//     line without "=" gets " = value" after the key.
//   - An entry without a line is inserted after the key line named by its
//     After, else after the last key line of its section (after the header
//     when it has none), in document order.
//   - A section without a line is appended after a blank line.
//   - An entry or section of original that doc lacks is removed; a section
//     goes with every line up to the next line starting with "[".
//
// Moving entries or sections is not supported. Write reads its output back
// and returns an error naming the section and key unless that gives doc
// again, so an edit Ikemen GO would read differently (a value with ";" or a
// line break, a key with "=" or a space, ...) is refused.
//
// A value counts as unchanged when it equals the original one after the
// invalid UTF-8 of the original became U+FFFD, as JSON makes it.
func Write(original []byte, doc Document) ([]byte, error) {
	// tokenize and ReadDocument cut one BOM from the text: Write tokenizes the
	// same text, and cuts its own BOM only to put it back on the output.
	sections := tokenize(string(original))
	src, hadBOM := strings.CutPrefix(string(original), bom)
	lines := strings.SplitAfter(src, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	p := plan{lines: lines, replaced: map[int]string{}, removed: map[int]bool{}, inserted: map[int][]DocumentEntry{}}
	if err := p.reconcile(sections, doc); err != nil {
		return nil, err
	}
	text := p.render(lineEnding(src))
	if src != "" && !strings.HasSuffix(src, "\n") {
		text = strings.TrimSuffix(text, lineEnding(src))
	}
	if hadBOM {
		text = bom + text
	}
	if err := checkReadBack(doc, ReadDocument(text)); err != nil {
		return nil, err
	}
	return []byte(text), nil
}

// plan is what changes in the lines of the original, by 1-based line number.
type plan struct {
	lines    []string // with their line endings
	replaced map[int]string
	removed  map[int]bool
	inserted map[int][]DocumentEntry // after the line
	appended []DocumentSection
}

func (p *plan) reconcile(sections []iniSection, doc Document) error {
	kept := make([]bool, len(sections))
	previous := -1
	for _, want := range doc.Sections {
		if want.Line == 0 {
			if err := checkFreeLines(want); err != nil {
				return err
			}
			p.appended = append(p.appended, want)
			continue
		}
		if len(want.Lines) > 0 {
			return fmt.Errorf("section %q: free lines are only written for a section to add", want.Name)
		}
		i := slices.IndexFunc(sections, func(s iniSection) bool { return s.line == want.Line })
		if i < 0 || !sameText(sections[i].inner, want.Name) {
			return fmt.Errorf("section %q: line %d is not its header in the original", want.Name, want.Line)
		}
		if i <= previous {
			return fmt.Errorf("section %q: moving sections is not supported", want.Name)
		}
		previous = i
		kept[i] = true
		if err := p.reconcileEntries(sections[i], want); err != nil {
			return err
		}
	}
	for i, s := range sections {
		if !kept[i] {
			p.removeLines(s.line, s.line+len(s.lines)-1)
		}
	}
	return nil
}

func (p *plan) reconcileEntries(s iniSection, want DocumentSection) error {
	original := entriesOf(s)
	kept := make([]bool, len(original))
	previous := -1
	anchor := s.line
	if len(original) > 0 {
		anchor = original[len(original)-1].Line
	}
	for _, e := range want.Entries {
		if e.Line == 0 {
			at := anchor
			if e.After != 0 {
				if !slices.ContainsFunc(original, func(o DocumentEntry) bool { return o.Line == e.After }) {
					return fmt.Errorf("section %q key %q: line %d is not a key line of the section in the original", want.Name, e.Key, e.After)
				}
				at = e.After
			}
			p.inserted[at] = append(p.inserted[at], e)
			continue
		}
		i := slices.IndexFunc(original, func(o DocumentEntry) bool { return o.Line == e.Line })
		if i < 0 || !sameText(original[i].Key, e.Key) {
			return fmt.Errorf("section %q key %q: line %d is not its key line in the original", want.Name, e.Key, e.Line)
		}
		if i <= previous {
			return fmt.Errorf("section %q key %q: moving entries is not supported", want.Name, e.Key)
		}
		previous = i
		kept[i] = true
		if !sameText(original[i].Value, e.Value) {
			p.replaced[e.Line] = rewriteValue(p.lines[e.Line-1], e.Value)
		}
	}
	for i, o := range original {
		if !kept[i] {
			p.removeLines(o.Line, o.Line)
		}
	}
	return nil
}

func (p *plan) removeLines(first, last int) {
	for line := first; line <= last; line++ {
		p.removed[line] = true
	}
}

func (p plan) render(ending string) string {
	var out []string
	for number, line := range p.lines {
		number++
		if replacement, ok := p.replaced[number]; ok {
			line = replacement
		}
		if !p.removed[number] {
			out = append(out, line)
		}
		if len(p.inserted[number]) > 0 {
			out = terminated(out, ending)
			for _, e := range p.inserted[number] {
				out = append(out, entryText(e)+ending)
			}
		}
	}
	for _, s := range p.appended {
		if len(out) > 0 {
			out = append(terminated(out, ending), ending)
		}
		out = append(out, "["+s.Name+"]"+ending)
		for _, e := range s.Entries {
			out = append(out, entryText(e)+ending)
		}
		for _, line := range s.Lines {
			out = append(out, line+ending)
		}
	}
	return strings.Join(out, "")
}

// terminated gives the last line its ending when it has none, which only
// happens to the last line of the original.
func terminated(out []string, ending string) []string {
	if n := len(out); n > 0 && !strings.HasSuffix(out[n-1], "\n") {
		out[n-1] += ending
	}
	return out
}

func entryText(e DocumentEntry) string {
	return e.Key + " = " + e.Value
}

// lineEnding is the first line ending of src, "\n" when it has none.
func lineEnding(src string) string {
	i := strings.Index(src, "\n")
	if i > 0 && src[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// rewriteValue replaces the value of a key line, keeping the key, the spacing
// around the value, the comment and the line ending.
func rewriteValue(line, value string) string {
	body := strings.TrimRight(line, "\r\n")
	ending := line[len(body):]
	code, comment := body, ""
	if i := strings.Index(body, ";"); i >= 0 {
		code, comment = body[:i], body[i:]
	}
	if eq := strings.Index(code, "="); eq >= 0 {
		lead, _, trail := splitSpace(code[eq+1:])
		return code[:eq+1] + lead + value + trail + comment + ending
	}
	lead, core, trail := splitSpace(code)
	key := core[:strings.IndexAny(core, " \t")]
	return lead + key + " = " + value + trail + comment + ending
}

// splitSpace cuts the whitespace around s. A blank s is all lead.
func splitSpace(s string) (lead, core, trail string) {
	core = strings.TrimSpace(s)
	if core == "" {
		return s, "", ""
	}
	lead = s[:len(s)-len(strings.TrimLeftFunc(s, unicode.IsSpace))]
	trail = s[len(strings.TrimRightFunc(s, unicode.IsSpace)):]
	return lead, core, trail
}

// sameText compares two texts as JSON would carry them: each invalid UTF-8
// byte counts as U+FFFD.
func sameText(a, b string) bool {
	return a == b || asJSONText(a) == asJSONText(b)
}

// asJSONText maps each invalid UTF-8 byte of s to U+FFFD, as encoding/json does.
func asJSONText(s string) string {
	return strings.Map(func(r rune) rune { return r }, s)
}

// checkReadBack returns an error naming the first section or key of want that
// got does not hold as written.
func checkReadBack(want, got Document) error {
	for i, w := range want.Sections {
		if i >= len(got.Sections) || !sameText(w.Name, got.Sections[i].Name) {
			return fmt.Errorf("section %q would not read back as written", w.Name)
		}
		if err := checkEntriesReadBack(w, got.Sections[i]); err != nil {
			return err
		}
	}
	if extra := len(got.Sections) - len(want.Sections); extra > 0 {
		return fmt.Errorf("writing adds the section %q", got.Sections[len(want.Sections)].Name)
	}
	return nil
}

// checkFreeLines refuses a free line that would not stay one line of the
// section: a line break, or a header.
func checkFreeLines(s DocumentSection) error {
	for _, line := range s.Lines {
		if strings.ContainsAny(line, "\r\n") || strings.HasPrefix(strings.TrimSpace(line), "[") {
			return fmt.Errorf("section %q: the line %q cannot be written as a line of the section", s.Name, line)
		}
	}
	return nil
}

func checkEntriesReadBack(want, got DocumentSection) error {
	// A free line reads back as a key line: its text up to the first space.
	for _, line := range want.Lines {
		if key, value, ok := keyLine(line); ok {
			want.Entries = append(slices.Clone(want.Entries), DocumentEntry{Key: key, Value: value})
		}
	}
	for i, w := range want.Entries {
		if i >= len(got.Entries) || !sameText(w.Key, got.Entries[i].Key) || !sameText(w.Value, got.Entries[i].Value) {
			return fmt.Errorf("section %q key %q would not read back as written", want.Name, w.Key)
		}
	}
	if len(got.Entries) > len(want.Entries) {
		return fmt.Errorf("section %q: writing adds the key %q", want.Name, got.Entries[len(want.Entries)].Key)
	}
	return nil
}
