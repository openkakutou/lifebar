package view

import "image/color"

// The fonts of Ikemen GO's own font/ folder are not ours to ship: the small and
// the bold bitmap fonts carry a Creative Commons Attribution 3.0 notice in their
// .def and nothing on their sprite files, and debug.def is a TrueType font
// (Open Sans). A lifebar that names default-3x5.def or default-3x5-bold.def
// without a copy would draw nothing here, so the library draws it with a font
// of its own made to the same cell (size, spacing and offset of the .def): the
// glyph shapes below are drawn for this library, 3 pixels wide and 5 tall,
// the bold one being the same shapes stretched to 7 rows in a cell two columns wider.

// smallGlyphs is each character as 5 rows of '#' and '.', 3 wide unless the row
// says otherwise. A lower case letter has the shape of its capital.
var smallGlyphs = map[rune][5]string{
	'A':  {".#.", "#.#", "###", "#.#", "#.#"},
	'B':  {"##.", "#.#", "##.", "#.#", "##."},
	'C':  {".##", "#..", "#..", "#..", ".##"},
	'D':  {"##.", "#.#", "#.#", "#.#", "##."},
	'E':  {"###", "#..", "##.", "#..", "###"},
	'F':  {"###", "#..", "##.", "#..", "#.."},
	'G':  {".##", "#..", "#.#", "#.#", ".##"},
	'H':  {"#.#", "#.#", "###", "#.#", "#.#"},
	'I':  {"###", ".#.", ".#.", ".#.", "###"},
	'J':  {"..#", "..#", "..#", "#.#", ".#."},
	'K':  {"#.#", "#.#", "##.", "#.#", "#.#"},
	'L':  {"#..", "#..", "#..", "#..", "###"},
	'M':  {"#.#", "###", "###", "#.#", "#.#"},
	'N':  {"##.", "#.#", "#.#", "#.#", "#.#"},
	'O':  {".#.", "#.#", "#.#", "#.#", ".#."},
	'P':  {"##.", "#.#", "##.", "#..", "#.."},
	'Q':  {".#.", "#.#", "#.#", "##.", ".##"},
	'R':  {"##.", "#.#", "##.", "#.#", "#.#"},
	'S':  {".##", "#..", ".#.", "..#", "##."},
	'T':  {"###", ".#.", ".#.", ".#.", ".#."},
	'U':  {"#.#", "#.#", "#.#", "#.#", "###"},
	'V':  {"#.#", "#.#", "#.#", "#.#", ".#."},
	'W':  {"#.#", "#.#", "###", "###", "#.#"},
	'X':  {"#.#", "#.#", ".#.", "#.#", "#.#"},
	'Y':  {"#.#", "#.#", ".#.", ".#.", ".#."},
	'Z':  {"###", "..#", ".#.", "#..", "###"},
	'0':  {"###", "#.#", "#.#", "#.#", "###"},
	'1':  {".#.", "##.", ".#.", ".#.", "###"},
	'2':  {"##.", "..#", ".#.", "#..", "###"},
	'3':  {"##.", "..#", ".#.", "..#", "##."},
	'4':  {"#.#", "#.#", "###", "..#", "..#"},
	'5':  {"###", "#..", "##.", "..#", "##."},
	'6':  {".##", "#..", "###", "#.#", "###"},
	'7':  {"###", "..#", ".#.", ".#.", ".#."},
	'8':  {"###", "#.#", "###", "#.#", "###"},
	'9':  {"###", "#.#", "###", "..#", "##."},
	'!':  {"#", "#", "#", ".", "#"},
	'"':  {"#.#", "#.#", "...", "...", "..."},
	'#':  {"#.#", "###", "#.#", "###", "#.#"},
	'$':  {".##", "##.", ".#.", ".##", "##."},
	'%':  {"#.#", "..#", ".#.", "#..", "#.#"},
	'&':  {".#.", "#.#", ".#.", "#.#", ".##"},
	'\'': {"#", "#", ".", ".", "."},
	'(':  {".#", "#.", "#.", "#.", ".#"},
	')':  {"#.", ".#", ".#", ".#", "#."},
	'*':  {"#.#", ".#.", "###", ".#.", "#.#"},
	'+':  {"...", ".#.", "###", ".#.", "..."},
	',':  {".", ".", ".", "#", "#"},
	'-':  {"...", "...", "###", "...", "..."},
	'.':  {".", ".", ".", ".", "#"},
	'/':  {"..#", "..#", ".#.", "#..", "#.."},
	':':  {".", "#", ".", "#", "."},
	';':  {".", "#", ".", "#", "#"},
	'<':  {"..#", ".#.", "#..", ".#.", "..#"},
	'=':  {"...", "###", "...", "###", "..."},
	'>':  {"#..", ".#.", "..#", ".#.", "#.."},
	'?':  {"##.", "..#", ".#.", "...", ".#."},
	'@':  {".#.", "#.#", "###", "#..", ".##"},
	'[':  {"##", "#.", "#.", "#.", "##"},
	'\\': {"#..", "#..", ".#.", "..#", "..#"},
	']':  {"##", ".#", ".#", ".#", "##"},
	'^':  {".#.", "#.#", "...", "...", "..."},
	'_':  {"...", "...", "...", "...", "###"},
	'`':  {"#.", ".#", "..", "..", ".."},
	'{':  {".##", ".#.", "#..", ".#.", ".##"},
	'|':  {"#", "#", "#", "#", "#"},
	'}':  {"##.", ".#.", "..#", ".#.", "##."},
	'~':  {"...", ".##", "##.", "...", "..."},
}

var white = color.RGBA{R: 255, G: 255, B: 255, A: 255}

// standIn is the library's font for one of the game's own fonts, nil when that
// font has no glyph to draw (debug.def, TrueType).
func standIn(name string) *font {
	switch name {
	case "default-3x5.def":
		return standInFont([2]int{3, 5}, [2]int{1, 1}, [2]int{0, 0}, false)
	case "default-3x5-bold.def":
		return standInFont([2]int{5, 8}, [2]int{-1, 0}, [2]int{-1, 0}, true)
	}
	return nil
}

func standInFont(size, spacing, offset [2]int, bold bool) *font {
	bank := map[rune]*glyph{}
	for r, rows := range smallGlyphs {
		g := smallGlyph(rows)
		if bold {
			g = boldGlyph(g)
		}
		bank[r] = g
		if r >= 'A' && r <= 'Z' {
			bank[r+'a'-'A'] = g
		}
	}
	return &font{size: size, spacing: spacing, offset: offset, banks: []map[rune]*glyph{bank}, standIn: true}
}

func smallGlyph(rows [5]string) *glyph {
	w := len(rows[0])
	g := &glyph{w: w, h: 5, pixels: make([]color.RGBA, w*5)}
	for y, row := range rows {
		for x := 0; x < w; x++ {
			if row[x] == '#' {
				g.pixels[y*w+x] = white
			}
		}
	}
	return g
}

// boldGlyph is a 3x5 glyph stretched to 7 rows and centred in a cell two
// columns wider (a 1 wide one in 3, a 3 wide one in 5), as the game's bold font
// is cut: with its advance of one pixel less than the cell, each letter keeps
// the blank column that parts it from the next.
func boldGlyph(src *glyph) *glyph {
	rows := []int{0, 1, 1, 2, 3, 3, 4}
	w := src.w + 2
	g := &glyph{w: w, h: len(rows), pixels: make([]color.RGBA, w*len(rows))}
	for y, sy := range rows {
		for x := 0; x < src.w; x++ {
			g.pixels[y*w+1+x] = src.pixels[sy*src.w+x]
		}
	}
	return g
}
