package view

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
)

// callsView is a view of testdata/round-calls.def: its texts are built-in ones,
// the sheet is that of the full lifebar.
func callsView(t *testing.T) *View {
	t.Helper()
	fsys := fullFS(t)
	fsys["fight.def"].Data = readTestdata(t, "testdata/round-calls.def")
	return openFS(t, fsys)
}

// drawnText is the sprites and texts of l, each with its place.
func drawnText(l *List) string {
	var out []string
	for _, op := range l.Ops {
		switch op.Kind {
		case OpSprite:
			out = append(out, fmt.Sprintf("%d@%g,%g", op.Group, op.X, op.Y))
		case OpText:
			out = append(out, fmt.Sprintf("%q@%g,%g", l.Texts[op.Text], op.X, op.Y))
		}
	}
	return strings.Join(out, " ")
}

// recordedRound is a round of testdata/round-calls.json: Ikemen GO's own
// FightScreenRound (fightscreen.go, commit 54d4148a) played it with
// round-calls.def in a scratch program, which noted what it drew and the sounds
// it started at each displayed frame where one of the two changes.
type recordedRound struct {
	Name                  string
	State                 State
	Finish                Finish
	SkipRound, SkipFinish bool
	// Intro is the round clock of each frame, Held the frames of the slow motion
	// that hold a tick, Decided the first frame that finds the round decided.
	Intro   []int
	Held    []int
	Decided int
	// Changes are the frame, what is drawn, the sounds.
	Changes [][3]any
}

func recordedRounds(t *testing.T) []recordedRound {
	t.Helper()
	var rounds []recordedRound
	if err := json.Unmarshal(readTestdata(t, "testdata/round-calls.json"), &rounds); err != nil {
		t.Fatal(err)
	}
	if len(rounds) == 0 {
		t.Fatal("no round recorded")
	}
	return rounds
}

func TestAnnouncer_ShowsAndSoundsTheCallsAsIkemenGoDoes(t *testing.T) {
	for _, round := range recordedRounds(t) {
		t.Run(round.Name, func(t *testing.T) {
			v := callsView(t)
			var a Announcer
			var sounds []lifebar.SoundRef
			want, next := "", 0
			for frame, intro := range round.Intro {
				clock := RoundClock{Intro: intro, SkipRound: round.SkipRound, SkipFinish: round.SkipFinish}
				if frame >= round.Decided {
					clock.Finish = round.Finish
				}
				v.StepOutro(&a, &round.State, clock)
				if !slices.Contains(round.Held, frame) {
					v.StepCalls(&a, &round.State, clock)
				}
				round.State.Calls = a.Calls()
				v.out = &List{}
				v.addCalls(&round.State)

				wantSounds := ""
				if next < len(round.Changes) && round.Changes[next][0] == float64(frame) {
					want, wantSounds = round.Changes[next][1].(string), round.Changes[next][2].(string)
					next++
				}
				if got := drawnText(v.out); got != want {
					t.Fatalf("frame %d, calls %v:\n got %s\nwant %s", frame, round.State.Calls, got, want)
				}
				sounds = a.DrainSounds(sounds[:0])
				gotSounds := ""
				for _, s := range sounds {
					gotSounds += fmt.Sprintf("%d,%d ", s.Group, s.Number)
				}
				if gotSounds != wantSounds {
					t.Fatalf("frame %d sounds %q, want %q", frame, gotSounds, wantSounds)
				}
			}
		})
	}
}

// A new round's intro forgets the calls of the last one.
func TestAnnouncer_StartsAgainWithTheIntroOfARound(t *testing.T) {
	v := callsView(t)
	var a Announcer
	st := &State{Round: 1}
	for intro := v.lb.Round.CtrlTime; intro > 0; intro-- {
		v.StepCalls(&a, st, RoundClock{Intro: intro})
	}
	if a.Calls() == [4]Shown{} {
		t.Fatal("no call showed in the intro")
	}
	v.StepCalls(&a, st, RoundClock{Intro: v.lb.Round.CtrlTime + 1})
	if a.Calls() != [4]Shown{} {
		t.Errorf("calls in the next intro = %v, want none", a.Calls())
	}
}

// The calls that end the round do not start by the frames alone, nor before the
// fight call is over.
func TestAnnouncer_WaitsForTheRoundToBeDecided(t *testing.T) {
	v := callsView(t)
	var a Announcer
	st := &State{Round: 1}
	for range 50 {
		v.StepOutro(&a, st, RoundClock{Intro: -1, Finish: FinishKO})
	}
	v.StepCalls(&a, st, RoundClock{Intro: -1, Finish: FinishKO})
	if got := a.Calls()[finishSlot]; got.Call != CallNone {
		t.Errorf("KO slot = %v before the fight call is over, want none", got)
	}
	if got := a.DrainSounds(nil); len(got) != 0 {
		t.Errorf("sounds = %v, want none", got)
	}
}

// A double KO shows no win call, unless dko.showdraw asks for the draw one.
func TestAnnouncer_ADoubleKOShowsADrawOnlyWhenAsked(t *testing.T) {
	for _, showDraw := range []bool{false, true} {
		v := callsView(t)
		v.lb.Round.DkoShowDraw = showDraw
		var a Announcer
		st := &State{Round: 2, Winner: -1}
		for range 60 {
			v.StepCalls(&a, st, RoundClock{Intro: 0})
		}
		drawn := false
		for intro := -1; intro > -60; intro-- {
			clock := RoundClock{Intro: intro, Finish: FinishDKO}
			v.StepOutro(&a, st, clock)
			v.StepCalls(&a, st, clock)
			call := a.Calls()[winSlot].Call
			if call == CallWin {
				t.Fatalf("showdraw %v: a win call after a double KO", showDraw)
			}
			drawn = drawn || call == CallDraw
		}
		if drawn != showDraw {
			t.Errorf("showdraw %v: the draw call showed = %v", showDraw, drawn)
		}
	}
}
