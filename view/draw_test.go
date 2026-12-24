package view

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/lifebar"
)

func oneOnOneState(life [2]int) *State {
	st := &State{Seconds: 99}
	for side := range st.Sides {
		st.Sides[side].Fighters[0] = Fighter{Life: life[side], LifeMax: 1000, Sheet: side}
	}
	return st
}

// A viewer that sets a value and lets its clock run sees the trailing life as
// a match does: the front fill drops at once, halfway to the new life each
// tick (1 -> 0.75), the trailing one waits mid.delay (30) ticks at the life
// before, then catches up.
func TestDraw_TrailsALifeSetByAViewerAsAMatchDoes(t *testing.T) {
	v := newFixtureView(t)
	var l List
	v.Draw(&l, oneOnOneState([2]int{1000, 1000}), 0)
	v.Draw(&l, oneOnOneState([2]int{500, 1000}), 1)
	if got := v.fr.meters[0]; got.Top != 0.75 || got.Mid != 1 {
		t.Errorf("meter right after the set = top %v mid %v, want 0.75 and 1", got.Top, got.Mid)
	}
	for tick := 2; tick <= 20; tick++ {
		v.Draw(&l, oneOnOneState([2]int{500, 1000}), tick)
	}
	if got := v.fr.meters[0].Mid; got != 1 {
		t.Errorf("mid 20 ticks after the set = %v, want 1 still frozen", got)
	}
	for tick := 21; tick <= 80; tick++ {
		v.Draw(&l, oneOnOneState([2]int{500, 1000}), tick)
	}
	if got := v.fr.meters[0]; got.Mid >= 0.75 || got.Mid < got.Top {
		t.Errorf("mid 80 ticks after the set = %v, want it caught up below 0.75 and not under top %v", got.Mid, got.Top)
	}
}

// Drawn every tick or once every 20, the lifebar reaches the same list: a tick
// that jumps steps the meters as many times as the ticks it skips.
func TestDraw_AJumpOfTicksDrawsWhatEveryTickDraws(t *testing.T) {
	steady, jumping := newFixtureView(t), newFixtureView(t)
	var a, b List
	for _, v := range []*View{steady, jumping} {
		v.Draw(&a, oneOnOneState([2]int{1000, 1000}), 0)
		v.Draw(&b, oneOnOneState([2]int{300, 1000}), 1)
	}
	for tick := 2; tick <= 20; tick++ {
		steady.Draw(&a, oneOnOneState([2]int{300, 1000}), tick)
	}
	jumping.Draw(&b, oneOnOneState([2]int{300, 1000}), 20)
	if !slices.Equal(a.Ops, b.Ops) || !slices.Equal(a.Texts, b.Texts) {
		t.Errorf("every tick:\n%+v\none jump:\n%+v", a.Ops, b.Ops)
	}
}

// Reset starts the meters full again, as a new match does, even at a tick
// that is not lower than the last one.
func TestDraw_ResetStartsTheMetersFull(t *testing.T) {
	v := newFixtureView(t)
	var l List
	v.Draw(&l, oneOnOneState([2]int{1000, 1000}), 5)
	v.Draw(&l, oneOnOneState([2]int{100, 1000}), 6)
	v.Reset()
	v.Draw(&l, oneOnOneState([2]int{1000, 1000}), 7)
	if got := v.fr.meters[0]; got.Top != 1 || got.Mid != 1 {
		t.Errorf("meter after Reset = top %v mid %v, want full", got.Top, got.Mid)
	}
}

// The calls on screen are drawn at the [Round] pos by the lifebar's own call of
// each kind; a win call names the winning team in slot order.
func TestDraw_ANameOfEachWinnerFillsTheWinCall(t *testing.T) {
	v := fullView(t)
	call := shownText("%s & %s Win")
	call.Font.No = 2
	v.lb.Round.Win[1] = lifebar.Announcement{Text: call}
	st := &State{Seconds: 99, Round: 2, Winner: 1, WinnerNames: []string{"Ken", "Kai"}}
	st.Calls[3] = Shown{Call: CallWin}
	var l List
	v.Draw(&l, st, 0)
	if !slices.Contains(l.Texts, "Ken & Kai Win") {
		t.Errorf("texts = %q, want the win call naming Ken and Kai", l.Texts)
	}
}

