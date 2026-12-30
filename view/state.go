package view

import (
	"encoding/json"
	"fmt"

	"github.com/openkakutou/lifebar"
)

// The sizes of a match, as Ikemen GO and the engine have them: eight players
// (four a side), and so eight portraits and as many again for teammates.
const (
	MaxPlayers  = 8
	MaxTeamSize = 4
	// Portraits is how many portraits a match has: two for each sheet.
	Portraits = 2 * MaxPlayers
)

// NoDrawLimit is the limit of draw games of a side that has none.
const NoDrawLimit = -1

// NoClock is a round clock that does not run: no fade is drawn from it.
const NoClock = -1

// NoTimeLimit is the seconds left of a round without a time limit.
const NoTimeLimit = -1

// DefaultPowerMax is the power cap of a fighter whose character sets none
// (Ikemen GO's default, 3000).
const DefaultPowerMax = 3000

// SlotOf is the slot of member of side: slot k of side s is the layout's
// player 2k+s+1.
func SlotOf(side, member int) int { return member*2 + side }

// SideOfSlot is the side slot belongs to.
func SideOfSlot(slot int) int { return slot & 1 }

// MemberOfSlot is the member of its side slot is.
func MemberOfSlot(slot int) int { return slot >> 1 }

// Team is how a side fights: its mode and its number of members.
type Team struct {
	Mode lifebar.TeamMode `json:"mode"`
	Size int              `json:"size"`
}

// teamModes are the names of the modes in JSON.
var teamModes = map[string]lifebar.TeamMode{
	"single": lifebar.Single,
	"simul":  lifebar.Simul,
	"turns":  lifebar.Turns,
	"tag":    lifebar.Tag,
}

// MarshalJSON writes {"mode":"simul","size":2}, what DecodeState reads.
func (t Team) MarshalJSON() ([]byte, error) {
	for name, mode := range teamModes {
		if mode == t.Mode {
			return json.Marshal(struct {
				Mode string `json:"mode"`
				Size int    `json:"size"`
			}{name, t.Size})
		}
	}
	return nil, fmt.Errorf("view: team mode %d has no name", t.Mode)
}

// Face is the size and axis of a fighter's portrait; a zero Size is a fighter
// without one. Scl is the ratio of its character's localcoord (320 over its
// width) the portrait is drawn with on top of the layout's scale, as Ikemen
// GO's portraitscale; 0 reads 1.
type Face struct {
	Size [2]int  `json:"size"`
	Axis [2]int  `json:"axis"`
	Scl  float64 `json:"scl"`
}

// Faces are a match's portraits, by Portrait.
type Faces [Portraits]Face

// Portrait numbers a sheet's portrait: its lifebar face, or with mate its
// teammate face (a Turns side's waiting members). The sheet is the slot of the
// fighter's character in the match, so one-on-one portraits are 0 and 1.
func Portrait(sheet int, mate bool) int {
	if mate {
		return MaxPlayers + sheet
	}
	return sheet
}

// Gauge is a guard or stun bar's reading. A bar is drawn only when On: a
// fighter without guard points or without a dizzy has no such bar in Ikemen GO.
type Gauge struct {
	On     bool `json:"on"`
	Points int  `json:"points"`
	Max    int  `json:"max"`
}

// HitState is whether a fighter is getting hit, as the lifebar's trailing life
// bar reads it (Ikemen GO's getHit: it has received hits or is in a hit
// reaction, and is not KO'd over: LifeBar.step, fightscreen.go:558). Only the
// life bar's trailing fill reads it: the power, guard, stun and red life bars
// are drawn from values the state already holds (fightscreen.go has no other
// receivedHits or moveType read in a bar).
type HitState int

