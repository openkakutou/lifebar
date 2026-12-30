package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

// addCombos adds each side's combo counter where it has slid to
// (FightScreenCombo.draw, fightscreen.go:2735-2830): the background, the text
// as an animation or sprite, the text (several lines, %i the hits, %d the
// damage, %p its percentage), the counter (%i the hits), the top, each on its
// layer. The counter and the text are the variants the hits reach and shake
// for the ticks after the hits changed; with autoalign the first team's text
// and background move right by the width of its counter, and the second team's
// counter left by the width of its text.
func (v *View) addCombos(st *State, ticks int) {
	s := v.screen()
	for i := range v.lb.Combo {
		if st.Combos[i].Shown && !v.fr.sides[i].hides(PartCombo) {
			v.addCombo(s, &v.lb.Combo[i], &st.Combos[i], i, ticks)
		}
	}
}

func (v *View) addCombo(s lifebar.Screen, co *lifebar.Combo, c *Combo, side, ticks int) {
	fnt := float32(1)
	if v.lb.DoubleRes {
		fnt = 0.5
	}
	counter := lifebar.PickTextPoints(co.Counter, co.CounterVariants, c.Hits)
	text := lifebar.PickTextPoints(co.Text, co.TextVariants, c.Hits)
	anim := lifebar.PickPoints(co.TextAnim, co.TextAnimVariants, c.Hits)
	counterText := strings.Replace(counter.Text, "%i", strconv.Itoa(c.Hits), 1)
	lines := comboLines(text.Text, co, c)

	// x is where the block is, from pos.
	x := float32(0)
	if co.StartX <= 0 {
		x = float32(c.X)
		if side == 1 {
			x = -x
		}
	}
	counterWidth := v.textWidth(&counter, counterText, fnt)
	if side == 0 && co.AutoAlign {
		x += counterWidth
	}
	counterShift := float32(0)
	if side == 0 && co.AutoAlign {
		counterShift = counterWidth
	}
	lineHeight, blockWidth := v.textBlock(&text, lines, fnt)
	if side == 1 && co.AutoAlign {
		counterShift = blockWidth
	}
	age := ticks
	if c.Changed > 0 {
		age = c.Changed
	}

	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		v.beginOwner(SectionCombo, side)
		bg := co.Bg
		bg.Layout.Offset[0] += x
		v.addElement(s, &bg, co.Pos, layer, ticks)
		textAnim := shakenElement(anim, co.TextShake, c.Changed)
		textAnim.Layout.Offset[0] += x
		v.addElement(s, &textAnim, co.Pos, layer, ticks)
		if text.Font.No >= 0 && text.Layout.LayerNo == layer {
			_, _, scale := co.TextShake.At(c.Changed)
			for k, line := range lines {
				shaken := shakenText(text, co.TextShake, c.Changed)
				shaken.Layout.Offset[0] += x
				shaken.Layout.Offset[1] += float32(k) * lineHeight * float32(scale)
				v.addText(s, &shaken, co.Pos, line, age)
			}
		}
		if counter.Font.No >= 0 && counter.Layout.LayerNo == layer {
			shaken := shakenText(counter, co.CounterShake, c.Changed)
			shaken.Layout.Offset[0] += x - counterShift
			v.addText(s, &shaken, co.Pos, counterText, age)
		}
		top := co.Top
		top.Layout.Offset[0] += x
		v.addElement(s, &top, co.Pos, layer, ticks)
	}
}

// shakenText is t moved and scaled by shake age ticks after the hits changed:
// Ikemen GO prints it at (position + shake) / scale with its drawing scale
// times the shake's, so its own offset is scaled with it and the shake's offset
// is not (FightScreenCombo.draw, fightscreen.go:2797-2819).
func shakenText(t lifebar.Text, shake lifebar.Shake, age int) lifebar.Text {
	dx, dy, scale := shake.At(age)
	t.Layout.Offset, t.Layout.Scale = shakenLayout(t.Layout, dx, dy, scale)
	return t
}

// shakenElement is shakenText for an element.
func shakenElement(e lifebar.Element, shake lifebar.Shake, age int) lifebar.Element {
	dx, dy, scale := shake.At(age)
	e.Layout.Offset, e.Layout.Scale = shakenLayout(e.Layout, dx, dy, scale)
	return e
}

