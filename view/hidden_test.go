package view

import (
	"slices"
	"testing"

	"github.com/openkakutou/lifebar"
)

// sectionsOf are the sections and sides l draws something of.
func sectionsOf(l *List) map[OwnerSpan]bool {
	drawn := map[OwnerSpan]bool{}
	for _, span := range l.Owners {
		if span.To > span.From {
			drawn[OwnerSpan{Section: span.Section, Side: span.Side}] = true
		}
	}
	return drawn
}

// everything is a state of two fighters that has something to draw in each part of fullView's lifebar.
func everything(v *View) *State {
	st := &State{Round: 1, Seconds: 42, WinsNeeded: [2]int{2, 2}, Mode: "versus", RoundTicks: NoClock, FadeOutTicks: NoClock}
	shown := solidAt(5, [2]float32{})
	text := shownText("text")
	text.Font.No = 2
	for side := range st.Sides {
		st.Sides[side].Fighters[0] = Fighter{Name: "Ken", Life: 500, LifeMax: 1000, Power: PowerLevel{Value: 100, Max: 1000}, Sheet: side, Guard: Gauge{On: true, Points: 5, Max: 10}, Stun: Gauge{On: true, Points: 5, Max: 10}}
		st.Combos[side] = Combo{Shown: true, Hits: 3}
		st.Messages[side] = []Message{{Start: 0, Text: "Counter", Time: 100}}
		layout := v.layoutOf(Team{})
		layout.Guard[side].Bg0, layout.Stun[side].Bg0 = shown, shown
		st.Faces[Portrait(side, false)] = portrait
		v.lb.WinIcon[side].Bg0, v.lb.WinIcon[side].UseIconUpTo = shown, 2
		v.lb.Combo[side].Bg = shown
		v.lb.Action[side].Text.Font.No = 2
		v.lb.WinCount[side] = lifebar.ModeText{Enabled: map[string]bool{"versus": true}, Text: text}
	}
	v.lb.HasAction = true
	return st
}

// Each part a fighter hides is gone for it alone, the rest is drawn; the parts of a side are those its first fighter
// hides (FightScreen.draw, v1.0.0, fightscreen.go:5632-5828).
func TestDraw_AFighterHidesAPartOfItsOwn(t *testing.T) {
	v := fullView(t)
	st := everything(v)
	var l List
	v.Draw(&l, st, 30)
	all := sectionsOf(&l)
	for _, tt := range []struct {
		part    Parts
		section Section
	}{
		{PartLife, SectionLife}, {PartPower, SectionPower}, {PartGuard, SectionGuard}, {PartStun, SectionStun}, {PartFace, SectionFace},
		{PartName, SectionName}, {PartWinIcons, SectionWinIcon}, {PartCombo, SectionCombo}, {PartMessages, SectionAction},
	} {
		gone := OwnerSpan{Section: tt.section, Side: 1}
		if !all[gone] {
			t.Fatalf("%q is not drawn when nothing is hidden: the test cannot tell", tt.section)
		}
		st.Sides[1].Fighters[0].Hidden = tt.part
		v.Draw(&l, st, 30)
		drawn := sectionsOf(&l)
		if drawn[gone] || len(drawn) != len(all)-1 {
			t.Errorf("hiding %q leaves %v of %v", tt.section, drawn, all)
		}
	}
}

// The match hides its clock alone, or all the bars, the win counts included: the combos, the messages and the calls stay
// (fightscreen.go:5633, 5774, 5812-5843).
func TestDraw_TheMatchHidesTheTimeOrTheBars(t *testing.T) {
	v := fullView(t)
	st := everything(v)
	var l List
	v.Draw(&l, st, 30)
	all := sectionsOf(&l)
	st.Hidden = PartTime
	v.Draw(&l, st, 30)
	clock := OwnerSpan{Section: SectionTime, Side: SharedSide}
	if drawn := sectionsOf(&l); !all[clock] || drawn[clock] || len(drawn) != len(all)-1 {
		t.Errorf("without the time: %v of %v", drawn, all)
	}
	st.Hidden = PartBars
	v.Draw(&l, st, 30)
	drawn := sectionsOf(&l)
	for span := range drawn {
		if !slices.Contains([]Section{SectionCombo, SectionAction, SectionRound}, span.Section) {
			t.Errorf("%q is drawn without the bars", span.Section)
		}
	}
	if len(drawn) < 4 {
		t.Errorf("without the bars: %v, want the combos and the messages of both sides", drawn)
	}
}
