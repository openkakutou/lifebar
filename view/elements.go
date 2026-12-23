package view

import (
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/lifebar"
)

// addCombos adds each side's combo counter where it has slid to
// (FightScreenCombo.draw, fs.go:2723): its background, the counter (%i the
// hits), the text (%i the hits, %d the damage), the top.
// shortcut: autoalign, the hit-count font variants, %p and the shakes are
// not applied; upgrade with the lifebar's own parameters when a lifebar needs them.
func (v *View) addCombos(st *State, ticks int) {
	s := v.screen()
	for i := range v.lb.Combo {
		co := &v.lb.Combo[i]
		c := &st.Combos[i]
		if !c.Shown {
			continue
		}
		pos := co.Pos
		if co.StartX <= 0 {
			if i == 0 {
				pos[0] += int(c.X)
			} else {
				pos[0] -= int(c.X)
			}
		}
		for layer := range 3 {
			v.beginLayer(layer)
			v.addElement(s, &co.Bg, pos, layer, ticks)
		}
		hits := strconv.Itoa(c.Hits)
		if co.Counter.Font.No >= 0 {
			v.addText(s, &co.Counter, pos, strings.Replace(co.Counter.Text, "%i", hits, 1), ticks)
		}
		if co.Text.Font.No >= 0 {
			text := strings.Replace(co.Text.Text, "%i", hits, 1)
			v.addText(s, &co.Text, pos, strings.Replace(text, "%d", strconv.Itoa(c.Damage), 1), ticks)
		}
		for layer := range 3 {
			v.beginLayer(layer)
			v.addElement(s, &co.Top, pos, layer, ticks)
		}
	}
}

// addFaces adds each slot's portrait (FightScreenFace.draw,
// fs.go:1970-2022): its backgrounds, the face sprite, the KO layer once the
// fighter is out, then the top; a Turns side's teammates before its first.
// shortcut: palfx sharing and darken sharing are not applied.
func (v *View) addFaces(ticks int, faces *Faces) {
	s := v.screen()
	fr := &v.fr
	for layer := range 3 {
		v.beginLayer(layer)
		for side := range fr.sides {
			sf := &fr.sides[side]
			first, last, step := seatOrder(sf.count, sf.layout.Face[side].LeaderOnTop)
			for k := first; k != last; k += step {
				fa := &sf.layout.Face[SlotOf(side, k)]
				if k == 0 {
					v.addTeammateFaces(s, sf, &sf.layout.Face[side].Teammate, layer, ticks, faces)
				}
				seat := &sf.bars[k]
				v.addElement(s, &fa.Bg, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg0, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg1, fa.Pos, layer, ticks)
				v.addElement(s, &fa.Bg2, fa.Pos, layer, ticks)
				v.addFace(s, faces, Portrait(seat.sheet, false), fa.FaceLayout, fa.Pos, layer)
				if seat.health <= 0 {
					v.addElement(s, &fa.Ko, fa.Pos, layer, ticks)
				}
				v.addElement(s, &fa.Top, fa.Pos, layer, ticks)
			}
		}
	}
}

// addFace adds portrait at pos, on layer when its layout says so, unless the
// fighter has no portrait.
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
	v.out.Ops = append(v.out.Ops, Op{Kind: OpFace, Face: portrait, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX})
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
	}
	return &icons.Normal
}

// addWinIcons adds each player's win icons (FightScreenWinIcon.draw,
// fs.go:2313-2357): a bg0 per round it takes to win, then an icon per round
// won, the perfect icon over a perfect one; past useiconupto wins, the
// counter text instead.
func (v *View) addWinIcons(st *State, ticks int) {
	s := v.screen()
	for i := range v.lb.WinIcon {
		wi := &v.lb.WinIcon[i]
		at := func(k int) [2]int {
			return [2]int{wi.Pos[0] + wi.IconOffset[0]*k, wi.Pos[1] + wi.IconOffset[1]*k}
		}
		wins := st.Wins[i]
		for layer := range 3 {
			v.beginLayer(layer)
			for k := range min(wi.UseIconUpTo, st.WinsNeeded[i]) {
				v.addElement(s, &wi.Bg0, at(k), layer, ticks)
			}
			if len(wins) > wi.UseIconUpTo {
				continue
			}
			for k, win := range wins {
				v.addElement(s, winIcon(&wi.Icons, win.Type), at(k), layer, ticks)
				if win.Perfect {
					v.addElement(s, &wi.Icons.Perfect, at(k), layer, ticks)
				}
			}
		}
		if len(wins) > wi.UseIconUpTo && wi.Counter.Font.No >= 0 {
			v.addText(s, &wi.Counter, wi.Pos, strings.Replace(wi.Counter.Text, "%i", strconv.Itoa(len(wins)), 1), ticks)
		}
	}
}

// addCalls adds the round, fight and KO calls showing, at the [Round] pos
// (fs.go:4030-4200).
func (v *View) addCalls(st *State) {
	s := v.screen()
	pos := v.lb.Round.Pos
	for _, shown := range st.Calls {
		if shown.Call == CallNone {
			continue
		}
		a := v.announcement(shown.Call, st)
		for layer := range 3 {
			v.beginLayer(layer)
			v.addElement(s, &a.Element, pos, layer, shown.Elapsed)
		}
		if a.Text.Text != "" {
			v.addText(s, &a.Text, pos, callText(a.Text.Text, st.Round, st.WinnerNames), shown.Elapsed)
		}
	}
}

// announcement is the lifebar's announcement of a call shown, in round
// st.Round and, for a win, of the side st.Winner.
func (v *View) announcement(c Call, st *State) *lifebar.Announcement {
	r := &v.lb.Round
	switch c {
	case CallRound:
		return roundCall(r, st.Round)
	case CallFight:
		return &r.Fight
	case CallWin:
		return &r.Win[min(max(st.Winner, 0), 1)]
	case CallDraw:
		return &r.Draw
	case CallDKO:
		return &r.Dko
	case CallTO:
		return &r.To
	}
	return &r.Ko
}

// roundCall is the round call of round roundNo: its own when the lifebar
// draws one, else round.default.
func roundCall(r *lifebar.Round, roundNo int) *lifebar.Announcement {
	if roundNo >= 1 && roundNo <= len(r.Round) && drawable(&r.Round[roundNo-1]) {
		return &r.Round[roundNo-1]
	}
	return &r.RoundDefault
}

// drawable reports a call with something to show.
func drawable(c *lifebar.Announcement) bool {
	return c.Element.HasAnim || c.Element.HasSprite || c.Text.Text != ""
}

// callText is a call's text, %i standing for the round number and each %s
// for the next name of the winning team, "" when it has no more.
func callText(text string, roundNo int, names []string) string {
	text = strings.ReplaceAll(text, "%i", strconv.Itoa(roundNo))
	for _, name := range names {
		text = strings.Replace(text, "%s", name, 1)
	}
	return strings.ReplaceAll(text, "%s", "")
}
