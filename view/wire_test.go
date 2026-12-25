package view

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
)

// Each kind of op is written as the web painters read it, every field in its
// place, the way the game's own frame writes them.
func TestAppendJSON_WritesEachOpAsItsArray(t *testing.T) {
	l := List{
		Ops: []Op{
			{Kind: OpSprite, Group: 1, Image: 2, X: 8.5, Y: 8, W: 132, H: 12, FlipX: true},
			{Kind: OpFace, Face: 9, X: -17.5, Y: 60.5, W: 28.5, H: 51.5},
			{Kind: OpGlyph, Font: 1, Bank: 2, Rune: 'é', X: 1, Y: 2, W: 9, H: 13},
			{Kind: OpText, Text: 1, X: 154, Y: 15},
			{Kind: OpClip, X: 10, Y: 0, W: 64, H: 240},
			{Kind: OpNoClip},
		},
		Texts: []string{"Player 1", "a \"quoted\"\n\x01 text"},
	}
	got := string(l.AppendJSON(nil))
	want := `{"ops":[[0,1,2,8.5,8,132,12,1],[1,9,-17.5,60.5,28.5,51.5,0],[2,1,2,233,1,2,9,13],[3,1,154,15],[4,10,0,64,240],[5]],` +
		`"texts":["Player 1","a \"quoted\"\u000a\u0001 text"]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	var back struct {
		Ops   [][]float64 `json:"ops"`
		Texts []string    `json:"texts"`
	}
	if err := json.Unmarshal([]byte(got), &back); err != nil {
		t.Fatalf("not JSON: %v: %s", err, got)
	}
	if back.Texts[1] != l.Texts[1] {
		t.Errorf("text 1 = %q, want %q", back.Texts[1], l.Texts[1])
	}
	if len(back.Ops) != 6 || len(back.Ops[2]) != 8 || back.Ops[2][3] != 233 || back.Ops[0][7] != 1 || back.Ops[5][0] != 5 || len(back.Ops[5]) != 1 {
		t.Errorf("ops = %v", back.Ops)
	}
}

// A number JSON cannot carry is written as 0, not as a broken list.
func TestAppendJSON_WritesANonFiniteNumberAsZero(t *testing.T) {
	l := List{Ops: []Op{{Kind: OpClip, X: float32(math.NaN()), Y: float32(math.Inf(1)), W: 1, H: 2}}}
	if got := string(l.AppendJSON(nil)); got != `{"ops":[[4,0,0,1,2]],"texts":[]}` {
		t.Errorf("got %s", got)
	}
}

// A slant is two trailing numbers of a sprite or glyph, the shift of its top
// edge and of its bottom edge, written only when there is one: a painter that
// reads the first eight numbers (the v0.12 painters) draws the unslanted box.
func TestAppendJSON_WritesTheSlantAfterTheFieldsOfAV012Op(t *testing.T) {
	l := List{Ops: []Op{
		{Kind: OpSprite, Group: 1, Image: 2, X: 8, Y: 8, W: 132, H: 12, ShearTop: 0, ShearBottom: -5.25},
		{Kind: OpGlyph, Font: 1, Rune: 'a', X: 1, Y: 2, W: 9, H: 13, ShearTop: 4, ShearBottom: -22},
		{Kind: OpSprite, Group: 1, Image: 2, X: 8, Y: 8, W: 132, H: 12},
	}}

	got := string(l.AppendJSON(nil))

	want := `{"ops":[[0,1,2,8,8,132,12,0,0,-5.25],[2,1,0,97,1,2,9,13,4,-22],[0,1,2,8,8,132,12,0]],"texts":[]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// A turn is six more numbers after the slant, which is then written even when
// it is 0: a painter that reads the slant at its place draws the upright box.
func TestAppendJSON_WritesTheTurnAfterTheSlant(t *testing.T) {
	l := List{Ops: []Op{
		{Kind: OpSprite, Group: 1, Image: 2, X: 8, Y: 8, W: 132, H: 12, Turn: [6]float32{0, -1, 1, 0, 2.5, 100}},
		{Kind: OpShift, Group: 1, Image: 2, X: 8, Y: 8, W: 132, H: 12, FlipX: true, Turn: [6]float32{-1, 0, 0, -1, 20, 30}},
	}}

	got := string(l.AppendJSON(nil))

	want := `{"ops":[[0,1,2,8,8,132,12,0,0,0,0,-1,1,0,2.5,100],[10,1,2,8,8,132,12,1,0,0,-1,0,0,-1,20,30]],"texts":[]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// An effect is a state op the v0.12 painters do not know and skip: the tint
// as hue, invert, gray, add r g b, mul r g b; the blend as type, source
// alpha, destination alpha; each lifted by its own op.
func TestAppendJSON_WritesTheStateOpsOfTintsAndBlends(t *testing.T) {
	l := List{
		Ops: []Op{
			{Kind: OpTint, Effect: 1},
			{Kind: OpBlend, Blend: lifebar.Blend{Trans: lifebar.TransAdd, Src: 128, Dst: 64}},
			{Kind: OpSprite, Group: 1, Image: 2, X: 8, Y: 8, W: 4, H: 4},
			{Kind: OpShift, Group: 3, Image: 4, X: 8, Y: 9, W: 5, H: 6, FlipX: true},
			{Kind: OpNoBlend},
			{Kind: OpNoTint},
		},
		Tints: []lifebar.Tint{
			{Mul: [3]float32{1, 1, 1}},
			{Hue: 0.25, Invert: true, Gray: 0.5, Add: [3]float32{0.5, 0, -1}, Mul: [3]float32{1, 0.5, 2}},
		},
	}

	got := string(l.AppendJSON(nil))

	want := `{"ops":[[6,0.25,1,0.5,0.5,0,-1,1,0.5,2],[8,1,128,64],[0,1,2,8,8,4,4,0],[10,3,4,8,9,5,6,1],[9],[7]],"texts":[]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestAppendJSON_WritesTheEffectThatChangesNothingForAnUnknownTint(t *testing.T) {
	l := List{Ops: []Op{{Kind: OpTint, Effect: 3}}}

	got := string(l.AppendJSON(nil))

	if want := `{"ops":[[6,0,0,0,0,0,0,1,1,1]],"texts":[]}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestWire_WritesAFillAsItsBoxColourAndAlpha(t *testing.T) {
	l := &List{Ops: []Op{{Kind: OpFill, W: 320, H: 240, Color: [3]int{1, 2, 3}, Alpha: 128}}}
	if got, want := string(l.AppendJSON(nil)), `[11,0,0,320,240,1,2,3,128]`; !strings.Contains(got, want) {
		t.Errorf("wire = %s, want it to hold %s", got, want)
	}
}

func TestDecodeState_RoundClocksDoNotRunUnlessTheStateSaysSo(t *testing.T) {
	var s State
	if err := DecodeState([]byte(`{}`), &s); err != nil || s.RoundTicks != NoClock || s.FadeOutTicks != NoClock {
		t.Errorf("empty state: %v, %d, %d", err, s.RoundTicks, s.FadeOutTicks)
	}
	if err := DecodeState([]byte(`{"roundTicks":4,"fadeOutTicks":0}`), &s); err != nil || s.RoundTicks != 4 || s.FadeOutTicks != 0 {
		t.Errorf("clocks: %v, %d, %d", err, s.RoundTicks, s.FadeOutTicks)
	}
}