// Each call of a kind has its own announcement: round, fight, KO, double KO,
// time over, win of a side, draw.
func TestDraw_EachCallKindShowsItsOwnAnnouncement(t *testing.T) {
	v := fullView(t)
	mark := func(group int) lifebar.Announcement {
		return lifebar.Announcement{Element: solidAt(group, [2]float32{})}
	}
	r := &v.lb.Round
	r.Fight, r.Ko, r.Dko, r.To, r.Draw = mark(5), mark(6), mark(7), mark(8), mark(9)
	r.Win = [2]lifebar.Announcement{mark(10), mark(11)}
	for _, c := range []struct {
		call   Call
		winner int
		want   int
	}{
		{CallRound, 0, 12}, {CallFight, 0, 5}, {CallKO, 0, 6}, {CallDKO, 0, 7}, {CallTO, 0, 8},
		{CallDraw, 0, 9}, {CallWin, 0, 10}, {CallWin, 1, 11},
	} {
		st := &State{Round: 1, Winner: c.winner, Calls: [4]Shown{{Call: c.call}}}
		var l List
		v.Draw(&l, st, 0)
		var groups []int
		for _, op := range ofKind(l.Ops, OpSprite) {
			if op.X == 160 && op.Y == 100 {
				groups = append(groups, op.Group)
			}
		}
		if !slices.Equal(groups, []int{c.want}) {
			t.Errorf("call %d of winner %d draws groups %v at the round pos, want [%d]", c.call, c.winner, groups, c.want)
		}
	}
}

// A sample shows full life bars: a lifebar that changes its front fill under
// half life shows the full one.
func TestFontSample_ShowsTheFrontFillOfAFullLife(t *testing.T) {
	v := newFixtureView(t)
	v.lb.Life[0].FrontVariants = []lifebar.Variant{{From: 50, Element: solidAt(4, [2]float32{2, 2})}}
	var l List
	v.Sample(&l, 0)
	got := ofKind(l.Ops, OpSprite)[2]
	if got.Group != 4 {
		t.Errorf("front fill of the sample is sprite group %d, want the full-life variant 4", got.Group)
	}
}

func TestOpen_ReportsAFightDefThatCannotBeRead(t *testing.T) {
	_, _, err := Open(fstest.MapFS{}, "fight.def")
	if !errors.Is(err, ErrNoDef) {
		t.Errorf("error = %v, want ErrNoDef", err)
	}
}

// A file the lifebar names but the page did not give is reported and the view
// still draws, as the lifebar would without it.
func TestOpen_ReportsAMissingFontAndDrawsItsTextsBuiltIn(t *testing.T) {
	fsys := fullFS(t)
	delete(fsys, "num1.fnt")
	v, problems, err := Open(fsys, "fight.def")
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || problems[0].Key != "font1" || !errors.Is(problems[0], lifebar.ErrFileNotFound) {
		t.Fatalf("problems = %v, want font1 not found", problems)
	}
	var l List
	v.Draw(&l, oneOnOneState([2]int{1000, 1000}), 0)
	if got := countKind(l.Ops, OpGlyph); got != 0 {
		t.Errorf("%d glyphs without the font, want 0", got)
	}
	if !slices.Contains(l.Texts, "99") {
		t.Errorf("texts = %q, want the timer built in", l.Texts)
	}
}

func TestOpen_FindsTheSheetAndTheGlyphsOfItsFonts(t *testing.T) {
	v := fullView(t)
	if got := v.SheetPath(); got != "fight.sff" {
		t.Errorf("SheetPath = %q, want fight.sff", got)
	}
	pixels, w, h, ok := v.GlyphPixels(1, 0, '1')
	if !ok || w != 9 || h != 13 || len(pixels) != 9*13 {
		t.Errorf("glyph 1 = %d pixels, %dx%d, ok %v; want 9x13", len(pixels), w, h, ok)
	}
	opaque := 0
	for _, p := range pixels {
		if p.A == 255 {
			opaque++
		}
	}
	if opaque == 0 || opaque == len(pixels) {
		t.Errorf("%d of %d pixels opaque, want a glyph with a transparent background", opaque, len(pixels))
	}
	if _, _, _, ok := v.GlyphPixels(1, 0, 'z'); ok {
		t.Error("a glyph the font lacks resolved")
	}
	if _, _, _, ok := v.GlyphPixels(2, 0, '1'); ok {
		t.Error("a glyph of a font that is not loaded resolved")
	}
}

