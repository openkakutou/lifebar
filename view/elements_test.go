package view

import (
	"github.com/openkakutou/character/air"
	"slices"
	"testing"

	"github.com/openkakutou/lifebar"
)

// Each face is the fighters' portrait placed at its [Face] pos less the
// sprite's axis (the face sprite 0,0 is 57x103 with its axis at 25,99): p1 at
// 30,110, p2 at 290,110. A fighter out of life gets the KO layer (6,0, 16x16)
// over its face, at the [Face] pos.
func TestAddFaces_PlacesThePortraitsAndTheKOLayerOfAFighterOutOfLife(t *testing.T) {
	portrait := Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}}
	face := func(side int, x float32) Op {
		return Op{Kind: OpFace, Face: side, X: x, Y: 11, W: 57, H: 103}
	}
	for _, c := range []struct {
		name   string
		health [2]int
		want   []Op
	}{
		{"both alive", [2]int{1000, 1000}, []Op{face(0, 5), face(1, 265)}},
		{"p1 out of life", [2]int{0, 1000}, []Op{face(0, 5), sprite(6, 0, 30, 110, 16, 16), face(1, 265)}},
		{"p2 below zero", [2]int{1, -5}, []Op{face(0, 5), face(1, 265), sprite(6, 0, 290, 110, 16, 16)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := fullView(t)
			v.fr = oneOnOneFrame(v, c.health)
			v.addFaces(0, &Faces{portrait, portrait})
			equalOps(t, v.out.Ops, c.want)
		})
	}
}

// Ikemen GO draws a portrait at its character's portraitscale, 320 over the
// localcoord width (char.go:4264, fightscreen.go:2009): the face of a
// 640-wide character is half the size, still standing on its [Face] pos by its
// axis (30,110 less the axis 25,99 halved).
func TestAddFaces_DrawsThePortraitOfAnotherLocalcoordAtItsCharactersSize(t *testing.T) {
	v := fullView(t)
	v.fr = oneOnOneFrame(v, [2]int{1000, 1000})
	wide := Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}, Scl: 0.5}
	v.addFaces(0, &Faces{wide, portrait})
	equalOps(t, v.out.Ops, []Op{
		{Kind: OpFace, Face: 0, X: 17.5, Y: 60.5, W: 28.5, H: 51.5},
		{Kind: OpFace, Face: 1, X: 265, Y: 11, W: 57, H: 103},
	})
}

// A lifebar of another localcoord scales its positions (1280x720: a quarter)
// but not its portraits: Ikemen GO draws a face at its layout scale times the
// character's portraitscale times the lifebar's portrait scale, 1 here
// (fightscreen.go:2009, common.go:1440), not times the lifebar scale. The face
// pos 30,110 lands at 7.5,27.5 and the 57x103 sprite stands on it by its axis
// 25,99 at its own size, halved for a 640-wide character.
func TestAddFaces_KeepsThePortraitSizeUnderALifebarOfAnotherLocalcoord(t *testing.T) {
	v := fullView(t)
	v.lb.Localcoord = [2]int{1280, 720}
	v.fr = oneOnOneFrame(v, [2]int{1000, 1000})
	wide := Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}, Scl: 0.5}
	v.addFaces(0, &Faces{portrait, wide})
	equalOps(t, v.out.Ops, []Op{
		{Kind: OpFace, Face: 0, X: -17.5, Y: -71.5, W: 57, H: 103},
		{Kind: OpFace, Face: 1, X: 60, Y: -22, W: 28.5, H: 51.5},
	})
}

// The names come after the portraits and their plates, layer by layer
// (FightScreen.draw, v1.0.0, fightscreen.go:5725-5774): a lifebar writes them on
// the plate it gives as the background of the portrait.
func TestDraw_WritesTheNamesOverThePlatesOfThePortraits(t *testing.T) {
	v := fullView(t)
	v.fonts[1] = numFont(t)
	var list List
	v.Draw(&list, &State{Faces: Faces{{Size: [2]int{10, 10}}}}, 1)
	lastPlate, firstName := -1, -1
	for _, run := range list.Owners {
		if run.Section == SectionFace {
			lastPlate = max(lastPlate, run.To)
		}
		if run.Section == SectionName && firstName < 0 {
			firstName = run.From
		}
	}
	if lastPlate < 0 || firstName < lastPlate {
		t.Errorf("the names start at op %d, the portraits end at %d", firstName, lastPlate)
	}
}