// The hit states. The zero value is what a viewer's sliders give: nobody
// says whether the fighter is hit, so a drop in its life stands for the hit.
const (
	// HitFromLife: a drop in life since the last tick is a hit.
	HitFromLife HitState = iota
	// HitNot: the fighter is not getting hit, whatever its life did.
	HitNot
	// HitYes: the fighter is getting hit.
	HitYes
)

// Parts are parts of the lifebar that a match leaves out for a while, as the AssertSpecial flags of Ikemen GO's
// characters do. What moves in them goes on moving.
type Parts uint16

// The parts of a fighter's own (Fighter.Hidden). The win icons, the combo counter and the messages are a side's: they
// go with the first of its fighters.
const (
	PartLife Parts = 1 << iota
	PartPower
	PartGuard
	PartStun
	PartFace
	PartName
	PartWinIcons
	PartCombo
	PartMessages
	// PartTime and PartBars are the match's (State.Hidden): the clock, and all the lifebar but the combo counters, the
	// messages and the calls.
	PartTime
	PartBars
)

// has reports part among p.
func (p Parts) has(part Parts) bool { return p&part != 0 }

// Fighter is what a bar slot shows of one fighter.
type Fighter struct {
	Name string `json:"name"`
	// Life and LifeMax are its life and its cap.
	Life    int        `json:"life"`
	LifeMax int        `json:"lifeMax"`
	Power   PowerLevel `json:"power"`
	// Sheet is the portrait sheet of its character (see Portrait).
	Sheet int `json:"sheet"`
	// Guard and Stun are its guard and stun points, when it has them.
	Guard Gauge `json:"guard"`
	Stun  Gauge `json:"stun"`
	// RedLife is its red life, the life it could win back, when RedLifeOn.
	RedLife   int  `json:"redLife"`
	RedLifeOn bool `json:"redLifeOn"`
	// Hit says whether it is getting hit: a match gives HitYes or HitNot every
	// tick (the engine's getHit); the zero value lets a drop in life say it.
	Hit HitState `json:"hit"`
	// Hidden are its parts left out (FightScreen.draw, v1.0.0, fightscreen.go:5632-5828).
	Hidden Parts `json:"hidden"`
}

// Member is a character of a Turns side, waiting or fought.
type Member struct {
	Name  string `json:"name"`
	Sheet int    `json:"sheet"`
}

// Side is what a side shows. Slot k of side s is the layout's player 2k+s+1.
type Side struct {
	Team Team `json:"team"`
	// Fighters are the bars drawn: a Simul or Tag side's members in order, the
	// first of a Single or Turns side being the one on the field. Team.Size of
	// them are read for a Simul or Tag side, the first one otherwise.
	Fighters [MaxTeamSize]Fighter `json:"fighters"`
	// SharedPower says the side's members draw on one power, shown by the first.
	SharedPower bool `json:"sharedPower"`
	// Members are a Turns side's characters in order (Team.Size of them), the
	// first Out of them out of the fight; the next is on the field.
	Members [MaxTeamSize]Member `json:"members"`
	Out     int                 `json:"out"`
}

// WinType is how a round was won (Ikemen GO's WT_*).
type WinType int

// The win types, in Ikemen GO's order.
const (
	WinNormal WinType = iota
	WinSpecial
	WinHyper
	WinCheese
	WinTime
	WinThrow
	WinSuicide
	WinTeammate
)

// Win is a round won, as the win icons and the win call show it: its type,
// perfect when no member of the winning team has lost life, else clutch when
// none has more than the lifebar's clutch.threshold percent of its life left
// (Round.ClutchThreshold; roundEndDecision, system.go:3541-3603).
type Win struct {
	Type    WinType `json:"type"`
	Perfect bool    `json:"perfect"`
	Clutch  bool    `json:"clutch"`
}

