package lifebar

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/openkakutou/character/air"
)

// ikemenPose is one line of testdata/interpolated-actions.json: what Ikemen
// GO's own functions give after a step (see testdata/PROVENANCE.md).
type ikemenPose struct {
	group, image              int
	x, y                      float32
	scaleX, scaleY, angle     float32
	blend                     Blend
	blank                     bool
	mirroredFrame, upsideDown bool
}

func readIkemenPoses(t *testing.T, path string) map[int][]ikemenPose {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string][][13]float32
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	out := map[int][]ikemenPose{}
	for key, rows := range raw {
		action, err := strconv.Atoi(key)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			out[action] = append(out[action], ikemenPose{
				group: int(r[0]), image: int(r[1]), x: r[2], y: r[3],
				scaleX: r[4], scaleY: r[5], angle: r[6],
				blend: Blend{Trans: Trans(r[7]), Src: uint8(r[8]), Dst: uint8(r[9])},
				blank: r[10] == 1, mirroredFrame: r[11] < 0, upsideDown: r[12] < 0,
			})
		}
	}
	return out
}

// comparePoses compares each tick of each action with what Ikemen GO gives,
// and reports the ticks compared.
func comparePoses(t *testing.T, lb *Lifebar, want map[int][]ikemenPose) int {
	t.Helper()
	compared := 0
	for action, poses := range want {
		e := Element{HasAnim: true, Anim: action}
		for tick, w := range poses {
			compared++
			got, shown := lb.PoseAt(e, tick)
			if shown == w.blank {
				t.Errorf("action %d tick %d: shown = %v, want %v", action, tick, shown, !w.blank)
				continue
			}
			if !shown {
				continue
			}
			if got.Group != w.group || got.Image != w.image || got.Blend != w.blend || got.FlipX != w.mirroredFrame || got.FlipY != w.upsideDown {
				t.Errorf("action %d tick %d: %+v, want %+v", action, tick, got, w)
				continue
			}
			for _, pair := range [][2]float32{{got.X, w.x}, {got.Y, w.y}, {got.ScaleX, w.scaleX}, {got.ScaleY, w.scaleY}, {got.Angle, w.angle}} {
				// The golden file has the digits of a float32.
				if math.Abs(float64(pair[0]-pair[1])) > 1e-4 {
					t.Errorf("action %d tick %d: %+v, want %+v", action, tick, got, w)
					break
				}
			}
		}
	}
	return compared
}

// Each tick of the actions of testdata/interpolated-actions.def: the sprite,
// offset, scale, angle and blend are the ones of Ikemen GO's functions.
func TestPoseAt_IsWhatIkemenGOShowsAtEachTick(t *testing.T) {
	src, err := os.ReadFile("testdata/interpolated-actions.def")
	if err != nil {
		t.Fatal(err)
	}
	lb, warnings := Parse(string(src))
	if len(warnings) != 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	if got := comparePoses(t, &lb, readIkemenPoses(t, "testdata/interpolated-actions.json")); got != 300 {
		t.Errorf("%d ticks compared, want 300", got)
	}
}

func TestPoseAt_OfASpriteIsTheSpriteAsItIs(t *testing.T) {
	lb := &Lifebar{}

	got, shown := lb.PoseAt(Element{HasSprite: true, Sprite: SpriteRef{Group: 4, Image: 2}}, 12)

	want := Pose{Group: 4, Image: 2, ScaleX: 1, ScaleY: 1, Blend: Blend{Src: 255}}
	if !shown || got != want {
		t.Errorf("pose = %+v %v, want %+v", got, shown, want)
	}
}

func TestPoseAt_ShowsNothingForAnEmptyElement(t *testing.T) {
	lb := &Lifebar{Animations: map[int]air.Animation{1: {}}}
	for name, e := range map[string]Element{
		"no sprite":       {},
		"unknown action":  {HasAnim: true, Anim: 7},
		"action no frame": {HasAnim: true, Anim: 1},
	} {
		if got, shown := lb.PoseAt(e, 0); shown {
			t.Errorf("%s shows %+v", name, got)
		}
	}
}

// The library reads a blend's type (air gives none) and air its alphas: both
// must read the same alphas in a token.
func TestParseBlend_ReadsTheAlphasTheAirPackageReads(t *testing.T) {
	for _, token := range []string{"", "A", "a1", "S", "SA", "AS128D64", "as300d12", "SS17D230", "SAS5", "SASD9", "AS10D", "xA", "z", "AS0D256", "S9", "AB"} {
		src, dst, blended := air.Frame{Blend: air.BlendMode(token)}.Alphas()
		if src+dst == 256 {
			dst = 255 - src
		}
		got := ParseBlend(token)
		if int(got.Src) != src || int(got.Dst) != dst || (got.Trans != TransNone) != blended {
			t.Errorf("%q: %+v, air reads %d, %d, blended %v", token, got, src, dst, blended)
		}
	}
}