func shakenLayout(l lifebar.Layout, dx, dy, scale float64) (offset, size [2]float32) {
	factor := float32(scale)
	offset = [2]float32{l.Offset[0]*factor + float32(dx), l.Offset[1]*factor + float32(dy)}
	size = [2]float32{l.Scale[0] * factor, l.Scale[1] * factor}
	return offset, size
}

// comboLines is the combo text with %i, %d and %p replaced, split at each \n
// written in the file.
func comboLines(template string, co *lifebar.Combo, c *Combo) []string {
	if template == "" {
		return nil
	}
	text := strings.Replace(template, "%i", strconv.Itoa(c.Hits), 1)
	text = strings.Replace(text, "%d", strconv.Itoa(c.Damage), 1)
	if strings.Contains(template, "%p") {
		text = strings.Replace(text, "%p", comboPercent(co, c.Percent), 1)
	}
	return strings.Split(text, `\n`)
}

// comboPercent is the percentage cut, not rounded, to the decimal places of the
// section and written with its separator (fightscreen.go:2775-2788).
func comboPercent(co *lifebar.Combo, percent float64) string {
	places := max(co.DecimalPlaces, 0)
	scale := math.Pow10(places)
	cut := math.Floor(float64(float32(percent))*scale) / scale
	written := strconv.FormatFloat(cut, 'f', places, 64)
	whole, fraction, found := strings.Cut(written, ".")
	if places > 0 && found {
		return whole + co.DecimalSeparator + fraction
	}
	return whole
}

// textWidth is the width in lifebar units of text printed as t, 0 when its
// font is not loaded (Fnt.TextWidth times the layout's and the font's scale).
func (v *View) textWidth(t *lifebar.Text, text string, fnt float32) float32 {
	f := v.fonts[t.Font.No]
	if f == nil {
		return 0
	}
	return float32(f.width(text, t.Font.Bank)) * t.Layout.Scale[0] * fnt
}

// textBlock is the height of a line of t and the width of its widest line.
func (v *View) textBlock(t *lifebar.Text, lines []string, fnt float32) (lineHeight, width float32) {
	f := v.fonts[t.Font.No]
	if f == nil {
		return 0, 0
	}
	lineHeight = float32(f.size[1]+f.spacing[1]) * t.Layout.Scale[1] * fnt
	for _, line := range lines {
		width = max(width, v.textWidth(t, line, fnt))
	}
	return lineHeight, width
}

// addFaces adds each slot's portrait (FightScreenFace.draw,
// fs.go:1970-2022): its backgrounds, the face sprite, the KO layer once the
// fighter is out, then the top; a Turns side's teammates before its first.
// shortcut: palfx sharing and darken sharing are not applied.
func (v *View) addFaces(ticks int, faces *Faces) {
	s := v.screen()
	fr := &v.fr
	for layer := FirstLayer; layer <= LastLayer; layer++ {
		v.beginLayer(layer)
		for side := range fr.sides {
			sf := &fr.sides[side]
			first, last, step := seatOrder(sf.count, sf.layout.Face[side].LeaderOnTop)
			for k := first; k != last; k += step {
				if sf.bars[k].hidden.has(PartFace) {
					continue
				}
				fa := &sf.layout.Face[SlotOf(side, k)]
				v.beginOwner(SectionFace, side)
				if k == 0 {
					v.addTeammateFaces(s, sf, &sf.layout.Face[side].Teammate, layer, ticks, faces)
				}
				seat := &sf.bars[k]
				v.beginOwner(SectionFace, side)
				v.addElement(s, &fa.Bg, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg0, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg1, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg2, fa.Pos, layer, ticks)
				portrait := Portrait(seat.sheet, false)
				v.addFace(s, faces, portrait, fa.FaceLayout, fa.Pos, layer)
				// The KO layer is over a portrait: none without one (v1.0.0, fightscreen.go:1864-1905).
				hasFace := faces[portrait].Size != [2]int{}
				if hasFace && seat.health <= 0 {
					v.addElement(s, &fa.Ko, fa.Pos, layer, ticks)
				}
				v.addElement(s, &fa.Top, fa.Pos, layer, ticks)
			}
		}
	}
}

