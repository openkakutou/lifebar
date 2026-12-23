package lifebar

import "testing"

// runs is the palette effect of an element that ReadPalFX left with these
// keys, time -1 (endless) unless set.
func runs(p PalFX) PalFX {
	if p.Mul == [3]int{} {
		p.Mul = [3]int{256, 256, 256}
	}
	if p.Color == 0 {
		p.Color = 1
	}
	return p
}

func TestPalFXTint_IsNeutralBeforeTheFirstStep(t *testing.T) {
	p := runs(PalFX{Time: -1, Add: [3]int{255, 0, 0}})

	if got := p.Tint(0); !got.Neutral() {
		t.Errorf("Tint(0) = %+v, want neutral: Ikemen GO samples an effect that was never stepped as the identity (image.go:92)", got)
	}
}

func TestPalFXTint_AppliesAddAndMulAsShaderUniforms(t *testing.T) {
	p := runs(PalFX{Time: -1, Add: [3]int{51, 0, -102}, Mul: [3]int{128, 256, 512}})

	got := p.Tint(7)

	// add / 255 and mul / 256, image.go:192-210.
	want := Tint{Add: [3]float32{0.2, 0, -0.4}, Mul: [3]float32{0.5, 1, 2}}
	if got != want {
		t.Errorf("Tint(7) = %+v, want %+v", got, want)
	}
}

func TestPalFXTint_RunsForTimeTicksThenStops(t *testing.T) {
	p := runs(PalFX{Time: 3, Add: [3]int{255, 255, 255}})

	for age, running := range map[int]bool{0: false, 1: true, 3: true, 4: false, 100: false} {
		got := !p.Tint(age).Neutral()
		if got != running {
			t.Errorf("Tint(%d) running = %v, want %v for time=3", age, got, running)
		}
	}
}

func TestPalFXTint_NeverRunsWithTimeZero(t *testing.T) {
	p := runs(PalFX{Time: 0, Add: [3]int{255, 255, 255}})

	if got := p.Tint(5); !got.Neutral() {
		t.Errorf("Tint(5) = %+v, want neutral: time=0 leaves the effect disabled (image.go:312)", got)
	}
}

func TestPalFXTint_SineAddFollowsItsCycleOneTickBehindTheAge(t *testing.T) {
	// The effect is refreshed before its timers tick (PalFX.step), so the
	// n-th step shows the sine at phase n-1.
	p := runs(PalFX{Time: -1, SinAdd: [3]int{100, 0, 0}, SinAddCycle: 4})

	// Phases 0..3 of a cycle of 4: sin 0, 1, 0, -1; cut to a whole number.
	want := map[int]float32{1: 0, 2: 100.0 / 255, 3: 0, 4: -100.0 / 255, 5: 0, 6: 100.0 / 255}
	for age, add := range want {
		if got := p.Tint(age).Add[0]; got != add {
			t.Errorf("Tint(%d).Add[0] = %v, want %v", age, got, add)
		}
	}
}

func TestPalFXTint_ACycleOfTwoStartsAQuarterOn(t *testing.T) {
	p := runs(PalFX{Time: -1, SinAdd: [3]int{100, 0, 0}, SinAddCycle: 2})

	// phase 0: sin((0 + pi/2) / 2) = sin(pi/4) = 0.7071 -> 70; phase 1: sin((2pi + pi/2) / 2) = sin(5pi/4) = -0.7071 -> -70.
	if got := p.Tint(1).Add[0]; got != 70.0/255 {
		t.Errorf("Tint(1).Add[0] = %v, want 70/255", got)
	}
	if got := p.Tint(2).Add[0]; got != -70.0/255 {
		t.Errorf("Tint(2).Add[0] = %v, want -70/255", got)
	}
}

func TestPalFXTint_ACycleOfOneDoesNotRun(t *testing.T) {
	p := runs(PalFX{Time: -1, SinAdd: [3]int{100, 0, 0}, SinAddCycle: 1})

	if got := p.Tint(2); !got.Neutral() {
		t.Errorf("Tint(2) = %+v, want neutral: a cycle needs more than 1 tick (image.go:211)", got)
	}
}

func TestPalFXTint_SineMulColorAndHueAddToTheirBase(t *testing.T) {
	p := runs(PalFX{
		Time: -1, Mul: [3]int{256, 256, 256}, Color: 0.5, Hue: 0.25,
		SinMul: [3]int{-128, 0, 0}, SinMulCycle: 4,
		SinColor: 128, SinColorCycle: 4, SinHue: 256, SinHueCycle: 4,
	})

	got := p.Tint(2) // phase 1: sine 1

	if got.Mul[0] != 128.0/256 {
		t.Errorf("Mul[0] = %v, want (256-128)/256", got.Mul[0])
	}
	if got.Gray != 1-(0.5+0.5) {
		t.Errorf("Gray = %v, want 1 - (color 0.5 + 128/256)", got.Gray)
	}
	if got.Hue != 0.25+0.5 {
		t.Errorf("Hue = %v, want 0.25 + 256/512", got.Hue)
	}
}

func TestPalFXTint_GreyIsOneLessColorAndInvertIsCarried(t *testing.T) {
	p := runs(PalFX{Time: -1, Color: 0.25, InvertAll: true})

	got := p.Tint(1)

	if got.Gray != 0.75 || !got.Invert {
		t.Errorf("Tint(1) = %+v, want gray 0.75 and invert", got)
	}
}

func TestTintWithColor_StacksTheFontColorOnTheMulCutToAWholeNumber(t *testing.T) {
	base := Tint{Mul: [3]float32{0.5, 1, 1}}

	got := base.WithColor(1, 0.5, 0.3333)

	// eMul 128, 256, 256 times 1, 0.5, 0.3333 cut: 128, 128, 85 (image.go:456-458).
	want := [3]float32{128.0 / 256, 128.0 / 256, 85.0 / 256}
	if got.Mul != want {
		t.Errorf("Mul = %v, want %v", got.Mul, want)
	}
}
