package lifebar

import (
	"reflect"
	"testing"
)

func TestParse_ReadsEveryTeamLayoutOfTheIkemenGODefaultFightDef(t *testing.T) {
	lb, warnings := Parse(fixture(t, "ikemen-default-fight.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	slots := map[string]struct {
		layout TeamLayout
		want   int
	}{
		"Simul": {lb.Simul, 8}, "Turns": {lb.Turns, 2}, "Tag": {lb.Tag, 8},
		"Simul3P": {lb.Simul3P, 6}, "Simul4P": {lb.Simul4P, 8},
		"Tag3P": {lb.Tag3P, 6}, "Tag4P": {lb.Tag4P, 8},
	}
	for name, s := range slots {
		l := s.layout
		for kind, n := range map[string]int{
			"Life": len(l.Life), "Power": len(l.Power), "Guard": len(l.Guard),
			"Stun": len(l.Stun), "Face": len(l.Face), "Name": len(l.Name),
		} {
			if n != s.want {
				t.Errorf("%s.%s has %d slots, want %d", name, kind, n, s.want)
			}
		}
	}
	checks := []struct {
		name      string
		got, want [2]int
	}{
		{"Simul life p1", lb.Simul.Life[0].Pos, [2]int{595, 46}},
		{"Simul life p3", lb.Simul.Life[2].Pos, [2]int{607, 34}},
		{"Simul3P life p3", lb.Simul3P.Life[2].Pos, [2]int{607, 38}},
		{"Tag4P life p7", lb.Tag4P.Life[6].Pos, [2]int{619, 26}},
		{"Turns life p1", lb.Turns.Life[0].Pos, [2]int{595, 40}},
		{"Guard p1", lb.Guard[0].Pos, [2]int{16, 16}},
		{"Guard p2", lb.Guard[1].Pos, [2]int{1264, 16}},
		{"Stun p1", lb.Stun[0].Pos, [2]int{123, 3}},
		{"Tag guard p1", lb.Tag.Guard[0].Pos, [2]int{16, 16}},
		{"Simul face p3", lb.Simul.Face[2].Pos, [2]int{144, 84}},
		{"Simul name p3", lb.Simul.Name[2].Pos, [2]int{28, 165}},
		{"Tag4P name p7", lb.Tag4P.Name[6].Pos, [2]int{58, 184}},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s pos = %v, want %v", c.name, c.got, c.want)
		}
	}
	// No [Simul Powerbar] or [Turns Guardbar]: players 1 and 2 are the single
	// layout's.
	if !reflect.DeepEqual(lb.Simul.Power[:2], lb.Power[:]) {
		t.Errorf("Simul power p1-p2 = %+v, want the single layout's", lb.Simul.Power[:2])
	}
	if !reflect.DeepEqual(lb.Turns.Guard, lb.Guard[:]) {
		t.Errorf("Turns guard = %+v, want the single layout's", lb.Turns.Guard)
	}
	// [Simul Guardbar] is written empty: it keeps the defaults, no copy.
	if g := lb.Simul.Guard[0]; g.Top.HasSprite || g.Pos != ([2]int{}) {
		t.Errorf("Simul guard p1 = %+v, want the defaults of an empty section", g)
	}
}

func TestParse_ReadsAGaugeBar(t *testing.T) {
	lb, _ := Parse(`[Guardbar]
p*.range.x = 0, 100
p1.warn.range = 10, 20
p1.warn.spr = 93, 0
p1.shift.spr = 94, 0
p1.value.text = "%d pts"
p1.value50.font = 2, 0, 1
p2.value0.text = "low"
p1.front50.spr = 5, 0
p1.invertfill = 1
p2.scalefill = 1
leaderontop = 1
`)

	p1, p2 := lb.Guard[0], lb.Guard[1]
	if p1.RangeX != [2]int{0, 100} || p2.RangeX != [2]int{0, 100} {
		t.Errorf("range.x = %v %v, want 0,100 from p*", p1.RangeX, p2.RangeX)
	}
	if p1.WarnRange != [2]int{10, 20} || p1.Warn.Sprite != (SpriteRef{93, 0}) || p1.Shift.Sprite != (SpriteRef{94, 0}) {
		t.Errorf("p1 warn/shift = %v %+v %+v", p1.WarnRange, p1.Warn, p1.Shift)
	}
	if p1.Value.Text != "%d pts" || p2.Value.Text != "%d" {
		t.Errorf("value text = %q %q, want %q and the %%d default", p1.Value.Text, p2.Value.Text, "%d pts")
	}
	if len(p1.ValueVariants) != 1 || p1.ValueVariants[0].From != 50 || p1.ValueVariants[0].Text.Font.No != 2 {
		t.Errorf("p1 value variants = %+v, want one from 50 in font 2", p1.ValueVariants)
	}
	if len(p2.ValueVariants) != 1 || p2.ValueVariants[0].From != 0 || p2.ValueVariants[0].Text.Text != "low" {
		t.Errorf("p2 value variants = %+v, want value0", p2.ValueVariants)
	}
	if len(p1.FrontVariants) != 1 || p1.FrontVariants[0].From != 50 {
		t.Errorf("p1 front variants = %+v", p1.FrontVariants)
	}
	if !p1.InvertFill || p1.ScaleFill || p2.InvertFill || !p2.ScaleFill {
		t.Errorf("fill flags = %v %v / %v %v", p1.InvertFill, p1.ScaleFill, p2.InvertFill, p2.ScaleFill)
	}
	if !p1.LeaderOnTop || !p2.LeaderOnTop {
		t.Error("leaderontop, read without prefix, not set")
	}
	if lb.Stun[0].Value.Text != "%d" {
		t.Errorf("stun value without [Stunbar] = %q, want %%d", lb.Stun[0].Value.Text)
	}
}

