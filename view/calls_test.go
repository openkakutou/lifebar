package view

import (
	"slices"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

// callsDrawn is what a view draws for st, the calls alone.
func callsDrawn(v *View, st *State) string {
	v.out = &List{}
	v.addCalls(st)
	return drawnText(v.out)
}

// The background and top layers of the calls that end a round play while the
// call waits, so they are further than its picture: the "WINNER!" of a lifebar
// whose win.time is 60 is 60 ticks in when the name shows.
func TestDraw_TheLayersOfAnEndCallHavePlayedItsWait(t *testing.T) {
	v := fullView(t)
	v.lb.Animations[20] = air.Animation{Frames: []air.Frame{{Group: 7, Time: 60}, {Group: 8, Time: 40}, {Group: 9, Time: -1}}}
	moving := lifebar.Element{HasAnim: true, Anim: 20, Layout: solidAt(1, [2]float32{}).Layout}
	call := lifebar.Announcement{Element: solidAt(5, [2]float32{}), DisplayTime: 180, Bg: []lifebar.Element{moving}, Top: moving}
	r := &v.lb.Round
	r.Pos = [2]int{}
	r.Fight, r.Ko, r.Dko, r.To, r.Draw, r.Win[0] = call, call, call, call, call, call
	r.FightTime, r.KoTime, r.DkoTime, r.ToTime, r.WinTime = 60, 50, 50, 50, 60
	for _, c := range []struct {
		call    Call
		elapsed int
		want    string
	}{
		{CallFight, 0, "7@0,0 5@0,0 7@0,0"},
		{CallFight, 60, "8@0,0 5@0,0 8@0,0"},
		{CallKO, 0, "8@0,0 5@0,0 8@0,0"},
		{CallKO, 40, "9@0,0 5@0,0 9@0,0"},
		{CallDKO, 0, "8@0,0 5@0,0 8@0,0"},
		{CallTO, 0, "8@0,0 5@0,0 8@0,0"},
		{CallWin, 0, "8@0,0 5@0,0 8@0,0"},
		{CallWin, 39, "8@0,0 5@0,0 8@0,0"},
		{CallWin, 40, "9@0,0 5@0,0 9@0,0"},
		{CallDraw, 0, "8@0,0 5@0,0 8@0,0"},
	} {
		st := &State{Round: 1, Calls: [4]Shown{{Call: c.call, Elapsed: c.elapsed}}}
		if got := callsDrawn(v, st); got != c.want {
			t.Errorf("call %d at %d draws %s, want %s", c.call, c.elapsed, got, c.want)
		}
	}
}

// The bars hidden by a dialogue leave the calls and the fades on screen (FightScreen.visible, v1.0.0,
// fightscreen.go:5622-5629, 5834-5843).
func TestDraw_HiddenBarsLeaveTheCallsAndTheFades(t *testing.T) {
	v := fullView(t)
	v.lb.Round.Pos = [2]int{}
	v.lb.Round.Fight = lifebar.Announcement{Element: solidAt(5, [2]float32{}), DisplayTime: 90}
	v.lb.Round.FadeIn = lifebar.Fade{Time: 30, Anim: -1}
	st := &State{Round: 1, RoundTicks: 10, FadeOutTicks: NoClock, Calls: [4]Shown{{Call: CallFight}}}
	var shown, hidden List
	v.Draw(&shown, st, 10)
	st.BarsHidden = true
	v.Draw(&hidden, st, 11)
	if len(shown.Ops) <= 2 {
		t.Fatalf("%d ops with the bars, want more than the call and the fade", len(shown.Ops))
	}
	if len(hidden.Ops) != 2 || hidden.Ops[0].Kind != OpSprite || hidden.Ops[1].Kind != OpFill {
		t.Errorf("hidden bars draw %+v, want the call and the fade", hidden.Ops)
	}
}

// A fight call that waits its fight.time prints its text already, but has no
// picture yet.
func TestDraw_AFightCallThatWaitsShowsItsTextOnly(t *testing.T) {
	v := fullView(t)
	text := shownText("Fight")
	text.Font.No = 2
	v.lb.Round.Fight = lifebar.Announcement{Text: text, DisplayTime: 9, Bg: []lifebar.Element{solidAt(7, [2]float32{})}}
	st := &State{Round: 1, Calls: [4]Shown{{}, {Call: CallFight, Elapsed: -4}}}
	callsDrawn(v, st)
	if len(v.out.Ops) != 1 || !slices.Equal(v.out.Texts, []string{"Fight"}) {
		t.Errorf("ops = %+v texts %q, want the text alone", v.out.Ops, v.out.Texts)
	}
	v.lb.Round.Fight.Element = solidAt(5, [2]float32{})
	if got := callsDrawn(v, st); got != "" {
		t.Errorf("with a picture: %s, want nothing before it starts", got)
	}
}

// A call is drawn layer by layer, as the game passes over the fight screen: a
// background on layer 2 covers a text on layer 1.
func TestDraw_ACallIsDrawnLayerByLayer(t *testing.T) {
	v := fullView(t)
	over := solidAt(7, [2]float32{})
	over.Layout.LayerNo = 2
	picture := solidAt(5, [2]float32{})
	picture.Layout.LayerNo = 1
	v.lb.Round.Pos = [2]int{}
	v.lb.Round.Ko = lifebar.Announcement{Element: picture, Bg: []lifebar.Element{over}, DisplayTime: -2}
	st := &State{Round: 1, Calls: [4]Shown{{}, {}, {Call: CallKO}}}
	if got := callsDrawn(v, st); got != "5@0,0 7@0,0" {
		t.Errorf("drawn %s, want the picture of layer 1 then the background of layer 2", got)
	}
}

// How the round was won shows with the win call, the perfect or clutch one
// first, at its own place and for its own time.
func TestDraw_HowTheRoundWasWonShowsWithTheWinCall(t *testing.T) {
	v := fullView(t)
	r := &v.lb.Round
	r.WinTime = 60
	r.Win[1] = lifebar.Announcement{DisplayTime: 180}
	mark := func(group int) lifebar.WinTypeCall {
		return lifebar.WinTypeCall{Pos: [2]int{group, 0}, Bg: solidAt(group, [2]float32{}), Text: lifebar.Text{Font: lifebar.TextFont{No: -1}}, Time: 50, DisplayTime: 20}
	}
	r.WinTypes[1] = lifebar.WinTypeCalls{Normal: mark(1), Hyper: mark(2), Teammate: mark(3), Perfect: mark(4), Clutch: mark(5)}
	for _, c := range []struct {
		name    string
		win     Win
		elapsed int
		want    string
	}{
		{"normal", Win{}, 0, "1@1,0"},
		{"perfect hyper", Win{Type: WinHyper, Perfect: true}, 0, "4@4,0 2@2,0"},
		{"clutch teammate", Win{Type: WinTeammate, Clutch: true}, 0, "5@5,0 3@3,0"},
		{"its last tick, 20 after its 50", Win{}, 9, "1@1,0"},
		{"after it", Win{}, 10, ""},
	} {
		st := &State{Round: 1, Winner: 1, RoundWin: c.win, Calls: [4]Shown{{}, {}, {}, {Call: CallWin, Elapsed: c.elapsed}}}
		if got := callsDrawn(v, st); got != c.want {
			t.Errorf("%s: drawn %q, want %q", c.name, got, c.want)
		}
	}
	if got := callsDrawn(v, &State{Round: 1, Calls: [4]Shown{{}, {}, {}, {Call: CallDraw}}}); got != "" {
		t.Errorf("a draw shows %q, want no win type", got)
	}
}

func TestDraw_TheWinCallOfATeamAndOfAPlayerAgainstTheComputer(t *testing.T) {
	v := fullView(t)
	r := &v.lb.Round
	call := func(text string) lifebar.Announcement {
		return lifebar.Announcement{Text: lifebar.Text{Text: text, Font: lifebar.TextFont{No: 2}}, DisplayTime: 9}
	}
	lost, beat := call("%s lost"), call("%s beat it")
	r.Win = [2]lifebar.Announcement{call("%s 1"), call("%s 1")}
	r.WinTeam = [3][2]lifebar.Announcement{{call("%s and %s"), call("%s and %s")}, {call("Team %s"), call("Team %s")}, {call("%d %s"), call("%d %s")}}
	r.AIWin[0][0], r.AILose[0][0] = &lost, &beat
	for _, c := range []struct {
		name   string
		size   int
		mode   lifebar.TeamMode
		winner int
		ai     [2]float32
		want   string
	}{
		{"alone", 1, lifebar.Single, 0, [2]float32{}, "Ann 1"},
		{"a team of two", 2, lifebar.Simul, 0, [2]float32{}, "Ann and Bob"},
		{"three", 3, lifebar.Tag, 0, [2]float32{}, "Team Ann"},
		{"four of the second side", 4, lifebar.Simul, 1, [2]float32{}, "2 Ann"},
		{"a turns side fights one at a time", 3, lifebar.Turns, 0, [2]float32{}, "Ann 1"},
		{"the player beats the computer", 1, lifebar.Single, 0, [2]float32{0, 4}, "Ann beat it"},
		{"the computer beats the player", 1, lifebar.Single, 1, [2]float32{0, 4}, "Zed lost"},
		{"no such call for that side", 1, lifebar.Single, 0, [2]float32{4, 0}, "Ann 1"},
		{"two computers", 1, lifebar.Single, 0, [2]float32{4, 4}, "Ann 1"},
	} {
		st := &State{Round: 1, Winner: c.winner, AILevels: c.ai, WinnerNames: []string{"Ann", "Bob"}, LoserNames: []string{"Zed"}, Calls: [4]Shown{{Call: CallWin}}}
		st.Sides[c.winner].Team = Team{Mode: c.mode, Size: c.size}
		callsDrawn(v, st)
		if !slices.Equal(v.out.Texts, []string{c.want}) {
			t.Errorf("%s: %q, want %q", c.name, v.out.Texts, c.want)
		}
	}
}

func TestFormatCall_FormatsAsTheGameDoes(t *testing.T) {
	for _, c := range []struct {
		text string
		args []any
		want string
	}{
		{"Round %i", []any{int32(3)}, "Round 3"},
		{"Round %02i", []any{int32(3)}, "Round 03"},
		{"Final", []any{int32(3)}, "Final"},
		{"%s Wins", []any{"Ken", "Kai"}, "Ken Wins"},
		{"%s & %s", []any{"Ken"}, "Ken & %!s(MISSING)"},
		{"%li%%", []any{int32(9)}, "9%"},
		{"100%", nil, "100%!(NOVERB)"},
	} {
		if got := formatCall(c.text, c.args...); got != c.want {
			t.Errorf("%q with %v = %q, want %q", c.text, c.args, got, c.want)
		}
	}
}

// A win icon has the icon of its type, the perfect or the clutch one over it,
// and a top over each place.
func TestDraw_AWinIconHasItsTypeItsClutchAndItsTop(t *testing.T) {
	v := fullView(t)
	wi := &v.lb.WinIcon[0]
	wi.Icons.Teammate, wi.Icons.Clutch, wi.Top = solidAt(5, [2]float32{}), solidAt(6, [2]float32{}), solidAt(12, [2]float32{})
	st := &State{Round: 2, WinsNeeded: [2]int{2, 0}, Wins: [2][]Win{{{Type: WinTeammate, Clutch: true}}, {}}}
	v.out = &List{}
	v.addWinIcons(st, 0)
	var groups []int
	for _, op := range v.out.Ops {
		groups = append(groups, op.Group)
	}
	if want := []int{7, 7, 5, 6, 12, 12}; !slices.Equal(groups, want) {
		t.Errorf("groups = %v, want %v: two places, the win and its clutch, two tops", groups, want)
	}
}
