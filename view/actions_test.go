package view

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/lifebar"
)

// actionDef is a lifebar of 320x240 with an [Action] section whose numbers are
// easy to follow: team 1 stacks at 100,50 and team 2 at 220,50, a message is
// 20x10 (sprite 11,0, the background) and slides in from 80 away (start.x
// 40), in halves (showspeed 2), stays 3 ticks (displaytime) and slides out by
// 8 a tick (hidespeed), 3 messages at most. Its animation 500 shows sprite
// 12,0 for 2 ticks then 13,0 for 3.
const actionDef = `[Info]
localcoord = 320,240
[Files]
sff = fight.sff
font1 = num1.fnt
[Begin Action 500]
12,0, 0,0, 2
13,0, 0,0, 3
[Action]
team1.pos = 100,50
team1.spacing = 0,20
team1.start.x = -40
team2.pos = 220,50
team2.spacing = 0,20
team2.start.x = 360
team1.displaytime = 3
team2.displaytime = 3
team1.showspeed = 2
team2.showspeed = 2
team1.hidespeed = 8
team2.hidespeed = 8
team1.max = 3
team2.max = 3
team1.bg.spr = 11,0
team2.bg.spr = 11,0
team1.front.offset = 2,3
team2.front.offset = 2,3
team1.text.font = 1,0,1
team2.text.font = 1,0,1
team1.text.offset = 4,5
team2.text.offset = 4,5
`

// actionView is the view of actionDef with its [Action] section's keys
// replaced by the lines of changes ("team1.max = 2").
func actionView(t *testing.T, changes ...string) *View {
	t.Helper()
	def := actionDef
	for _, change := range changes {
		key, _, _ := strings.Cut(change, " =")
		var kept []string
		for _, line := range strings.Split(def, "\n") {
			if !strings.HasPrefix(line, key+" =") {
				kept = append(kept, line)
			}
		}
		def = strings.Join(kept, "\n") + change + "\n"
	}
	fsys := fstest.MapFS{
		"fight.def": {Data: []byte(def)},
		"fight.sff": {Data: sheetOf(t, []spec{{11, 20, 10, 1, 2}, {12, 8, 8, 3, 3}, {13, 6, 6, 4, 4}, {14, 8, 8, 5, 5}})},
		"num1.fnt":  {Data: readTestdata(t, "../testdata/files/num1.fnt")},
	}
	return openFS(t, fsys)
}

func messageState(side int, messages ...Message) *State {
	st := &State{Seconds: NoTimeLimit}
	st.Messages[side] = messages
	return st
}

// spritesOf are the sprite ops of group in l, in order.
func spritesOf(l *List, group int) []Op {
	var out []Op
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Group == group {
			out = append(out, op)
		}
	}
	return out
}

func glyphsOf(l *List) []Op {
	var out []Op
	for _, op := range l.Ops {
		if op.Kind == OpGlyph {
			out = append(out, op)
		}
	}
	return out
}

func near32(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-4 }

// onlyBackground draws st at tick and returns the one background of a message
// there, failing when there is not exactly one.
func onlyBackground(t *testing.T, v *View, st *State, tick int) Op {
	t.Helper()
	var l List
	v.Draw(&l, st, tick)
	bgs := spritesOf(&l, 11)
	if len(bgs) != 1 {
		t.Fatalf("tick %d: %d backgrounds, want 1", tick, len(bgs))
	}
	return bgs[0]
}

