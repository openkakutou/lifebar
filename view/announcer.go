package view

import "github.com/openkakutou/lifebar"

// Finish is how a round was decided (Ikemen GO's FT_*).
type Finish int

// The ways a round is decided.
const (
	FinishNone Finish = iota
	FinishKO
	FinishDKO
	// FinishTO is a time over one side won, FinishTODraw one nobody won.
	FinishTO
	FinishTODraw
)

// RoundClock is what an Announcer reads of a match.
type RoundClock struct {
	// Intro is Ikemen GO's sys.intro before the tick counts it down: above the
	// lifebar's ctrl.time before the calls, 0 while the round is fought, then
	// less than 0, one less each tick, from the tick that decides the round.
	Intro  int
	Finish Finish
	// SkipRound, SkipFight, SkipFinish and SkipWin are the global flags
	// SkipRoundDisplay, SkipFightDisplay, SkipKODisplay and SkipWinDisplay.
	SkipRound, SkipFight, SkipFinish, SkipWin bool
}

// Announcer paces the calls of a round as Ikemen GO does (FightScreenRound.act,
// handleRoundIntro and handleRoundOutro, fightscreen.go:3563-3960). A host keeps
// one, set to its zero value when a round starts, and
//
//   - calls StepOutro once a displayed frame, the KO slow motion's included,
//     but not while the match is paused;
//   - then StepCalls once a tick of the match, with the clock as it was before
//     the tick;
//   - gives Calls to State.Calls and plays the sounds DrainSounds returns.
type Announcer struct {
	round, fight, finish, win callClock
	outro                     bool
	calls                     [4]Shown
	sounds                    []lifebar.SoundRef
}

// callClock is where a call is: waiting, showing or over, and the ticks since
// it started to wait.
type callClock struct {
	phase callPhase
	timer int
}

type callPhase int

const (
	callWaits callPhase = iota
	callShows
	callOver
)

// Calls are the calls to show, for State.Calls.
func (a *Announcer) Calls() [4]Shown { return a.calls }

// DrainSounds returns dst followed by the sounds of the lifebar's own .snd that
// are due since the last call, and forgets them.
func (a *Announcer) DrainSounds(dst []lifebar.SoundRef) []lifebar.SoundRef {
	dst = append(dst, a.sounds...)
	a.sounds = a.sounds[:0]
	return dst
}

func (a *Announcer) queueSound(s lifebar.SoundRef) {
	if s.Group >= 0 {
		a.sounds = append(a.sounds, s)
	}
}

// show sets the call of slot, timer ticks after it started to wait start.
func (a *Announcer) show(slot int, clock callClock, call Call, start int) {
	a.calls[slot] = Shown{}
	if clock.phase == callShows {
		a.calls[slot] = Shown{Call: call, Elapsed: clock.timer - start - 1}
	}
}

// The slots of State.Calls.
const (
	roundSlot = iota
	fightSlot
	finishSlot
	winSlot
)

// StepCalls advances a by a tick of the match: the round and fight calls, and
// the first tick of the calls that end the round. It reads of st the round, the
// rounds won and needed, the draw games, the teams, the AI levels, the winner
// and how it won.
func (v *View) StepCalls(a *Announcer, st *State, now RoundClock) {
	if now.Intro > v.lb.Round.CtrlTime {
		*a = Announcer{sounds: a.sounds}
		return
	}
	v.stepRoundCall(a, st, now)
	v.stepFightCall(a, now)
	if a.outro || a.fight.phase != callOver || now.Intro >= 0 || now.Finish == FinishNone {
		return
	}
	a.outro = true
	v.StepOutro(a, st, now)
}

func (v *View) stepRoundCall(a *Announcer, st *State, now RoundClock) {
	if now.SkipRound {
		a.round.phase = callOver
	}
	if a.round.phase != callOver {
		r := &v.lb.Round
		if a.round.timer == r.RoundSndTime {
			a.queueSound(v.roundSound(st))
		}
		if a.round.timer >= r.RoundTime {
			a.round.phase = phaseAt(a.round.timer-r.RoundTime+1, v.callEnd(CallRound, st))
		}
		a.round.timer++
	}
	a.show(roundSlot, a.round, CallRound, v.lb.Round.RoundTime)
}

// phaseAt is the phase of a call animTime ticks in (1 the first) that is over at
// tick end, -1 for never.
func phaseAt(animTime, end int) callPhase {
	if end >= 0 && animTime >= end {
		return callOver
	}
	return callShows
}