// Ikemen GO draws a portrait in its layout's window (FightScreenFace.draw, v1.0.0,
// fightscreen.go:1899-1900; calcLBRect, common.go:1226-1242): on a 1280x720
// lifebar, 0,16 to 130,64 is a quarter of that on the view.
func TestAddFaces_CutsAPortraitToItsWindow(t *testing.T) {
	v := fullView(t)
	v.lb.Localcoord = [2]int{1280, 720}
	v.lb.Face[0].FaceLayout.HasWindow = true
	v.lb.Face[0].FaceLayout.Window = [4]int{0, 16, 130, 48}
	v.fr = oneOnOneFrame(v, [2]int{1000, 1000})
	v.addFaces(0, &Faces{portrait, portrait})
	equalOps(t, v.out.Ops, []Op{
		{Kind: OpClip, X: 0, Y: 4, W: 32.5, H: 12},
		{Kind: OpFace, Face: 0, X: -17.5, Y: -71.5, W: 57, H: 103},
		{Kind: OpNoClip},
		{Kind: OpFace, Face: 1, X: 47.5, Y: -71.5, W: 57, H: 103},
	})
}

// A fighter without a portrait draws none, nor the KO layer that goes over it (v1.0.0, fightscreen.go:1864-1905).
func TestAddFaces_SkipsAFighterWithoutAPortrait(t *testing.T) {
	v := fullView(t)
	v.fr = oneOnOneFrame(v, [2]int{0, 1000})
	v.addFaces(0, &Faces{})
	equalOps(t, v.out.Ops, nil)
}

// A best of 3 is won in 2 rounds: each side gets a bg0 per round it takes at
// its pos and iconoffset (p1 20,30 and +14; p2 300,30 and -14), then an icon
// per round won in the order won, the perfect icon (14x14) over a perfect one.
func TestAddWinIcons_ShowsAnIconPerRoundWonOverTheBackgrounds(t *testing.T) {
	v := fullView(t)
	st := &State{WinsNeeded: [2]int{2, 2}} // a best of 3 is won in 2 rounds
	st.Wins[0] = []Win{{Type: WinNormal}, {Type: WinSpecial, Perfect: true}}
	v.addWinIcons(st, 0)
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 20, 30, 12, 12), sprite(7, 0, 34, 30, 12, 12),
		sprite(8, 0, 20, 30, 10, 10),
		sprite(9, 0, 34, 30, 10, 10), sprite(10, 0, 34, 30, 14, 14),
		sprite(7, 0, 300, 30, 12, 12), sprite(7, 0, 286, 30, 12, 12),
	})
}

// Past useiconupto wins the counter replaces the icons: the number of wins,
// in the built-in font here, left aligned at the pos with its top 7 above;
// p2, under the limit still, keeps its icons' backgrounds.
func TestAddWinIcons_ShowsTheCounterPastUseIconUpTo(t *testing.T) {
	v := fullView(t)
	v.lb.WinIcon[0].UseIconUpTo = 1
	st := &State{WinsNeeded: [2]int{2, 2}} // a best of 3 is won in 2 rounds
	st.Wins[0] = []Win{{Type: WinNormal}, {Type: WinNormal}}
	v.addWinIcons(st, 0)
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 20, 30, 12, 12),
		builtIn(0, 20, 23),
		sprite(7, 0, 300, 30, 12, 12), sprite(7, 0, 286, 30, 12, 12),
	})
	if len(v.out.Texts) != 1 || v.out.Texts[0] != "2" {
		t.Errorf("texts = %q, want [2]", v.out.Texts)
	}
}

