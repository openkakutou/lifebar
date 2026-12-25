package view

import (
	"fmt"
	"strings"

	"github.com/openkakutou/lifebar"
)

// addCalls adds the calls showing, layer by layer and in the order of st.Calls,
// each one's background layers, its picture or text, then its top layer
// (FightScreenRound.draw, fightscreen.go:4030-4284).
func (v *View) addCalls(st *State) {
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		v.beginOwner(SectionRound, SharedSide)
		for _, shown := range st.Calls {
			v.addCall(st, shown, layer)
		}
	}
}

func (v *View) addCall(st *State, shown Shown, layer int) {
	if shown.Call == CallNone {
		return
	}
	if shown.Elapsed < 0 && shown.Call != CallFight {
		return
	}
	if shown.Call == CallRound {
		v.addRoundCall(st, shown.Elapsed, layer)
		return
	}
	a, side := v.announcement(shown.Call, st)
	text := a.Text.Text
	if shown.Call == CallWin {
		text = resultText(text, side, st)
	}
	v.addAnnouncement(a, text, shown.Elapsed, shown.Elapsed+v.layersAhead(shown.Call), layer)
	if shown.Call == CallWin {
		v.addWinTypes(st, shown.Elapsed, layer)
	}
}

// layersAhead is how many ticks the background and top layers of a call have
// played when its picture starts. Those of the KO, double KO, time over, win and
// draw calls play while the call waits; those of the round and fight calls start
// with it (handleRoundOutro, fightscreen.go:3873-3878, 3893-3944).
func (v *View) layersAhead(call Call) int {
	if call == CallRound || call == CallFight {
		return 0
	}
	return max(v.callStart(call), 0)
}

// addAnnouncement adds an announcement on layer: its layers, its picture or
// text, then its top.
func (v *View) addAnnouncement(a *lifebar.Announcement, text string, elapsed, layersElapsed, layer int) {
	v.addLayers(a.Bg, layersElapsed, layer)
	v.addCallBody(a, text, elapsed, layer)
	v.addCallElement(&a.Top, v.lb.Round.Pos, layersElapsed, layer)
}

// addCallBody adds the picture of a call or, when it has none, the lines of text
// in its font, for the call's displaytime (AnimTextSnd.Draw, common.go:1677). A
// call that has not started (elapsed under 0) has no picture yet but its text.
func (v *View) addCallBody(a *lifebar.Announcement, text string, elapsed, layer int) {
	if a.DisplayTime > 0 && elapsed >= a.DisplayTime {
		return
	}
	if v.drawableElement(&a.Element) {
		v.addCallElement(&a.Element, v.lb.Round.Pos, elapsed, layer)
		return
	}
	if text == "" || a.Text.Font.No < 0 || a.Text.Layout.LayerNo != layer {
		return
	}
	fnt := float32(1)
	if v.lb.DoubleRes {
		fnt = 0.5
	}
	lines := strings.Split(text, `\n`)
	lineHeight, _ := v.textBlock(&a.Text, nil, fnt)
	for k, line := range lines {
		t := a.Text
		t.Layout.Offset[1] += float32(k) * lineHeight
		v.addText(v.screen(), &t, v.lb.Round.Pos, line, max(elapsed+1, 0))
	}
}

func (v *View) addLayers(layers []lifebar.Element, elapsed, layer int) {
	for i := range layers {
		v.addCallElement(&layers[i], v.lb.Round.Pos, elapsed, layer)
	}
}

// addCallElement adds an element of a call at pos, once it has started.
func (v *View) addCallElement(e *lifebar.Element, pos [2]int, elapsed, layer int) {
	if elapsed < 0 {
		return
	}
	v.addSprite(v.screen(), e, pos, layer, elapsed, elapsed+1, OpSprite, nil)
}

// announcement is the lifebar's announcement of a call but the round call, and
// the side a win call is for.
func (v *View) announcement(c Call, st *State) (a *lifebar.Announcement, side int) {
	r := &v.lb.Round
	switch c {
	case CallFight:
		return &r.Fight, SharedSide
	case CallWin:
		return v.resultCall(st)
	case CallDraw:
		return &r.Draw, SharedSide
	case CallDKO:
		return &r.Dko, SharedSide
	case CallTO:
		return &r.To, SharedSide
	}
	return &r.Ko, SharedSide
}

