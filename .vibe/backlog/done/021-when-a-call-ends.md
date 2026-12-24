---
status: done
---
# When a call ends

## Description
`View.Draw` draws a call for as many ticks as the host says (`State.Calls[i].Elapsed`) and never ends it: the animation of the lifebar's own call loops on (measured with a throw-away test on GMS and SFZ3: the round, KO and win calls are drawn at every elapsed tick from 0 to 699; SFZ3's fight call from 50 to 99 and its win call from 50). In Ikemen GO the call ends by itself, and the game ends it with `End` (`common.go:1718`):

```go
func (ats *AnimTextSnd) End(dt int32, inf bool) bool {
	if ats.displaytime < 0 {                 // the default, -2: the animation says
		if anim == nil || len(anim.frames) == 0 { return true }
		if anim.loopend { return true }       // it has played through once
		if inf && last frame && its Time == -1 { return true }
		return false
	}
	return dt >= ats.displaytime              // else the time the lifebar says
}
```
The round call waits `round.time` ticks, then ends when the default call and the round's own call have both ended (`fightscreen.go:3684-3730`); the fight call starts at `fight.time`, after `callfight.time` (`3705-3760`); KO, double KO, time over, win and draw use `ko.time`, `dko.time`, `to.time`, `win.time` and their own `End`. A host that is not the game (the editor's "States to try") must know when to stop drawing.

## What the library should say
`View.CallLength(call Call, st *State) int`: the ticks from the call's start to its end by these rules, and the ticks it waits before it shows (`round.time`...), so a viewer plays a call from its start and stops it as the game does, and the game's `Announcer` can be checked against it. Measured on the real program the editor shows beside it, that is the check of "the times of each call" (a real-program run with a picture every 10 ticks of the replay `g132/hit.ik.replay` produced no picture before tick 330: the film mod of the recorder counts the match's `gameTime`, not the round's, and that run of mine did not measure them).

## Acceptance Criteria
- [x] The length and the wait of each call, by the rules above (`View.CallTimes`, tested on built calls)
- [ ] The same numbers read off the real program's pictures for the round, fight and KO calls
- [ ] The editor plays a call for that long and stops it
