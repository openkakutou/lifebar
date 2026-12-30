package view

import (
	"math"

	"github.com/openkakutou/lifebar"
)

// liveMessage is a message of a side's stack as Ikemen GO keeps it (FSMsg,
// fightscreen.go:2960): where it has slid to, the ticks it still holds, and
// whether it has slid out (it then keeps its slot until the one under it goes).
type liveMessage struct {
	msg *Message
	// x is the counter: the distance from the message's place, twice start.x
	// when it comes and 0 once slid in.
	x float32
	// rest is the ticks left to hold, counted once the message is slid in.
	rest int
	// age is the ticks since it came or was refreshed, frames the ticks its
	// animations have played.
	age, frames int
	left        bool
}

// addMessages adds the messages of each side at tick (FightScreenAction.draw,
// fightscreen.go:3145): for each layer, each side's stack from the top slot
// down, a message's background, its front and its text. The stack at tick is
// worked out from the messages and the tick alone, by replaying the stack
// from the first message: see replayMessages.
func (v *View) addMessages(st *State, tick int) {
	if !v.lb.HasAction {
		return
	}
	var live [2][]liveMessage
	for side := range live {
		if len(st.Messages[side]) > 0 && !v.fr.sides[side].hides(PartMessages) {
			live[side] = v.replayMessages(side, tick, st.Messages[side])
		}
	}
	s := v.screen()
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		for side := range live {
			ac := &v.lb.Action[side]
			for slot := range live[side] {
				v.beginOwner(SectionAction, side)
				v.addMessage(s, ac, side, slot, &live[side][slot], layer)
			}
		}
	}
}

// addMessage adds the message in slot of its side's stack, on layer.
func (v *View) addMessage(s lifebar.Screen, ac *lifebar.Action, side, slot int, m *liveMessage, layer int) {
	if m.rest <= 0 && m.x == ac.StartX*2 {
		return
	}
	shift := float32(0)
	if ac.StartX <= 0 {
		shift = m.x
		if side == 1 {
			shift = -m.x
		}
	}
	pos := [2]int{ac.Pos[0] + slot*ac.Spacing[0], ac.Pos[1] + slot*ac.Spacing[1]}
	bg := ac.Bg
	bg.Layout.Offset[0] += shift
	v.addElement(s, &bg, pos, layer, m.frames)
	front := ac.Front
	front.Layout.Offset[0] += shift
	front.HasSprite, front.Sprite = m.msg.HasSprite, lifebar.SpriteRef{Group: m.msg.Sprite[0], Image: m.msg.Sprite[1]}
	_, known := v.lb.Animations[m.msg.Anim]
	front.HasAnim = m.msg.HasAnim && known
	front.Anim = m.msg.Anim
	v.addElement(s, &front, pos, layer, m.frames)
	if m.msg.Text == "" || ac.Text.Font.No < 0 {
		return
	}
	text := messageText(ac, m.msg)
	if text.Layout.LayerNo != layer {
		return
	}
	text.Layout.Offset[0] += shift
	v.addText(s, &text, pos, m.msg.Text, m.frames)
}

// messageText is the text a message is printed with: the section's, with the
// font, bank, alignment and colour the message gives. The section's palfx is
// not applied: Ikemen GO prints a message with the message's own
// (Layout.DrawText is given FSMsg.palfx, fightscreen.go:3205), which a
// message here has none of.
func messageText(ac *lifebar.Action, m *Message) lifebar.Text {
	text := ac.Text
	text.PalFX = lifebar.PalFX{}
	if m.HasFontNo && m.FontNo >= 0 {
		text.Font.No = m.FontNo
	}
	if m.HasFontBank && m.FontBank >= 0 {
		text.Font.Bank = m.FontBank
	}
	if m.HasFontAlign {
		text.Font.Align = m.FontAlign
	}
	if m.HasColor {
		for i := range text.Font.Color {
			text.Font.Color[i] = min(max(m.Color[i], 0), 255)
		}
		text.Font.Alpha = min(max(m.Color[3], 0), 255)
	}
	return text
}

// replayMessages is the stack of side at tick: the messages come at their
// Start tick, before that tick's step, and the stack steps once a tick. It
// starts at the first message and skips the ticks the stack is empty and
// nothing comes, so it costs the ticks messages are shown for; a replay and a
// jump give the same stack. It keeps its stack in the view, to reuse it.
func (v *View) replayMessages(side, tick int, msgs []Message) []liveMessage {
	ac := &v.lb.Action[side]
	fnt := float32(1)
	if v.lb.DoubleRes {
		fnt = 0.5
	}
	live := v.live[side][:0]
	next := 0
	for t := msgs[0].Start; t <= tick; t++ {
		for next < len(msgs) && msgs[next].Start <= t {
			live = addToStack(live, ac, &msgs[next])
			next++
		}
		live = stepStack(live, ac, fnt, v.lb.Localcoord[0])
		if len(live) == 0 && next == len(msgs) {
			break
		}
		if len(live) == 0 {
			t = max(t, msgs[next].Start-1)
		}
	}
	v.live[side] = live
	return live
}

