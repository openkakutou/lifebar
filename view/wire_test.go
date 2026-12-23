package view

import (
	"encoding/json"
	"math"
	"testing"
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
