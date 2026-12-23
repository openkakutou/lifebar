package view

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"
)

// messageCase is a set of pictures of the real Ikemen GO showing messages, to
// paint the same lifebar's messages against: the folder of the lifebar's
// fight.def, the pictures of the fight with the lifebar and of the same fight
// with a lifebar that draws nothing (printf patterns of the tick, in the
// 1280x720 capture), the ticks to compare, the zone of the 960x720 picture
// they are compared in (x, y, width, height), the messages the program was
// given, and the shifts to add to their start ticks (the host reports the
// ticks of its own clock; the shift that fits is reported).
type messageCase struct {
	Name     string       `json:"name"`
	Dir      string       `json:"dir"`
	Def      string       `json:"def"`
	Real     string       `json:"real"`
	Empty    string       `json:"empty"`
	Ticks    []int        `json:"ticks"`
	Zone     [4]int       `json:"zone"`
	Messages [2][]Message `json:"messages"`
	Shifts   []int        `json:"shifts"`
	Out      string       `json:"out"`
}

// TestCapture_MessagesAgainstTheRealProgram paints the messages of each case
// with the reference painter over the real program's picture of the fight
// without a lifebar, and reports how many pixels of the zone equal the real
// program's picture with the lifebar. It runs only when LIFEBAR_MESSAGE_CAPTURES
// names a JSON list of cases: the pictures are not in the repository.
func TestCapture_MessagesAgainstTheRealProgram(t *testing.T) {
	list := os.Getenv("LIFEBAR_MESSAGE_CAPTURES")
	if list == "" {
		t.Skip("LIFEBAR_MESSAGE_CAPTURES is not set")
	}
	data, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	var cases []messageCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) { runMessageCapture(t, c) })
	}
}

func runMessageCapture(t *testing.T, c messageCase) {
	def := c.Def
	if def == "" {
		def = "fight.def"
	}
	fsys := os.DirFS(c.Dir)
	v, _, err := Open(fsys, def)
	if err != nil {
		t.Fatal(err)
	}
	src := captureSource(v, fsys, nil)
	zone := image.Rect(c.Zone[0], c.Zone[1], c.Zone[0]+c.Zone[2], c.Zone[1]+c.Zone[3])
	shifts := c.Shifts
	if len(shifts) == 0 {
		shifts = []int{0}
	}
	// The 4:3 picture is the 960x720 in the middle of the 1280x720 capture.
	crop := func(img image.Image) image.Image { return cropZone(img, image.Rect(160, 0, 160+Width*3, Height*3)) }
	reals := map[int]image.Image{}
	empties := map[int]image.Image{}
	for _, tick := range c.Ticks {
		reals[tick] = crop(readPNG(t, fmt.Sprintf(c.Real, tick)))
		empties[tick] = crop(readPNG(t, fmt.Sprintf(c.Empty, tick)))
	}
	// paint is the picture of the list at tick with the messages started shift later.
	paint := func(tick, shift int) *image.RGBA {
		st := &State{Seconds: NoTimeLimit, Round: 1}
		for side := range st.Messages {
			for _, m := range c.Messages[side] {
				m.Start += shift
				st.Messages[side] = append(st.Messages[side], m)
			}
		}
		var l List
		v.Reset()
		v.Draw(&l, st, tick)
		p := newPainter(3, src)
		draw(p.img, empties[tick])
		p.paint(&l)
		return p.img
	}
	// What a shift is judged on is the pixels the messages change: those where
	// the real picture differs from the one without a lifebar, and those where
	// the painted one does.
	best, bestShift := -1.0, 0
	for _, shift := range shifts {
		same, total := 0, 0
		for _, tick := range c.Ticks {
			s, n := changedPixels(paint(tick, shift), reals[tick], empties[tick], zone)
			same, total = same+s, total+n
		}
		changed := float64(same) / float64(max(total, 1))
		t.Logf("%s shift %+d: %.2f%% of the %d pixels the messages change equal over %d ticks", c.Name, shift, 100*changed, total, len(c.Ticks))
		if changed > best {
			best, bestShift = changed, shift
		}
	}
	t.Logf("RESULT %s: best shift %+d, %.2f%% of the changed pixels", c.Name, bestShift, 100*best)
	totalSame, totalNear, totalAll := 0, 0, 0
	for _, tick := range c.Ticks {
		mine := paint(tick, bestShift)
		same := share(mine, reals[tick], zone, nil)
		without := share(empties[tick], reals[tick], zone, nil)
		s, nb, n := changedPixelsNear(mine, reals[tick], empties[tick], zone)
		t.Logf("RESULT %s tick %d: %.2f%% of the zone equal (the picture without the lifebar: %.2f%%), %d of %d changed pixels equal, %d within a pixel", c.Name, tick, 100*same, 100*without, s, n, nb)
		totalSame, totalNear, totalAll = totalSame+s, totalNear+nb, totalAll+n
		if c.Out != "" {
			h := zone.Dy()
			side := image.NewRGBA(image.Rect(0, 0, zone.Dx(), h*3+8))
			draw(side, cropZone(mine, zone))
			offsetDraw(side, cropZone(reals[tick], zone), h+4)
			offsetDraw(side, cropZone(empties[tick], zone), 2*h+8)
			writePNG(t, filepath.Join(c.Out, fmt.Sprintf("%s-%d.png", c.Name, tick)), side)
		}
	}
	t.Logf("RESULT %s: %.2f%% of %d changed pixels equal, %.2f%% within a pixel", c.Name, 100*float64(totalSame)/float64(max(totalAll, 1)), totalAll, 100*float64(totalNear)/float64(max(totalAll, 1)))
}

// changedPixels counts the pixels of zone where the real picture or the
// painted one differs from the picture without the lifebar, and among them
// those where the painted one is within 8/255 of the real one.
func changedPixels(mine, real, empty image.Image, zone image.Rectangle) (same, total int) {
	same, _, total = changedPixelsNear(mine, real, empty, zone)
	return same, total
}

// changedPixelsNear is changedPixels that also counts, as nearby, those
// changed pixels where the painted one is within 8/255 of the real one or of
// one of its eight neighbours: what is left of a sprite's edge, where a pixel
// of the real picture takes the next texel of the sprite.
func changedPixelsNear(mine, real, empty image.Image, zone image.Rectangle) (same, nearby, total int) {
	for y := zone.Min.Y; y < zone.Max.Y; y++ {
		for x := zone.Min.X; x < zone.Max.X; x++ {
			mr, mg, mb, _ := mine.At(x, y).RGBA()
			rr, rg, rb, _ := real.At(x, y).RGBA()
			er, eg, eb, _ := empty.At(x, y).RGBA()
			mineMoved := !(near(mr, er) && near(mg, eg) && near(mb, eb))
			realMoved := !(near(rr, er) && near(rg, eg) && near(rb, eb))
			if !mineMoved && !realMoved {
				continue
			}
			total++
			if near(mr, rr) && near(mg, rg) && near(mb, rb) {
				same++
				nearby++
				continue
			}
			if equalNearby(mr, mg, mb, real, x, y) {
				nearby++
			}
		}
	}
	return same, nearby, total
}

// equalNearby reports a pixel of real around x, y within 8/255 of r, g, b.
func equalNearby(r, g, b uint32, real image.Image, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			rr, rg, rb, _ := real.At(x+dx, y+dy).RGBA()
			if near(r, rr) && near(g, rg) && near(b, rb) {
				return true
			}
		}
	}
	return false
}
