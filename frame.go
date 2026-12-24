package lifebar

import "github.com/openkakutou/character/air"

// Frame returns the frame an element shows ticks ticks after its owner
// started, and false when it shows nothing: no sprite, an animation without
// frames, or a blank frame (Animation.isBlank, anim.go:604). A sprite is a
// single frame; an animation replaces it when both are set.
func (lb *Lifebar) Frame(e Element, ticks int) (air.Frame, bool) {
	var fr air.Frame
	switch {
	case e.HasAnim:
		var ok bool
		fr, ok = animFrame(lb.Animations[e.Anim], ticks)
		if !ok {
			return air.Frame{}, false
		}
	case e.HasSprite:
		fr = air.Frame{Group: e.Sprite.Group, Image: e.Sprite.Image}
	default:
		return air.Frame{}, false
	}
	if fr.IsBlank() {
		return air.Frame{}, false
	}
	return fr, true
}

// animFrame is the frame shown ticks ticks into a playback, as
// Animation.Action and animSeek step it (anim.go:923, 753): frames of time 0
// or less are skipped, except a last frame of time -1, which holds forever
// (anim.go:445); otherwise the playback returns to LoopStart once every
// frame has played. A LoopStart outside the frames is 0 (anim.go:440).
func animFrame(a air.Animation, ticks int) (air.Frame, bool) {
	index, _, ok := animElement(a, ticks)
	if !ok {
		return air.Frame{}, false
	}
	return a.Frames[index], true
}

// animElement is the index of the frame shown ticks ticks into a playback and
// how many ticks that frame has been shown (what air.Interpolate takes); a
// frame that holds for ever, or the last one of a playback with no time, has
// been shown the ticks past its start.
func animElement(a air.Animation, ticks int) (index, shown int, ok bool) {
	last := len(a.Frames) - 1
	if last < 0 {
		return 0, 0, false
	}
	holds := a.Frames[last].Time == -1
	total := playTime(a.Frames)
	t := max(ticks, 0)
	if t >= total && !holds {
		loopStart := a.LoopStart
		if loopStart < 0 || loopStart > last {
			loopStart = 0
		}
		loop := playTime(a.Frames[loopStart:])
		if loop == 0 {
			return last, 0, true
		}
		start := total - loop
		t = start + (t-start)%loop
	}
	elapsed := 0
	for i, fr := range a.Frames {
		elapsed += max(fr.Time, 0)
		if fr.Time > 0 && t < elapsed {
			return i, t - (elapsed - fr.Time), true
		}
	}
	return last, max(t-elapsed, 0), true
}

// FrameAt is Frame with what the action's Interpolate directives add to it at
// that tick (air.Interpolate): the sprite moves, scales and blends between one
// frame and the next. An element that is a sprite, or whose action has none,
// adds nothing.
func (lb *Lifebar) FrameAt(e Element, ticks int) (air.Frame, air.Interpolation, bool) {
	fr, ok := lb.Frame(e, ticks)
	if !ok {
		return air.Frame{}, air.Interpolation{}, false
	}
	if !e.HasAnim {
		return fr, air.Interpolation{SrcAlpha: 255}, true
	}
	a := lb.Animations[e.Anim]
	// Most actions interpolate nothing, and computing it allocates.
	if len(a.InterpolateOffset)+len(a.InterpolateScale)+len(a.InterpolateAngle)+len(a.InterpolateBlend) == 0 {
		return fr, air.Interpolation{SrcAlpha: 255}, true
	}
	index, shown, found := animElement(a, ticks)
	if !found {
		return fr, air.Interpolation{SrcAlpha: 255}, true
	}
	return fr, air.Interpolate(a, index, shown), true
}

// playTime is the ticks one pass over frames lasts.
func playTime(frames []air.Frame) int {
	total := 0
	for _, fr := range frames {
		total += max(fr.Time, 0)
	}
	return total
}