// A message of team 1 sits at pos plus its counter, which starts at twice
// start.x and loses half of what it has each tick (showspeed 2) until it is
// under a unit away; then the message holds 3 ticks (displaytime), counted
// from the first tick the counter is under 1 away, and slides out 8 a tick
// until the counter is past twice start.x (fightscreen.go:3111-3138). The
// counters are worked out by hand: -40, -20, -10, -5, -2.5, -1.25, -0.625
// (rest 3 to 2), -0.3125 (1), -0.15625 (0), then -8.15625 and 8 more per tick,
// gone once under -80 (-80.15625, the 19th tick).
func TestMessages_SlideInHoldAndSlideOut(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 0, Text: "1"})
	want := map[int]float32{
		0: 60, 1: 80, 2: 90, 3: 95, 4: 97.5, 5: 98.75, 6: 99.375, 7: 99.6875, 8: 99.84375,
		9: 91.84375, 10: 83.84375, 17: 27.84375,
	}

	for tick, x := range want {
		bg := onlyBackground(t, v, st, tick)
		if !near32(bg.X, x) || bg.Y != 50 || bg.W != 20 || bg.H != 10 {
			t.Errorf("tick %d: background at %v,%v %vx%v, want x %v at y 50 20x10", tick, bg.X, bg.Y, bg.W, bg.H, x)
		}
	}
	var l List
	v.Draw(&l, st, 18)
	if bgs := spritesOf(&l, 11); len(bgs) != 0 {
		t.Errorf("tick 18: %d backgrounds, want the message gone", len(bgs))
	}
}

func TestMessages_ShowNothingBeforeTheirStartTick(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 5, Text: "1"})
	var l List

	v.Draw(&l, st, 4)

	if len(spritesOf(&l, 11)) != 0 || len(glyphsOf(&l)) != 0 {
		t.Errorf("tick 4: %d ops, want the message of tick 5 not there yet", len(l.Ops))
	}
	if bg := onlyBackground(t, v, st, 5); bg.X != 60 {
		t.Errorf("tick 5: background at %v, want 60", bg.X)
	}
}

// A message that comes long after the first ones are gone is as if it came alone.
func TestMessages_SlideInFromTheirOwnStartTickWhateverCameBefore(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 4000, Text: "2"})

	bg := onlyBackground(t, v, st, 4001)

	if bg.X != 80 || bg.Y != 50 {
		t.Errorf("background at %v,%v, want 80,50 (the second tick of the second message)", bg.X, bg.Y)
	}
}

// Team 2's start.x 360 is mirrored to 320-360 = -40, and its messages come in
// from the right: x = pos minus the counter.
func TestMessages_SlideInFromTheRightForTheSecondTeam(t *testing.T) {
	v := actionView(t)
	st := messageState(1, Message{Start: 0, Text: "1"})

	for tick, x := range map[int]float32{0: 260, 1: 240, 3: 225, 9: 228.15625} {
		if bg := onlyBackground(t, v, st, tick); !near32(bg.X, x) {
			t.Errorf("tick %d: background at %v, want %v", tick, bg.X, x)
		}
	}
}

// A message takes the top slot by default and pushes the others down by the
// spacing; with NotTop it takes the first free slot, after the others.
func TestMessages_StackTheNewestOnTopAndNotTopBelow(t *testing.T) {
	v := actionView(t)
	var l List
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 1, Text: "2"}, Message{Start: 1, Text: "3", NotTop: true})

	v.Draw(&l, st, 1)

	bgs := spritesOf(&l, 11)
	if len(bgs) != 3 {
		t.Fatalf("%d backgrounds, want 3", len(bgs))
	}
	// [2, 1, 3]: the message of tick 1 on top, then the first, then the third.
	wantXY := [][2]float32{{60, 50}, {80, 70}, {60, 90}}
	for i, bg := range bgs {
		if !near32(bg.X, wantXY[i][0]) || bg.Y != wantXY[i][1] {
			t.Errorf("slot %d at %v,%v, want %v,%v", i, bg.X, bg.Y, wantXY[i][0], wantXY[i][1])
		}
	}
}

// With 3 messages in (max 3) the next one makes the oldest of those that hold
// or slide in leave: its time is cut to 0, so it slides out from where it is.
func TestMessages_MakeTheOldestLeaveWhenThereAreMax(t *testing.T) {
	v := actionView(t, "team1.max = 2")
	var l List
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 1, Text: "2"}, Message{Start: 2, Text: "3"})

	v.Draw(&l, st, 2)

	bgs := spritesOf(&l, 11)
	if len(bgs) != 3 {
		t.Fatalf("%d backgrounds, want 3", len(bgs))
	}
	// [3, 2, 1]; the first was at -20 after two ticks and slides out: -28.
	last := bgs[2]
	if !near32(last.X, 72) || last.Y != 90 {
		t.Errorf("the oldest message at %v,%v, want 72,90 (sliding out, not at 90,90)", last.X, last.Y)
	}
	if bgs[1].X != 80 || bgs[0].X != 60 {
		t.Errorf("the others at %v and %v, want 80 and 60, still sliding in", bgs[1].X, bgs[0].X)
	}
}

