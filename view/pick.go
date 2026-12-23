package view

import "github.com/openkakutou/lifebar"

// picked is a bar with the backgrounds and front its per-value variants pick:
// the bar's own element where it has no variant, so a bar copies nothing it
// does not change. A copy is a picked element, kept in the struct and not
// pointed at by it, so a picked stays on the stack.
type picked struct {
	bar  *lifebar.Bar
	own  [4]lifebar.Element
	made [4]bool
}

// The slots of own: bg0, bg1, bg2 and the front.
const (
	slotBg0 = iota
	slotBg1
	slotBg2
	slotFront
)

func (p *picked) element(slot int, base *lifebar.Element) *lifebar.Element {
	if p.made[slot] {
		return &p.own[slot]
	}
	return base
}

func (p *picked) bg0() *lifebar.Element   { return p.element(slotBg0, &p.bar.Bg0) }
func (p *picked) bg1() *lifebar.Element   { return p.element(slotBg1, &p.bar.Bg1) }
func (p *picked) bg2() *lifebar.Element   { return p.element(slotBg2, &p.bar.Bg2) }
func (p *picked) front() *lifebar.Element { return p.element(slotFront, &p.bar.Front) }

// pick sets slot to what pick chooses among variants, when there are any.
func (p *picked) pick(slot int, base *lifebar.Element, variants []lifebar.Variant, pick func(lifebar.Element, []lifebar.Variant) lifebar.Element) {
	p.made[slot] = len(variants) > 0
	if p.made[slot] {
		p.own[slot] = pick(*base, variants)
	}
}

// atRatio picks b's elements at ratio, the life over the max life.
func (p *picked) atRatio(b *lifebar.Bar, ratio float32) {
	p.bar = b
	at := func(e lifebar.Element, v []lifebar.Variant) lifebar.Element { return lifebar.Pick(e, v, ratio) }
	p.pick(slotBg0, &b.Bg0, b.Bg0Variants, at)
	p.pick(slotBg1, &b.Bg1, b.Bg1Variants, at)
	p.pick(slotBg2, &b.Bg2, b.Bg2Variants, at)
	p.pick(slotFront, &b.Front, b.FrontVariants, at)
}

// atPower picks b's elements at power (of max).
func (p *picked) atPower(b *lifebar.Bar, power, max int) {
	p.bar = b
	at := func(e lifebar.Element, v []lifebar.Variant) lifebar.Element {
		return lifebar.PickPower(e, v, power, max)
	}
	p.pick(slotBg0, &b.Bg0, b.Bg0Variants, at)
	p.pick(slotBg1, &b.Bg1, b.Bg1Variants, at)
	p.pick(slotBg2, &b.Bg2, b.Bg2Variants, at)
	p.pick(slotFront, &b.Front, b.FrontVariants, at)
}