// addFace adds portrait at pos, on layer when its layout says so, unless the
// fighter has no portrait, cut to its layout's window when it has one.
func (v *View) addFace(s lifebar.Screen, faces *Faces, portrait int, lay lifebar.Layout, pos [2]int, layer int) {
	face := faces[portrait]
	if face.Size == [2]int{} || lay.LayerNo != layer {
		return
	}
	// Ikemen GO draws the face at its layout scale times the character's
	// portraitscale times the lifebar's portrait scale, not times the lifebar
	// scale that Place applies (DrawFaceSprite, common.go:1440).
	scl := float64(1)
	if face.Scl != 0 {
		scl = face.Scl
	}
	factor := float32(scl * s.PortraitScale / s.Scale)
	lay.Scale[0] *= factor
	lay.Scale[1] *= factor
	p := s.Place(lifebar.Element{HasSprite: true, Layout: lay}, air.Frame{}, lifebar.SpriteBox{Axis: face.Axis, Size: face.Size}, pos)
	if lay.HasWindow {
		v.addClip(s.Window(lay.Window))
	}
	v.out.Ops = append(v.out.Ops, Op{Kind: OpFace, Face: portrait, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX})
	if lay.HasWindow {
		v.out.Ops = append(v.out.Ops, Op{Kind: OpNoClip})
	}
}

// addTeammateFaces adds a Turns side's waiting members (FightScreenFace.
// drawTeammates, fs.go:2024-2100): background, face, top, then the KO layer
// over a member that left.
func (v *View) addTeammateFaces(s lifebar.Screen, sf *sideFrame, t *lifebar.FaceTeammate, layer, ticks int, faces *Faces) {
	mates, count := sf.teammates(t.KoHide, t.Pos, t.Spacing)
	for _, mate := range mates[:count] {
		v.addElement(s, &t.Bg, mate.pos, layer, ticks)
		v.addElement(s, &t.Bg0, mate.pos, layer, ticks)
		v.addElement(s, &t.Bg1, mate.pos, layer, ticks)
		v.addElement(s, &t.Bg2, mate.pos, layer, ticks)
		v.addFace(s, faces, Portrait(sf.members[mate.member].sheet, true), t.FaceLayout, mate.pos, layer)
		v.addElement(s, &t.Top, mate.pos, layer, ticks)
		if mate.ko {
			v.addElement(s, &t.Ko, mate.pos, layer, ticks)
		}
	}
}

// winIcon is the icon of a win type.
func winIcon(icons *lifebar.WinIcons, t WinType) *lifebar.Element {
	switch t {
	case WinSpecial:
		return &icons.Special
	case WinHyper:
		return &icons.Hyper
	case WinCheese:
		return &icons.Cheese
	case WinTime:
		return &icons.Time
	case WinThrow:
		return &icons.Throw
	case WinSuicide:
		return &icons.Suicide
	case WinTeammate:
		return &icons.Teammate
	}
	return &icons.Normal
}

// addWinIcons adds each player's win icons (FightScreenWinIcon.draw,
// fs.go:2313-2386): a bg0 per round it takes to win, then an icon per round
// won, the perfect or clutch icon over it, then a top per round it takes to
// win; past useiconupto wins, the counter text instead of the icons.
// shortcut: an animated icon plays from the start of the lifebar's clock, not
// from the win it is for: no lifebar of the collection has one.
func (v *View) addWinIcons(st *State, ticks int) {
	s := v.screen()
	for i := range v.lb.WinIcon {
		if v.fr.sides[i].hides(PartWinIcons) {
			continue
		}
		wi := &v.lb.WinIcon[i]
		at := func(k int) [2]int {
			return [2]int{wi.Pos[0] + wi.IconOffset[0]*k, wi.Pos[1] + wi.IconOffset[1]*k}
		}
		wins := st.Wins[i]
		counted := len(wins) > wi.UseIconUpTo
		places := min(wi.UseIconUpTo, st.WinsNeeded[i])
		for layer := FirstLayer; layer <= LastLayer; layer++ {
			v.beginLayer(layer)
			v.beginOwner(SectionWinIcon, i)
			for k := range places {
				v.addElement(s, &wi.Bg0, at(k), layer, ticks)
			}
			if counted && wi.Counter.Font.No >= 0 && wi.Counter.Layout.LayerNo == layer {
				v.addText(s, &wi.Counter, wi.Pos, strings.Replace(wi.Counter.Text, "%i", strconv.Itoa(len(wins)), 1), ticks)
			}
			if !counted {
				for k, win := range wins {
					v.addWinIcon(s, &wi.Icons, win, at(k), layer, ticks)
				}
			}
			for k := range places {
				v.addElement(s, &wi.Top, at(k), layer, ticks)
			}
		}
	}
}