func TestSpritePixels_ReadsASpriteOfTheSheet(t *testing.T) {
	fsys := fullFS(t)
	v := openFS(t, fsys)
	pixels, w, h, err := v.SpritePixels(fsys, 2, 0)
	if err != nil || w != 128 || h != 8 || len(pixels) != 128*8 {
		t.Errorf("sprite 2,0 = %d pixels %dx%d, err %v; want 128x8", len(pixels), w, h, err)
	}
	if _, _, _, err := v.SpritePixels(fsys, 99, 0); err == nil {
		t.Error("a sprite the sheet lacks resolved")
	}
}

func TestHasCalls_IsTrueForALifebarThatDrawsItsRoundCalls(t *testing.T) {
	if !fullView(t).HasCalls() {
		t.Error("the full lifebar draws a round call")
	}
	if newFixtureView(t).HasCalls() {
		t.Error("the default lifebar draws none")
	}
}

// freezeView is the fixture lifebar with a frozen trailing fill (mid.freeze).
func freezeView(t *testing.T) *View {
	t.Helper()
	fsys := defaultFS(t)
	def := strings.Replace(string(fsys["fight.def"].Data), "p1.mid.offset = 2,2\n", "p1.mid.offset = 2,2\np1.mid.freeze = 1\n", 1)
	fsys["fight.def"] = &fstest.MapFile{Data: []byte(def)}
	return openFS(t, fsys)
}

// midAt draws a fight in which fighter 1 loses life at tick 1, then keeps it,
// and says how far the trailing fill is at tick, the hit state being what the host gives
// (hit, for ticks 1 to 30 included) and HitNot after, or left unknown.
func midAt(t *testing.T, hit HitState, tick int) float32 {
	t.Helper()
	v := freezeView(t)
	var l List
	for k := 0; k <= tick; k++ {
		st := oneOnOneState([2]int{1000, 1000})
		if k >= 1 {
			st.Sides[0].Fighters[0].Life = 500
		}
		if hit != HitFromLife {
			st.Sides[0].Fighters[0].Hit = HitNot
			if k >= 1 && k <= 30 {
				st.Sides[0].Fighters[0].Hit = hit
			}
		}
		v.Draw(&l, st, k)
	}
	return v.fr.meters[0].Mid
}

// With mid.freeze the trailing fill stays while the fighter is getting hit
// (getHit, fightscreen.go:558) and 30 ticks after (mid.delay): a host that says
// the fighter is in its hit reaction until tick 30 keeps it at tick 50, where the
// life dropping once, as a viewer sets it, has let it go from tick 31.
func TestDraw_FreezesTheTrailingFillWhileTheHostSaysTheFighterIsHit(t *testing.T) {
	given := midAt(t, HitYes, 50)
	inferred := midAt(t, HitFromLife, 50)

	if given != 1 {
		t.Errorf("trailing fill at tick 50 with the hit given = %v, want 1 (still frozen)", given)
	}
	if inferred >= 1 {
		t.Errorf("trailing fill at tick 50 inferred from the life = %v, want it melting", inferred)
	}
	if later := midAt(t, HitYes, 70); later >= 1 {
		t.Errorf("trailing fill at tick 70 = %v, want it melting 30 ticks after the hit reaction", later)
	}
}

// A hit the host denies does not freeze the fill although the life dropped.
func TestDraw_DoesNotFreezeTheTrailingFillOfAFighterTheHostSaysIsNotHit(t *testing.T) {
	if got := midAt(t, HitNot, 2); got >= 1 {
		t.Errorf("trailing fill 1 tick after a drop the host does not call a hit = %v, want it melting", got)
	}
}

