package view

import (
	"math"

	"github.com/openkakutou/lifebar"
)

// Turned reports a sprite whose box is moved by Turn.
func (op *Op) Turned() bool { return op.Turn != [6]float32{} }

// turn turns the sprite op, placed at p, by angle degrees counterclockwise
// around its axis (Animation.Draw, anim.go:1143-1150, and renderSpriteQuad,
// render.go:846-849).
//
// A turned sprite is slanted by another path of the renderer than an upright one:
// after it is turned (applyShear, render.go:474-486), from the bottom of its box, by the same
// slope the other way round. top and bottom are what Screen.Shear gives for
// the upright sprite: the slant goes in Turn, and the box keeps the shift of
// the row of its axis only.
func (op *Op) turn(p lifebar.Placement, angle, top, bottom float64) {
	kept := top
	if p.FlipY {
		kept = bottom
	}
	slant := top + bottom - 2*kept
	op.ShearTop, op.ShearBottom = 0, 0
	op.X += float32(kept)
	x, y := p.AnchorX+kept, p.AnchorY
	// slope is the shift along x of a point one pixel higher.
	slope := 0.0
	if p.H > 0 {
		slope = slant / p.H
		if p.FlipY {
			slope = -slope
		}
	}
	sin, cos := math.Sincos(angle * math.Pi / 180)
	a, b := cos+slope*sin, -sin
	c, d := sin-slope*cos, cos
	op.Turn = [6]float32{
		float32(a), float32(b), float32(c), float32(d),
		float32(x - a*x - c*y + slant), float32(y - b*x - d*y),
	}
}
