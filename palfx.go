package lifebar

import "math"

// Tint is a palette effect as Ikemen GO's sprite shader applies it
// (ShaderPalFX, image.go:192-210; sprite_lib.frag.glsl:139-150), in this order
// on the colour of each pixel: shift its hue by Hue (a share of the colour
// wheel), invert it when Invert, mix it with its grey by Gray (0 leaves it, 1
// is all grey, below 0 more vivid), add Add, then multiply by Mul. Add is the
// add key over 255 and Mul the mul key over 256, so the neutral Tint, which
// Neutral reports, has a Mul of 1 on each channel.
type Tint struct {
	Hue    float32
	Invert bool
	Gray   float32
	Add    [3]float32
	Mul    [3]float32
}

// neutral is the Tint that leaves colours as they are.
var neutral = Tint{Mul: [3]float32{1, 1, 1}}

// Neutral reports a Tint that leaves colours as they are.
func (t Tint) Neutral() bool { return t == neutral }

// WithColor is t with the font colour r, g, b (each 0 to 1) stacked on its
// Mul, which Ikemen GO cuts to a whole number of 256ths (PalFX.
// withStackedColor, image.go:444-461).
func (t Tint) WithColor(r, g, b float32) Tint {
	for i, factor := range [3]float32{r, g, b} {
		mul := int32(t.Mul[i] * 256)
		t.Mul[i] = float32(int32(float32(mul)*factor)) / 256
	}
	return t
}

// Tint is the effect an element or text with this palfx shows when Ikemen GO
// has stepped it age times: PalFX.step refreshes the sines at the phase the
// timers reached, then ticks them, so the n-th step shows the phase n-1
// (image.go:340-355). The effect shows from the first step for Time steps,
// for ever when Time is negative, never when it is 0 (PalFX.refresh,
// image.go:310-313). An effect that does not show is the neutral Tint, as
// PalFX.sample does (image.go:84-90).
// An element's palfx is stepped with its animation (AnimLayout.Action,
// common.go:1556), a text's with its owner (FSText.step, fightscreen.go:288),
// so age is the tick of the lifebar.
func (p PalFX) Tint(age int) Tint {
	if age < 1 || p.Time == 0 || (p.Time > 0 && age > p.Time) {
		return neutral
	}
	phase := age - 1
	t := Tint{Invert: p.InvertAll}
	add, mul := p.Add, p.Mul
	if sin, ok := sinePhase(phase, p.SinAddCycle); ok {
		for i := range add {
			add[i] += int(sin * float64(p.SinAdd[i]))
		}
	}
	if sin, ok := sinePhase(phase, p.SinMulCycle); ok {
		for i := range mul {
			mul[i] += int(sin * float64(p.SinMul[i]))
		}
	}
	color, hue := p.Color, p.Hue
	if sin, ok := sinePhase(phase, p.SinColorCycle); ok {
		color += float32(sin * (float64(p.SinColor) / 256))
	}
	if sin, ok := sinePhase(phase, p.SinHueCycle); ok {
		hue += float32(sin * (float64(p.SinHue) / 512))
	}
	t.Gray = 1 - color
	t.Hue = hue
	for i := range add {
		t.Add[i] = float32(add[i]) / 255
		t.Mul[i] = float32(mul[i]) / 256
	}
	return t
}

// sinePhase is the sine of a cycle of cycle ticks at phase ticks into it
// (PalFX.sinAdd and its siblings, image.go:211-285), and whether the cycle
// runs: one tick or less is no cycle. A cycle of 2 starts a quarter on.
func sinePhase(phase, cycle int) (float64, bool) {
	if cycle <= 1 {
		return 0, false
	}
	angle := 2 * math.Pi * float64(phase%cycle)
	if cycle == 2 {
		angle += math.Pi / 2
	}
	return math.Sin(angle / float64(cycle)), true
}