// refreshtype 2 (the default): a message equal to one shown takes its place,
// starts its time again and slides in again; 1 keeps its place and only starts
// its time again; 0 adds another.
func TestMessages_RefreshACopyAsTheControllerSays(t *testing.T) {
	cases := []struct {
		name    string
		refresh Refresh
		count   int
		x       float32
	}{
		{"reappear", RefreshReappear, 1, 60},
		{"timer", RefreshTimer, 1, 97.5},
		{"none", RefreshNone, 2, 60},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := actionView(t)
			var l List
			st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 4, Text: "1", Refresh: tc.refresh})

			v.Draw(&l, st, 4)

			bgs := spritesOf(&l, 11)
			if len(bgs) != tc.count {
				t.Fatalf("%d backgrounds, want %d", len(bgs), tc.count)
			}
			// The copy is at 60 on top; for timer the first goes on at 97.5.
			if !near32(bgs[0].X, tc.x) {
				t.Errorf("the message at %v, want %v", bgs[0].X, tc.x)
			}
		})
	}
}

// Refreshed at tick 7, with the counter at -0.625 and 2 ticks left to hold, the
// message holds 3 again: it is -0.078125 at tick 9, where alone it slides out
// (-8.15625), and slides out at tick 10 (-8.078125).
func TestMessages_HoldARefreshedMessageForItsTimeFromTheRefresh(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 7, Text: "1", Refresh: RefreshTimer})

	for tick, x := range map[int]float32{9: 99.921875, 10: 91.921875} {
		if bg := onlyBackground(t, v, st, tick); !near32(bg.X, x) {
			t.Errorf("tick %d: background at %v, want %v", tick, bg.X, x)
		}
	}
}

// A message that differs by its text is not a copy.
func TestMessages_DoNotTakeADifferentTextForACopy(t *testing.T) {
	v := actionView(t)
	var l List
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 1, Text: "2"})

	v.Draw(&l, st, 1)

	if bgs := spritesOf(&l, 11); len(bgs) != 2 {
		t.Errorf("%d backgrounds, want 2", len(bgs))
	}
}

// Time is the ticks the message holds, the lifebar's displaytime (3) when it
// is not above 0; TimeMul multiplies either, cut to a whole number.
func TestMessages_HoldForTheTimeOfTheController(t *testing.T) {
	cases := []struct {
		name string
		msg  Message
		tick int
		want float32
	}{
		// Time 1: the counter is -0.625 with 1 tick to hold, -0.3125 holding
		// the last, then it slides out: tick 7 is -8.625.
		{"time", Message{Text: "1", Time: 1}, 7, 91.375},
		{"the lifebar's time", Message{Text: "1", Time: -1}, 7, 99.6875},
		{"the lifebar's time by default", Message{Text: "1"}, 7, 99.6875},
		// 4 times 0.5 is 2: tick 8 has slid out.
		{"time multiplied", Message{Text: "1", Time: 4, TimeMul: 0.5}, 8, 91.6875},
		// 3 times 0.5 is 1.5, cut to 1: as a time of 1.
		{"displaytime multiplied", Message{Text: "1", Time: -1, TimeMul: 0.5}, 7, 91.375},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := actionView(t)

			bg := onlyBackground(t, v, messageState(0, tc.msg), tc.tick)

			if !near32(bg.X, tc.want) {
				t.Errorf("tick %d: background at %v, want %v", tc.tick, bg.X, tc.want)
			}
		})
	}
}

