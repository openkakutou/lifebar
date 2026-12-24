package lifebar

import (
	"slices"
	"strconv"
	"strings"
)

// The team sections and the guard and stun bars, as Ikemen GO's
// loadFightScreen reads them (src/fightscreen.go @ 54d4148a, :4810-5498).

// teamLayout is one team layout: its section prefix (the header's name, up
// to and including the space) and its number of player slots
// (fightscreen.go:4826-4842).
type teamLayout struct {
	prefix string
	slots  int
	field  func(lb *Lifebar) *TeamLayout
}

var teamLayouts = []teamLayout{
	{"simul ", 8, func(lb *Lifebar) *TeamLayout { return &lb.Simul }},
	{"turns ", 2, func(lb *Lifebar) *TeamLayout { return &lb.Turns }},
	{"tag ", 8, func(lb *Lifebar) *TeamLayout { return &lb.Tag }},
	{"simul_3p ", 6, func(lb *Lifebar) *TeamLayout { return &lb.Simul3P }},
	{"simul_4p ", 8, func(lb *Lifebar) *TeamLayout { return &lb.Simul4P }},
	{"tag_3p ", 6, func(lb *Lifebar) *TeamLayout { return &lb.Tag3P }},
	{"tag_4p ", 8, func(lb *Lifebar) *TeamLayout { return &lb.Tag4P }},
}

// teamKinds are the elements a team section holds, by the start of the
// header's subname that selects them (fightscreen.go:5096-5320).
var teamKinds = []string{"lifebar", "powerbar", "guardbar", "stunbar", "face", "name"}

func layoutByPrefix(prefix string) (teamLayout, bool) {
	for _, l := range teamLayouts {
		if l.prefix == prefix {
			return l, true
		}
	}
	return teamLayout{}, false
}

// teamKind is the kind a team section's subname selects: the first of
// teamKinds it starts with, lowercased, so "[Simul Lifebars]" is a life bar
// section. ok is false for a subname that selects none.
func teamKind(subname string) (kind string, ok bool) {
	subname = strings.ToLower(subname)
	for _, kind := range teamKinds {
		if strings.HasPrefix(subname, kind) {
			return kind, true
		}
	}
	return "", false
}

// readTeamSection fills every slot of kind in t from s.
func (r reader) readTeamSection(t *TeamLayout, slots int, kind string, s iniSection) {
	for i := range slots {
		k, pre := s.forPlayer("p", i+1), playerPrefix(i)
		switch kind {
		case "lifebar":
			t.Life = append(t.Life, r.playerLife(k, pre))
		case "powerbar":
			t.Power = append(t.Power, r.powerBar(k, pre))
		case "guardbar":
			t.Guard = append(t.Guard, r.gaugeBar(k, pre))
		case "stunbar":
			t.Stun = append(t.Stun, r.gaugeBar(k, pre))
		case "face":
			t.Face = append(t.Face, r.face(k, pre))
		case "name":
			t.Name = append(t.Name, r.name(k, pre))
		}
	}
}

// gaugeBar is readGuardBar and readStunBar (fightscreen.go:1302, :1577).
func (r reader) gaugeBar(k iniKeys, pre string) GaugeBar {
	g := GaugeBar{
		Bar:   withVariants(r.bar(k, pre), k, pre, r.floatVariants),
		Shift: r.element(k, pre+"shift.", 0),
		Warn:  r.element(k, pre+"warn.", 0),
		Value: text(k, pre+"value.", "%d", 0, 0),
	}
	g.ValueVariants = textVariants(k, pre, "value", "%d")
	k.ints(pre+"warn.range", &g.WarnRange[0], &g.WarnRange[1])
	k.flag(pre+"invertfill", &g.InvertFill)
	k.flag(pre+"scalefill", &g.ScaleFill)
	return g
}

// textVariants reads the per-value texts pre+name+N.* as readMultipleFSText
// does (fightscreen.go:399-415), in rising order: the value is the last digit
// run of the key, the first key found per value wins, and the text is read
// from pre+name+value+".": p1.value050.* is keyed 50 and read from
// p1.value50.. A variant 0 is the one shown below every other, in place of
// the base text.
func textVariants(k iniKeys, pre, name, fallback string) []TextVariant {
	return textVariantsAt(k, pre, name, fallback, 0, 0)
}

