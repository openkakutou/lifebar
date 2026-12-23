package view

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/openkakutou/lifebar"
)

// A page sends the state as JSON: a side's team by the name of its mode, the
// fighters, the calls, with everything it leaves out at its zero value.
func TestState_ReadsFromJSON(t *testing.T) {
	src := `{
		"seconds": 42, "round": 2, "winner": 1, "winnerNames": ["Ken"],
		"sides": [
			{"team": {"mode": "turns", "size": 3}, "out": 1,
			 "fighters": [{"name": "A", "life": 500, "lifeMax": 1000, "power": {"value": 1500, "max": 3000}, "guard": {"on": true, "points": 3, "max": 10}}],
			 "members": [{"name": "A", "sheet": 0}, {"name": "B", "sheet": 2}]},
			{"team": {}}
		],
		"wins": [[{"type": 1, "perfect": true}], []], "winsNeeded": [2, 2],
		"combos": [{"shown": true, "hits": 3, "damage": 40, "x": -105}],
		"calls": [{"call": 1, "elapsed": 7}],
		"faces": [{"size": [57, 103], "axis": [25, 99], "scl": 0.5}]
	}`
	var st State
	if err := json.Unmarshal([]byte(src), &st); err != nil {
		t.Fatal(err)
	}
	side := st.Sides[0]
	if side.Team != (Team{Mode: lifebar.Turns, Size: 3}) || side.Out != 1 || side.Members[1] != (Member{Name: "B", Sheet: 2}) {
		t.Errorf("side 0 = %+v", side)
	}
	f := side.Fighters[0]
	if f.Life != 500 || f.LifeMax != 1000 || f.Power != (PowerLevel{Value: 1500, Max: 3000}) || f.Guard != (Gauge{On: true, Points: 3, Max: 10}) {
		t.Errorf("fighter = %+v", f)
	}
	if st.Sides[1].Team != (Team{Mode: lifebar.Single}) {
		t.Errorf("an empty team = %+v, want single", st.Sides[1].Team)
	}
	if st.Seconds != 42 || st.Round != 2 || st.Winner != 1 || st.WinnerNames[0] != "Ken" || st.WinsNeeded != [2]int{2, 2} {
		t.Errorf("state = %+v", st)
	}
	if st.Wins[0][0] != (Win{Type: WinSpecial, Perfect: true}) || st.Combos[0] != (Combo{Shown: true, Hits: 3, Damage: 40, X: -105}) {
		t.Errorf("wins %+v combos %+v", st.Wins, st.Combos)
	}
	if st.Calls[0] != (Shown{Call: CallRound, Elapsed: 7}) || st.Faces[0] != (Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}, Scl: 0.5}) {
		t.Errorf("calls %+v faces %+v", st.Calls, st.Faces[0])
	}
}

func TestState_RefusesAnUnknownTeamMode(t *testing.T) {
	var st State
	err := json.Unmarshal([]byte(`{"sides":[{"team":{"mode":"ratio","size":2}}]}`), &st)
	if err == nil || !strings.Contains(err.Error(), `unknown team mode "ratio"`) {
		t.Errorf("error = %v, want an unknown team mode", err)
	}
}

// A state written as JSON reads back as it was, a team by the name of its mode.
func TestState_RoundTripsThroughJSON(t *testing.T) {
	st := State{Seconds: 7, Sides: [2]Side{{Team: Team{Mode: lifebar.Tag, Size: 2}}, {Team: Team{Mode: lifebar.Single, Size: 1}}}}
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"team":{"mode":"tag","size":2}`) {
		t.Errorf("team written as %s", data)
	}
	var back State
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Sides[0].Team != st.Sides[0].Team || back.Sides[1].Team != st.Sides[1].Team || back.Seconds != 7 {
		t.Errorf("read back %+v", back)
	}
}