// stepStack steps each message once (FightScreenAction.step,
// fightscreen.go:3111): it slides in by a share of its way while it has time
// to hold, counts the time down once it is less than a unit away, and slides
// out by hidespeed times the lifebar's scale when it has none, leaving once
// past twice start.x; the last message of the stack is dropped when it left.
func stepStack(live []liveMessage, ac *lifebar.Action, fnt float32, localWidth int) []liveMessage {
	hide := fnt * ac.HideSpeed * float32(localWidth) / 320
	for i := range live {
		m := &live[i]
		m.frames++
		if m.rest > 0 {
			slide := m.x / ac.ShowSpeed
			m.x -= slide
		} else {
			m.x -= hide
			if m.x < ac.StartX*2 {
				m.left = true
			}
		}
		if m.x > -1 && m.x < 1 {
			m.rest--
		}
		m.age++
	}
	if n := len(live); n > 0 && live[n-1].left {
		live = live[:n-1]
	}
	return live
}

// addToStack puts message m in the stack of ac (FightScreen.appendAction,
// fightscreen.go:6048): a copy of a message shown is refreshed, else when the
// stack is full its oldest message is told to leave, and the message takes the
// top slot, or the first one free after the others.
func addToStack(live []liveMessage, ac *lifebar.Action, m *Message) []liveMessage {
	if m.Text == "" && !m.HasSprite && !m.HasAnim {
		return live
	}
	rest := holdTime(ac, m)
	if m.Refresh != RefreshNone {
		for i := range live {
			shown := &live[i]
			if !shown.left && sameMessage(shown.msg, m) {
				shown.rest = rest
				shown.age = 0
				if m.Refresh == RefreshReappear {
					shown.x = ac.StartX * 2
				}
				return live
			}
		}
	}
	count := 0
	for i := range live {
		if !live[i].left {
			count++
		}
	}
	if count >= ac.Max {
		oldest, oldestAge := 0, 0
		for i := range live {
			if !live[i].left && live[i].rest > 0 && live[i].age > oldestAge {
				oldest, oldestAge = i, live[i].age
			}
		}
		if oldest < len(live) {
			live[oldest].rest = 0
		}
	}
	index := 0
	if m.NotTop {
		live, index = dropFirstLeft(live)
	}
	live = dropLeftNear(live, index)
	fresh := liveMessage{msg: m, x: ac.StartX * 2, rest: rest}
	live = append(live, liveMessage{})
	copy(live[index+1:], live[index:])
	live[index] = fresh
	return live
}

// dropFirstLeft removes the first message that left and returns the stack and
// the slot it was in, or the length of the stack when none left.
func dropFirstLeft(live []liveMessage) ([]liveMessage, int) {
	for i := range live {
		if live[i].left {
			return removeAt(live, i), i
		}
	}
	return live, len(live)
}

// dropLeftNear removes one message that left, so that it does not push the
// older ones down (insertFSMsg, fightscreen.go:2997): the first from the top
// for the top slot, else the last from the bottom up to index.
func dropLeftNear(live []liveMessage, index int) []liveMessage {
	if index == 0 {
		for i := range live {
			if live[i].left {
				return removeAt(live, i)
			}
		}
		return live
	}
	for i := len(live) - 1; i >= index; i-- {
		if live[i].left {
			return removeAt(live, i)
		}
	}
	return live
}

func removeAt(live []liveMessage, i int) []liveMessage {
	copy(live[i:], live[i+1:])
	return live[:len(live)-1]
}

// holdTime is the ticks a message holds: its time, or the section's
// displaytime, times its timemul and cut to a whole number
// (lifebarAction.Run, bytecode.go:13061).
func holdTime(ac *lifebar.Action, m *Message) int {
	rest := m.Time
	if rest <= 0 {
		rest = ac.DisplayTime
	}
	mul := float32(1)
	if m.TimeMul != 0 {
		mul = float32(m.TimeMul)
	}
	return int(int32(float32(rest) * mul))
}

// sameMessage is Ikemen GO's FSMsg.isEqual (fightscreen.go:3034): the same
// font, colour, animation, sprite and text.
func sameMessage(a, b *Message) bool {
	if a.Text != b.Text || a.HasColor != b.HasColor || (a.HasColor && a.Color != b.Color) {
		return false
	}
	if given(a.HasFontNo, a.FontNo) != given(b.HasFontNo, b.FontNo) ||
		given(a.HasFontBank, a.FontBank) != given(b.HasFontBank, b.FontBank) ||
		given(a.HasFontAlign, a.FontAlign) != given(b.HasFontAlign, b.FontAlign) {
		return false
	}
	return given(a.HasAnim, a.Anim) == given(b.HasAnim, b.Anim) &&
		given(a.HasSprite, a.Sprite[0]) == given(b.HasSprite, b.Sprite[0]) &&
		given(a.HasSprite, a.Sprite[1]) == given(b.HasSprite, b.Sprite[1])
}

// given is n when has, else a value no n is.
func given(has bool, n int) int {
	if has {
		return n
	}
	return math.MinInt
}