// A slot whose message left stays empty until the one after it does (only the
// last slot is dropped), and the next message that does not take the top
// fills it.
func TestMessages_KeepTheSlotOfAMessageThatLeftUntilTheNextTakesIt(t *testing.T) {
	v := actionView(t)
	first := Message{Start: 0, Text: "1", Time: 1}
	second := Message{Start: 1, Text: "2", Time: 100, NotTop: true}
	var l List

	// The first left at its 17th tick (16) and is still in the list, off the
	// left edge at -112.625, over the second, which keeps the slot under it.
	v.Draw(&l, messageState(0, first, second), 20)
	bgs := spritesOf(&l, 11)
	if len(bgs) != 2 || bgs[0].Y != 50 || !near32(bgs[0].X, -12.625) || bgs[1].Y != 70 || !near32(bgs[1].X, 100) {
		t.Errorf("tick 20: %+v, want the first out at -12.625,50 and the second at 100,70", bgs)
	}

	third := Message{Start: 25, Text: "3", NotTop: true}
	v.Draw(&l, messageState(0, first, second, third), 25)
	bgs = spritesOf(&l, 11)
	if len(bgs) != 2 || bgs[0].Y != 50 || !near32(bgs[0].X, 60) || bgs[1].Y != 70 {
		t.Errorf("tick 25: %+v, want the third in the slot the first left, at 60,50, and the second at y 70", bgs)
	}
}

func TestMessages_DrawTheFrontFromTheMessagesSpriteOrAnimation(t *testing.T) {
	v := actionView(t)
	var l List

	v.Draw(&l, messageState(0, Message{Text: "1", HasSprite: true, Sprite: [2]int{14, 0}}), 0)

	// 100-40 for the counter plus the front's offset 2,3.
	if front := spritesOf(&l, 14); len(front) != 1 || front[0].X != 62 || front[0].Y != 53 {
		t.Errorf("sprite front = %+v, want one at 62,53", front)
	}
	// The animation shows its first frame for 2 ticks, then the second.
	anim := Message{Text: "1", HasAnim: true, Anim: 500}
	v.Draw(&l, messageState(0, anim), 0)
	if len(spritesOf(&l, 12)) != 1 || len(spritesOf(&l, 13)) != 0 {
		t.Errorf("tick 0: want the first frame of the animation, got %+v", l.Ops)
	}
	v.Draw(&l, messageState(0, anim), 2)
	if len(spritesOf(&l, 12)) != 0 || len(spritesOf(&l, 13)) != 1 {
		t.Errorf("tick 2: want the second frame of the animation, got %+v", l.Ops)
	}
}

// The text is printed at the same place as the background, the section's text
// offset (4,5) apart, in the message's font where it gives one.
func TestMessages_PrintTheTextWithTheFontOfTheMessage(t *testing.T) {
	v := actionView(t)
	var in, held List
	msg := Message{Text: "1", FontBank: 2, HasFontBank: true}

	v.Draw(&in, messageState(0, msg), 3)
	v.Draw(&held, messageState(0, msg), 8)

	got, rest := glyphsOf(&in), glyphsOf(&held)
	if len(got) != 1 || len(rest) != 1 {
		t.Fatalf("%d and %d glyphs, want 1 each", len(got), len(rest))
	}
	if got[0].Bank != 2 || got[0].Rune != '1' || got[0].Font != 1 {
		t.Errorf("glyph = %+v, want '1' of bank 2 in font 1", got[0])
	}
	// Counters -5 and -0.15625 at ticks 3 and 8.
	if !near32(rest[0].X-got[0].X, 4.84375) {
		t.Errorf("the glyph moved by %v between ticks 3 and 8, want 4.84375", rest[0].X-got[0].X)
	}
	if !near32(rest[0].X, 100-0.15625+4) {
		t.Errorf("held glyph at x %v, want %v (pos + counter + text offset 4)", rest[0].X, 100-0.15625+4)
	}
	if rest[0].Y == 0 {
		t.Errorf("glyph at y 0")
	}
}

