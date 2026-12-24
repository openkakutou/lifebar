package view

import (
	"strings"
	"testing"
	"testing/fstest"
)

// comboDef is a lifebar of 320x240 with combo counters worked out for hand
// checks: team 1 at 100,80 and team 2 at 220,80, shown where they are (start.x
// -40), the counter and the text in num1.fnt (9x13 glyphs, advance 10, a line
// 14 high), the text "4" and the background a 20x10 sprite 11,0.
const comboDef = `[Info]
localcoord = 320,240
[Files]
sff = fight.sff
font1 = num1.fnt
[Begin Action 9]
12,0, 0,0, 1
[Combo]
team1.pos = 100,80
team2.pos = 220,80
team1.start.x = -40
team2.start.x = 360
team1.counter.font = 1,0,1
team2.counter.font = 1,0,-1
team1.text.text = "4"
team2.text.text = "4"
team1.text.font = 1,0,1
team2.text.font = 1,0,1
team1.bg0.spr = 11,0
team1.top.spr = 13,0
`

func comboView(t *testing.T, changes ...string) *View {
	t.Helper()
	def := comboDef
	for _, change := range changes {
		key, _, _ := strings.Cut(change, " =")
		var kept []string
		for _, line := range strings.Split(def, "\n") {
			if !strings.HasPrefix(line, key+" =") {
				kept = append(kept, line)
			}
		}
		def = strings.Join(kept, "\n") + change + "\n"
	}
	fsys := fstest.MapFS{
		"fight.def": {Data: []byte(def)},
		"fight.sff": {Data: sheetOf(t, []spec{{11, 20, 10, 1, 2}, {12, 8, 8, 3, 3}, {13, 6, 6, 4, 4}})},
		"num1.fnt":  {Data: readTestdata(t, "../testdata/files/num1.fnt")},
	}
	return openFS(t, fsys)
}

func comboList(v *View, side int, c Combo) *List {
	st := &State{Seconds: NoTimeLimit}
	st.Combos[side] = c
	var l List
	v.Draw(&l, st, 5)
	return &l
}

func runesOf(l *List) string {
	var out strings.Builder
	for _, op := range glyphsOf(l) {
		out.WriteRune(op.Rune)
	}
	return out.String()
}

// autoalign (the default): the counter of the first team ends where the rest
// starts, the text and the background being shifted right by its width (9 for a
// 1 digit counter) while the counter stays at pos (FightScreenCombo.draw,
// fightscreen.go:2759-2788).
func TestCombos_ShiftTheTextAndBackgroundOfTheFirstTeamByTheWidthOfTheCounter(t *testing.T) {
	aligned := comboList(comboView(t), 0, Combo{Shown: true, Hits: 3})
	plain := comboList(comboView(t, "team1.autoalign = 0"), 0, Combo{Shown: true, Hits: 3})

	for name, l := range map[string]*List{"aligned": aligned, "plain": plain} {
		if got := runesOf(l); got != "43" {
			t.Fatalf("%s: glyphs %q, want the text 4 then the counter 3", name, got)
		}
	}
	// The text is drawn first, the counter over it: the counter starts left of the text.
	gap := func(l *List) float32 {
		g := glyphsOf(l)
		return g[0].X - g[1].X
	}
	if got := gap(plain); got != 0 {
		t.Errorf("autoalign 0: the counter and the text start %v apart, want 0", got)
	}
	if got := gap(aligned); got != 9 {
		t.Errorf("autoalign: the counter starts %v left of the text, want 9", got)
	}
	if bg := spritesOf(aligned, 11); len(bg) != 1 || bg[0].X != 109 {
		t.Errorf("autoalign: background %+v, want it at 109", bg)
	}
	if bg := spritesOf(plain, 11); len(bg) != 1 || bg[0].X != 100 {
		t.Errorf("no autoalign: background %+v, want it at 100", bg)
	}
}

// The second team: the counter moves left by the width of the text block (the
// widest of its lines) instead.
func TestCombos_ShiftTheCounterOfTheSecondTeamByTheWidthOfTheText(t *testing.T) {
	l := comboList(comboView(t, "team2.text.text = \"44\\n5\"", "team2.counter.font = 1,0,1"), 1, Combo{Shown: true, Hits: 3})

	g := glyphsOf(l)
	if len(g) != 4 || runesOf(l) != "4453" {
		t.Fatalf("glyphs %q, want the lines 44 and 5, then the counter 3", runesOf(l))
	}
	// text at 220, counter at 220 minus the 19 of "44".
	if got := g[0].X - g[3].X; got != 19 {
		t.Errorf("the counter starts %v left of the text, want 19", got)
	}
}