func TestParse_CopiesMissingTeamSectionsAsIkemenGO(t *testing.T) {
	lb, _ := Parse(`[Simul Lifebar]
p1.pos = 1, 1
p5.pos = 5, 5
p7.pos = 7, 7
[Tag_3P Lifebar]
p1.pos = 30, 30
[Powerbar]
p1.pos = 100, 0
p2.pos = 200, 0
[Simul Powerbar]
p1.pos = 11, 0
[Simul Face]
p1.pos = 40, 40
`)

	if lb.Tag.Life[6].Pos != [2]int{7, 7} || lb.Tag4P.Life[4].Pos != [2]int{5, 5} {
		t.Errorf("Tag p7, Tag4P p5 = %v %v, want [Simul]'s through [Tag]", lb.Tag.Life[6].Pos, lb.Tag4P.Life[4].Pos)
	}
	if lb.Simul3P.Life[4].Pos != [2]int{5, 5} || len(lb.Simul3P.Life) != 6 {
		t.Errorf("Simul3P = %d slots, p5 %v, want 6 slots of [Simul]'s", len(lb.Simul3P.Life), lb.Simul3P.Life[4].Pos)
	}
	if lb.Tag3P.Life[0].Pos != [2]int{30, 30} {
		t.Errorf("Tag3P p1 = %v, want its own section", lb.Tag3P.Life[0].Pos)
	}
	if lb.Turns.Life[0].Pos != ([2]int{}) {
		t.Errorf("Turns life p1 = %v, want an empty section's (never copied)", lb.Turns.Life[0].Pos)
	}
	if lb.Simul.Power[0].Pos != [2]int{11, 0} {
		t.Errorf("Simul power p1 = %v, want its own section", lb.Simul.Power[0].Pos)
	}
	if lb.Turns.Power[1].Pos != [2]int{200, 0} || lb.Tag.Power[0].Pos != [2]int{100, 0} {
		t.Errorf("Turns p2, Tag p1 power = %v %v, want the single layout's", lb.Turns.Power[1].Pos, lb.Tag.Power[0].Pos)
	}
	if lb.Simul4P.Power[0].Pos != [2]int{11, 0} || lb.Simul4P.Power[2].Pos != ([2]int{}) {
		t.Errorf("Simul4P power p1, p3 = %v %v, want [Simul]'s p1 and a default p3",
			lb.Simul4P.Power[0].Pos, lb.Simul4P.Power[2].Pos)
	}
	if lb.Tag.Face[0].Pos != [2]int{40, 40} || lb.Tag3P.Face[0].Pos != [2]int{40, 40} {
		t.Errorf("Tag, Tag3P face p1 = %v %v, want [Simul Face]'s", lb.Tag.Face[0].Pos, lb.Tag3P.Face[0].Pos)
	}
}

func TestParse_TestsTeamHeadersInTheTextAsIkemenGO(t *testing.T) {
	lb, _ := Parse(`[Simul Lifebar]
p1.pos = 1, 1
[Lifebar]
; see [Tag Lifebar]
;[Simul_3P Lifebar]
`)

	if lb.Tag.Life[0].Pos != ([2]int{}) {
		t.Errorf("Tag p1 = %v, want defaults: a header in a comment counts as written", lb.Tag.Life[0].Pos)
	}
	if lb.Simul3P.Life[0].Pos != [2]int{1, 1} {
		t.Errorf("Simul3P p1 = %v, want [Simul]'s: a header right after ';' does not count", lb.Simul3P.Life[0].Pos)
	}
}

func TestParse_ReadsTeamSectionsByTheStartOfTheirSubname(t *testing.T) {
	lb, warnings := Parse(`[Simul Lifebars]
p1.pos = 1, 1
[Simul Lifebar]
p1.pos = 2, 2
[TURNS NAME]
p2.pos = 3, 3
[Simul Foo]
p1.pos = 9, 9
`)

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none for team sections", warnings)
	}
	if lb.Simul.Life[0].Pos != [2]int{1, 1} {
		t.Errorf("Simul p1 = %v, want the first section's", lb.Simul.Life[0].Pos)
	}
	if lb.Turns.Name[1].Pos != [2]int{3, 3} {
		t.Errorf("Turns name p2 = %v, want 3,3 (case ignored)", lb.Turns.Name[1].Pos)
	}
}