func TestMessages_TakeTheColourAndAlphaOfTheMessage(t *testing.T) {
	v := actionView(t)
	var l List
	msg := Message{Text: "1", HasColor: true, Color: [4]int{255, 0, 128, 128}}

	v.Draw(&l, messageState(0, msg), 3)

	// The colour multiplies in whole 256ths: 255/255 is 256/256, 128/255 is 128/256.
	if len(l.Tints) != 1 || l.Tints[0].Mul != [3]float32{1, 0, 0.5} {
		t.Errorf("tints = %+v, want one multiplying by 1, 0, 0.5", l.Tints)
	}
	var blend *Op
	for i := range l.Ops {
		if l.Ops[i].Kind == OpBlend {
			blend = &l.Ops[i]
		}
	}
	if blend == nil || blend.Blend.Trans != lifebar.TransAdd || blend.Blend.Src != 128 || blend.Blend.Dst != 127 {
		t.Errorf("blend = %+v, want an add of 128 over 127", blend)
	}
}

// The font number and the alignment of the message replace the section's.
func TestMessages_ReplaceTheFontAndAlignmentOfTheSection(t *testing.T) {
	v := actionView(t)
	var plain, right List
	msg := Message{Text: "1"}
	aligned := Message{Text: "1", HasFontAlign: true, FontAlign: -1}

	v.Draw(&plain, messageState(0, msg), 8)
	v.Draw(&right, messageState(0, aligned), 8)

	// Align -1 ends the text at its anchor: one 9 wide glyph further left.
	if got := glyphsOf(&plain)[0].X - glyphsOf(&right)[0].X; !near32(got, 9) {
		t.Errorf("right aligned glyph %v left of the left aligned one, want 9", got)
	}
}

func TestMessages_AreNotDrawnByALifebarWithoutAnActionSection(t *testing.T) {
	v := actionView(t)
	v.lb.HasAction = false
	var l List

	v.Draw(&l, messageState(0, Message{Text: "1"}), 3)

	if len(spritesOf(&l, 11)) != 0 || len(glyphsOf(&l)) != 0 {
		t.Errorf("%d ops, want no message", len(l.Ops))
	}
}

// A message with neither text, sprite nor animation is a sound only (the
// controller's snd), which Ikemen GO plays and does not stack.
func TestMessages_IgnoreAMessageThatIsOnlyASound(t *testing.T) {
	v := actionView(t)
	var l List

	v.Draw(&l, messageState(0, Message{Start: 0}), 3)

	if len(spritesOf(&l, 11)) != 0 {
		t.Errorf("%d backgrounds, want none", len(spritesOf(&l, 11)))
	}
}

// A state without messages gives the list the lifebar gave before them.
func TestMessages_LeaveTheListAsItWasWithoutAny(t *testing.T) {
	with := actionView(t)
	without := actionView(t)
	without.lb.HasAction = false
	var a, b List

	with.Draw(&a, &State{Seconds: NoTimeLimit}, 5)
	without.Draw(&b, &State{Seconds: NoTimeLimit}, 5)

	if len(a.Ops) != len(b.Ops) || len(a.Texts) != len(b.Texts) {
		t.Fatalf("%d ops against %d", len(a.Ops), len(b.Ops))
	}
	for i := range a.Ops {
		if a.Ops[i] != b.Ops[i] {
			t.Errorf("op %d = %+v, want %+v", i, a.Ops[i], b.Ops[i])
		}
	}
}

// The list is a function of the state and the tick: jumping to a tick gives
// what stepping to it does.
func TestMessages_GiveTheSameListWhetherDrawnInStepsOrByAJump(t *testing.T) {
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 3, Text: "2"}, Message{Start: 5, Text: "3", NotTop: true})
	stepped, jumped := actionView(t), actionView(t)
	var a, b List
	for tick := range 12 {
		stepped.Draw(&a, st, tick)
	}

	jumped.Draw(&b, st, 11)

	if len(a.Ops) != len(b.Ops) {
		t.Fatalf("%d ops against %d", len(a.Ops), len(b.Ops))
	}
	for i := range a.Ops {
		if a.Ops[i] != b.Ops[i] {
			t.Errorf("op %d = %+v, want %+v", i, a.Ops[i], b.Ops[i])
		}
	}
}