// A combo of 3 hits that did 100 damage, one tick after it showed: the counter
// of p1 has slid from its start.x*2 = -120 by x - x/8 (showspeed 8) to -105,
// added to its pos 40,100; p2's slides from -200 (start.x 300 mirrored at pos
// 200 gives -100) to -175 and is taken off its pos 200. Each draws its
// background 11,0 (60x20) and its texts, the counter right aligned for p2.
func TestAddCombos_PlacesTheCountersWhereTheySlideTo(t *testing.T) {
	v := fullView(t)
	st := &State{}
	st.Combos[0] = Combo{Shown: true, Hits: 3, Damage: 100, X: -105}
	st.Combos[1] = Combo{Shown: true, Hits: 3, Damage: 100, X: -175}
	v.addCombos(st, 0)
	equalOps(t, v.out.Ops, []Op{
		sprite(11, 0, -65, 100, 60, 20), builtIn(0, -65, 93), builtIn(1, -65, 93),
		sprite(11, 0, 375, 100, 60, 20), builtIn(2, 369, 93),
	})
	// The text is printed before the counter, which is over it (draw, fightscreen.go:2797-2823).
	want := []string{"3 hits 100", "3", "3"}
	for i, s := range want {
		if v.out.Texts[i] != s {
			t.Errorf("text %d = %q, want %q", i, v.out.Texts[i], s)
		}
	}
}

// A counter that has not seen a combo is not on screen.
func TestAddCombos_DrawsNothingWithoutACombo(t *testing.T) {
	v := fullView(t)
	v.addCombos(&State{}, 0)
	equalOps(t, v.out.Ops, nil)
}

// The first tick of the intro shows the round call at the [Round] pos 160,100:
// sprite 12,0 (80x30) alone, a call that has a picture not printing its text
// (AnimTextSnd.Draw, common.go:1682-1686).
func TestAddCalls_ShowsThePictureOfTheRoundCallAndNotItsText(t *testing.T) {
	v := fullView(t)
	v.addCalls(&State{Round: 1, Calls: [4]Shown{{Call: CallRound}}})
	equalOps(t, v.out.Ops, []Op{sprite(12, 0, 160, 100, 80, 30)})
}

// Without a picture the call prints its text centered, "Round %i" as "Round 1",
// 42 px wide in the built-in font, so from 139 and 7 above the pos.
func TestAddCalls_ShowsTheTextOfARoundCallWithoutAPicture(t *testing.T) {
	v := fullView(t)
	v.lb.Round.RoundDefault.Element = lifebar.Element{}
	v.addCalls(&State{Round: 1, Calls: [4]Shown{{Call: CallRound}}})
	equalOps(t, v.out.Ops, []Op{builtIn(0, 139, 93)})
	if len(v.out.Texts) != 1 || v.out.Texts[0] != "Round 1" {
		t.Errorf("texts = %q, want [Round 1]", v.out.Texts)
	}
}

// Infinite Dream writes round.default.text and round.default.font = -1: Ikemen
// GO prints nothing (common.go:1689), so neither does the call.
func TestAddCalls_ATextWithoutAFontIsNotPrinted(t *testing.T) {
	v := fullView(t)
	v.lb.Round.RoundDefault.Element = lifebar.Element{}
	v.lb.Round.RoundDefault.Text.Font.No = -1
	v.addCalls(&State{Round: 1, Calls: [4]Shown{{Call: CallRound}}})
	equalOps(t, v.out.Ops, nil)
	if v.HasCalls() {
		t.Error("a round call that can print nothing counts as a call")
	}
}

// A call leaves after its displaytime even when another one goes on (the
// default call under the round's own): the 30 ticks of the full lifebar's are
// the elapsed ticks 0 to 29 (AnimTextSnd.Draw, common.go:1678).
func TestAddCalls_ACallIsDrawnForItsDisplayTime(t *testing.T) {
	v := fullView(t)
	for elapsed, want := range map[int]int{0: 1, 29: 1, 30: 0} {
		*v.out = List{}
		v.addCalls(&State{Round: 1, Calls: [4]Shown{{Call: CallRound, Elapsed: elapsed}}})
		if got := len(ofKind(v.out.Ops, OpSprite)); got != want {
			t.Errorf("elapsed %d: %d sprites, want %d", elapsed, got, want)
		}
	}
}