func TestLayout_PicksTheLayoutOfAModeAndItsFighters(t *testing.T) {
	lb, _ := Parse(`[Lifebar]
p1.pos = 1, 0
[Simul Lifebar]
p1.pos = 2, 0
[Simul_3P Lifebar]
p1.pos = 3, 0
[Simul_4P Lifebar]
p1.pos = 4, 0
[Tag Lifebar]
p1.pos = 5, 0
[Tag_4P Lifebar]
p1.pos = 6, 0
[Turns Lifebar]
p1.pos = 7, 0
`)

	cases := []struct {
		mode     TeamMode
		fighters int
		want     int
		slots    int
	}{
		{Single, 1, 1, 2}, {Simul, 2, 2, 8}, {Simul, 3, 3, 6}, {Simul, 4, 4, 8},
		{Simul, 0, 2, 8}, {Tag, 2, 5, 8}, {Tag, 5, 6, 8}, {Turns, 3, 7, 2},
		{TeamMode(9), 2, 1, 2},
	}
	for _, c := range cases {
		l := lb.Layout(c.mode, c.fighters)
		if l.Life[0].Pos[0] != c.want || len(l.Life) != c.slots {
			t.Errorf("Layout(%d, %d) = p1 x %d, %d slots, want %d and %d",
				c.mode, c.fighters, l.Life[0].Pos[0], len(l.Life), c.want, c.slots)
		}
	}
	if single := lb.Layout(Single, 1); len(single.Guard) != 2 || len(single.Name) != 2 {
		t.Errorf("single layout = %d guard, %d name slots, want 2", len(single.Guard), len(single.Name))
	}
}

// fightscreen.go:1310-1322, 1585: guard and stun bars read their variants
// as the life bar does (p1.bg150. is keyed 150 and empty).
func TestParse_GuardAndStunVariantsAreKeyedAsIkemenGO(t *testing.T) {
	lb, _ := Parse("[Guardbar]\n" +
		"p1.front050.spr = 1,99\n" +
		"p1.front50.spr = 1,50\n" +
		"p1.bg150.spr = 1,1\n" +
		"[Stunbar]\n" +
		"p1.front20.5.spr = 2,1\n" +
		"p1.front30.spr = 2,30\n")
	g := lb.Guard[0]
	if len(g.FrontVariants) != 1 || g.FrontVariants[0].From != 50 || g.FrontVariants[0].Element.Sprite != (SpriteRef{1, 50}) {
		t.Errorf("guard FrontVariants = %+v, want one keyed 50 reading front50.", g.FrontVariants)
	}
	if len(g.Bg1Variants) != 1 || g.Bg1Variants[0].From != 150 || g.Bg1Variants[0].Element.HasSprite {
		t.Errorf("guard Bg1Variants = %+v, want one keyed 150, empty", g.Bg1Variants)
	}
	s := lb.Stun[0]
	if len(s.FrontVariants) != 1 || s.FrontVariants[0].From != 30 || s.FrontVariants[0].Element.Sprite != (SpriteRef{2, 30}) {
		t.Errorf("stun FrontVariants = %+v, want only front30", s.FrontVariants)
	}
}

// fightscreen.go:399-415: the guard value text is read from the value written
// without leading zeros.
func TestParse_ReadsGuardValueVariantsFromTheKeyOfTheirValue(t *testing.T) {
	lb, _ := Parse("[Guardbar]\n" +
		"p1.value050.text = \"zero-padded\"\n" +
		"p1.value50.text = \"plain\"\n")
	variants := lb.Guard[0].ValueVariants
	if len(variants) != 1 || variants[0].From != 50 || variants[0].Text.Text != "plain" {
		t.Errorf("ValueVariants = %+v, want one from 50 reading value50", variants)
	}
}

// fightscreen.go:406-407: the last digit run keys a value text.
func TestParse_GuardValueTextWithThreeDigitRunsIsKeyedByTheLastRun(t *testing.T) {
	lb, _ := Parse("[Guardbar]\n" +
		"p1.value20.5.text = \"x\"\n" +
		"p2.value20.5.text = \"x\"\n" +
		"p2.value5.text = \"five\"\n")
	p1 := lb.Guard[0].ValueVariants
	if len(p1) != 1 || p1[0].From != 5 || p1[0].Text.Text != "%d" {
		t.Errorf("p1 ValueVariants = %+v, want one from 5 with the default text", p1)
	}
	p2 := lb.Guard[1].ValueVariants
	if len(p2) != 1 || p2[0].From != 5 || p2[0].Text.Text != "five" {
		t.Errorf("p2 ValueVariants = %+v, want one from 5 reading value5", p2)
	}
}
