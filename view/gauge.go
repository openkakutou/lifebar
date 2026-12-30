package view

import (
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/lifebar"
)

// What a fighter's guard and stun points and red life add to the bars, as
// Ikemen GO draws them (GuardBar.draw, StunBar.draw, LifeBar.draw,
// fightscreen.go:1419-1530, 1692-1800, 700-800).
// shortcut: the trailing fill of a guard or stun bar follows its front fill at
// once, as a power bar's does here.

// redFill is a life bar's red life: the life it could win back, shown behind
// the front fill.
type redFill struct {
	on                       bool
	life                     *lifebar.PlayerLife
	health, redLife, lifeMax int
}

// layer is the layer the red life is drawn on, -1 when there is none.
func (r redFill) layer() int {
	if !r.on {
		return -1
	}
	return r.life.Red.Layout.LayerNo
}

// fraction is the red life over the max life, as Ikemen GO computes it (not
// clamped).
func (r redFill) fraction() float32 {
	if r.lifeMax <= 0 {
		return 0
	}
	return float32(r.redLife) / float32(r.lifeMax)
}

// addRed adds the red life element, clipped to what lies between the front
// fill and the red life, then its value text.
func (v *View) addRed(s lifebar.Screen, b *picked, f fills, layer, ticks int) {
	points := f.red.redLife - f.red.health
	red := lifebar.PickPoints(f.red.life.Red, f.red.life.RedVariants, points)
	fraction := f.red.fraction()
	_, clip := b.bar.Clips(s, f.top, fraction)
	if f.scale {
		clip, _ = b.bar.Clips(s, 1, 1)
		red = scaledAlong(b.bar, &red, fraction)
	}
	v.addClip(clip)
	v.addElement(s, &red, b.bar.Pos, layer, ticks)
	if f.red.life.RedValue.Font.No < 0 {
		return
	}
	value := lifebar.PickTextPoints(f.red.life.RedValue, f.red.life.RedValueVariants, points)
	if value.Layout.LayerNo != layer {
		return
	}
	text := strings.Replace(value.Text, "%d", strconv.Itoa(f.red.redLife), 1)
	text = strings.Replace(text, "%p", strconv.Itoa(int(math.Round(float64(fraction)*100))), 1)
	v.addText(s, &value, b.bar.Pos, text, ticks)
}

// gaugeKind picks the guard or the stun bars of a layout and a fighter's
// reading.
type gaugeKind int

const (
	guardBars gaugeKind = iota
	stunBars
)

func (k gaugeKind) bars(l lifebar.TeamLayout) []lifebar.GaugeBar {
	if k == guardBars {
		return l.Guard
	}
	return l.Stun
}

// section is the section of the bars of k.
func (k gaugeKind) section() Section {
	if k == guardBars {
		return SectionGuard
	}
	return SectionStun
}

// part is the part a fighter hides them with.
func (k gaugeKind) part() Parts {
	if k == guardBars {
		return PartGuard
	}
	return PartStun
}

func (k gaugeKind) reading(s seat) Gauge {
	if k == guardBars {
		return s.guard
	}
	return s.stun
}

// addGaugeBars adds side's guard or stun bars, one for each fighter that has
// the points: backgrounds, fills, value text, warning and top.
func (v *View) addGaugeBars(s lifebar.Screen, fr *frame, side, layer, ticks int, kind gaugeKind) {
	sf := &fr.sides[side]
	bars := kind.bars(sf.layout)
	first, last, step := seatOrder(sf.count, bars[side].LeaderOnTop)
	for k := first; k != last; k += step {
		reading := kind.reading(sf.bars[k])
		if !reading.On || sf.bars[k].hidden.has(kind.part()) {
			continue
		}
		g := &bars[SlotOf(side, k)]
		v.beginOwner(kind.section(), side)
		points := gaugeFraction(g, reading)
		var bar picked
		bar.atRatio(&g.Bar, points)
		v.addBarBody(s, &bar, layer, ticks, fills{top: points, mid: points, scale: g.ScaleFill, shift: &g.Shift, shiftFill: points})
		v.addGaugeValue(s, g, reading, points, layer, ticks)
		upper := float32(g.WarnRange[0]) / 100
		lower := float32(g.WarnRange[1]) / 100
		if points <= upper && points >= lower {
			v.addElement(s, &g.Warn, g.Pos, layer, ticks)
		}
		v.addElement(s, &g.Top, g.Pos, layer, ticks)
	}
}

// gaugeFraction is how full a guard or stun bar is, in float32 as Ikemen GO
// computes it, inverted with invertfill; 0 without a max.
func gaugeFraction(g *lifebar.GaugeBar, r Gauge) float32 {
	if r.Max <= 0 {
		return 0
	}
	points := float32(r.Points) / float32(r.Max)
	if g.InvertFill {
		return 1 - points
	}
	return points
}

// addGaugeValue adds a gauge's value text, %d the points and %p the percentage.
func (v *View) addGaugeValue(s lifebar.Screen, g *lifebar.GaugeBar, r Gauge, points float32, layer, ticks int) {
	if g.Value.Font.No < 0 {
		return
	}
	value := lifebar.PickText(g.Value, g.ValueVariants, points)
	if value.Layout.LayerNo != layer {
		return
	}
	text := strings.Replace(value.Text, "%d", strconv.Itoa(r.Points), 1)
	text = strings.Replace(text, "%p", strconv.Itoa(int(math.Round(float64(points)*100))), 1)
	v.addText(s, &value, g.Pos, text, ticks)
}
