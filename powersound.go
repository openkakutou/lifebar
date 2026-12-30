package lifebar

// LevelPower is the power of one level of a power bar.
const LevelPower = 1000

// LevelSound is the sound of a power that goes from before to now, of max, in one tick: that of the full bar, else that
// of the level reached; false when none plays (PowerBar.step, v1.0.0, fightscreen.go:1015-1041). The host does not ask
// while the bar is hidden (nobardisplay, nopowerbardisplay), nor on the first tick of a match.
func (p PowerBar) LevelSound(before, now, max int) (SoundRef, bool) {
	if now >= max && before < max && p.LevelMaxSnd.plays() {
		return p.LevelMaxSnd, true
	}
	level := now / LevelPower
	if level <= before/LevelPower || level > len(p.LevelSnd) {
		return SoundRef{}, false
	}
	sound := p.LevelSnd[level-1]
	if !sound.plays() {
		return SoundRef{}, false
	}
	return sound, true
}

// plays is false for -1, -1, a sound the lifebar does not give.
func (s SoundRef) plays() bool { return s.Group >= 0 && s.Number >= 0 }
