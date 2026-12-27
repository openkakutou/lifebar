package view

import (
	"math"
	"strconv"

	"github.com/openkakutou/lifebar"
)

// timerClock is how far the palette effect of each timer counter is: a tick
// steps the counter the one before showed and no other (FightScreenTime.step,
// v1.0.0, fightscreen.go:2310-2314), and nothing starts one again. The effect of
// a counter that takes over at ten seconds is then at its start, whatever the
// tick.
type timerClock struct {
	// ages is the steps of the counter, then of each of its variants; shown is
	// the place in it of the counter shown.
	ages  []int
	shown int
}

// step is steps ticks of the timer, the last of them showing counter shown of
// count.
func (c *timerClock) step(steps, shown, count int) {
	if len(c.ages) != count {
		c.ages = make([]int, count)
	}
	c.ages[c.shown] += steps
	c.shown = shown
}

// start is the first drawing, at tick: the counter shown has been so from the
// second tick on, the first having stepped the plain counter.
func (c *timerClock) start(tick, shown, count int) {
	c.ages, c.shown = make([]int, count), shown
	age := tick
	if shown > 0 {
		age--
	}
	c.ages[shown] = max(age, 0)
}

// age is the steps of the counter shown.
func (c *timerClock) age() int { return c.ages[c.shown] }

// shownCounter is the place of the counter shown with seconds left: 0 for the
// plain one, else one more than its place among the variants. The highest one is
// shown without a time limit (FightScreenTime.draw, v1.0.0,
// fightscreen.go:2337-2352).
func shownCounter(t *lifebar.Time, seconds int) int {
	points := seconds
	if seconds == NoTimeLimit {
		points = math.MaxInt
	}
	shown := 0
	for i, variant := range t.CounterVariants {
		if !variant.Max && (variant.From == 0 || points >= variant.From) {
			shown = i + 1
		}
	}
	return shown
}

// addTimer adds the seconds left as they are, "o" without a time limit, in the
// counter shown, age steps into its palette effect.
func (v *View) addTimer(s lifebar.Screen, seconds, age int) {
	t := &v.lb.Time
	if t.Counter.Font.No < 0 {
		return
	}
	v.beginOwner(SectionTime, SharedSide)
	timer := "o"
	if seconds != NoTimeLimit {
		timer = strconv.Itoa(seconds)
	}
	counter := &t.Counter
	shown := shownCounter(t, seconds)
	if shown > 0 {
		counter = &t.CounterVariants[shown-1].Text
	}
	v.addText(s, counter, t.Pos, timer, age)
}