// resultCall is the win call of the round st.Winner won, and the side it is for
// (fightscreen.go:3898-3936): ai.win of the side of a player the
// computer beat, ai.lose of a player who beat it, when the lifebar has them, else
// the win call of the size of the winning team.
func (v *View) resultCall(st *State) (a *lifebar.Announcement, side int) {
	r := &v.lb.Round
	winner := min(max(st.Winner, 0), 1)
	loser := 1 - winner
	playerWon, playerLost := st.AILevels[winner] == 0, st.AILevels[loser] == 0
	size := callSize(&st.Sides[winner].Team)
	if playerLost && !playerWon {
		call := r.AIWin[callSize(&st.Sides[loser].Team)-1][loser]
		if call != nil {
			return call, loser
		}
	}
	if playerWon && !playerLost {
		call := r.AILose[size-1][winner]
		if call != nil {
			return call, winner
		}
	}
	if size > 1 {
		return &r.WinTeam[size-2][winner], winner
	}
	return &r.Win[winner], winner
}

// callSize is the team size a win call is chosen by: the members that fight
// together (numSimul: a Turns side is one).
func callSize(t *Team) int {
	if t.Mode != lifebar.Simul && t.Mode != lifebar.Tag {
		return 1
	}
	return min(max(t.Size, 1), MaxTeamSize)
}

// addWinTypes adds what the lifebar shows for the way the round was won: the
// perfect or the clutch call, then the one of the win type
// (fightscreen.go:4256-4284). They wait and play from the start of the win
// call's wait, and show with the win call only.
func (v *View) addWinTypes(st *State, elapsed, layer int) {
	timer := elapsed + 1 + v.layersAhead(CallWin)
	for _, c := range v.winTypeCalls(st) {
		v.addWinType(c, timer, layer)
	}
}

// winTypeCalls are the calls for the way the round was won, nil for none.
func (v *View) winTypeCalls(st *State) [2]*lifebar.WinTypeCall {
	calls := &v.lb.Round.WinTypes[min(max(st.Winner, 0), 1)]
	out := [2]*lifebar.WinTypeCall{nil, winTypeCall(calls, st.RoundWin.Type)}
	switch {
	case st.RoundWin.Perfect:
		out[0] = &calls.Perfect
	case st.RoundWin.Clutch:
		out[0] = &calls.Clutch
	}
	return out
}

func winTypeCall(calls *lifebar.WinTypeCalls, t WinType) *lifebar.WinTypeCall {
	switch t {
	case WinSpecial:
		return &calls.Special
	case WinHyper:
		return &calls.Hyper
	case WinCheese:
		return &calls.Cheese
	case WinTime:
		return &calls.Time
	case WinThrow:
		return &calls.Throw
	case WinSuicide:
		return &calls.Suicide
	case WinTeammate:
		return &calls.Teammate
	}
	return &calls.Normal
}

// addWinType adds the background and the text of c, timer steps in
// (FSBgTextSnd.bgDraw and draw, fightscreen.go:344-356).
func (v *View) addWinType(c *lifebar.WinTypeCall, timer, layer int) {
	if c == nil || timer <= c.Time || timer > c.Time+c.DisplayTime {
		return
	}
	v.addCallElement(&c.Bg, c.Pos, timer-c.Time-1, layer)
	if c.Text.Font.No < 0 || c.Text.Layout.LayerNo != layer {
		return
	}
	v.addText(v.screen(), &c.Text, c.Pos, c.Text.Text, timer)
}

// addRoundCall adds the round call as Ikemen GO draws it (fightscreen.go:
// 4036-4143): the default call's layers, those of the single or final round's
// call when it is the one, the default call, then the call of the round over it
// and the top layer. The default call shows its text only when the round's call
// has none. What the game draws but does not play shows its text only.
func (v *View) addRoundCall(st *State, elapsed, layer int) {
	r := &v.lb.Round
	const still = -1
	played, special := v.playedRound(st)
	ref := v.roundCall(st)
	defaultLayers, defaultTop := elapsed, elapsed
	if special && played.HasBg0 {
		defaultLayers = still
	}
	if special && v.drawableElement(&played.Top) {
		defaultTop = still
	}
	v.addLayers(r.RoundDefault.Bg, defaultLayers, layer)
	refElapsed := still
	if ref != nil && ref == played {
		refElapsed = elapsed
	}
	if ref == &r.RoundSingle || ref == &r.RoundFinal {
		refLayers := refElapsed
		if !ref.HasBg0 {
			refLayers = still
		}
		v.addLayers(ref.Bg, refLayers, layer)
	}
	text := ""
	if ref == nil || ref.Text.Text == "" {
		text = formatCall(r.RoundDefault.Text.Text, int32(st.Round))
	}
	v.addCallBody(&r.RoundDefault, text, elapsed, layer)
	if ref != nil {
		v.addCallBody(ref, formatCall(ref.Text.Text, int32(st.Round)), refElapsed, layer)
	}
	top, topElapsed := &r.RoundDefault.Top, defaultTop
	own := v.specialRound(st)
	if own != nil && v.drawableElement(&own.Top) {
		top, topElapsed = &own.Top, still
		if own == played {
			topElapsed = elapsed
		}
	}
	v.addCallElement(top, v.lb.Round.Pos, topElapsed, layer)
}

