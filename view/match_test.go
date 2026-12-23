package view

import (
	"testing"

	"github.com/openkakutou/lifebar"
)

// The life bar's fill is the fighter's life over its maximum, clamped to
// [0, 1]; a maximum of 0 or below draws an empty bar instead of dividing by 0.
func TestLifeFraction_ClampsAndGuardsTheMaximum(t *testing.T) {
	for _, c := range []struct {
		name          string
		life, lifeMax int
		want          float64
	}{
		{"half", 500, 1000, 0.5},
		{"below zero", -30, 1000, 0},
		{"above the maximum", 1200, 1000, 1},
		{"maximum of zero", 500, 0, 0},
		{"negative maximum", 500, -10, 0},
	} {
		if got := LifeFraction(c.life, c.lifeMax); got != c.want {
			t.Errorf("%s: LifeFraction(%d, %d) = %v, want %v", c.name, c.life, c.lifeMax, got, c.want)
		}
	}
}

// Each win type shows its own [WinIcon] element; a type the lifebar has no
// element for falls back to the normal win icon.
func TestWinIcon_PicksTheElementOfEachWinType(t *testing.T) {
	icon := func(n int) lifebar.Element { return lifebar.Element{HasAnim: true, Anim: n} }
	icons := lifebar.WinIcons{
		Normal: icon(1), Special: icon(2), Hyper: icon(3), Cheese: icon(4),
		Time: icon(5), Throw: icon(6), Suicide: icon(7),
	}
	for _, c := range []struct {
		t    WinType
		want lifebar.Element
	}{
		{WinNormal, icons.Normal},
		{WinSpecial, icons.Special},
		{WinHyper, icons.Hyper},
		{WinCheese, icons.Cheese},
		{WinTime, icons.Time},
		{WinThrow, icons.Throw},
		{WinSuicide, icons.Suicide},
		{WinType(99), icons.Normal},
	} {
		if got := *winIcon(&icons, c.t); got != c.want {
			t.Errorf("winIcon(%d) = %+v, want %+v", c.t, got, c.want)
		}
	}
}

// The power bar fills against the fighter's own PowerMax: a 5000-power
// character at 3000 is 60% full, not full (engine v2.77.3).
func TestPowerLevel_FillsAgainstTheFightersPowerMax(t *testing.T) {
	for _, c := range []struct {
		p    PowerLevel
		want float64
	}{
		{PowerLevel{Value: 3000, Max: 5000}, 0.6},
		{PowerLevel{Value: 3000, Max: 3000}, 1},
		{PowerLevel{Value: 1500, Max: 1000}, 1},
		{PowerLevel{Value: 0, Max: 0}, 0},
	} {
		if got := c.p.Fraction(); got != c.want {
			t.Errorf("%+v.Fraction() = %v, want %v", c.p, got, c.want)
		}
	}
}

// With levelbars the bar shows the power within its level, and the top level
// is full at the max: 1000 of 3000 has just filled level 1, so it reads empty.
func TestPowerLevel_LevelFractionFillsWithinTheLevelReached(t *testing.T) {
	for _, c := range []struct {
		p    PowerLevel
		want float32
	}{
		{PowerLevel{Value: 0, Max: 3000}, 0},
		{PowerLevel{Value: 500, Max: 3000}, 0.5},
		{PowerLevel{Value: 1000, Max: 3000}, 0},
		{PowerLevel{Value: 2250, Max: 3000}, 0.25},
		{PowerLevel{Value: 3000, Max: 3000}, 1},
		{PowerLevel{Value: 9000, Max: 3000}, 1},
		{PowerLevel{Value: 0, Max: 0}, 0},
	} {
		if got := c.p.LevelFraction(); got != c.want {
			t.Errorf("%+v.LevelFraction() = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestCallText_PutsTheRoundNumber(t *testing.T) {
	if got := callText("Round %i", 3, nil); got != "Round 3" {
		t.Errorf("got %q", got)
	}
	if got := callText("%s Wins", 3, []string{"Kung Fu Man"}); got != "Kung Fu Man Wins" {
		t.Errorf("got %q", got)
	}
	// Each %s takes the next name; with none left it is empty.
	if got := callText("%s & %s & %s", 3, []string{"Ken", "Kai"}); got != "Ken & Kai & " {
		t.Errorf("got %q", got)
	}
	if got := callText("%s & %s", 3, []string{"Ken", "Kai"}); got != "Ken & Kai" {
		t.Errorf("two names: got %q", got)
	}
}

func TestAtRatio_PicksTheBarsVariants(t *testing.T) {
	b := lifebar.Bar{Front: lifebar.Element{Anim: 1}, FrontVariants: []lifebar.Variant{{From: 29, Element: lifebar.Element{Anim: 2}}}}
	var p picked
	p.atRatio(&b, lifeRatio(seat{health: 290, lifeMax: 1000}))
	if got := p.front().Anim; got != 2 {
		t.Errorf("at 290/1000: front anim %d, want 2", got)
	}
	p.atRatio(&b, lifeRatio(seat{health: 289, lifeMax: 1000}))
	if got := p.front().Anim; got != 1 {
		t.Errorf("at 289/1000: front anim %d, want 1", got)
	}
	p.atRatio(&b, lifeRatio(seat{health: 290}))
	if got := p.front().Anim; got != 1 {
		t.Errorf("without a max life: front anim %d, want 1", got)
	}
}

// A bar that has no variant is drawn from its own elements, copied nowhere:
// what a frame draws then costs no copy of a bar's few kilobytes.
func TestPicked_UsesTheBarsOwnElementsWhereItHasNoVariant(t *testing.T) {
	b := lifebar.Bar{Front: lifebar.Element{Anim: 1}}
	var p picked
	p.atRatio(&b, 0.5)
	if p.front() != &b.Front || p.bg0() != &b.Bg0 || p.bg1() != &b.Bg1 || p.bg2() != &b.Bg2 {
		t.Error("a bar without variants did not use its own elements")
	}
	p.atPower(&b, 10, 100)
	if p.front() != &b.Front || p.bg0() != &b.Bg0 {
		t.Error("a power bar without variants did not use its own elements")
	}
}

func TestAtPower_PicksTheBarsVariants(t *testing.T) {
	b := lifebar.Bar{Front: lifebar.Element{Anim: 1}, FrontVariants: []lifebar.Variant{{From: 1000, Element: lifebar.Element{Anim: 2}}, {Max: true, Element: lifebar.Element{Anim: 3}}}}
	var p picked
	p.atPower(&b, 1500, 3000)
	if got := p.front().Anim; got != 2 {
		t.Errorf("at 1500: front anim %d, want 2", got)
	}
	p.atPower(&b, 999, 3000)
	if got := p.front().Anim; got != 1 {
		t.Errorf("at 999: front anim %d, want 1", got)
	}
	p.atPower(&b, 3000, 3000)
	if got := p.front().Anim; got != 3 {
		t.Errorf("at max: front anim %d, want 3", got)
	}
}