// A text of several lines (written \n) puts each one lineheight under the
// last: a glyph's height 13 plus the font's spacing 1.
func TestCombos_PrintEachLineOfTheTextUnderTheLast(t *testing.T) {
	l := comboList(comboView(t, "team1.text.text = \"4\\n5\\n6\""), 0, Combo{Shown: true, Hits: 3})

	g := glyphsOf(l)
	if runesOf(l) != "4563" {
		t.Fatalf("glyphs %q, want the lines 4, 5, 6 and the counter 3", runesOf(l))
	}
	if g[1].Y-g[0].Y != 14 || g[2].Y-g[1].Y != 14 {
		t.Errorf("lines at y %v, %v, %v, want 14 apart", g[0].Y, g[1].Y, g[2].Y)
	}
}

// %p is the damage in percent, cut (not rounded) to the decimal places of the
// [Combo] section and written with its separator; %i the hits and %d the damage.
func TestCombos_WritePercentOfDamageAsTheFormatSays(t *testing.T) {
	cases := []struct {
		name    string
		changes []string
		want    string
	}{
		{"no places", []string{`team1.text.text = "%p"`}, "12"},
		{"one place, no separator", []string{`team1.text.text = "%p"`, "format.decimal.places = 1"}, "127"},
		{"hits damage and percent", []string{`team1.text.text = "%i%d%p"`}, "3" + "45" + "12"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := comboList(comboView(t, tc.changes...), 0, Combo{Shown: true, Hits: 3, Damage: 45, Percent: 12.79})

			got := runesOf(l)
			// The text is drawn first, the counter (3) after it.
			if got != tc.want+"3" {
				t.Errorf("glyphs %q, want the text %q then the counter 3", got, tc.want)
			}
		})
	}
}

// counterN. and textN. replace the counter and the text once the hits reach N.
func TestCombos_TakeTheCounterAndTextOfTheHighestVariantTheHitsReach(t *testing.T) {
	changes := []string{"team1.counter10.font = 1,2,1", "team1.text10.text = \"5\"", "team1.text10.font = 1,3,1"}
	few := comboList(comboView(t, changes...), 0, Combo{Shown: true, Hits: 9})
	many := comboList(comboView(t, changes...), 0, Combo{Shown: true, Hits: 12})

	if got := glyphsOf(few); runesOf(few) != "49" || got[0].Bank != 0 || got[1].Bank != 0 {
		t.Errorf("9 hits: %q banks %d %d, want 4 and 9 in bank 0", runesOf(few), got[0].Bank, got[1].Bank)
	}
	got := glyphsOf(many)
	if runesOf(many) != "512" || got[0].Bank != 3 || got[1].Bank != 2 || got[2].Bank != 2 {
		t.Errorf("12 hits: %q, want the text 5 in bank 3 and the counter 12 in bank 2", runesOf(many))
	}
}

// The text can be a sprite or an animation (text.spr): it is drawn under the
// text, at the text block, with the background before and the top after it all.
func TestCombos_DrawTheBackgroundTheTextAnimationTheTextTheCounterAndTheTopInThatOrder(t *testing.T) {
	l := comboList(comboView(t, "team1.text.spr = 12,0"), 0, Combo{Shown: true, Hits: 3})

	var order []string
	for _, op := range l.Ops {
		switch {
		case op.Kind == OpSprite && op.Group == 11:
			order = append(order, "bg")
		case op.Kind == OpSprite && op.Group == 12:
			order = append(order, "anim")
		case op.Kind == OpGlyph && op.Rune == '4':
			order = append(order, "text")
		case op.Kind == OpGlyph && op.Rune == '3':
			order = append(order, "counter")
		case op.Kind == OpSprite && op.Group == 13:
			order = append(order, "top")
		}
	}
	if got := strings.Join(order, " "); got != "bg anim text counter top" {
		t.Errorf("order %q, want bg anim text counter top", got)
	}
	if anim := spritesOf(l, 12); len(anim) != 1 || anim[0].X != 109 {
		t.Errorf("text sprite %+v, want it at the text block, 109", anim)
	}
}