// specialRound is the call of a single or a final round, nil for another round.
func (v *View) specialRound(st *State) *lifebar.Announcement {
	if singleRound(st) {
		return &v.lb.Round.RoundSingle
	}
	if finalRound(st) {
		return &v.lb.Round.RoundFinal
	}
	return nil
}

// playedRound is the call Ikemen GO plays over the default one, nil for none:
// the single or final round's when it has a sound (special is then true), else
// the round's own (handleRoundIntro, fightscreen.go:3684-3765).
func (v *View) playedRound(st *State) (call *lifebar.Announcement, special bool) {
	own := v.specialRound(st)
	if own != nil && own.Sound.Group != -1 {
		return own, true
	}
	if st.Round >= 1 && st.Round <= len(v.lb.Round.Round) {
		return &v.lb.Round.Round[st.Round-1], false
	}
	return nil, false
}

// roundCall is the call Ikemen GO draws over the default one, nil for none:
// the single or final round's when it has something to draw or a bg0, else the
// round's own when it has something to draw (fightscreen.go:4058-4097).
func (v *View) roundCall(st *State) *lifebar.Announcement {
	own := v.specialRound(st)
	if own != nil && (v.drawable(own) || own.HasBg0) {
		return own
	}
	r := &v.lb.Round
	if st.Round >= 1 && st.Round <= len(r.Round) && v.drawable(&r.Round[st.Round-1]) {
		return &r.Round[st.Round-1]
	}
	return nil
}

// finalRound reports a round after the first in which both sides are on their
// decisive round and both have reached their limit of draw games, the game not
// keeping its rounds (system.go:1997, roundIsFinal): a limit below 0 is never
// reached.
func finalRound(st *State) bool {
	if st.PersistRounds || st.Round <= 1 {
		return false
	}
	for side := range st.WinsNeeded {
		if !decisive(st, side) {
			return false
		}
		if limit := st.MaxDraws[side]; limit < 0 || st.Draws < limit {
			return false
		}
	}
	return true
}

// decisive reports a side that wins the match with its next round
// (system.go:2537).
func decisive(st *State, side int) bool {
	needed := st.WinsNeeded[side]
	return needed >= 1 && len(st.Wins[side]) >= needed-1
}

// singleRound reports the first round of a match in which each side needs one
// round more than it has won at most: both are on their decisive round
// (system.go:1986, 2536).
func singleRound(st *State) bool {
	if st.PersistRounds || st.Round != 1 {
		return false
	}
	return decisive(st, 0) && decisive(st, 1)
}

// drawableElement reports an element with a sprite, or an action with frames.
func (v *View) drawableElement(e *lifebar.Element) bool {
	if e.HasAnim {
		return len(v.lb.Animations[e.Anim].Frames) > 0
	}
	return e.HasSprite
}

// drawable reports a call with something to show: a picture, or a text and its
// font (AnimTextSnd.HasDrawable, common.go:1708).
func (v *View) drawable(c *lifebar.Announcement) bool {
	return v.drawableElement(&c.Element) || (c.Text.Text != "" && c.Text.Font.No >= 0)
}

// resultText is the text of the win call of side: each %d takes the number of the
// next player of the side and each %s its name (fightscreen.go:4240-4254).
// Without a name the %s are dropped.
func resultText(text string, side int, st *State) string {
	names := st.WinnerNames
	if side != min(max(st.Winner, 0), 1) {
		names = st.LoserNames
	}
	if len(names) == 0 {
		return strings.ReplaceAll(text, "%s", "")
	}
	var args []any
	for member, name := range names {
		if strings.Contains(text, "%d") {
			args = append(args, SlotOf(side, member)+1)
		}
		if strings.Contains(text, "%s") {
			args = append(args, name)
		}
	}
	if len(args) == 0 {
		return text
	}
	return formatCall(text, args...)
}