// addWinIcon adds the icon of a win, and over it the one of a perfect or clutch
// win.
func (v *View) addWinIcon(s lifebar.Screen, icons *lifebar.WinIcons, win Win, pos [2]int, layer, ticks int) {
	v.addElement(s, winIcon(icons, win.Type), pos, layer, ticks)
	if win.Perfect {
		v.addElement(s, &icons.Perfect, pos, layer, ticks)
		return
	}
	if win.Clutch {
		v.addElement(s, &icons.Clutch, pos, layer, ticks)
	}
}

// addModeSections adds the sections that show in the game mode of the state, in
// Ikemen GO's order (fightscreen.go:5909-5941): [Timer], each side's [Score],
// [Match], each side's [AILevel], each side's [WinCount]. Each is a background,
// a text with its value in place of its % codes, and a top, drawn when the
// section lists the mode as enabled and its font is set.
func (v *View) addModeSections(st *State, ticks int) {
	if st.Mode == "" {
		return
	}
	s := v.screen()
	if showsIn(&v.lb.Timer, st.Mode) {
		v.addModeText(s, SectionTimer, SharedSide, &v.lb.Timer, timerText(&v.lb.Timer, st.ElapsedTicks), ticks)
	}
	for side := range v.lb.Score {
		sc := &v.lb.Score[side]
		total := st.Scores[side]
		if !showsIn(sc, st.Mode) || (total == 0 && sc.IntegerPad == 0) {
			continue
		}
		v.addModeText(s, SectionScore, side, sc, scoreText(sc, total), ticks)
	}
	if showsIn(&v.lb.Match, st.Mode) {
		v.addModeText(s, SectionMatch, SharedSide, &v.lb.Match, strings.Replace(v.lb.Match.Text.Text, "%s", strconv.Itoa(st.MatchNo), 1), ticks)
	}
	for side := range v.lb.AILevel {
		ai := &v.lb.AILevel[side]
		level := st.AILevels[side]
		if level <= 0 || !showsIn(ai, st.Mode) {
			continue
		}
		v.addModeText(s, SectionAILevel, side, ai, aiLevelText(ai, level), ticks)
	}
	for side := range v.lb.WinCount {
		wc := &v.lb.WinCount[side]
		if !showsIn(wc, st.Mode) {
			continue
		}
		v.addModeText(s, SectionWinCount, side, wc, strings.Replace(wc.Text.Text, "%s", strconv.Itoa(st.WinCounts[side]), 1), ticks)
	}
}

// showsIn tells whether a mode section is drawn in the game mode; its text is worked out only then, as that allocates.
func showsIn(m *lifebar.ModeText, mode string) bool {
	return m.Enabled[mode] && m.Text.Font.No >= 0
}

// addModeText adds one mode section's background, text and top.
func (v *View) addModeText(s lifebar.Screen, section Section, side int, m *lifebar.ModeText, text string, ticks int) {
	v.beginOwner(section, side)
	v.addElement(s, &m.Bg, m.Pos, m.Bg.Layout.LayerNo, ticks)
	v.addText(s, &m.Text, m.Pos, text, ticks)
	v.addElement(s, &m.Top, m.Pos, m.Top.Layout.LayerNo, ticks)
}