func TestMessages_DoNotAllocateOnceWarm(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 0, Text: "1"}, Message{Start: 2, Text: "2", HasColor: true, Color: [4]int{9, 9, 9, 100}},
		Message{Start: 3, Text: "3", NotTop: true, HasSprite: true, Sprite: [2]int{14, 0}})
	st.Messages[1] = []Message{{Start: 1, Text: "4"}}
	var l List
	tick := 5
	v.Draw(&l, st, tick)

	got := testing.AllocsPerRun(20, func() {
		tick++
		v.Draw(&l, st, tick)
	})

	if got != 0 {
		t.Errorf("%v allocations per Draw, want 0", got)
	}
}

// A start.x above 0 turns the sliding off: the message is at pos while it
// shows (draw, fightscreen.go:3151-3159).
func TestMessages_StayAtTheirPositionWhenStartXIsAboveZero(t *testing.T) {
	v := actionView(t, "team1.start.x = 40")
	st := messageState(0, Message{Start: 0, Text: "1"})

	for _, tick := range []int{0, 1, 3} {
		if bg := onlyBackground(t, v, st, tick); bg.X != 100 {
			t.Errorf("tick %d: background at %v, want 100", tick, bg.X)
		}
	}
}

// The list says which layer (0 to 2) each run of its ops is on, so that a host
// can paint a layer between the match's sprites (Ikemen GO's draw(0), draw(1),
// draw(2), system.go:3807-3843).
func TestLayers_SayWhichLayerEachRunOfOpsIsOn(t *testing.T) {
	v := actionView(t, "team1.bg.layerno = 0", "team1.text.layerno = 2")
	var l List
	st := messageState(0, Message{Start: 0, Text: "1"})

	v.Draw(&l, st, 3)

	layerOf := func(i int) int {
		for _, span := range l.Layers {
			if i >= span.From && i < span.To {
				return span.Layer
			}
		}
		return -99
	}
	bg, glyph := -1, -1
	for i, op := range l.Ops {
		if op.Kind == OpSprite && op.Group == 11 {
			bg = i
		}
		if op.Kind == OpGlyph {
			glyph = i
		}
	}
	if bg < 0 || glyph < 0 {
		t.Fatalf("no background or glyph in %+v", l.Ops)
	}
	if layerOf(bg) != 0 || layerOf(glyph) != 2 {
		t.Errorf("background on layer %d, glyph on layer %d, want 0 and 2 (spans %+v)", layerOf(bg), layerOf(glyph), l.Layers)
	}
}

// The spans cut the whole list, in order, none empty and no two neighbours of
// the same layer, for a lifebar with every kind of element.
func TestLayers_CutTheWholeListInOrder(t *testing.T) {
	v := fullView(t)
	var l List
	st := &State{Seconds: 50, Round: 1, WinsNeeded: [2]int{2, 2}, Wins: [2][]Win{{{}}, {}}, Combos: [2]Combo{{Shown: true, Hits: 3}, {}},
		Calls: [4]Shown{{Call: CallRound}}}
	st.Sides[0].Fighters[0] = Fighter{Name: "A", Life: 500, LifeMax: 1000}
	st.Sides[1].Fighters[0] = Fighter{Name: "B", Life: 900, LifeMax: 1000}
	st.Faces[0], st.Faces[1] = portrait, portrait

	v.Draw(&l, st, 5)

	if len(l.Ops) == 0 || len(l.Layers) == 0 {
		t.Fatalf("%d ops in %d spans", len(l.Ops), len(l.Layers))
	}
	next := 0
	for i, span := range l.Layers {
		if span.From != next || span.To <= span.From || span.Layer < FirstLayer || span.Layer > LastLayer {
			t.Errorf("span %d = %+v, want it to start at %d, hold ops and be on layer -1 to 2", i, span, next)
		}
		if i > 0 && l.Layers[i-1].Layer == span.Layer {
			t.Errorf("spans %d and %d are neighbours of layer %d", i-1, i, span.Layer)
		}
		next = span.To
	}
	if next != len(l.Ops) {
		t.Errorf("the spans end at %d of %d ops", next, len(l.Ops))
	}
}