// Before any call is due, nothing is drawn.
func TestAddCalls_DrawsNothingBeforeACallIsDue(t *testing.T) {
	v := fullView(t)
	v.addCalls(&State{})
	equalOps(t, v.out.Ops, nil)
}

// A call draws its layers bg0 to bg31 in order, then its own element and text,
// then its top layer (fightscreen.go:4136-4143).
func TestAddCalls_DrawsTheLayersOfACallAroundIt(t *testing.T) {
	v := fullView(t)
	fight := lifebar.Announcement{Element: solidAt(5, [2]float32{})}
	fight.Bg = []lifebar.Element{solidAt(6, [2]float32{}), solidAt(7, [2]float32{})}
	fight.Top = solidAt(8, [2]float32{})
	v.lb.Round.Fight = fight
	v.addCalls(&State{Round: 1, Calls: [4]Shown{{Call: CallFight}}})
	var groups []int
	for _, op := range ofKind(v.out.Ops, OpSprite) {
		groups = append(groups, op.Group)
	}
	if !slices.Equal(groups, []int{6, 7, 5, 8}) {
		t.Errorf("sprites drawn = %v, want the layers 6 and 7, the call 5, its top 8", groups)
	}
}

// Round 1 of a match each side wins with one round is the single round: its call
// is drawn over the default one; with more rounds to win only the default is
// drawn (fightscreen.go:3673, 4056, 4093-4110; system.go:1986).
func TestAddCalls_TheFirstRoundOfASingleRoundMatchShowsTheSingleCall(t *testing.T) {
	v := fullView(t)
	v.lb.Round.RoundSingle = lifebar.Announcement{Element: onLayer(2, solidAt(9, [2]float32{}))}
	for _, c := range []struct {
		name   string
		round  int
		needed [2]int
		want   []int
	}{
		{"one round to win each", 1, [2]int{1, 1}, []int{12, 9}},
		{"two rounds to win", 1, [2]int{2, 2}, []int{12}},
		{"one side needs two", 1, [2]int{1, 2}, []int{12}},
		{"a later round", 2, [2]int{1, 1}, []int{12}},
	} {
		*v.out = List{}
		v.addCalls(&State{Round: c.round, WinsNeeded: c.needed, Calls: [4]Shown{{Call: CallRound}}})
		var groups []int
		for _, op := range ofKind(v.out.Ops, OpSprite) {
			groups = append(groups, op.Group)
		}
		if !slices.Equal(groups, c.want) {
			t.Errorf("%s: sprites drawn %v, want %v", c.name, groups, c.want)
		}
	}
}

// The default call's text gives way to the text of the call over it, which
// takes the round number too; a round's own call is drawn over the default one,
// and the single round's top layer over the default top (fightscreen.go:4085-4160).
func TestAddCalls_TheTextAndTheTopOfTheCallOverTheDefaultReplaceThem(t *testing.T) {
	v := fullView(t)
	r := &v.lb.Round
	r.RoundDefault.Top = solidAt(5, [2]float32{})
	r.RoundDefault.Element = lifebar.Element{}
	written := func(text string) lifebar.Text {
		t := r.RoundDefault.Text
		t.Text = text
		return t
	}
	r.RoundSingle = lifebar.Announcement{Text: written("Get Ready"), Top: solidAt(6, [2]float32{})}
	r.Round[1] = lifebar.Announcement{Text: written("Number %i")}
	for _, c := range []struct {
		name   string
		st     State
		groups []int
		texts  []string
	}{
		{"single", State{Round: 1, WinsNeeded: [2]int{1, 1}}, []int{6}, []string{"Get Ready"}},
		{"numbered", State{Round: 2, WinsNeeded: [2]int{3, 3}}, []int{5}, []string{"Number 2"}},
		{"default", State{Round: 3, WinsNeeded: [2]int{3, 3}}, []int{5}, []string{"Round 3"}},
	} {
		*v.out = List{}
		c.st.Calls[0] = Shown{Call: CallRound}
		v.addCalls(&c.st)
		var groups []int
		for _, op := range ofKind(v.out.Ops, OpSprite) {
			groups = append(groups, op.Group)
		}
		if !slices.Equal(groups, c.groups) || !slices.Equal(v.out.Texts, c.texts) {
			t.Errorf("%s: sprites %v and texts %q, want %v and %q", c.name, groups, v.out.Texts, c.groups, c.texts)
		}
	}
}

