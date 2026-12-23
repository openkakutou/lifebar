package lifebar

import "testing"

func TestParseBlend_ReadsTheTokensOfAnAirFrame(t *testing.T) {
	// Every row is derived from ReadAnimFrame (anim.go:118-170) and
	// alphaToBlend (anim.go:972-1000), not from ParseBlend.
	tests := []struct {
		token string
		want  Blend
	}{
		{"", Blend{TransNone, 255, 0}},
		{"A", Blend{TransAdd, 255, 255}},
		{"a", Blend{TransAdd, 255, 255}},
		{"A1", Blend{TransAdd, 255, 128}},
		{"S", Blend{TransSub, 255, 255}},
		{"SA", Blend{TransSubAdd, 255, 255}},
		{"AS128D64", Blend{TransAdd, 128, 64}},
		{"as128d64", Blend{TransAdd, 128, 64}},
		{"AS64", Blend{TransAdd, 64, 0}},
		{"AS999D999", Blend{TransAdd, 255, 255}},
		{"SS50D200", Blend{TransSub, 50, 200}},
		{"SAS100D50", Blend{TransSubAdd, 100, 50}},
		{" H A", Blend{TransAdd, 255, 255}},
		{"xyz", Blend{TransNone, 255, 0}},
		// Only the first letter picks the type; the rest is an error Ikemen GO logs and goes on (anim.go:156-168).
		{"AB", Blend{TransAdd, 255, 255}},
		// src + dst = 256 reads as 255, dst = 255 - src (anim.go:990-993).
		{"AS128D128", Blend{TransAdd, 128, 127}},
		{"AS256", Blend{TransAdd, 255, 0}},
	}
	for _, tc := range tests {
		if got := ParseBlend(tc.token); got != tc.want {
			t.Errorf("ParseBlend(%q) = %+v, want %+v", tc.token, got, tc.want)
		}
	}
}

func TestBlend_PlainIsTheFullyOpaqueCases(t *testing.T) {
	tests := map[Blend]bool{
		{TransNone, 255, 0}:   true,
		{TransAdd, 255, 0}:    true,
		{TransAdd, 255, 255}:  false,
		{TransAdd, 128, 127}:  false,
		{TransSub, 255, 0}:    false,
		{TransNone, 255, 255}: false,
	}
	for b, want := range tests {
		if got := b.Plain(); got != want {
			t.Errorf("%+v.Plain() = %v, want %v", b, got, want)
		}
	}
}

func TestParseBlend_AllocatesNothing(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		ParseBlend(" AS128D64")
		ParseBlend("A1")
	})
	if allocs != 0 {
		t.Errorf("%v allocations per call, want 0: it runs for every frame of a list", allocs)
	}
}

// The shift element of a bar is added at a source alpha of what the fill lacks
// and a destination alpha of the fill, cut to whole numbers (LifeBar.step,
// fightscreen.go:566-568; renderWithBlending, render.go:1121-1140).
func TestShiftBlend_GivesTheFillAndWhatItLacksAsAlphas(t *testing.T) {
	tests := []struct {
		fill float32
		want Blend
	}{
		{0, Blend{TransAdd, 255, 0}},
		{0.5, Blend{TransAdd, 127, 127}},
		{0.75, Blend{TransAdd, 63, 191}},
		{1, Blend{TransAdd, 0, 255}},
		// A fill past the bar's ends is cut to them.
		{1.5, Blend{TransAdd, 0, 255}},
		{-0.5, Blend{TransAdd, 255, 0}},
	}
	for _, tc := range tests {
		if got := ShiftBlend(tc.fill); got != tc.want {
			t.Errorf("ShiftBlend(%v) = %+v, want %+v", tc.fill, got, tc.want)
		}
	}
}
