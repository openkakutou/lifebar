package view

import (
	"testing"

	"github.com/openkakutou/lifebar"
)

// pulsingTimer is a view of a timer whose counters pulse, one under 10 seconds and
// one from 10 on.
func pulsingTimer(t *testing.T) *View {
	t.Helper()
	lb, _ := lifebar.Parse("[Time]\npos = 160,20\ncounter.font = 1,0,0\n" +
		"counter1.font = 1,0,0\ncounter1.palfx.sinmul = 0,128,128,20\n" +
		"counter10.font = 1,0,0\ncounter10.palfx.sinmul = 0,128,128,20\n")
	v := New(&lb, lifebar.Resources{}, nil)
	v.fonts[1] = numFont(t)
	return v
}

// timerAges is the steps of the counter shown at each tick from first to last, the
// seconds left being those secondsAt gives.
func timerAges(v *View, first, last int, secondsAt func(tick int) int) map[int]int {
	ages := map[int]int{}
	var list List
	for tick := first; tick <= last; tick++ {
		v.Draw(&list, &State{Seconds: secondsAt(tick)}, tick)
		ages[tick] = v.fr.timerAge
	}
	return ages
}

// The timer steps the counter the tick before drew, then draws the one of the
// seconds left (FightScreenTime.step and draw, v1.0.0, fightscreen.go:2310-2352):
// counter1 takes over at tick 100 with its effect not started, and starts at
// tick 101.
func TestTimer_ACounterThatTakesOverStartsItsPulse(t *testing.T) {
	v := pulsingTimer(t)
	ages := timerAges(v, 1, 130, func(tick int) int {
		if tick < 100 {
			return 11
		}
		return 9
	})
	for tick, want := range map[int]int{1: 0, 2: 1, 99: 98, 100: 0, 101: 1, 130: 30} {
		if ages[tick] != want {
			t.Errorf("tick %d: %d steps, want %d", tick, ages[tick], want)
		}
	}
}

// Nothing starts a counter again at a new round (FightScreenTime.reset,
// v1.0.0, fightscreen.go:2316-2319): it goes on from where it was.
func TestTimer_ACounterGoesOnInTheNextRound(t *testing.T) {
	v := pulsingTimer(t)
	seconds := func(int) int { return 50 }
	timerAges(v, 1, 40, seconds)
	ages := timerAges(v, 1, 3, seconds)
	if ages[1] != 40 || ages[3] != 42 {
		t.Errorf("ages %v, want 40 then 42", ages)
	}
	v.Reset()
	if ages = timerAges(v, 1, 2, seconds); ages[2] != 1 {
		t.Errorf("after Reset: %v, want 1 at tick 2", ages)
	}
}

// A page that draws one tick only shows the counter as if it had been there from
// the start.
func TestTimer_AFirstDrawingLateShowsTheTicksGone(t *testing.T) {
	ages := timerAges(pulsingTimer(t), 300, 300, func(int) int { return 5 })
	if ages[300] != 299 {
		t.Errorf("%d steps, want 299", ages[300])
	}
}
