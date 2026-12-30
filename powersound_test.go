package lifebar

import "testing"

// PowerBar.step, v1.0.0, fightscreen.go:1015-1041.
func TestLevelSound_IsThatOfTheLevelReached(t *testing.T) {
	bar := PowerBar{LevelMaxSnd: SoundRef{Group: 1, Number: 9}}
	for i := range bar.LevelSnd {
		bar.LevelSnd[i] = SoundRef{Group: 21, Number: i}
	}
	withoutMax := bar
	withoutMax.LevelMaxSnd = SoundRef{Group: -1, Number: -1}
	silentLevel := bar
	silentLevel.LevelSnd[0] = SoundRef{Group: -1, Number: -1}
	for name, c := range map[string]struct {
		bar              PowerBar
		before, now, max int
		want             SoundRef
		sounds           bool
	}{
		"no level reached":                     {bar, 100, 999, 3000, SoundRef{}, false},
		"level 1":                              {bar, 999, 1000, 3000, SoundRef{Group: 21, Number: 0}, true},
		"two levels at once, the higher alone": {bar, 0, 2500, 3000, SoundRef{Group: 21, Number: 1}, true},
		"the full bar, not its level":          {bar, 2990, 3000, 3000, SoundRef{Group: 1, Number: 9}, true},
		"a full bar under a level":             {bar, 0, 500, 500, SoundRef{Group: 1, Number: 9}, true},
		"the full bar without its sound":       {withoutMax, 2990, 3000, 3000, SoundRef{Group: 21, Number: 2}, true},
		"a full bar that stays full":           {bar, 3000, 3000, 3000, SoundRef{}, false},
		"power spent":                          {bar, 3000, 1000, 3000, SoundRef{}, false},
		"a level without a sound":              {silentLevel, 0, 1000, 3000, SoundRef{}, false},
		"a level over the ninth":               {bar, 9000, 10000, 12000, SoundRef{}, false},
	} {
		got, sounds := c.bar.LevelSound(c.before, c.now, c.max)
		if got != c.want || sounds != c.sounds {
			t.Errorf("%s: %+v, %v, want %+v, %v", name, got, sounds, c.want, c.sounds)
		}
	}
}