// The counter shakes for the ticks after the hit count changed: Changed 1 is
// the first of them, where a wave of amplitude 5 along 0 degrees at its top
// moves it 5 to the right and a scale of 1.3 makes its glyphs 9 * 1.3 wide.
func TestCombos_ShakeTheCounterAfterTheHitsChanged(t *testing.T) {
	changes := []string{"team1.counter.shake.time = 10", "team1.counter.shake.freq = 90", "team1.counter.shake.ampl = 5", "team1.counter.shake.dir = 0", "team1.counter.shake.scale = 1.3"}
	rest := comboList(comboView(t, changes...), 0, Combo{Shown: true, Hits: 3})
	shaking := comboList(comboView(t, changes...), 0, Combo{Shown: true, Hits: 3, Changed: 1})
	over := comboList(comboView(t, changes...), 0, Combo{Shown: true, Hits: 3, Changed: 11})

	at := func(l *List) Op { g := glyphsOf(l); return g[len(g)-1] }
	if shaken := at(shaking); !near32(shaken.X-at(rest).X, 5) || !near32(shaken.W, 11.7) || !near32(shaken.H, 16.9) {
		t.Errorf("shaking counter %+v against %+v, want 5 to the right, 11.7 wide and 16.9 high", shaken, at(rest))
	}
	if at(over) != at(rest) {
		t.Errorf("counter after the shake %+v, want it at rest %+v", at(over), at(rest))
	}
}

// ownerOf is the owner of op i, the zero Owner when no run holds it.
func ownerOf(l *List, i int) OwnerSpan {
	for _, span := range l.Owners {
		if i >= span.From && i < span.To {
			return span
		}
	}
	return OwnerSpan{}
}

// The list says which element each run of ops belongs to, so that an editor
// can find the combo of a side under the pointer.
func TestOwners_NameTheSectionAndSideOfEachRunOfOps(t *testing.T) {
	l := comboList(comboView(t), 1, Combo{Shown: true, Hits: 3})

	found := false
	for i, op := range l.Ops {
		if op.Kind != OpGlyph {
			continue
		}
		found = true
		if got := ownerOf(l, i); got.Section != SectionCombo || got.Side != 1 {
			t.Errorf("glyph %d owned by %+v, want the combo of side 1", i, got)
		}
	}
	if !found {
		t.Fatal("no glyph")
	}
}

// Every op of a lifebar with every kind of element is in a run, in order and
// without a gap, and each kind of section is named.
func TestOwners_CutTheWholeListAndNameEachSection(t *testing.T) {
	v := fullView(t)
	var l List
	st := &State{Seconds: 50, Round: 1, WinsNeeded: [2]int{2, 2}, Wins: [2][]Win{{{}}, {}}, Combos: [2]Combo{{Shown: true, Hits: 3}, {}},
		Calls: [4]Shown{{Call: CallRound}}}
	st.Sides[0].Fighters[0] = Fighter{Name: "A", Life: 500, LifeMax: 1000, Power: PowerLevel{Value: 500, Max: 3000}}
	st.Sides[1].Fighters[0] = Fighter{Name: "B", Life: 900, LifeMax: 1000}
	st.Faces[0], st.Faces[1] = portrait, portrait

	v.Draw(&l, st, 5)

	next := 0
	seen := map[Section]bool{}
	for i, span := range l.Owners {
		if span.From != next || span.To <= span.From {
			t.Errorf("run %d = %+v, want it to start at %d and hold ops", i, span, next)
		}
		seen[span.Section] = true
		next = span.To
	}
	if next != len(l.Ops) {
		t.Errorf("the runs end at %d of %d ops", next, len(l.Ops))
	}
	for _, want := range []Section{SectionLife, SectionPower, SectionFace, SectionName, SectionTime, SectionWinIcon, SectionCombo, SectionRound} {
		if !seen[want] {
			t.Errorf("no run for %q in %+v", want, l.Owners)
		}
	}
}

func TestOwners_AreWrittenAfterTheLayersOfTheWire(t *testing.T) {
	l := List{Ops: []Op{{Kind: OpNoClip}, {Kind: OpNoClip}}, Owners: []OwnerSpan{{Section: SectionLife, Side: 1, From: 0, To: 1}, {Section: SectionRound, Side: SharedSide, From: 1, To: 2}}}

	got := string(l.AppendJSON(nil))

	want := `{"ops":[[5],[5]],"texts":[],"owners":[["lifebar",1,0,1],["round",-1,1,2]]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
