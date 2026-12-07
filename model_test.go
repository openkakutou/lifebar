package lifebar

import "testing"

func textAt(s string) Text { return Text{Text: s} }

// fightscreen.go:833-838: the highest variant the value reaches.
func TestPickText_ShowsTheHighestVariantTheValueReaches(t *testing.T) {
	variants := []TextVariant{{From: 20, Text: textAt("b")}, {From: 60, Text: textAt("c")}}
	for value, want := range map[float64]string{10: "base", 20: "b", 59.9: "b", 100: "c"} {
		if got := PickText(textAt("base"), variants, value, 100).Text; got != want {
			t.Errorf("value %v: %q, want %q", value, got, want)
		}
	}
}

func TestPickText_ShowsAMaxVariantOnceTheValueIsFull(t *testing.T) {
	variants := []TextVariant{{From: 500, Text: textAt("b")}, {Max: true, Text: textAt("max")}}
	for value, want := range map[float64]string{100: "base", 500: "b", 999: "b", 1000: "max"} {
		if got := PickText(textAt("base"), variants, value, 1000).Text; got != want {
			t.Errorf("value %v: %q, want %q", value, got, want)
		}
	}
}

func TestPickText_ReplacesTheBaseWithAVariantZero(t *testing.T) {
	variants := []TextVariant{{From: 0, Text: textAt("zero")}}
	if got := PickText(textAt("base"), variants, 0, 100).Text; got != "zero" {
		t.Errorf("got %q, want zero", got)
	}
	if got := PickText(textAt("base"), nil, 50, 100).Text; got != "base" {
		t.Errorf("without variants: got %q, want base", got)
	}
}

// fightscreen.go:1252: the value text is chosen with the counter's keys.
func TestValueText_FollowsTheCounterKeys(t *testing.T) {
	p := PowerBar{
		Value:           textAt("v"),
		CounterVariants: []TextVariant{{From: 1000}, {From: 2000}, {Max: true}},
		ValueVariants: []TextVariant{
			{From: 1000, Text: textAt("v1")}, {From: 2000, Text: textAt("v2")}, {Max: true, Text: textAt("vm")},
		},
	}
	for power, want := range map[int]string{0: "v", 999: "v", 1000: "v1", 2500: "v2", 3000: "vm"} {
		if got := p.ValueText(power, 3000).Text; got != want {
			t.Errorf("power %d: %q, want %q", power, got, want)
		}
	}
}

func TestValueText_KeepsTheValueWhenItHasNoTextAtTheCountersKey(t *testing.T) {
	p := PowerBar{
		Value:           textAt("v"),
		CounterVariants: []TextVariant{{From: 1000}, {Max: true}},
		ValueVariants:   []TextVariant{{From: 500, Text: textAt("v5")}},
	}
	for _, power := range []int{1500, 3000} {
		if got := p.ValueText(power, 3000).Text; got != "v" {
			t.Errorf("power %d: %q, want the base v (Ikemen GO would crash)", power, got)
		}
	}
	if got := p.ValueText(600, 3000).Text; got != "v" {
		t.Errorf("below the counter's first key: %q, want v", got)
	}
}

func TestValueText_UsesValueVariantZeroAtTheBaseKey(t *testing.T) {
	p := PowerBar{Value: textAt("v"), ValueVariants: []TextVariant{{From: 0, Text: textAt("v0")}}}
	if got := p.ValueText(10, 3000).Text; got != "v0" {
		t.Errorf("got %q, want v0", got)
	}
}

// fightscreen.go:854.
func TestWarnShown_BetweenTheRangeBounds(t *testing.T) {
	l := PlayerLife{WarnRange: [2]int{30, 10}}
	for life, want := range map[float64]bool{0.05: false, 0.10: true, 0.2: true, 0.30: true, 0.31: false, 1: false} {
		if got := l.WarnShown(life); got != want {
			t.Errorf("life %v: %v, want %v", life, got, want)
		}
	}
}

func TestWarnShown_HoldsOnlyAtZeroWithoutARange(t *testing.T) {
	if !(PlayerLife{}).WarnShown(0) {
		t.Error("life 0 without range: false, want true (0 <= 0 and 0 >= 0)")
	}
	if (PlayerLife{}).WarnShown(0.5) {
		t.Error("life 0.5 without range: true, want false")
	}
}

func TestPickText_StartsFromAVariantZeroWhateverTheValue(t *testing.T) {
	variants := []TextVariant{{From: 0, Text: textAt("zero")}, {From: 20, Text: textAt("b")}}
	if got := PickText(textAt("base"), variants, -5, 100).Text; got != "zero" {
		t.Errorf("negative value: %q, want zero", got)
	}
}