func TestLayers_AreWrittenAfterTheTextsOfTheWire(t *testing.T) {
	l := List{Ops: []Op{{Kind: OpNoClip}, {Kind: OpNoClip}}, Layers: []LayerSpan{{Layer: 0, From: 0, To: 1}, {Layer: 2, From: 1, To: 2}}}

	got := string(l.AppendJSON(nil))

	want := `{"ops":[[5],[5]],"texts":[],"layers":[[0,0,1],[2,1,2]]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestLayers_DoNotAllocateOnceWarm(t *testing.T) {
	v := actionView(t)
	st := messageState(0, Message{Start: 0, Text: "1"})
	var l List
	tick := 3
	v.Draw(&l, st, tick)

	got := testing.AllocsPerRun(20, func() {
		tick++
		v.Draw(&l, st, tick)
	})

	if got != 0 {
		t.Errorf("%v allocations per Draw, want 0", got)
	}
}

// "Counter hit" of the Kira film came at ticks 816 and 849: the second is a copy
// of the first, still on screen, so it takes its place and slides in again, and
// from then on the stack is that of the second message alone (displaytime 60).
func TestMessages_ShowACopyThatCameWhileTheFirstWasHeldAsTheCopyAlone(t *testing.T) {
	both := messageState(1, Message{Start: 816, Text: "1"}, Message{Start: 849, Text: "1"})
	alone := messageState(1, Message{Start: 849, Text: "1"})
	a, b := actionView(t, "team2.displaytime = 60"), actionView(t, "team2.displaytime = 60")
	for tick := 849; tick <= 935; tick += 2 {
		var la, lb List
		a.Draw(&la, both, tick)
		b.Draw(&lb, alone, tick)
		if len(la.Ops) != len(lb.Ops) {
			t.Fatalf("tick %d: %d ops, want %d as the copy alone", tick, len(la.Ops), len(lb.Ops))
		}
		for i := range la.Ops {
			if la.Ops[i] != lb.Ops[i] {
				t.Fatalf("tick %d: op %d = %+v, want %+v", tick, i, la.Ops[i], lb.Ops[i])
			}
		}
	}
}

// An element on layer -1 is drawn, and first: Ikemen GO draws the fight screen
// in four passes, -1 to 2 (system.go:3754-3843).
func TestLayers_DrawTheElementsOfLayerMinusOneFirst(t *testing.T) {
	def := "[Info]\nlocalcoord = 320,240\n[Files]\nsff = fight.sff\n[Lifebar]\np1.pos = 8,8\np1.bg0.spr = 11,0\np1.bg0.layerno = -1\np1.front.spr = 12,0\np1.range.x = 0,7\n"
	fsys := fstest.MapFS{
		"fight.def": {Data: []byte(def)},
		"fight.sff": {Data: sheetOf(t, []spec{{11, 20, 10, 1, 2}, {12, 8, 8, 3, 3}})},
	}
	v := openFS(t, fsys)
	var l List

	v.Draw(&l, oneOnOneState([2]int{1000, 1000}), 3)

	if len(l.Layers) < 2 || l.Layers[0].Layer != -1 {
		t.Fatalf("spans %+v, want layer -1 first", l.Layers)
	}
	under := l.Ops[l.Layers[0].From:l.Layers[0].To]
	var groups []int
	for _, op := range under {
		if op.Kind == OpSprite {
			groups = append(groups, op.Group)
		}
	}
	if len(groups) != 1 || groups[0] != 11 {
		t.Errorf("layer -1 draws sprites of groups %v, want only 11", groups)
	}
	for _, span := range l.Layers[1:] {
		for _, op := range l.Ops[span.From:span.To] {
			if op.Kind == OpSprite && op.Group == 11 {
				t.Errorf("the layer -1 sprite is also in the span %+v", span)
			}
		}
	}
}
