package lifebar

import "github.com/openkakutou/character/air"

// Pose is what an element shows at one tick: a sprite and how it is drawn,
// the frame's own fields moved by the action's Interpolate lines as Ikemen
// GO's Animation.UpdateInterpolation moves them (anim.go:855-922).
type Pose struct {
	Group, Image int
	// X and Y are the offset from the element's position as Ikemen GO holds
	// it: a frame written with the H flip has its X negated, one with the V
	// flip its Y (anim.go:75-86). Mirroring the sprite negates it back, so the
	// sprite moves the way the frame is written.
	X, Y float32
	// FlipX and FlipY are the frame's own flips.
	FlipX, FlipY bool
	// ScaleX and ScaleY multiply the element's scale; the offset is not scaled
	// by them. A negative one mirrors the sprite.
	ScaleX, ScaleY float32
	// Angle turns the sprite counterclockwise around its axis, in degrees.
	Angle float32
	Blend Blend
}

// PoseAt is the pose e shows ticks ticks after its owner started, and false
// when it shows nothing: see Frame, and a scale of 0 (Animation.isBlank,
// anim.go:604).
func (lb *Lifebar) PoseAt(e Element, ticks int) (Pose, bool) {
	if !e.HasAnim {
		fr, ok := lb.Frame(e, ticks)
		return PoseOf(fr), ok
	}
	a := lb.Animations[e.Anim]
	index, shown, ok := animElement(a, ticks)
	if !ok || a.Frames[index].IsBlank() {
		return Pose{}, false
	}
	p := PoseOf(a.Frames[index])
	// Most actions interpolate nothing, and computing it allocates.
	if len(a.InterpolateOffset)+len(a.InterpolateScale)+len(a.InterpolateAngle)+len(a.InterpolateBlend) > 0 {
		p.move(air.Interpolate(a, index, shown))
	}
	if p.ScaleX == 0 || p.ScaleY == 0 {
		return Pose{}, false
	}
	return p, true
}

// PoseOf is the pose of a frame by itself, moved by no Interpolate line.
func PoseOf(fr air.Frame) Pose {
	p := Pose{
		Group: fr.Group, Image: fr.Image, X: float32(fr.X), Y: float32(fr.Y),
		FlipX:  fr.Flip == air.FlipH || fr.Flip == air.FlipHV,
		FlipY:  fr.Flip == air.FlipV || fr.Flip == air.FlipHV,
		ScaleX: valueOr(fr.XScale, 1), ScaleY: valueOr(fr.YScale, 1), Angle: valueOr(fr.Angle, 0),
		Blend: ParseBlend(string(fr.Blend)),
	}
	if p.FlipX {
		p.X = -p.X
	}
	if p.FlipY {
		p.Y = -p.Y
	}
	return p
}

func valueOr(value *float64, fallback float32) float32 {
	if value == nil {
		return fallback
	}
	return float32(*value)
}

// move adds what the action's Interpolate lines give. The alphas are cut to
// whole numbers, and a pair that adds up to 256 is read as 255
// (Animation.alphaToBlend, anim.go:972-1006).
func (p *Pose) move(by air.Interpolation) {
	p.X += float32(by.OffsetX)
	p.Y += float32(by.OffsetY)
	p.ScaleX += float32(by.ScaleX)
	p.ScaleY += float32(by.ScaleY)
	p.Angle += float32(by.Angle)
	if !by.Blended {
		return
	}
	src, dst := int(float32(by.SrcAlpha)), int(float32(by.DstAlpha))
	if src+dst == 256 {
		dst = 255 - src
	}
	p.Blend.Src, p.Blend.Dst = uint8(src), uint8(dst)
}
