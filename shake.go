package lifebar

import "math"

// Shake is the shaking of a combo counter or text, as Ikemen GO's ComboShake
// holds it (fightscreen.go:2857): for Time ticks after the hit count changes
// the element moves by Ampl along the angle Dir (turned by DirAdd a tick) with
// the wave sin(Phase + Freq * elapsed) in degrees, and is scaled by Scale to the
// power of that wave, both fading by the power Decay of the time left. The zero
// value of a lifebar that writes nothing is Freq 60, Scale 1, Decay 1 and no
// time, which does nothing.
type Shake struct {
	Time   int     `json:"time"`
	Freq   float32 `json:"freq"`
	Phase  float32 `json:"phase"`
	Ampl   float32 `json:"ampl"`
	Scale  float32 `json:"scale"`
	Dir    float32 `json:"dir"`
	DirAdd float32 `json:"dirAdd"`
	Decay  float32 `json:"decay"`
}

// defaultShake is the shake of a lifebar that writes none (newFightScreenCombo,
// fightscreen.go:2494-2504).
func defaultShake() Shake { return Shake{Freq: 60, Scale: 1, Decay: 1} }

// At is the offset in lifebar units and the scale factor of the shake age ticks
// after the hit count changed, the tick it changed being 1 (ComboShake.restart
// then update, fightscreen.go:2865-2905); age 0, or past Time, is no shake.
func (s Shake) At(age int) (dx, dy, scale float64) {
	if s.Time <= 0 || age < 1 || age > s.Time {
		return 0, 0, 1
	}
	elapsed := float32(age - 1)
	left := float32(s.Time) - elapsed
	decay := float32(1)
	if s.Decay != 0 {
		decay = float32(math.Pow(float64(left/float32(s.Time)), float64(s.Decay)))
	}
	phase := rad(s.Phase) + rad(s.Freq)*elapsed
	wave := float32(math.Sin(float64(phase)))
	if s.Ampl != 0 {
		val := s.Ampl * decay * wave
		angle := rad(s.Dir + s.DirAdd*elapsed)
		dx = float64(val * float32(math.Cos(float64(angle))))
		dy = float64(-val * float32(math.Sin(float64(angle))))
	}
	scale = 1
	if s.Scale != 1 {
		exponent := float32(math.Log(float64(s.Scale))) * decay * wave
		scale = float64(float32(math.Exp(float64(exponent))))
	}
	return dx, dy, scale
}

func rad(degrees float32) float32 { return degrees * math.Pi / 180 }
