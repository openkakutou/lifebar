package lifebar

import (
	"math"
	"testing"
)

// SFZ3's counter: 20 ticks of a 90 degrees a tick wave of amplitude 5 along
// 90 degrees (down), growing the text to 1.3 and decaying linearly. Worked out
// from ComboShake.update (fightscreen.go:2860-2905): at the n-th tick since the
// restart, elapsed = n-1, the decay is (time-elapsed)/time, the wave is
// sin(phase + freq*elapsed).
func TestShake_FollowsTheWaveOfAComboShake(t *testing.T) {
	s := Shake{Time: 20, Freq: 90, Phase: 90, Ampl: 5, Scale: 1.3, Decay: 1, Dir: 90}
	cases := []struct {
		age    int
		dy     float64
		factor float64
	}{
		{1, -5, 1.3},                  // sin 90 = 1, decay 1: moved up by 5 (y is negated), grown by 1.3
		{2, 0, 1},                     // sin 180 = 0
		{3, 4.5, math.Pow(1.3, -0.9)}, // sin 270 = -1, decay 0.9: 4.5 down, exp(ln 1.3 * 0.9 * -1)
	}
	for _, tc := range cases {
		dx, dy, scale := s.At(tc.age)
		if math.Abs(dx) > 1e-4 || math.Abs(dy-tc.dy) > 1e-4 || math.Abs(scale-tc.factor) > 1e-4 {
			t.Errorf("age %d: offset %v,%v scale %v, want 0,%v and %v", tc.age, dx, dy, scale, tc.dy, tc.factor)
		}
	}
}

func TestShake_StopsAfterItsTimeAndWithoutAnAge(t *testing.T) {
	s := Shake{Time: 20, Freq: 90, Phase: 90, Ampl: 5, Scale: 1.3, Decay: 1, Dir: 90}

	for _, age := range []int{0, 21, 500} {
		dx, dy, scale := s.At(age)
		if dx != 0 || dy != 0 || scale != 1 {
			t.Errorf("age %d: offset %v,%v scale %v, want none", age, dx, dy, scale)
		}
	}
	if _, dy, _ := s.At(20); dy == 0 {
		t.Error("age 20 (the last tick of 20) shows nothing")
	}
	if dx, dy, scale := (Shake{Freq: 60, Scale: 1, Decay: 1, Ampl: 5}).At(3); dx != 0 || dy != 0 || scale != 1 {
		t.Errorf("a shake of time 0 moves: %v,%v %v", dx, dy, scale)
	}
}

// The old syntax: counter.shake = 1 is 8 ticks of scale 1.35 (the value of
// MUGEN) with no amplitude, and counter.time and counter.mult then give the
// scale 1 + time * mult (fightscreen.go:2542-2557).
func TestShake_ReadsTheOldAndTheNewSyntax(t *testing.T) {
	lb, _ := Parse("[Info]\nlocalcoord = 320,240\n[Combo]\nteam1.pos = 1,1\nteam2.pos = 2,2\nteam1.counter.shake = 1\nteam1.counter.time = 7\nteam1.counter.mult = 0.5\n" +
		"team2.counter.shake = 1\n" +
		"team1.text.shake.time = 20\nteam1.text.shake.freq = 90\nteam1.text.shake.ampl = 10\nteam1.text.shake.dir = 90\n")

	if got, want := lb.Combo[0].CounterShake, (Shake{Time: 7, Freq: 60, Phase: 90, Scale: 4.5, Decay: 1}); got != want {
		t.Errorf("team 1 counter shake = %+v, want %+v", got, want)
	}
	if got, want := lb.Combo[1].CounterShake, (Shake{Time: 8, Freq: 60, Phase: 90, Scale: 1.35, Decay: 1}); got != want {
		t.Errorf("team 2 counter shake = %+v, want %+v", got, want)
	}
	// A freq of 90 or more gives the default phase 90.
	if got, want := lb.Combo[0].TextShake, (Shake{Time: 20, Freq: 90, Phase: 90, Ampl: 10, Scale: 1, Decay: 1, Dir: 90}); got != want {
		t.Errorf("team 1 text shake = %+v, want %+v", got, want)
	}
	if got := lb.Combo[1].TextShake; got != (Shake{Freq: 60, Scale: 1, Decay: 1}) {
		t.Errorf("team 2 text shake = %+v, want the default one, which does nothing", got)
	}
}