// formatCall is Ikemen GO's OldSprintf (common.go:807): text with its C verbs
// replaced by args, %i and %u standing for %d and the h, l and L sizes dropped;
// arguments with no verb are dropped, and a verb with no argument is written as
// Go writes it.
func formatCall(text string, args ...any) string {
	var format strings.Builder
	verbs := 0
	for i := 0; i < len(text); i++ {
		format.WriteByte(text[i])
		if text[i] != '%' {
			continue
		}
		i++
		for i < len(text) && strings.IndexByte(" -+#.0123456789", text[i]) >= 0 {
			format.WriteByte(text[i])
			i++
		}
		if i < len(text) && strings.IndexByte("hlL", text[i]) >= 0 {
			i++
		}
		if i >= len(text) {
			break
		}
		verb := text[i]
		if verb != '%' {
			verbs++
		}
		if verb == 'i' || verb == 'u' {
			verb = 'd'
		}
		format.WriteByte(verb)
	}
	if len(args) > verbs {
		args = args[:verbs]
	}
	return fmt.Sprintf(format.String(), args...)
}

// CallTimes says when a call shows and when it ends, in ticks from the start
// the host gives it (the tick its timer reads 0), by Ikemen GO's rules: the call
// waits its time (round.time, fight.time, ko.time and the 10 ticks a MUGEN
// lifebar adds to the KO, double KO and time over calls, win.time), then is
// drawn until `End` says it is over (common.go:1718). length is the ticks it is
// drawn, -1 when it never ends by itself (the game ends it). The host gives
// Elapsed to Draw as the ticks since the start less the wait, and stops
// drawing at length. An Announcer does both.
func (v *View) CallTimes(call Call, st *State) (start, length int) {
	if call <= CallNone || call > CallDraw {
		return 0, 0
	}
	ends := v.callEnd(call, st)
	if ends < 0 {
		return v.callStart(call), -1
	}
	return v.callStart(call), ends - 1
}

// callStart is the ticks a call waits before it shows.
func (v *View) callStart(call Call) int {
	r := &v.lb.Round
	switch call {
	case CallRound:
		return r.RoundTime
	case CallFight:
		return r.FightTime
	case CallDKO:
		return r.DkoTime + v.lb.FinishCallDelay()
	case CallTO:
		return r.ToTime + v.lb.FinishCallDelay()
	case CallWin, CallDraw:
		return r.WinTime
	}
	return r.KoTime + v.lb.FinishCallDelay()
}

// callEnd is the first tick of a call, 1 being the one it starts at, at which
// Ikemen GO finds it over, -1 when it never does.
func (v *View) callEnd(call Call, st *State) int {
	r := &v.lb.Round
	switch call {
	case CallRound:
		ends := v.endTick(&r.RoundDefault, true, false)
		played, _ := v.playedRound(st)
		if played == nil {
			return ends
		}
		return bothEnd(ends, v.endTick(played, true, false))
	case CallFight:
		// The call also waits for its sound's time.
		return max(v.endTick(&r.Fight, true, true), r.FightSndTime-r.FightTime+1)
	}
	a, _ := v.announcement(call, st)
	return v.endTick(a, false, false)
}

// bothEnd is the first tick at which two calls have both ended, -1 when one
// never does.
func bothEnd(a, b int) int {
	if a < 0 || b < 0 {
		return -1
	}
	return max(a, b)
}

// endTick is the first animTime (1 at the first tick of the call) at which
// AnimTextSnd.End is true for a, -1 when it never is. inf is End's second
// argument (a held last frame counts as the end), actionFirst whether the game
// moves the action before it asks (the fight call) or after (the others), which
// is one tick of difference.
func (v *View) endTick(a *lifebar.Announcement, inf, actionFirst bool) int {
	if a.DisplayTime >= 0 {
		return max(a.DisplayTime, 1)
	}
	if !v.drawableElement(&a.Element) {
		return 1
	}
	if !a.Element.HasAnim {
		return spriteEnd(inf, actionFirst)
	}
	frames := v.lb.Animations[a.Element.Anim].Frames
	held := frames[len(frames)-1].Time == -1
	if held && !inf {
		return -1
	}
	total := 0
	for _, f := range frames {
		total += max(f.Time, 0)
	}
	if actionFirst {
		return max(total, 1)
	}
	return total + 1
}

// spriteEnd is endTick for a call that is a sprite: Ikemen GO holds it on
// screen but counts it as an action of 0 ticks, over once it has moved.
func spriteEnd(inf, actionFirst bool) int {
	if inf || actionFirst {
		return 1
	}
	return 2
}