// roundSound is the sound of the round call: the single or final round's, the
// round's own, else the default one's (fightscreen.go:3682-3692).
func (v *View) roundSound(st *State) lifebar.SoundRef {
	played, _ := v.playedRound(st)
	if played != nil && played.Sound.Group != -1 {
		return played.Sound
	}
	return v.lb.Round.RoundDefault.Sound
}

// stepFightCall advances the fight call: callfight.time after the round call
// started to show, it waits its fight.time then plays
// (fightscreen.go:3761-3800).
func (v *View) stepFightCall(a *Announcer, now RoundClock) {
	r := &v.lb.Round
	if a.round.phase == callOver && now.SkipFight {
		a.fight.phase = callOver
	}
	switch a.fight.phase {
	case callWaits:
		if a.round.phase == callWaits {
			return
		}
		if a.fight.timer < r.CallFightTime {
			a.fight.timer++
			return
		}
		a.fight = callClock{phase: callShows}
	case callShows:
		if a.fight.timer == r.FightSndTime {
			a.queueSound(r.Fight.Sound)
		}
		if a.fight.timer >= r.FightTime {
			a.fight.phase = phaseAt(a.fight.timer-r.FightTime+1, v.callEnd(CallFight, nil))
		}
		a.fight.timer++
	}
	a.show(fightSlot, a.fight, CallFight, r.FightTime)
}

// StepOutro advances the KO and win calls by a displayed frame, once StepCalls
// has started them: they do not slow down with the fighters
// (fightscreen.go:3589-3604).
func (v *View) StepOutro(a *Announcer, st *State, now RoundClock) {
	if !a.outro {
		return
	}
	v.stepFinishCall(a, st, now)
	v.stepWinCall(a, st, now)
}

// finishCall is the call of a round decided by finish, and its sound's time.
func (v *View) finishCall(finish Finish) (call Call, sndTime int) {
	r := &v.lb.Round
	switch finish {
	case FinishDKO:
		return CallDKO, r.DkoSndTime
	case FinishTO, FinishTODraw:
		return CallTO, r.ToSndTime
	}
	return CallKO, r.KoSndTime
}

func (v *View) stepFinishCall(a *Announcer, st *State, now RoundClock) {
	if now.SkipFinish {
		a.finish.phase = callOver
	}
	call, sndTime := v.finishCall(now.Finish)
	if a.finish.phase != callOver {
		v.stepCall(a, &a.finish, st, call, sndTime+v.lb.FinishCallDelay())
	}
	a.show(finishSlot, a.finish, call, v.callStart(call))
}

// stepCall advances a call that ends a round (stepCallTimers,
// fightscreen.go:3814-3842).
func (v *View) stepCall(a *Announcer, clock *callClock, st *State, call Call, sndTime int) {
	if clock.timer == sndTime {
		announcement, _ := v.announcement(call, st)
		a.queueSound(announcement.Sound)
	}
	start := v.callStart(call)
	if clock.timer >= start {
		clock.phase = phaseAt(clock.timer-start+1, v.callEnd(call, st))
	}
	clock.timer++
}

// winCall is the call that follows the end of a round: draw for a time over
// nobody won or a double KO with dko.showdraw, none for a double KO without, else
// the winner's (fightscreen.go:3887-3897).
func (v *View) winCall(finish Finish) Call {
	if finish == FinishTODraw || (finish == FinishDKO && v.lb.Round.DkoShowDraw) {
		return CallDraw
	}
	if finish == FinishDKO {
		return CallNone
	}
	return CallWin
}

// stepWinCall advances the win or draw call, from over.waittime after the
// round was decided, and the sounds of the way it was won.
func (v *View) stepWinCall(a *Announcer, st *State, now RoundClock) {
	r := &v.lb.Round
	if now.SkipWin {
		a.win.phase = callOver
	}
	call := v.winCall(now.Finish)
	if a.win.phase != callOver && call != CallNone && now.Intro < -r.OverWaitTime {
		timer := a.win.timer
		v.stepCall(a, &a.win, st, call, r.WinSndTime)
		if call == CallWin {
			v.queueWinTypeSounds(a, st, timer)
		}
	}
	a.show(winSlot, a.win, call, r.WinTime)
}

func (v *View) queueWinTypeSounds(a *Announcer, st *State, timer int) {
	for _, c := range v.winTypeCalls(st) {
		if c != nil && timer == c.SndTime {
			a.queueSound(c.Sound)
		}
	}
}