// Combo is a side's combo counter as it stands: the counter slides in once a
// combo reaches 2 hits and out again, so the caller owns the sliding (X is its
// offset, 0 shown) and says whether the counter is on screen.
type Combo struct {
	Shown  bool    `json:"shown"`
	Hits   int     `json:"hits"`
	Damage int     `json:"damage"`
	X      float64 `json:"x"`
	// Percent is the damage of the combo as a share of the life of what it
	// hit, in percent (the %p of the combo text).
	Percent float64 `json:"percent"`
	// Changed is the ticks since the hit count last changed, that tick being 1:
	// the counter and the text shake for as long as the lifebar says (0 for no
	// shake), and their palette effects start again from it.
	Changed int `json:"changed"`
}

// Call is a lifebar announcement.
type Call int

// The calls, as the match announces them.
const (
	CallNone Call = iota
	CallRound
	CallFight
	CallKO
	CallDKO
	CallTO
	CallWin
	CallDraw
)

// Shown is a call on screen and how many ticks its animation has played, 0 at
// the first one it shows: the ticks since the start CallTimes gives. An
// Announcer gives them. The background and top layers of a call that have played
// longer are at their own tick from this one. A negative Elapsed is a fight call
// that still waits its fight.time: Ikemen GO prints its text already.
type Shown struct {
	Call    Call `json:"call"`
	Elapsed int  `json:"elapsed"`
}

// Refresh is what a message does when one equal to it is already shown (the
// controller's refreshtype).
type Refresh int

// The refreshes. The zero value is the controller's default.
const (
	// RefreshReappear (refreshtype 2): the shown one takes the time of the new
	// message and slides in again.
	RefreshReappear Refresh = iota
	// RefreshTimer (refreshtype 1): the shown one takes the time of the new
	// message where it is.
	RefreshTimer
	// RefreshNone (refreshtype 0): the new message is added as another.
	RefreshNone
)

// Message is one message of the lifebar's [Action] section, as the controller
// that sent it gave it: nothing of it refers to the lifebar. A host adds one
// to State.Messages for the side of the character that sent it when the
// controller runs, in the order they come, Start being the tick of the
// lifebar it ran at, and drops those of a round when the round ends. A sound
// alone (no Text, sprite or animation) shows nothing and need not be added.
// A message is shown from Start, slid in, held, slid out and gone by itself;
// the host does not keep a list alive.
type Message struct {
	// Start is the tick the message came at, in the clock Draw is given.
	Start int    `json:"start"`
	Text  string `json:"text"`
	// HasSprite and Sprite are the sprite of the lifebar's sheet to show,
	// HasAnim and Anim an animation of the lifebar's own [Begin Action N]. A
	// sprite or an animation of a character or of the common effects is not
	// drawn (the lifebar holds neither).
	HasSprite bool   `json:"hasSprite"`
	Sprite    [2]int `json:"sprite"`
	HasAnim   bool   `json:"hasAnim"`
	Anim      int    `json:"anim"`
	// NotTop puts the message after the others (the controller's top = 0),
	// where it takes the top by default.
	NotTop bool `json:"notTop"`
	// Time is the ticks it holds once slid in, the lifebar's displaytime when
	// not above 0; TimeMul multiplies it, 0 reading 1. A time of exactly 0
	// (a message that never holds) cannot be given.
	Time    int     `json:"time"`
	TimeMul float64 `json:"timeMul"`
	// The font, bank and alignment replace the section's when given, and the
	// colour (red, green, blue, alpha, 0 to 255) replaces its font colour.
	HasFontNo    bool   `json:"hasFontNo"`
	FontNo       int    `json:"fontNo"`
	HasFontBank  bool   `json:"hasFontBank"`
	FontBank     int    `json:"fontBank"`
	HasFontAlign bool   `json:"hasFontAlign"`
	FontAlign    int    `json:"fontAlign"`
	HasColor     bool   `json:"hasColor"`
	Color        [4]int `json:"color"`
	// Refresh is what to do with a copy shown.
	Refresh Refresh `json:"refresh"`
}