// A round after the first, both sides on their decisive round and both at their
// limit of draw games, is the final round: its call is drawn over the default one
// (fightscreen.go:3675, 4066-4083; system.go:1997). Any of the three failing, or
// the game keeping its rounds (PersistRounds), is a round like any other.
func TestAddCalls_ARoundBothSidesDecideAtTheirDrawLimitShowsTheFinalCall(t *testing.T) {
	v := fullView(t)
	v.lb.Round.RoundFinal = lifebar.Announcement{Element: onLayer(2, solidAt(9, [2]float32{})), Top: onLayer(2, solidAt(6, [2]float32{}))}
	one := []Win{{}}
	final := State{Round: 2, WinsNeeded: [2]int{2, 2}, Wins: [2][]Win{one, one}, Draws: 1, MaxDraws: [2]int{1, 1}}
	for _, c := range []struct {
		name   string
		change func(*State)
		want   []int
	}{
		{"final", func(*State) {}, []int{12, 9, 6}},
		{"the limit is more than the draws so far", func(s *State) { s.MaxDraws = [2]int{2, 1} }, []int{12}},
		{"no limit", func(s *State) { s.MaxDraws = [2]int{-1, -1} }, []int{12}},
		{"a limit of 0 is reached by no draw", func(s *State) { s.Draws, s.MaxDraws = 0, [2]int{0, 0} }, []int{12, 9, 6}},
		{"one side not decisive", func(s *State) { s.Wins[1] = nil }, []int{12}},
		{"the first round", func(s *State) { s.Round = 1 }, []int{12}},
		{"rounds that persist", func(s *State) { s.PersistRounds = true }, []int{12}},
	} {
		st := final
		st.Wins = [2][]Win{one, one}
		c.change(&st)
		st.Calls[0] = Shown{Call: CallRound}
		*v.out = List{}
		v.addCalls(&st)
		var groups []int
		for _, op := range ofKind(v.out.Ops, OpSprite) {
			groups = append(groups, op.Group)
		}
		if !slices.Equal(groups, c.want) {
			t.Errorf("%s: sprites drawn %v, want %v", c.name, groups, c.want)
		}
	}
}