func TestFonts_DescribesTheFontsItDrawsInOrderOfNumber(t *testing.T) {
	v := fullView(t)
	fonts := v.Fonts()
	if len(fonts) == 0 || fonts[0].Number != 1 {
		t.Fatalf("Fonts = %+v, want font 1 first", fonts)
	}
	f := fonts[0]
	if f.Banks < 1 || f.Glyphs < 10 {
		t.Errorf("font 1 = %+v, want at least a bank and the digits", f)
	}
	for i := 1; i < len(fonts); i++ {
		if fonts[i].Number <= fonts[i-1].Number {
			t.Errorf("fonts not in order of number: %+v", fonts)
		}
	}
}

func TestFontSample_PlacesTheGlyphsOfATextLeftToRightAsTheFontLaysThemOut(t *testing.T) {
	v := fullView(t)
	glyphs, w, h, ok := v.FontSample(1, 0, "10")
	if !ok || len(glyphs) != 2 {
		t.Fatalf("Sample = %v, %v, ok %v; want two glyphs", glyphs, w, ok)
	}
	if glyphs[0].R != '1' || glyphs[1].R != '0' {
		t.Errorf("glyphs = %+v, want 1 then 0", glyphs)
	}
	if glyphs[0].X != 0 || glyphs[0].Y < 0 || glyphs[1].X <= glyphs[0].X {
		t.Errorf("positions = %+v, want the first at the left edge and the second to its right", glyphs)
	}
	if w <= 9 || h < 13 {
		t.Errorf("size = %dx%d, want at least the two glyphs' width and a glyph's height", w, h)
	}
}

func TestFontSample_ReportsAFontThatIsNotDrawnAndKeepsAnUnknownCharacterAsASpace(t *testing.T) {
	v := fullView(t)
	if _, _, _, ok := v.FontSample(99, 0, "1"); ok {
		t.Error("a font that is not loaded gave a sample")
	}
	glyphs, _, _, ok := v.FontSample(1, 0, "1?1")
	if !ok || len(glyphs) != 2 {
		t.Fatalf("glyphs = %+v, want the two 1s, the unknown character a gap", glyphs)
	}
	if glyphs[1].X-glyphs[0].X <= 9+9 {
		t.Errorf("gap = %v, want more than two glyph widths, a space between", glyphs[1].X-glyphs[0].X)
	}
}

func TestVersions_TellTheHostWhatTheLifebarSaysOfItsVersionAndWhetherTheFinishCallsWait(t *testing.T) {
	old := fstest.MapFS{"fight.def": {Data: []byte("[Info]\nmugenversion = 1.0\n[Lifebar]\n")}}
	modern := fstest.MapFS{"fight.def": {Data: []byte("[Info]\nikemenversion = 1.0\n[Lifebar]\n")}}
	o, _, _ := Open(old, "fight.def")
	m, _, _ := Open(modern, "fight.def")

	mugen, ikemen := o.Versions()
	if mugen != "1.0" || ikemen != "" || o.FinishCallDelay() != 10 {
		t.Errorf("old lifebar: %q, %q, delay %d", mugen, ikemen, o.FinishCallDelay())
	}
	if _, ikemen = m.Versions(); ikemen != "1.0" || m.FinishCallDelay() != 0 {
		t.Errorf("modern lifebar: %q, delay %d", ikemen, m.FinishCallDelay())
	}
}

func TestOpenWith_ReadsALifebarWithoutLocalcoordAtTheMotifsAndOpenKeepsTheDefault(t *testing.T) {
	fsys := fstest.MapFS{"fight.def": {Data: []byte("[Lifebar]\np1.pos = 10,10\n")}}

	plain, _, err := Open(fsys, "fight.def")
	if err != nil {
		t.Fatal(err)
	}
	motif, _, err := OpenWith(fsys, "fight.def", lifebar.Options{MotifLocalcoord: [2]int{1280, 720}})
	if err != nil {
		t.Fatal(err)
	}
	if plain.lb.Localcoord != [2]int{320, 240} || motif.lb.Localcoord != [2]int{1280, 720} {
		t.Errorf("localcoord = %v with Open, %v with the motif's", plain.lb.Localcoord, motif.lb.Localcoord)
	}
}