// State is everything a lifebar shows of a match, as plain values: nothing in
// it refers to a game or an engine, so a match, a viewer's sliders and a test
// all fill the same thing.
type State struct {
	Sides [2]Side `json:"sides"`
	// Faces are the size and axis of each portrait; a zero one has no portrait.
	Faces Faces `json:"faces"`
	// Seconds is the seconds left of the round, NoTimeLimit without a limit.
	Seconds int `json:"seconds"`
	// Round is the number of the round played.
	Round int `json:"round"`
	// Wins are the rounds each side won, WinsNeeded how many it takes to win.
	Wins       [2][]Win `json:"wins"`
	WinsNeeded [2]int   `json:"winsNeeded"`
	// Draws is the draw games played so far in the match, MaxDraws each side's
	// limit of them (NoDrawLimit for none: what a JSON state with no "maxDraws"
	// says) and PersistRounds that the game keeps its rounds from one match to
	// the next. With the wins they say whether a round is the final one
	// (system.go:1997, roundIsFinal).
	Draws int `json:"draws"`
	// Mode is the game mode ("versus", "arcade", "training", "survival",
	// "watch"...: the names of the `enabled.` keys of the mode sections) and
	// WinCounts the wins of each side in a row: the [WinCount] of a side shows
	// in the modes it lists.
	Mode      string `json:"mode"`
	WinCounts [2]int `json:"winCounts"`
	// The values the mode sections show: the match's time so far in ticks
	// ([Timer]), the match number ([Match]), the score of each side ([Score])
	// and its AI level ([AILevel], nothing drawn at 0). A side at level 0 has a
	// player: the win call of a match of a player against the computer may be
	// another one (ai.win, ai.lose), in any mode.
	ElapsedTicks  int        `json:"elapsedTicks"`
	MatchNo       int        `json:"matchNo"`
	Scores        [2]float32 `json:"scores"`
	AILevels      [2]float32 `json:"aiLevels"`
	MaxDraws      [2]int     `json:"maxDraws"`
	PersistRounds bool       `json:"persistRounds"`
	Combos        [2]Combo   `json:"combos"`
	// RoundTicks are the ticks since the round started and FadeOutTicks those
	// since its fade out did (NoClock when it is not running: what a JSON state
	// with no "roundTicks" says). [Round]'s fade in and fade out are drawn from
	// them, over all the rest.
	RoundTicks   int `json:"roundTicks"`
	FadeOutTicks int `json:"fadeOutTicks"`
	// Calls are the calls on screen: round, fight, KO, then win, CallNone in the
	// slots of those not showing. Winner is the winning side of the win call,
	// WinnerNames the names of its team in slot order (the %s of the call's text)
	// and LoserNames those of the other team, which the call a player who loses to
	// the computer sees names (ai.win). RoundWin is how the round was won: the win
	// call shows with it what the lifebar has for that ("Perfect!").
	Calls       [4]Shown `json:"calls"`
	Winner      int      `json:"winner"`
	WinnerNames []string `json:"winnerNames"`
	LoserNames  []string `json:"loserNames"`
	RoundWin    Win      `json:"roundWin"`
	// Messages are the [Action] messages of each side's round so far, in the
	// order they came (see Message).
	Messages [2][]Message `json:"messages"`
	// BarsHidden leaves the calls and the fades alone on screen: Ikemen GO hides all the rest while a character
	// dialogue plays (FightScreen.visible, v1.0.0, fightscreen.go:5622-5629, 5834-5843). The meters go on.
	BarsHidden bool `json:"barsHidden"`
	// Hidden is PartTime, PartBars or both, for those left out; the parts of a fighter are its own (Fighter.Hidden).
	Hidden Parts `json:"hidden"`
	// Printed are the texts the match writes over the screen, in the order they are drawn.
	// shortcut: a JSON state cannot give any (see decode.go); upgrade when a host that is not in Go has some.
	Printed []Printed `json:"-"`
}