func TestDecodeState_ReadsTheDrawLimitsAndTakesNoLimitWhenAbsent(t *testing.T) {
	var s State
	if err := DecodeState([]byte(`{"draws":2,"maxDraws":[1,3],"persistRounds":true}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Draws != 2 || s.MaxDraws != [2]int{1, 3} || !s.PersistRounds {
		t.Errorf("state = %+v", s)
	}
	var none State
	if err := DecodeState([]byte(`{"round":2}`), &none); err != nil {
		t.Fatal(err)
	}
	if none.MaxDraws != [2]int{-1, -1} {
		t.Errorf("MaxDraws = %v with none given, want -1, -1 (no limit)", none.MaxDraws)
	}
}

// A win count is drawn for a side in the game modes its [WinCount] lists, with
// the side's wins in place of %s (fightscreen.go:4699, 5937-5941).
func TestAddWinCounts_DrawTheWinsOfASideInTheModesItShowsIn(t *testing.T) {
	v := fullView(t)
	written := func(text string) lifebar.Text {
		wc := v.lb.Time.Counter
		wc.Font.No = 99 // a font that is not loaded: the built-in text, which the list keeps
		wc.Text = text
		return wc
	}
	v.lb.WinCount[0] = lifebar.WinCount{Pos: [2]int{10, 8}, Text: written("WINS %s"), Enabled: map[string]bool{"versus": true}}
	v.lb.WinCount[1] = lifebar.WinCount{Pos: [2]int{200, 8}, Text: written("%s WINS"), Enabled: map[string]bool{"versus": true, "watch": true}}
	for _, c := range []struct {
		name string
		mode string
		want []string
	}{
		{"versus", "versus", []string{"WINS 3", "5 WINS"}},
		{"watch", "watch", []string{"5 WINS"}},
		{"no mode", "", nil},
		{"arcade", "arcade", nil},
	} {
		*v.out = List{}
		st := State{Round: 1, Mode: c.mode, WinCounts: [2]int{3, 5}}
		v.addModeSections(&st, 0)
		if !slices.Equal(v.out.Texts, c.want) {
			t.Errorf("%s: texts %q, want %q", c.name, v.out.Texts, c.want)
		}
	}
}

func TestDecodeState_ReadsTheGameModeAndTheWinCounts(t *testing.T) {
	var s State
	if err := DecodeState([]byte(`{"mode":"versus","winCounts":[4,2]}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Mode != "versus" || s.WinCounts != [2]int{4, 2} {
		t.Errorf("state = %+v", s)
	}
}

// The mode sections draw in the modes they list (fightscreen.go:5909-5941), each with
// its value in place of its % codes.
func TestAddModeSections_DrawTheTimerScoreMatchAndAILevelInTheirModes(t *testing.T) {
	v := fullView(t)
	text := func(s string) lifebar.Text {
		x := v.lb.Time.Counter
		x.Font.No = 99
		x.Text = s
		return x
	}
	modes := func(names ...string) map[string]bool {
		m := map[string]bool{}
		for _, n := range names {
			m[n] = true
		}
		return m
	}
	v.lb.Timer = lifebar.ModeText{Text: text("T %m:%s.%x"), Enabled: modes("timeattack")}
	v.lb.Match = lifebar.ModeText{Text: text("STAGE %s"), Enabled: modes("survival")}
	v.lb.Score[0] = lifebar.ModeText{Text: text("%s"), Enabled: modes("arcade"), IntegerSeparator: ",", DecimalSeparator: ".", IntegerPad: 6, DecimalPlaces: 1, Max: 1e9}
	v.lb.AILevel[1] = lifebar.ModeText{Text: text("CPU-%s %p"), Enabled: modes("watch"), DecimalSeparator: ".", DecimalPlaces: 1}
	for _, c := range []struct {
		name string
		st   State
		want []string
	}{
		// 61.5 seconds: Ikemen GO's floating point arithmetic gives 49 hundredths, not 50.
		{"time attack", State{Mode: "timeattack", ElapsedTicks: 60*61 + 30}, []string{"T 01:01.49"}},
		{"survival", State{Mode: "survival", MatchNo: 3}, []string{"STAGE 3"}},
		{"arcade, padded and separated", State{Mode: "arcade", Scores: [2]float32{1234.56, 0}}, []string{"001,234.5"}},
		{"arcade, a zero score with no pad draws nothing but the padded zeros", State{Mode: "arcade"}, []string{"000,000.0"}},
		{"watch, an AI level", State{Mode: "watch", AILevels: [2]float32{0, 4}}, []string{"CPU-4.0 50"}},
		{"watch with no AI level", State{Mode: "watch"}, nil},
		{"versus shows none of them", State{Mode: "versus", MatchNo: 3}, nil},
	} {
		*v.out = List{}
		c.st.Round = 1
		v.addModeSections(&c.st, 0)
		if !slices.Equal(v.out.Texts, c.want) {
			t.Errorf("%s: texts %q, want %q", c.name, v.out.Texts, c.want)
		}
	}
}

func TestDecodeState_ReadsTheModeValues(t *testing.T) {
	var s State
	if err := DecodeState([]byte(`{"elapsedTicks":99,"matchNo":4,"scores":[1.5,2],"aiLevels":[3,0.5]}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.ElapsedTicks != 99 || s.MatchNo != 4 || s.Scores != [2]float32{1.5, 2} || s.AILevels != [2]float32{3, 0.5} {
		t.Errorf("state = %+v", s)
	}
}

// When a call shows and ends, by Ikemen GO's rules (common.go:1718 End, fightscreen.go:
// 3684-3830, 3814-3840): it waits its time, then is drawn until End says so, a
// displaytime of 0 or more by that many ticks, a negative one by its action.
func TestCallTimes_FollowTheWaitAndTheEndOfEachCall(t *testing.T) {
	v := fullView(t)
	r := &v.lb.Round
	number := 100
	action := func(frames ...int) lifebar.Element {
		list := make([]air.Frame, len(frames))
		for i, time := range frames {
			list[i] = air.Frame{Time: time}
		}
		number++
		v.lb.Animations[number] = air.Animation{Number: number, Frames: list}
		return lifebar.Element{HasAnim: true, Anim: number}
	}
	r.RoundTime, r.FightTime, r.KoTime, r.WinTime = 20, 5, 10, 30
	r.RoundDefault = lifebar.Announcement{DisplayTime: 40}
	r.Fight = lifebar.Announcement{DisplayTime: -2, Element: action(6, 4)}
	r.Ko = lifebar.Announcement{DisplayTime: -2, Element: action(3, 2)}
	r.Draw = lifebar.Announcement{DisplayTime: 25}
	st := &State{Round: 1, WinsNeeded: [2]int{2, 2}, MaxDraws: [2]int{-1, -1}}

	for _, c := range []struct {
		name          string
		call          Call
		start, length int
	}{
		{"round: its time, then the default's displaytime less one", CallRound, 20, 39},
		{"fight: an action played once, 6 + 4 ticks, the end checked after it moves", CallFight, 5, 9},
		{"ko: an action played once, 3 + 2 ticks and one more as the end is checked before it moves (the 10 of a MUGEN lifebar added to its start)", CallKO, 10 + 10, 5},
		{"draw: its win time and displaytime", CallDraw, 30, 24},
	} {
		start, length := v.CallTimes(c.call, st)
		if start != c.start || length != c.length {
			t.Errorf("%s: start %d, length %d; want %d, %d", c.name, start, length, c.start, c.length)
		}
	}
}

func TestCallTimes_ACallWithNothingToWaitForIsNotDrawnAndAHeldOneNeverEndsWhereTheGameDoesNotSayItDoes(t *testing.T) {
	v := fullView(t)
	r := &v.lb.Round
	r.Fight = lifebar.Announcement{DisplayTime: -2}
	v.lb.Animations[8] = air.Animation{Number: 8, Frames: []air.Frame{{Time: 5}, {Time: -1}}}
	r.Ko = lifebar.Announcement{DisplayTime: -2, Element: lifebar.Element{HasAnim: true, Anim: 8}}
	r.Win[0] = lifebar.Announcement{DisplayTime: -2, Element: lifebar.Element{HasAnim: true, Anim: 8}}
	st := &State{Round: 1, Winner: 0, MaxDraws: [2]int{-1, -1}}

	if _, length := v.CallTimes(CallFight, st); length != 0 {
		t.Errorf("fight with no action: length %d, want 0 (ended at its first tick)", length)
	}
	if _, length := v.CallTimes(CallWin, st); length != -1 {
		t.Errorf("win on a held frame: length %d, want -1 (the win call does not end on a held frame)", length)
	}
}

// The round's fade covers the screen with its colour, dark at the first tick of
// a round and lighter each tick until its time is over (Fade.draw, rect.go:134:
// alpha 255 less 255 times (elapsed - 1) over the time), over everything else.
func TestFade_CoversTheScreenFromTheFirstTickOfTheRound(t *testing.T) {
	v := fullView(t)
	v.lb.Round.FadeIn = lifebar.Fade{Time: 30, Col: [3]int{1, 2, 3}, Anim: -1}
	for _, c := range []struct {
		name  string
		ticks int
		alpha int
		drawn bool
	}{
		{"the first tick is fully covered", 0, 255, true},
		{"after 15 ticks half", 16, 127, true},
		{"the last tick of the time", 30, 8, true},
		{"after its time nothing", 31, 0, false},
		{"no round clock nothing", -1, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var l List
			v.Draw(&l, &State{Round: 1, RoundTicks: c.ticks, FadeOutTicks: -1, WinsNeeded: [2]int{2, 2}, MaxDraws: [2]int{-1, -1}}, 0)
			var fills []Op
			for _, op := range l.Ops {
				if op.Kind == OpFill {
					fills = append(fills, op)
				}
			}
			if !c.drawn {
				if len(fills) != 0 {
					t.Fatalf("fills = %+v, want none", fills)
				}
				return
			}
			want := Op{Kind: OpFill, W: 320, H: 240, Color: [3]int{1, 2, 3}, Alpha: c.alpha}
			if len(fills) != 1 || fills[0] != want {
				t.Fatalf("fills = %+v, want [%+v]", fills, want)
			}
			if last := l.Ops[len(l.Ops)-1]; last.Kind != OpFill {
				t.Errorf("the fade is under %+v, it must be over everything", last)
			}
		})
	}
}

// The fade out starts clear and ends covered (alpha 255 times elapsed over the
// time), and an action that exists is drawn instead of the colour for its length.
func TestFade_OutGrowsAndAnActionReplacesTheColour(t *testing.T) {
	v := fullView(t)
	v.lb.Round.FadeOut = lifebar.Fade{Time: 10, Col: [3]int{9, 9, 9}, Anim: -1}
	var l List
	v.Draw(&l, &State{Round: 1, RoundTicks: -1, FadeOutTicks: 5, WinsNeeded: [2]int{2, 2}, MaxDraws: [2]int{-1, -1}}, 0)
	want := Op{Kind: OpFill, W: 320, H: 240, Color: [3]int{9, 9, 9}, Alpha: 127}
	if last := l.Ops[len(l.Ops)-1]; last != want {
		t.Errorf("last op = %+v, want %+v", last, want)
	}

	v.lb.Animations[40] = air.Animation{Number: 40, Frames: []air.Frame{{Time: 4}}}
	v.lb.Round.FadeIn = lifebar.Fade{Time: 30, Col: [3]int{1, 2, 3}, HasAnim: true, Anim: 40}
	for _, c := range []struct {
		ticks int
		fills int
	}{{0, 0}, {3, 0}, {4, 0}} {
		l = List{}
		v.Draw(&l, &State{Round: 1, RoundTicks: c.ticks, FadeOutTicks: -1, WinsNeeded: [2]int{2, 2}, MaxDraws: [2]int{-1, -1}}, 0)
		for _, op := range l.Ops {
			if op.Kind == OpFill {
				t.Errorf("tick %d: a fill is drawn where the action replaces the colour: %+v", c.ticks, op)
			}
		}
	}
}

// An action that interpolates its offset moves the sprite from one frame's
// offset to the next one's over the first frame's time: the default lifebar's
// FIGHT! (action 520) flies in from (-640,-640) this way (Animation.
// UpdateInterpolation, anim.go:855).
func TestAddElement_FollowsTheInterpolationOfAnAction(t *testing.T) {
	v := fullView(t)
	lb, _ := lifebar.Parse("[Begin Action 9]\n1,0, -40,-20, 10\nInterpolate Offset\n1,0, 0,0, 10\n")
	v.lb.Animations[9] = lb.Animations[9]
	if got := v.lb.Animations[9].InterpolateOffset; len(got) != 1 || got[0] != 1 {
		t.Fatalf("interpolate offset read as %v, want [1]", got)
	}
	e := lifebar.Element{HasAnim: true, Anim: 9, Layout: lifebar.Layout{Facing: 1, VFacing: 1, Scale: [2]float32{1, 1}}}
	xAt := func(ticks int) float32 {
		v.out = &List{}
		v.addElement(v.screen(), &e, [2]int{100, 100}, e.Layout.LayerNo, ticks)
		if len(v.out.Ops) != 1 {
			t.Fatalf("tick %d: %d ops, want 1", ticks, len(v.out.Ops))
		}
		return v.out.Ops[0].X
	}
	start, middle, last := xAt(0), xAt(5), xAt(10)
	// From -40 at tick 0 to 0 at tick 10: 20 units in at tick 5.
	if middle-start != 20 || last-start != 40 {
		t.Errorf("x at ticks 0, 5, 10 = %v, %v, %v; want it to move 20 then 20 more", start, middle, last)
	}
}