// timerText is FightScreenTimer.draw's text (fightscreen.go:4386): %m, %s and %x
// are the minutes, seconds and hundredths of the time so far, two digits at least,
// worked out in floating point as Ikemen GO does.
func timerText(m *lifebar.ModeText, ticks int) string {
	totalSec := float64(ticks) / 60
	h := math.Floor(totalSec / 3600)
	min := math.Floor((totalSec/3600 - h) * 60)
	sec := math.Floor(((totalSec/3600-h)*60 - min) * 60)
	hundredths := math.Floor((((totalSec/3600-h)*60-min)*60 - sec) * 100)
	two := func(f float64) string {
		text := fmt.Sprintf("%.0f", f)
		if len(text) < 2 {
			text = "0" + text
		}
		return text
	}
	text := strings.Replace(m.Text.Text, "%m", two(min), 1)
	text = strings.Replace(text, "%s", two(sec), 1)
	return strings.Replace(text, "%x", two(hundredths), 1)
}

// scoreText is FightScreenScore.draw's text (fightscreen.go:4473): the score
// kept between the range's ends, its integer part padded with zeros and cut in
// threes by the separator, the decimals cut to their places.
func scoreText(m *lifebar.ModeText, total float32) string {
	if total > m.Max {
		total = m.Max
	} else if total < m.Min {
		total = m.Min
	}
	whole, decimals, _ := strings.Cut(fmt.Sprintf("%f", total), ".")
	for i := m.IntegerPad - len(whole); i > 0; i-- {
		whole = "0" + whole
	}
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + m.IntegerSeparator + whole[i:]
	}
	if m.DecimalPlaces < len(decimals) {
		decimals = decimals[:max(m.DecimalPlaces, 0)]
	}
	separator := ""
	if m.DecimalPlaces > 0 {
		separator = m.DecimalSeparator
	}
	return strings.Replace(m.Text.Text, "%s", whole+separator+decimals, 1)
}

// aiLevelText is FightScreenAiLevel.draw's text (fightscreen.go:4624): %s the
// level with its decimal places, %p its share of the top level 8, in percent.
func aiLevelText(m *lifebar.ModeText, level float32) string {
	whole, decimals, _ := strings.Cut(fmt.Sprintf("%f", level), ".")
	if m.DecimalPlaces < len(decimals) {
		decimals = decimals[:max(m.DecimalPlaces, 0)]
	}
	separator := ""
	if m.DecimalPlaces > 0 {
		separator = m.DecimalSeparator
	}
	text := strings.Replace(m.Text.Text, "%s", whole+separator+decimals, 1)
	return strings.Replace(text, "%p", fmt.Sprintf("%.0f", level/8*100), 1)
}

// addFades adds [Round]'s fade in or fade out over everything drawn, the fade
// out first when both run (FightScreenRound.drawFade, fightscreen.go:4292). An
// action that exists replaces the colour and sets the fade's length
// (Fade.init, rect.go:78); a negative time is none.
func (v *View) addFades(st *State) {
	r := &v.lb.Round
	if st.FadeOutTicks >= 0 && v.addFade(&r.FadeOut, st.FadeOutTicks, false) {
		return
	}
	if st.RoundTicks >= 0 {
		v.addFade(&r.FadeIn, st.RoundTicks, true)
	}
}

// addFade adds the fade at elapsed ticks and reports whether it is running.
func (v *View) addFade(f *lifebar.Fade, elapsed int, fadeIn bool) bool {
	if f.HasAnim {
		length := 0
		for _, frame := range v.lb.Animations[f.Anim].Frames {
			if frame.Time > 0 {
				length += frame.Time
			}
		}
		if length > 0 {
			if elapsed >= length {
				return false
			}
			v.beginLayer(LastLayer)
			v.beginOwner(SectionRound, SharedSide)
			v.addElement(v.screen(), &lifebar.Element{HasAnim: true, Anim: f.Anim}, [2]int{}, LastLayer, elapsed)
			return true
		}
	}
	if f.Time <= 0 || elapsed > f.Time {
		return false
	}
	alpha := 255 * elapsed / f.Time
	if fadeIn {
		alpha = int(math.Floor(255 - 255*float64(elapsed-1)/float64(f.Time)))
	}
	v.beginLayer(LastLayer)
	v.beginOwner(SectionRound, SharedSide)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpFill, W: 320, H: 240, Color: f.Col, Alpha: min(max(alpha, 0), 255)})
	return true
}