// textVariantsAt is textVariants for texts on layer layerNo with align by default.
func textVariantsAt(k iniKeys, pre, name, fallback string, layerNo, align int) []TextVariant {
	seen := map[int]bool{}
	var out []TextVariant
	for _, runs := range keyDigitRuns(k, pre, name) {
		n := atoi(runs[len(runs)-1])
		if seen[n] {
			continue
		}
		seen[n] = true
		textPrefix := pre + name + strconv.Itoa(n) + "."
		out = append(out, TextVariant{From: n, Text: text(k, textPrefix, fallback, layerNo, align)})
	}
	slices.SortFunc(out, func(a, b TextVariant) int { return a.From - b.From })
	return out
}

// fillTeamLayouts reads, from empty text, every team section the file did
// not have (or read), then applies Ikemen GO's copies for the missing ones.
func (r reader) fillTeamLayouts(lb *Lifebar, read map[string]bool, src string) {
	for _, l := range teamLayouts {
		for _, kind := range teamKinds {
			if !read[l.prefix+kind] {
				r.readTeamSection(l.field(lb), l.slots, kind, iniSection{keys: iniKeys{}})
			}
		}
	}
	copyMissingTeamSections(lb, src)
}

// copyMissingTeamSections copies, into a team layout whose section header the
// file does not contain, the slots of another layout, as Ikemen GO does after
// reading (fightscreen.go:4850-4876, 5410-5497):
//   - life bars, faces and names: [Tag], [Simul_3P] and [Simul_4P] take
//     [Simul]'s, [Tag_3P] and [Tag_4P] take [Tag]'s, every slot. [Simul] and
//     [Turns] are not copied: Ikemen GO leaves them unset, Parse reads them
//     from empty text.
//   - power, guard and stun bars: [Simul], [Turns] and [Tag] take the single
//     layout's, [Simul_3P] and [Simul_4P] [Simul]'s, [Tag_3P] and [Tag_4P]
//     [Tag]'s, players 1 and 2 only; the other slots keep the defaults.
//
// A header is "contained" as Ikemen GO tests it: anywhere in the lowercased
// text, a comment included, except right after a ";". teamLayouts lists
// each layout after the ones it copies from, as Ikemen GO's sorted order
// does.
func copyMissingTeamSections(lb *Lifebar, src string) {
	text := strings.ToLower(strings.TrimSpace(src))
	missing := func(prefix, kind string) bool {
		header := "[" + prefix + kind + "]"
		return !strings.Contains(strings.ReplaceAll(text, ";"+header, ""), header)
	}
	single := TeamLayout{Power: lb.Power[:], Guard: lb.Guard[:], Stun: lb.Stun[:]}
	for _, l := range teamLayouts {
		t := l.field(lb)
		var sameSize, pair *TeamLayout // where every slot, or players 1 and 2, come from
		switch l.prefix {
		case "simul ", "turns ":
			pair = &single
		case "tag ":
			sameSize, pair = &lb.Simul, &single
		case "simul_3p ", "simul_4p ":
			sameSize, pair = &lb.Simul, &lb.Simul
		case "tag_3p ", "tag_4p ":
			sameSize, pair = &lb.Tag, &lb.Tag
		}
		if sameSize != nil {
			if missing(l.prefix, "lifebar") {
				t.Life = slices.Clone(sameSize.Life[:l.slots])
			}
			if missing(l.prefix, "face") {
				t.Face = slices.Clone(sameSize.Face[:l.slots])
			}
			if missing(l.prefix, "name") {
				t.Name = slices.Clone(sameSize.Name[:l.slots])
			}
		}
		if missing(l.prefix, "powerbar") {
			copy(t.Power, pair.Power[:2])
		}
		if missing(l.prefix, "guardbar") {
			copy(t.Guard, pair.Guard[:2])
		}
		if missing(l.prefix, "stunbar") {
			copy(t.Stun, pair.Stun[:2])
		}
	}
}
