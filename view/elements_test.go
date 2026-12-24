package view

import (
	"testing"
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

// A fighter without a portrait draws none, its other face layers stay.
func TestAddFaces_SkipsAFighterWithoutAPortrait(t *testing.T) {
	v := fullView(t)
	v.fr = oneOnOneFrame(v, [2]int{0, 1000})
	v.addFaces(0, &Faces{})
	equalOps(t, v.out.Ops, []Op{sprite(6, 0, 30, 110, 16, 16)})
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
// sprite 12,0 (80x30), then its text centered, "Round %i" as "Round 1", 42 px
// wide in the built-in font, so from 139 and 7 above the pos.
func TestAddCalls_ShowsTheRoundCallWithItsText(t *testing.T) {
	v := fullView(t)
	st := &State{Round: 1, Calls: [4]Shown{{Call: CallRound}}}
	v.addCalls(st)
	equalOps(t, v.out.Ops, []Op{sprite(12, 0, 160, 100, 80, 30), builtIn(0, 139, 93)})
	if len(v.out.Texts) != 1 || v.out.Texts[0] != "Round 1" {
		t.Errorf("texts = %q, want [Round 1]", v.out.Texts)
	}
}

// Before any call is due, nothing is drawn.
func TestAddCalls_DrawsNothingBeforeACallIsDue(t *testing.T) {
	v := fullView(t)
	v.addCalls(&State{})
	equalOps(t, v.out.Ops, nil)
}
