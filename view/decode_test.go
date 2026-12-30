package view

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
)

// fullState has no field at its zero value, so a field the decoder forgets
// shows as a difference.
func fullState() State {
	st := State{
		Seconds: 42, Round: 3, BarsHidden: true, Hidden: PartTime | PartBars, Winner: 1, WinnerNames: []string{"Ken", "Éléonore \"the\" \\ best"},
		LoserNames: []string{"Kai"}, RoundWin: Win{Type: WinTeammate, Perfect: true, Clutch: true},
		Wins:       [2][]Win{{{Type: WinHyper, Perfect: true}, {Type: WinSuicide, Clutch: true}}, {{Type: WinCheese}}},
		WinsNeeded: [2]int{2, 3},
		Combos:     [2]Combo{{Shown: true, Hits: 4, Damage: 120, X: -105.5, Percent: 12.5, Changed: 7}, {Shown: true, Hits: 9, Damage: 7, X: 3, Percent: 0.7, Changed: 1}},
		Calls:      [4]Shown{{CallRound, 1}, {CallFight, 2}, {CallKO, 3}, {CallDraw, 4}},
	}
	for i := range st.Faces {
		st.Faces[i] = Face{Size: [2]int{57 + i, 103}, Axis: [2]int{25, 99 - i}, Scl: 0.25 + float64(i)}
	}
	for side := range st.Sides {
		s := &st.Sides[side]
		s.Team = Team{Mode: lifebar.Tag, Size: 4}
		s.SharedPower, s.Out = true, 2
		for k := range s.Fighters {
			s.Fighters[k] = Fighter{
				Name: "F" + string(rune('A'+k)), Life: 100 + k, LifeMax: 1000, Power: PowerLevel{Value: 1500.5 + float64(k), Max: 3000},
				Sheet: k*2 + side, Guard: Gauge{On: true, Points: 5 + k, Max: 100}, Stun: Gauge{On: true, Points: 6, Max: 200 + k},
				RedLife: 300 + k, RedLifeOn: true, Hit: HitState(k % 3), Hidden: PartLife | PartMessages,
			}
			s.Members[k] = Member{Name: "M" + string(rune('a'+k)), Sheet: k * 2}
		}
	}
	st.Sides[1].Team = Team{Mode: lifebar.Turns, Size: 3}
	st.Messages = [2][]Message{
		{{
			Start: 120, Text: "First \"attack\"", HasSprite: true, Sprite: [2]int{9, 3}, HasAnim: true, Anim: 7, NotTop: true,
			Time: 45, TimeMul: 1.5, HasFontNo: true, FontNo: 2, HasFontBank: true, FontBank: 1, HasFontAlign: true, FontAlign: -1,
			HasColor: true, Color: [4]int{255, 200, 100, 50}, Refresh: RefreshNone,
		}, {Start: 130, Text: "Counter hit", Refresh: RefreshTimer}},
		{{Start: 7, Text: "é"}},
	}
	return st
}

// What encoding/json writes of a State is what DecodeState reads back, field
// for field.
func TestDecodeState_ReadsWhatEncodingJSONWrites(t *testing.T) {
	want := fullState()
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got State
	if err := DecodeState(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("read back\n%+v\nwant\n%+v", got, want)
	}
}

// Spaces, keys it does not know at any depth, nulls and extra array elements
// are not a problem; a null leaves a field at zero.
func TestDecodeState_SkipsWhatItDoesNotKnow(t *testing.T) {
	src := ` { "extra": {"a": [1, 2.5e3, "x\"y", true, null, {"b": []}]}, "seconds" : 7 ,
		"round": null, "winsNeeded": [1, 2, 3], "sides": [ {"team": {"mode":"simul", "size": 2, "more": 1}, "fighters": [{"name": "A", "unknown": [1]}], "out": null}, {}, {"team": {"mode": "tag"}} ],
		"calls": [{"call": 2}, {}, {}, {}, {"call": 5}], "winnerNames": null }`
	var st State
	if err := DecodeState([]byte(src), &st); err != nil {
		t.Fatal(err)
	}
	if st.Seconds != 7 || st.Round != 0 || st.WinsNeeded != [2]int{1, 2} || st.Sides[0].Team != (Team{Mode: lifebar.Simul, Size: 2}) ||
		st.Sides[0].Fighters[0].Name != "A" || st.Calls[0].Call != CallFight || st.Calls[3].Call != CallNone || st.WinnerNames != nil {
		t.Errorf("state = %+v", st)
	}
}

// A state decoded into a used State replaces it: what the JSON leaves out is
// zero (no limit of draw games and no round clock, not 0), not what the State held.
func TestDecodeState_StartsFromAnEmptyState(t *testing.T) {
	st := fullState()
	if err := DecodeState([]byte(`{"seconds": 1}`), &st); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(st, State{Seconds: 1, MaxDraws: [2]int{NoDrawLimit, NoDrawLimit}, RoundTicks: NoClock, FadeOutTicks: NoClock}) {
		t.Errorf("state = %+v, want only the seconds", st)
	}
}

func TestDecodeState_ReadsEscapesAndSurrogatePairs(t *testing.T) {
	var st State
	if err := DecodeState([]byte(`{"winnerNames": ["a\n\t\"\\\/\b\f\r\u00e9\ud83d\ude00z"]}`), &st); err != nil {
		t.Fatal(err)
	}
	if want := "a\n\t\"\\/\b\f\ré😀z"; len(st.WinnerNames) != 1 || st.WinnerNames[0] != want {
		t.Errorf("names = %q, want %q", st.WinnerNames, want)
	}
}

func TestDecodeState_RefusesWhatIsNotAState(t *testing.T) {
	for name, src := range map[string]string{
		"empty":                     ``,
		"not an object":             `[1]`,
		"truncated":                 `{"seconds": 1`,
		"truncated string":          `{"winnerNames": ["abc`,
		"trailing data":             `{} {}`,
		"a text for a number":       `{"seconds": "ten"}`,
		"a fraction for an integer": `{"seconds": 1.5}`,
		"a number for a name":       `{"winnerNames": [3]}`,
		"a bad literal":             `{"sides": [{"sharedPower": tru}]}`,
		"a bad escape":              `{"winnerNames": ["\q"]}`,
		"a bad unicode escape":      `{"winnerNames": ["\u12"]}`,
		"an unknown mode":           `{"sides": [{"team": {"mode": "ratio"}}]}`,
		"a missing colon":           `{"seconds" 1}`,
		"a missing comma":           `{"seconds": 1 "round": 2}`,
	} {
		t.Run(name, func(t *testing.T) {
			var st State
			if err := DecodeState([]byte(src), &st); err == nil {
				t.Errorf("no error for %s", src)
			}
		})
	}
}

// The error says where, so a page can find its mistake.
func TestDecodeState_TheErrorSaysWhereItStopped(t *testing.T) {
	var st State
	err := DecodeState([]byte(`{"seconds": 1, "round": x}`), &st)
	if err == nil || !strings.Contains(err.Error(), "byte ") {
		t.Errorf("error = %v, want a position", err)
	}
}

// Reading a state decodes no more than the few strings it holds, and the
// messages' own.
func TestDecodeState_AllocatesLittle(t *testing.T) {
	data, err := json.Marshal(fullState())
	if err != nil {
		t.Fatal(err)
	}
	var st State
	got := testing.AllocsPerRun(20, func() {
		if err := DecodeState(data, &st); err != nil {
			t.Fatal(err)
		}
	})
	if got > 40 {
		t.Errorf("%v allocations to read a state, want the 18 names, the 3 messages and a few slices only", got)
	}
}
