package lifebar

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func fixture(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParse_ReadsTheIkemenGODefaultFightDef(t *testing.T) {
	lb, warnings := Parse(fixture(t, "ikemen-default-fight.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{1280, 720} {
		t.Errorf("Localcoord = %v, want 1280x720", lb.Localcoord)
	}
	if lb.Files.Sprites != "fight.sff" || lb.Files.Sounds != "fight.snd" {
		t.Errorf("Files = %+v, want fight.sff and fight.snd", lb.Files)
	}
	if lb.Files.FightFxSprites != "fightfx.sff" || lb.Files.FightFxSounds != "common.snd" {
		t.Errorf("FightFx files = %q %q, want fightfx.sff and common.snd (comments cut)",
			lb.Files.FightFxSprites, lb.Files.FightFxSounds)
	}
	if lb.Files.FightFx[0] != "" {
		t.Errorf("FightFx[0] = %q, want empty (fx1 is commented out)", lb.Files.FightFx[0])
	}
	if got := lb.Files.Fonts[1]; got != (Font{File: "ikemen1/fonts/Menu2.def"}) {
		t.Errorf("Fonts[1] = %+v", got)
	}
	if got := lb.Files.Fonts[9]; got.File != "ikemen1/fonts/Round.def" {
		t.Errorf("Fonts[9] = %+v", got)
	}

	p1, p2 := lb.Life[0], lb.Life[1]
	if p1.Pos != [2]int{595, 40} || p2.Pos != [2]int{684, 40} {
		t.Errorf("life pos = %v %v, want 595,40 and 684,40", p1.Pos, p2.Pos)
	}
	if p1.RangeX != [2]int{15, -460} || p2.RangeX != [2]int{-15, 460} {
		t.Errorf("life range.x = %v %v", p1.RangeX, p2.RangeX)
	}
	if p1.Front.Sprite != (SpriteRef{13, 3}) || !p1.Front.HasSprite || p1.Front.Layout.Facing != 1 {
		t.Errorf("p1 front = %+v, want sprite 13,3 facing 1", p1.Front)
	}
	if p2.Front.Sprite != (SpriteRef{13, 3}) || p2.Front.Layout.Facing != -1 {
		t.Errorf("p2 front = %+v, want sprite 13,3 facing -1", p2.Front)
	}
	if p1.Mid.Sprite != (SpriteRef{12, 0}) || p1.Bg0.Sprite != (SpriteRef{10, 0}) || p1.Top.Sprite != (SpriteRef{11, 0}) {
		t.Errorf("p1 mid/bg0/top = %v %v %v", p1.Mid.Sprite, p1.Bg0.Sprite, p1.Top.Sprite)
	}

	w1 := lb.Power[0]
	if w1.Pos != [2]int{568, 83} || w1.RangeX != [2]int{-4, -206} {
		t.Errorf("power p1 pos/range = %v %v", w1.Pos, w1.RangeX)
	}
	if w1.Front.Sprite != (SpriteRef{43, 0}) || w1.Front.Layout.Offset != [2]float32{-4, 4} {
		t.Errorf("power p1 front = %+v", w1.Front)
	}
	if w1.Bg0.Layout.Offset != [2]float32{0, 3} {
		t.Errorf("power p1 bg0 offset = %v, want 0,3", w1.Bg0.Layout.Offset)
	}

	if f := lb.Face[0]; f.Pos != [2]int{20, 20} || f.FaceSprite != (SpriteRef{9000, 0}) || f.Bg1.Sprite != (SpriteRef{51, 0}) {
		t.Errorf("face p1 = %+v", f)
	}
	if f := lb.Face[1]; f.FaceLayout.Facing != -1 || f.Bg0.Layout.Facing != -1 {
		t.Errorf("face p2 = %+v, want facing -1", f)
	}

	if n := lb.Name[0]; n.Pos != [2]int{13, 145} || n.Name.Font != (TextFont{No: 3, Bank: 0, Align: 1, Color: [3]int{-1, -1, -1}, Alpha: 255}) {
		t.Errorf("name p1 = %+v", n)
	}
	if n := lb.Name[1]; n.Pos != [2]int{1267, 145} || n.Name.Font.Align != -1 {
		t.Errorf("name p2 = %+v", n)
	}

	ti := lb.Time
	if ti.Pos != [2]int{640, 105} || ti.Counter.Font.No != 2 || ti.FramesPerCount != 60 {
		t.Errorf("time = %+v", ti)
	}
	if ti.Counter.Layout.Scale != [2]float32{2, 2} || ti.Counter.Layout.Offset != [2]float32{0, 30} {
		t.Errorf("time counter layout = %+v", ti.Counter.Layout)
	}

	wi := lb.WinIcon[0]
	if wi.Pos != [2]int{544, 120} || wi.IconOffset != [2]int{-32, 0} || wi.Bg0.Sprite != (SpriteRef{120, 0}) {
		t.Errorf("winicon p1 = %+v", wi)
	}
	if wi.Counter.Font != (TextFont{No: 4, Color: [3]int{230, 255, 242}, Alpha: 255}) {
		t.Errorf("winicon counter font = %+v", wi.Counter.Font)
	}

	c0, c1 := lb.Combo[0], lb.Combo[1]
	if c0.Pos != [2]int{130, 260} || c0.StartX != -240 || c0.Counter.Font.No != 6 || c0.Counter.Layout.LayerNo != 2 {
		t.Errorf("combo team1 = %+v", c0)
	}
	if c1.Pos != [2]int{1150, 260} || c1.StartX != -240 {
		t.Errorf("combo team2 pos/start.x = %v %v, want 1150,260 and 1280-1520", c1.Pos, c1.StartX)
	}

	a0, a1 := lb.Action[0], lb.Action[1]
	if a0.Pos != [2]int{30, 377} || a0.Spacing != [2]int{0, 32} || a0.Max != 8 || a0.StartX != -240 {
		t.Errorf("action team1 = %+v", a0)
	}
	if a0.DisplayTime != 60 || a0.ShowSpeed != 2 || a0.HideSpeed != 8 {
		t.Errorf("action team1 timing = %+v", a0)
	}
	if a1.Pos != [2]int{1250, 377} || a1.StartX != -240 {
		t.Errorf("action team2 pos/start.x = %v %v, want 1250,377 and 1280-1520", a1.Pos, a1.StartX)
	}

	r := lb.Round
	if r.StartWaitTime != 30 || r.RoundTime != 0 || r.RoundSndTime != 0 {
		t.Errorf("round times = %d %d %d", r.StartWaitTime, r.RoundTime, r.RoundSndTime)
	}
	if r.RoundDefault.Text.Text != "R   %i" || r.RoundDefault.Text.Font.No != 9 ||
		r.RoundDefault.DisplayTime != 55 || r.RoundDefault.Sound != (SoundRef{0, 11}) {
		t.Errorf("round.default = %+v", r.RoundDefault)
	}
	if r.Round[0].Sound != (SoundRef{0, 1}) || r.Round[8].Sound != (SoundRef{0, 9}) ||
		r.Round[0].Text.Layout.Offset != [2]float32{640, 380} {
		t.Errorf("round1/round9 = %+v %+v", r.Round[0], r.Round[8])
	}
	if r.RoundFinal.Text.Text != "F   R" {
		t.Errorf("round.final.text = %q, want the first of its two keys", r.RoundFinal.Text.Text)
	}
	if !r.Fight.Element.HasAnim || r.Fight.Element.Anim != 520 || r.Fight.Sound != (SoundRef{1, 0}) {
		t.Errorf("fight = %+v", r.Fight)
	}

	a, ok := lb.Animations[400]
	if !ok || len(a.Frames) != 1 || a.Frames[0].Group != 400 || a.Frames[0].Time != -1 {
		t.Errorf("Animations[400] = %+v", a)
	}
	a = lb.Animations[500]
	if len(a.Frames) != 4 || a.Frames[2].X != -150 || a.Frames[2].Time != 10 {
		t.Errorf("Animations[500] = %+v, want 4 frames with frame 2 at x=-150 for 10 ticks", a)
	}
}

func TestParse_ReadsTheVHDBars(t *testing.T) {
	lb, warnings := Parse(fixture(t, "vhd-ikemen-go-fixture.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{1280, 720} {
		t.Errorf("Localcoord = %v", lb.Localcoord)
	}
	if lb.Files.Sprites != "fightHD.sff" || lb.Files.Fonts[5].File != "font/VPHD_Time.def" ||
		lb.Files.FightFxAnimations != "fightfx.air" {
		t.Errorf("Files = %+v", lb.Files)
	}
	bg0 := lb.Life[0].Bg0
	if !bg0.HasAnim || bg0.Anim != 170 || bg0.Layout.Offset != [2]float32{640, 78} || bg0.Layout.LayerNo != 0 {
		t.Errorf("life p1 bg0 = %+v, want anim 170 at 640,78 (the [Simul Lifebar] one is 75)", bg0)
	}
	if lb.Power[0].Bg1.Layout.Scale != [2]float32{0.75, 0.75} {
		t.Errorf("power p1 bg1 scale = %v, want .75,.75", lb.Power[0].Bg1.Layout.Scale)
	}
	if lb.Face[0].FaceLayout.Scale != [2]float32{0.75, 0.75} || lb.Face[0].FaceLayout.Offset != [2]float32{40, 17} {
		t.Errorf("face p1 layout = %+v", lb.Face[0].FaceLayout)
	}
	if lb.Name[0].Pos != [2]int{139, 64} || lb.Name[1].Name.Font.No != 6 || lb.Name[1].Name.Font.Align != -1 {
		t.Errorf("names = %+v %+v", lb.Name[0], lb.Name[1])
	}
	if lb.Time.Pos != [2]int{640, 107} || lb.Time.Counter.Font.No != 5 {
		t.Errorf("time = %+v (the ;640,132 tail is a comment)", lb.Time)
	}
	if lb.WinIcon[0].Pos != [2]int{530, 124} || lb.WinIcon[0].IconOffset != [2]int{-33, 0} ||
		lb.WinIcon[1].Counter.Font.Bank != -1 {
		t.Errorf("winicon = %+v %+v", lb.WinIcon[0], lb.WinIcon[1])
	}
	r := lb.Round
	if r.RoundTime != 20 || !r.RoundDefault.Element.HasAnim || r.RoundDefault.Element.Anim != 300 ||
		r.RoundDefault.DisplayTime != 170 || r.RoundDefault.Text.Layout.Offset != [2]float32{640, 410} {
		t.Errorf("round = %+v", r.RoundDefault)
	}

	if len(lb.Animations) != 3 {
		t.Errorf("Animations = %d, want 170, 220 and 300", len(lb.Animations))
	}
	a := lb.Animations[170]
	if len(a.Frames) != 2 || a.Frames[0].Group != 11 || a.Frames[0].Image != 3 ||
		a.Frames[0].Time != 1080 || a.Frames[1].Time != 1 {
		t.Errorf("Animations[170] = %+v", a)
	}
}

func TestParse_ReadsTheVHDCombosThroughMugenSyntaxWhenNoIkemenVersionIsDeclared(t *testing.T) {
	lb, _ := Parse(fixture(t, "vhd-ikemen-go-fixture.def"))

	c0 := lb.Combo[0]
	if c0.Pos != [2]int{0, 250} || c0.StartX != -150 || c0.DisplayTime != 100 || c0.Text.Text != "G%i" {
		t.Errorf("combo team1 = %+v", c0)
	}
	// No team2.pos: team 2 reads the unprefixed keys and mirrors its x across localcoord.
	c1 := lb.Combo[1]
	if c1.Pos != [2]int{1280, 0} || c1.Counter.Font.No != 2 || c1.Counter.Font.Align != 1 {
		t.Errorf("combo team2 = %+v, want pos 1280,0 and the unprefixed counter.font 2,0,1", c1)
	}
	if c0.Counter.Font.No != -1 {
		t.Errorf("combo team1 counter font = %d, want -1: its counter.font key has no team1. prefix", c0.Counter.Font.No)
	}
}

func TestParse_ReadsTheMFJ2ClassicMugenLifebar(t *testing.T) {
	lb, warnings := Parse(fixture(t, "mfj2-classic-mugen-fixture.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{640, 480} {
		t.Errorf("Localcoord = %v, want 640x480 (the commented 1280,720 is ignored)", lb.Localcoord)
	}
	if lb.Files.Sprites != "sff/fight.sff" || lb.Files.Fonts[8].File != "font/18x18-2.fnt" ||
		lb.Files.FightFxSounds != "snd/common.snd" {
		t.Errorf("Files = %+v", lb.Files)
	}
	p1, p2 := lb.Life[0], lb.Life[1]
	if p1.Pos != [2]int{0, 20} || p2.Pos != [2]int{320, 20} {
		t.Errorf("life pos = %v %v", p1.Pos, p2.Pos)
	}
	if p1.Bg0.Sprite != (SpriteRef{10, 0}) || p2.Bg0.Sprite != (SpriteRef{10, 1}) {
		t.Errorf("life bg0 = %v %v", p1.Bg0.Sprite, p2.Bg0.Sprite)
	}
	if !p1.Bg1.HasAnim || p1.Bg1.Anim != 111 || p1.Bg1.Layout.Offset != [2]float32{2, 6} {
		t.Errorf("life p1 bg1 = %+v", p1.Bg1)
	}
	if p1.Bg2.Layout.LayerNo != 1 || p1.Front.Sprite != (SpriteRef{14, 0}) || p1.RangeX != [2]int{283, 66} {
		t.Errorf("life p1 bg2/front/range = %+v", p1)
	}
	c0, c1 := lb.Combo[0], lb.Combo[1]
	if c0.Pos != [2]int{60, 172} || c0.StartX != -80 || c0.Text.Font.No != 6 || c0.Text.Text != "%iH" {
		t.Errorf("combo team1 = %+v", c0)
	}
	if c1.Pos != [2]int{580, 172} || c1.StartX != -80 {
		t.Errorf("combo team2 pos/start.x = %v %v, want 580,172 and 640-720", c1.Pos, c1.StartX)
	}
	if wi := lb.WinIcon[0]; wi.Pos != [2]int{282, 80} || wi.IconOffset != [2]int{-10, 0} ||
		wi.Counter.Font.No != 7 || wi.Icons.Normal.Sprite != (SpriteRef{80, 0}) || wi.Icons.Normal.Layout.LayerNo != 2 {
		t.Errorf("winicon p1 = %+v", wi)
	}
	if len(lb.Animations) != 6 {
		t.Errorf("Animations = %d, want 6", len(lb.Animations))
	}
	if f := lb.Animations[132].Frames; len(f) != 1 || f[0].Group != 13 || f[0].Image != 1 || f[0].Blend != "A1" {
		t.Errorf("Animations[132] frames = %+v", f)
	}
}

func TestParse_ReadsTheGameDefaultLifebar(t *testing.T) {
	lb, warnings := Parse(fixture(t, "game-default-fight.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{320, 240} || lb.Files.Sprites != "fight.sff" {
		t.Errorf("Localcoord/Files = %v %+v", lb.Localcoord, lb.Files)
	}
	if lb.Life[0].Pos != [2]int{8, 8} || lb.Life[1].RangeX != [2]int{2, 129} {
		t.Errorf("life = %+v %+v", lb.Life[0], lb.Life[1])
	}
	if m := lb.Life[0].Mid; m.Sprite != (SpriteRef{3, 0}) || m.Layout.Offset != [2]float32{2, 2} {
		t.Errorf("life p1 mid = %+v", m)
	}
	if lb.Power[1].Pos != [2]int{208, 22} || lb.Power[1].RangeX != [2]int{101, 2} {
		t.Errorf("power p2 = %+v", lb.Power[1])
	}
	if lb.Name[1].Pos != [2]int{312, 42} || lb.Name[1].Name.Font.Align != -1 {
		t.Errorf("name p2 = %+v", lb.Name[1])
	}
	if lb.Time.Pos != [2]int{160, 22} || lb.Time.Counter.Font.No != 1 {
		t.Errorf("time = %+v", lb.Time)
	}
}

func TestParse_ReadsTheGMSFixtureWithoutWarningOnIkemenOnlySections(t *testing.T) {
	lb, warnings := Parse(fixture(t, "gms-ikemen-go-fixture.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none for [FightFx], [Simul_3P Lifebar], [Guardbar], [Stunbar]", warnings)
	}
	if lb.Localcoord != [2]int{320, 240} || lb.Files.FightFx[0] != "gofx.def" || lb.Files.Fonts[3].File != "font/round.fnt" {
		t.Errorf("Localcoord/Files = %v %+v", lb.Localcoord, lb.Files)
	}
	if lb.Life[0].Pos != [2]int{142, 12} || lb.Life[0].Bg0.Layout.Scale != [2]float32{0.5, 0.5} {
		t.Errorf("life p1 = %+v", lb.Life[0])
	}
	if c := lb.Combo[0]; c.Pos != [2]int{10, 98} || c.StartX != -40 || c.Text.Text != "H%iC" ||
		c.Text.Font != (TextFont{No: 4, Bank: 0, Align: 1, Color: [3]int{-1, -1, -1}, Alpha: 255}) {
		t.Errorf("combo team1 = %+v", c)
	}
}

func TestParse_DropsKeysAfterATruncatedHeader(t *testing.T) {
	lb, warnings := Parse(fixture(t, "truncated-real-fixture.def"))

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none: a line that is not a header is not a section", warnings)
	}
	if lb.Localcoord != [2]int{320, 240} || lb.Files.Sprites != "fight.sff" || lb.Files.FightFxSounds != "common.snd" {
		t.Errorf("Localcoord/Files = %v %+v", lb.Localcoord, lb.Files)
	}
	if lb.Combo[0].Pos != [2]int{} {
		t.Errorf("combo team1 pos = %v, want 0,0: [Combo has no closing bracket", lb.Combo[0].Pos)
	}
}

func TestParse_GivesIkemenDefaultsOnEmptyInput(t *testing.T) {
	lb, warnings := Parse("")

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{320, 240} {
		t.Errorf("Localcoord = %v, want 320x240", lb.Localcoord)
	}
	if lb.Animations == nil || len(lb.Animations) != 0 {
		t.Errorf("Animations = %v, want empty and non-nil", lb.Animations)
	}
	front := lb.Life[0].Front
	if front.HasSprite || front.HasAnim || front.Layout.Facing != 1 || front.Layout.VFacing != 1 ||
		front.Layout.Scale != [2]float32{1, 1} || front.Layout.LayerNo != 0 {
		t.Errorf("life front = %+v, want an empty element with facing 1 and scale 1", front)
	}
	if l := lb.Life[1]; !l.MidFreeze || l.MidDelay != 30 || l.MidMult != 1 || l.MidSteps != 8 {
		t.Errorf("life trail = %+v, want freeze, delay 30, mult 1, steps 8", l)
	}
	if f := lb.Face[0]; f.FaceSprite != (SpriteRef{Group: -1}) || !f.FacePalShare || f.FacePalFxShare ||
		f.Teammate.FaceSprite != (SpriteRef{Group: -1}) || !f.Teammate.FacePalShare {
		t.Errorf("face = %+v", f)
	}
	if lb.WinIcon[0].UseIconUpTo != 4 {
		t.Errorf("UseIconUpTo = %d, want 4", lb.WinIcon[0].UseIconUpTo)
	}
	if lb.Time.FramesPerCount != 60 {
		t.Errorf("FramesPerCount = %d, want 60", lb.Time.FramesPerCount)
	}
	if lb.Time.Counter.Font != (TextFont{No: -1, Color: [3]int{-1, -1, -1}, Alpha: 255}) {
		t.Errorf("time counter font = %+v", lb.Time.Counter.Font)
	}
	if c := lb.Combo[1]; c.DisplayTime != 90 || c.ShowSpeed != 8 || c.HideSpeed != 4 || !c.AutoAlign ||
		c.Counter.Text != "%i" || c.Counter.Layout.LayerNo != 2 || c.Counter.Font.Align != -1 {
		t.Errorf("combo team2 = %+v", c)
	}
	if a := lb.Action[0]; a.DisplayTime != 90 || a.ShowSpeed != 8 || a.HideSpeed != 4 || a.Max != 8 {
		t.Errorf("action = %+v", a)
	}
	r := lb.Round
	if r.StartWaitTime != 30 || r.CtrlTime != 30 || r.SlowTime != 60 || r.SlowFadeTime != 45 || r.SlowSpeed != 0.25 {
		t.Errorf("round times = %+v", r)
	}
	if r.OverHitTime != 10 || r.OverWaitTime != 45 || r.OverWinTime != 45 || r.OverForceWinTime != 900 ||
		r.OverTime != 210 || r.ShutterTime != 15 || r.ClutchThreshold != 10 || r.CallFightTime != 60 {
		t.Errorf("round over times = %+v", r)
	}
	if r.Ko.Sound != (SoundRef{Group: -1}) || r.Ko.DisplayTime != -2 || r.Ko.Element.Layout.LayerNo != 1 ||
		r.Round[0].Element.Layout.LayerNo != 2 {
		t.Errorf("round announcements: ko = %+v, round1 = %+v", r.Ko, r.Round[0])
	}
}

func TestParse_StripsAByteOrderMarkAndReadsCRLFAndFFFDComments(t *testing.T) {
	lb, warnings := Parse("\xef\xbb\xbf[Info]\r\nlocalcoord = 640,480 ; ��\r\n\r\n[Time]\r\npos = 3,4\r\n")

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if lb.Localcoord != [2]int{640, 480} || lb.Time.Pos != [2]int{3, 4} {
		t.Errorf("Localcoord = %v, Time.Pos = %v", lb.Localcoord, lb.Time.Pos)
	}
}

func TestParse_ReadsAnIndentedHeaderAsAHeaderBecauseIkemenTrimsEveryLine(t *testing.T) {
	lb, _ := Parse("[Time]\npos = 1,2\n  [Lifebar]\n  p1.pos = 3,4\n")

	if lb.Time.Pos != [2]int{1, 2} || lb.Life[0].Pos != [2]int{3, 4} {
		t.Errorf("Time.Pos = %v, Life[0].Pos = %v, want 1,2 and 3,4", lb.Time.Pos, lb.Life[0].Pos)
	}
}

func TestParse_EndsASectionAtAHeaderWithoutClosingBracket(t *testing.T) {
	lb, warnings := Parse("[Time]\npos = 1,2\n[Lifebar\npos = 9,9\np1.pos = 3,4\n")

	if lb.Time.Pos != [2]int{1, 2} {
		t.Errorf("Time.Pos = %v, want 1,2", lb.Time.Pos)
	}
	if lb.Life[0].Pos != [2]int{} {
		t.Errorf("Life[0].Pos = %v, want 0,0: [Lifebar has no closing bracket", lb.Life[0].Pos)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestParse_ReadsAKeyWithoutEqualsAsEmptyAndHidesALaterOne(t *testing.T) {
	withBare, _ := Parse("[Time]\nframespercount bar\nframespercount = 30\n")
	plain, _ := Parse("[Time]\nframespercount = 30\n")

	if withBare.Time.FramesPerCount != 60 {
		t.Errorf("FramesPerCount = %d, want the default 60: the bare key stored an empty value first", withBare.Time.FramesPerCount)
	}
	if plain.Time.FramesPerCount != 30 {
		t.Errorf("FramesPerCount = %d, want 30", plain.Time.FramesPerCount)
	}
}

func TestParse_FirstSectionWinsWhenASectionRepeats(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.pos = 1,1\n[Lifebar]\np1.pos = 2,2\np2.pos = 3,3\n[Info]\nlocalcoord = 100,200\n[Info]\nlocalcoord = 300,400\n")

	if lb.Life[0].Pos != [2]int{1, 1} {
		t.Errorf("Life[0].Pos = %v, want 1,1", lb.Life[0].Pos)
	}
	if lb.Life[1].Pos != [2]int{} {
		t.Errorf("Life[1].Pos = %v, want 0,0: the second [Lifebar] is ignored whole", lb.Life[1].Pos)
	}
	if lb.Localcoord != [2]int{100, 200} {
		t.Errorf("Localcoord = %v, want 100,200", lb.Localcoord)
	}
}

func TestParse_UsesOnlyTheFirstFilesSection(t *testing.T) {
	lb, _ := Parse("[Files]\nsff = a.sff\n[Files]\nsff = b.sff\nsnd = b.snd\n")

	if lb.Files.Sprites != "a.sff" || lb.Files.Sounds != "" {
		t.Errorf("Files = %+v, want only the first section", lb.Files)
	}
}

func TestParse_ReadsFontsWithTheirHeightsAndSkipsFontsWithoutAFile(t *testing.T) {
	lb, _ := Parse("[Files]\nfont2 = a.def\nfont2.height = 16\nfont3.height = 12\nfont4 = \nfont x = z\n")

	if got := lb.Files.Fonts[2]; got != (Font{File: "a.def", Height: 16}) {
		t.Errorf("Fonts[2] = %+v", got)
	}
	if len(lb.Files.Fonts) != 1 {
		t.Errorf("Fonts = %+v, want only font 2", lb.Files.Fonts)
	}
}

func TestParse_LocalcoordWithOneValueKeepsTheDefaultHeight(t *testing.T) {
	lb, _ := Parse("[Info]\nlocalcoord = 640\n")

	if lb.Localcoord != [2]int{640, 240} {
		t.Errorf("Localcoord = %v, want 640,240", lb.Localcoord)
	}
}

func TestParse_ResolvesPlayerSelectors(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p*.front.spr = 1,1\n" +
		"p1.front.spr = 2,2\n" +
		"p1|p3.pos = 5,5\n" +
		"p2.pos = 7,7\n" +
		"p*.range.x = 1,2\n" +
		"p1|p2.range.x = 3,4\n")

	if lb.Life[0].Front.Sprite != (SpriteRef{2, 2}) || lb.Life[1].Front.Sprite != (SpriteRef{1, 1}) {
		t.Errorf("front sprites = %v %v, want 2,2 (explicit) and 1,1 (p*)",
			lb.Life[0].Front.Sprite, lb.Life[1].Front.Sprite)
	}
	if lb.Life[0].Pos != [2]int{5, 5} || lb.Life[1].Pos != [2]int{7, 7} {
		t.Errorf("pos = %v %v, want 5,5 (p1|p3) and 7,7 (explicit p2)", lb.Life[0].Pos, lb.Life[1].Pos)
	}
	if lb.Life[0].RangeX != [2]int{1, 2} || lb.Life[1].RangeX != [2]int{1, 2} {
		t.Errorf("range.x = %v %v, want 1,2 for both: the first selector in the file wins", lb.Life[0].RangeX, lb.Life[1].RangeX)
	}
}

func TestParse_ResolvesTeamSelectorsInComboWhenAnIkemenVersionIsDeclared(t *testing.T) {
	lb, _ := Parse("[Info]\nikemenversion = 1.0\n[Combo]\nteam*.pos = 10,20\nteam2.displaytime = 33\n")

	if lb.Combo[0].Pos != [2]int{10, 20} || lb.Combo[1].Pos != [2]int{10, 20} {
		t.Errorf("combo pos = %v %v, want 10,20 for both (no mirroring with prefixes)", lb.Combo[0].Pos, lb.Combo[1].Pos)
	}
	if lb.Combo[0].DisplayTime != 90 || lb.Combo[1].DisplayTime != 33 {
		t.Errorf("combo displaytime = %d %d, want 90 and 33", lb.Combo[0].DisplayTime, lb.Combo[1].DisplayTime)
	}
}

func TestParse_ReadsUnprefixedComboKeysAndMirrorsTeam2WithoutAnIkemenVersion(t *testing.T) {
	lb, _ := Parse("[Info]\nlocalcoord = 320,240\n[Combo]\nteam*.pos = 10,20\npos = 100,5\nstart.x = -30\n")

	if lb.Combo[0].Pos != [2]int{100, 5} || lb.Combo[0].StartX != -30 {
		t.Errorf("combo team1 = %+v, want pos 100,5 start.x -30 (team*.pos is not a selector here)", lb.Combo[0])
	}
	if lb.Combo[1].Pos != [2]int{220, 5} || lb.Combo[1].StartX != -30 {
		t.Errorf("combo team2 = %+v, want pos 320-100,5 and the raw start.x", lb.Combo[1])
	}
}

func TestParse_KeepsTheSecondTeamStartXMovingWhenItsMirrorIsPositive(t *testing.T) {
	lb, _ := Parse("[Info]\nlocalcoord = 320,240\n[Action]\nteam2.pos = 250,10\nteam2.start.x = 200\n")

	// 320-200 = 120 >= 0, so Ikemen GO uses min(pos.x - start.x, 0) = min(50, 0) = 0.
	if got := lb.Action[1].StartX; got != 0 {
		t.Errorf("StartX = %v, want 0", got)
	}
	lb, _ = Parse("[Info]\nlocalcoord = 320,240\n[Action]\nteam2.pos = 100,10\nteam2.start.x = 200\n")
	if got := lb.Action[1].StartX; got != -100 {
		t.Errorf("StartX = %v, want -100 (min(100-200, 0))", got)
	}
}

func TestParse_ReadsNumbersAndLayoutAsIkemenDoes(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.pos = 12abc, -3x\n" +
		"p1.bg0.layerno = 7\n" +
		"p1.bg0.facing = -3\n" +
		"p2.bg0.facing = 0\n" +
		"p2.bg0.vfacing = -1\n" +
		"p2.bg0.scale = .5, 2.\n")

	if lb.Life[0].Pos != [2]int{12, -3} {
		t.Errorf("Pos = %v, want 12,-3", lb.Life[0].Pos)
	}
	if bg := lb.Life[0].Bg0.Layout; bg.LayerNo != 2 || bg.Facing != -1 {
		t.Errorf("p1 bg0 layout = %+v, want layerno capped at 2 and facing -1", bg)
	}
	if bg := lb.Life[1].Bg0.Layout; bg.Facing != 1 || bg.VFacing != -1 || bg.Scale != [2]float32{0.5, 2} {
		t.Errorf("p2 bg0 layout = %+v, want facing 1, vfacing -1, scale 0.5,2", bg)
	}
}

func TestParse_IgnoresAnAnimKeyWhoseActionDoesNotExist(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.spr = 4,5\np1.front.anim = 999\np1.mid.anim = 7\n[Begin Action 7]\n7,0, 0,0, 3\n")

	if f := lb.Life[0].Front; !f.HasSprite || f.Sprite != (SpriteRef{4, 5}) || f.HasAnim {
		t.Errorf("front = %+v, want its sprite kept and no anim", f)
	}
	if m := lb.Life[0].Mid; !m.HasAnim || m.Anim != 7 || m.HasSprite {
		t.Errorf("mid = %+v, want anim 7", m)
	}
}

func TestParse_ClampsAndDefaultsRoundTimes(t *testing.T) {
	lb, _ := Parse("[Round]\nround.time = 12\nko.time = 5\nko.sndtime = 6\nto.sndtime = 9\n" +
		"slow.time = 100\nslow.speed = 5\nover.hittime = 0\nstart.waittime = -4\nctrl.time = 0\n")
	r := lb.Round

	if r.RoundSndTime != 12 {
		t.Errorf("RoundSndTime = %d, want round.time", r.RoundSndTime)
	}
	if r.KoTime != 5 || r.KoSndTime != 6 || r.DkoTime != 5 || r.DkoSndTime != 6 || r.ToTime != 5 || r.ToSndTime != 9 {
		t.Errorf("ko/dko/to times = %+v", r)
	}
	if r.SlowFadeTime != 75 || r.SlowSpeed != 1 {
		t.Errorf("slow = %d %v, want fadetime 75 and speed capped at 1", r.SlowFadeTime, r.SlowSpeed)
	}
	if r.OverHitTime != 1 || r.StartWaitTime != 1 || r.CtrlTime != 1 {
		t.Errorf("minimums = %d %d %d, want 1 1 1", r.OverHitTime, r.StartWaitTime, r.CtrlTime)
	}
	lb, _ = Parse("[Round]\nslow.time = 100\nslow.fadetime = 200\n")
	if lb.Round.SlowFadeTime != 100 {
		t.Errorf("SlowFadeTime = %d, want it capped at slow.time", lb.Round.SlowFadeTime)
	}
}

func TestParse_WarnsOnlyOnSectionsIkemenIgnores(t *testing.T) {
	src := "[Info]\n" + // 1
		"\n" + // 2
		"[Foo]\n" + // 3
		"[GuardBar]\n" + // 4
		"[Simul Lifebar]\n" + // 5
		"[Begin Action 5]\n" + // 6
		"5,0, 0,0, 1\n" + // 7
		"[P1 Life Bar]\n" + // 8
		"[Turns Whatever]\n" + // 9
		"[Tag_4P Name]\n" + // 10
		"[Timer]\n" + // 11
		"[Lifebar ]\n" // 12
	_, warnings := Parse(src)

	want := []Warning{{Section: "Foo", Line: 3}, {Section: "P1 Life Bar", Line: 8}, {Section: "Lifebar ", Line: 12}}
	if !reflect.DeepEqual(warnings, want) {
		t.Errorf("warnings = %v, want %v", warnings, want)
	}
}

// Ikemen GO reads a frame only from a line starting with a digit or '-'
// and skips the others (anim.go): the action of a line that is not a frame
// is kept, without warning; empty, it holds the next block's frames.
func TestParse_SkipsALineThatIsNotAFrame(t *testing.T) {
	lb, warnings := Parse("[Begin Action 1]\n1,0, 0,0, 5\n" +
		"[Begin Action 2]\nthis is not a frame\n" +
		"[Begin Action 3]\n3,0, 0,0, 7\n3,1, 0,0, 8\n")

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if a := lb.Animations[1]; len(a.Frames) != 1 || a.Frames[0].Time != 5 {
		t.Errorf("Animations[1] = %+v", a)
	}
	if a := lb.Animations[2]; len(a.Frames) != 2 || a.Frames[0].Group != 3 {
		t.Errorf("Animations[2] = %+v, want the next block's frames", a)
	}
	if a := lb.Animations[3]; len(a.Frames) != 2 {
		t.Errorf("Animations[3] = %+v", a)
	}
}

func TestParse_KeepsTheFirstOfTwoActionsWithTheSameNumber(t *testing.T) {
	lb, _ := Parse("[Begin Action 1]\n1,0, 0,0, 5\n[Begin Action 1]\n1,0, 0,0, 9\n")

	if a := lb.Animations[1]; len(a.Frames) != 1 || a.Frames[0].Time != 5 {
		t.Errorf("Animations[1] = %+v, want the first block", a)
	}
}

func TestParse_ReadsAnimationsWhateverTheCaseOfTheHeader(t *testing.T) {
	lb, _ := Parse("[BEGIN action 4] ; c\n4,0, 0,0, 2\n")

	if a := lb.Animations[4]; len(a.Frames) != 1 {
		t.Errorf("Animations[4] = %+v", a)
	}
}

func FuzzParse(f *testing.F) {
	for _, name := range []string{
		"ikemen-default-fight.def", "vhd-ikemen-go-fixture.def", "mfj2-classic-mugen-fixture.def",
		"gms-ikemen-go-fixture.def", "truncated-real-fixture.def", "game-default-fight.def",
	} {
		f.Add(fixture(f, name))
	}
	f.Add("[Lifebar\n[]\n[ ]\n[a b]\np*.x|.y = \n= \n\x00\xff")
	f.Fuzz(func(t *testing.T, src string) {
		lb, _ := Parse(src)
		if lb.Animations == nil {
			t.Fatal("Animations is nil")
		}
	})
}

func TestParse_GivesAnEmptyActionTheFramesOfTheNextActionInTheFile(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.anim = 10\n" +
		"[Begin Action 10]\n" +
		"[Begin Action 11]\n" +
		"[Begin Action 12]\n11,0, 0,0, 7\n" +
		"[Begin Action 13]\n")

	for _, number := range []int{10, 11, 12} {
		a := lb.Animations[number]
		if len(a.Frames) != 1 || a.Frames[0].Group != 11 || a.Frames[0].Time != 7 {
			t.Errorf("Animations[%d] = %+v, want the frame 11,0 of action 12", number, a)
		}
		if a.Number != number {
			t.Errorf("Animations[%d].Number = %d", number, a.Number)
		}
	}
	if a := lb.Animations[13]; len(a.Frames) != 0 {
		t.Errorf("Animations[13] = %+v, want it empty at the end of the file", a)
	}
	if !lb.Life[0].Front.HasAnim || lb.Life[0].Front.Anim != 10 {
		t.Errorf("front = %+v, want anim 10", lb.Life[0].Front)
	}
}

// Copy Action (Ikemen GO, anim.go:359-370): the action copies action 1.
func TestParse_CopyActionCopiesTheNamedAction(t *testing.T) {
	lb, warnings := Parse("[Begin Action 1]\n1,0, 0,0, 5\n" +
		"[Begin Action 2]\nCopy Action 1\n" +
		"[Begin Action 3]\n3,0, 0,0, 7\n")

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if a := lb.Animations[2]; len(a.Frames) != 1 || a.Frames[0].Group != 1 {
		t.Errorf("Animations[2] = %+v, want action 1's frame", a)
	}
	if len(lb.Animations[1].Frames) != 1 || len(lb.Animations[3].Frames) != 1 {
		t.Errorf("Animations = %+v, want actions 1 and 3 kept", lb.Animations)
	}
}

func TestParse_ReadsTeammateFaceAndNameKeys(t *testing.T) {
	lb, _ := Parse("[Face]\n" +
		"p1.teammate.pos = 5,6\n" +
		"p1.teammate.spacing = 7,8\n" +
		"p1.teammate.face.spr = 9,3\n" +
		"p1.teammate.ko.hide = 1\n" +
		"p1.teammate.face.palshare = 0\n" +
		"[Name]\n" +
		"p1.teammate.pos = 1,2\n" +
		"p1.teammate.spacing = 3,4\n" +
		"p1.teammate.name.text = \"Bob\"\n" +
		"p1.teammate.ko.hide = 1\n")

	f := lb.Face[0].Teammate
	if f.Pos != [2]int{5, 6} || f.Spacing != [2]int{7, 8} || f.FaceSprite != (SpriteRef{9, 3}) ||
		!f.KoHide || f.FacePalShare {
		t.Errorf("face teammate = %+v", f)
	}
	if lb.Face[1].Teammate.KoHide || !lb.Face[1].Teammate.FacePalShare {
		t.Errorf("player 2 face teammate = %+v, want defaults", lb.Face[1].Teammate)
	}
	n := lb.Name[0].Teammate
	if n.Pos != [2]int{1, 2} || n.Spacing != [2]int{3, 4} || n.Name.Text != "Bob" || !n.KoHide {
		t.Errorf("name teammate = %+v", n)
	}
}

func TestParse_ReadsTheTrailingMeterAndBarFlags(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.range.y = 2,9\n" +
		"leaderontop = 1\n" +
		"mid.shift = 1\n" +
		"mid.delay = 12\n" +
		"mid.mult = 1.5\n" +
		"mid.steps = 3\n" +
		"[Powerbar]\n" +
		"p1.levelbars = 1\n")

	l := lb.Life[0]
	if l.RangeY != [2]int{2, 9} || !l.LeaderOnTop || !l.MidShift || l.MidDelay != 12 ||
		l.MidMult != 1.5 || l.MidSteps != 3 {
		t.Errorf("life = %+v", l)
	}
	if !lb.Life[1].LeaderOnTop || lb.Life[1].RangeY != [2]int{0, 0} {
		t.Errorf("player 2 life = %+v, want the shared leaderontop and no range.y", lb.Life[1])
	}
	if !lb.Power[0].LevelBars || lb.Power[1].LevelBars {
		t.Errorf("levelbars = %v %v, want true false", lb.Power[0].LevelBars, lb.Power[1].LevelBars)
	}
}

func TestParse_RaisesTheTrailingMeterStepsToOne(t *testing.T) {
	lb, _ := Parse("[Lifebar]\nmid.steps = 0.5\n")

	if lb.Life[0].MidSteps != 1 {
		t.Errorf("MidSteps = %v, want 1", lb.Life[0].MidSteps)
	}
}

func TestParse_ReadsRoundTimesAndAnnouncementsOfEachOutcome(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"fight.time = 15\n" +
		"dko.time = 11\n" +
		"to.time = 12\n" +
		"draw.displaytime = 13\n" +
		"round.single.displaytime = 14\n" +
		"win.time = 16\n")

	r := lb.Round
	if r.FightTime != 15 || r.FightSndTime != 15 || r.DkoTime != 11 || r.ToTime != 12 ||
		r.Draw.DisplayTime != 13 || r.RoundSingle.DisplayTime != 14 ||
		r.WinTime != 16 || r.WinSndTime != 16 {
		t.Errorf("round = %+v", r)
	}
	if r.KoTime != 0 || r.DkoSndTime != 0 || r.RoundDefault.DisplayTime != -2 {
		t.Errorf("round = %+v, want the other times at their defaults", r)
	}
}

func TestParse_ClampsTheSlowSpeedAndOverTimesOnBothSides(t *testing.T) {
	low, _ := Parse("[Round]\nslow.speed = 0.001\n" +
		"over.hittime = 0\nover.waittime = -5\nover.wintime = 0\nover.forcewintime = -1\nover.time = 0\n")
	r := low.Round
	if r.SlowSpeed != 0.01 {
		t.Errorf("SlowSpeed = %v, want the 0.01 floor", r.SlowSpeed)
	}
	if r.OverHitTime != 1 || r.OverWaitTime != 1 || r.OverWinTime != 1 || r.OverForceWinTime != 1 || r.OverTime != 1 {
		t.Errorf("over times = %d %d %d %d %d, want 1 each",
			r.OverHitTime, r.OverWaitTime, r.OverWinTime, r.OverForceWinTime, r.OverTime)
	}

	ok, _ := Parse("[Round]\nslow.speed = 0.5\n" +
		"over.hittime = 3\nover.waittime = 4\nover.wintime = 5\nover.forcewintime = 6\nover.time = 7\n")
	r = ok.Round
	if r.SlowSpeed != 0.5 {
		t.Errorf("SlowSpeed = %v, want 0.5 kept", r.SlowSpeed)
	}
	if r.OverHitTime != 3 || r.OverWaitTime != 4 || r.OverWinTime != 5 || r.OverForceWinTime != 6 || r.OverTime != 7 {
		t.Errorf("over times = %d %d %d %d %d, want 3 4 5 6 7",
			r.OverHitTime, r.OverWaitTime, r.OverWinTime, r.OverForceWinTime, r.OverTime)
	}
}

func TestParse_ReadsComboAutoAlignAndClampsShowSpeedOnBothSides(t *testing.T) {
	lb, _ := Parse("[Combo]\n" +
		"team1.pos = 1,2\n" +
		"team1.autoalign = 0\n" +
		"team1.showspeed = 5\n" +
		"showspeed = 0.2\n" +
		"[Action]\n" +
		"team1.showspeed = 0.3\n" +
		"team2.showspeed = 6\n")

	c1, c2 := lb.Combo[0], lb.Combo[1]
	if c1.AutoAlign || c1.ShowSpeed != 5 {
		t.Errorf("combo 1 = autoalign %v showspeed %v, want false 5", c1.AutoAlign, c1.ShowSpeed)
	}
	if !c2.AutoAlign || c2.ShowSpeed != 1 {
		t.Errorf("combo 2 = autoalign %v showspeed %v, want true 1 (shared key 0.2 raised)", c2.AutoAlign, c2.ShowSpeed)
	}
	if lb.Action[0].ShowSpeed != 1 || lb.Action[1].ShowSpeed != 6 {
		t.Errorf("action showspeed = %v %v, want 1 6", lb.Action[0].ShowSpeed, lb.Action[1].ShowSpeed)
	}
}

func TestIsVersionZero_FollowsIkemenVersionParsing(t *testing.T) {
	cases := map[string]bool{
		"": true, "0": true, "0.0": true, "0.0.7": true, "x": true,
		"0.5": false, "1": false, "1.0": false,
	}
	for version, want := range cases {
		if got := isVersionZero(version); got != want {
			t.Errorf("isVersionZero(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestParse_PicksTheComboSyntaxFromTheLastInfoBeforeTheCombo(t *testing.T) {
	combo := "[Combo]\nteam*.pos = 10,20\n"
	cases := []struct {
		name, src string
		wantPos   [2]int
	}{
		{"info before combo, Ikemen syntax", "[Info]\nikemenversion = 1.0\n" + combo, [2]int{10, 20}},
		{"info after combo, legacy syntax", combo + "[Info]\nikemenversion = 1.0\n", [2]int{0, 0}},
		{"two infos, the last one is legacy", "[Info]\nikemenversion = 1.0\n[Info]\nikemenversion = 0.0\n" + combo, [2]int{0, 0}},
		{"two infos, the last one is Ikemen", "[Info]\nikemenversion = 0.0\n[Info]\nikemenversion = 1.0\n" + combo, [2]int{10, 20}},
	}
	for _, c := range cases {
		lb, _ := Parse(c.src)
		if lb.Combo[0].Pos != c.wantPos {
			t.Errorf("%s: Combo[0].Pos = %v, want %v", c.name, lb.Combo[0].Pos, c.wantPos)
		}
	}
}

// fightscreen.go:3484-3520: each side's win call reads p1. / p2. keys over
// the shared win. ones.
// fightscreen.go:3457-3468 readATS: a side whose pN.win.text, spr or anim
// exists reads its whole call from pN.win.*, otherwise wholly from win.*.
func TestParse_ReadsEachSidesWinCall(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"win.text = \"%s Wins\"\n" +
		"win.displaytime = 90\n" +
		"win.snd = 5,0\n" +
		"p2.win.text = \"%s Wins!\"\n" +
		"p2.win.offset = 3,4\n")
	w1, w2 := lb.Round.Win[0], lb.Round.Win[1]
	if w1.Text.Text != "%s Wins" || w1.DisplayTime != 90 || w1.Sound != (SoundRef{5, 0}) {
		t.Errorf("p1 win = %+v", w1)
	}
	if w2.Text.Text != "%s Wins!" || w2.Text.Layout.Offset != [2]float32{3, 4} {
		t.Errorf("p2 win = %+v, want its own text and offset", w2)
	}
	if w2.DisplayTime != -2 || w2.Sound.Group != -1 {
		t.Errorf("p2 win = %+v, want the defaults, not the shared win.* keys", w2)
	}
	none, _ := Parse("[Round]\n")
	if none.Round.Win[0].DisplayTime != -2 || none.Round.Win[0].Sound.Group != -1 {
		t.Errorf("no win keys: %+v, want the defaults", none.Round.Win[0])
	}
}

func TestParse_APlayerKeyWithoutTextSprOrAnimIsIgnored(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"win.text = \"%s Wins\"\n" +
		"win.snd = 5,0\n" +
		"p1.win.snd = 7,0\n")
	if got := lb.Round.Win[0].Sound; got != (SoundRef{5, 0}) {
		t.Errorf("p1 win sound = %+v, want win.snd 5,0 (no p1.win.text/spr/anim)", got)
	}
}

func TestParse_APlayerSpriteSelectsThePlayerKeys(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"win.text = \"%s Wins\"\n" +
		"p2.win.spr = 3,1\n")
	w2 := lb.Round.Win[1]
	if w2.Text.Text != "" || w2.Element.Sprite != (SpriteRef{3, 1}) {
		t.Errorf("p2 win = %+v, want sprite 3,1 and no shared text", w2)
	}
}

// fightscreen.go:378-396, 640-655: a life bar's front50 shows from 50 % of
// life on, the plain front below; a power bar's frontmax once power is full
// (readPBKeys, resolvePBKey).
func TestParse_PerValueBarElements(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.front.spr = 1,0\n" +
		"p1.front50.spr = 1,50\n" +
		"p1.front80.spr = 1,80\n" +
		"[Powerbar]\n" +
		"p1.front.spr = 2,0\n" +
		"p1.front1000.spr = 2,1\n" +
		"p1.frontmax.spr = 2,9\n")
	life := lb.Life[0].Bar
	for ratio, want := range map[float32]int{0.10: 0, 0.50: 50, 0.79: 50, 1: 80} {
		if got := Pick(life.Front, life.FrontVariants, ratio).Sprite.Image; got != want {
			t.Errorf("life ratio %v: front image %d, want %d", ratio, got, want)
		}
	}
	power := lb.Power[0].Bar
	for value, want := range map[int]int{500: 0, 1500: 1, 3000: 9} {
		if got := PickPower(power.Front, power.FrontVariants, value, 3000).Sprite.Image; got != want {
			t.Errorf("power %v: front image %d, want %d", value, got, want)
		}
	}
	if len(lb.Life[1].FrontVariants) != 0 {
		t.Errorf("p2 variants = %+v, want none", lb.Life[1].FrontVariants)
	}
}

// fightscreen.go:521-526, 358-375: red elements are read like front ones;
// p1.red.value5. is a red value text, never a red element, and p1.red5. is
// never a red value text.
func TestLoad_ReadsRedVariants(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.red.spr = 3,0\n" +
		"p1.red20.spr = 3,20\n" +
		"p1.red5x.spr = 3,99\n" +
		"p1.red.value5.font = 1\n" +
		"p1.red.value5.text = \"R\"\n" +
		"p1.red.value.text = \"%p\"\n" +
		"p2.red0.spr = 4,1\n" +
		"p2.red.spr = 4,0\n")
	p1 := lb.Life[0]
	if p1.Red.Sprite != (SpriteRef{3, 0}) {
		t.Errorf("Red = %+v, want sprite 3,0", p1.Red)
	}
	if len(p1.RedVariants) != 1 || p1.RedVariants[0].From != 20 || p1.RedVariants[0].Element.Sprite.Image != 20 {
		t.Errorf("RedVariants = %+v, want only red20", p1.RedVariants)
	}
	if p1.RedValue.Text != "%p" {
		t.Errorf("RedValue.Text = %q, want %%p", p1.RedValue.Text)
	}
	if len(p1.RedValueVariants) != 1 || p1.RedValueVariants[0].From != 5 || p1.RedValueVariants[0].Text.Text != "R" {
		t.Errorf("RedValueVariants = %+v, want only red.value5", p1.RedValueVariants)
	}
	if len(p1.ValueVariants) != 0 {
		t.Errorf("ValueVariants = %+v, want none: red.value5 is not value5", p1.ValueVariants)
	}
	p2 := lb.Life[1]
	if len(p2.RedVariants) != 1 || p2.RedVariants[0].From != 0 || p2.RedVariants[0].Element.Sprite.Image != 1 {
		t.Errorf("p2 RedVariants = %+v, want an explicit red0 replacing the base", p2.RedVariants)
	}
	if got := PickPoints(p2.Red, p2.RedVariants, 0).Sprite; got != (SpriteRef{4, 1}) {
		t.Errorf("p2 red picked = %v, want 4,1 (variant 0 replaces the base)", got)
	}
}

// fightscreen.go:490-552.
func TestLoad_ReadsLifeShiftWarnValueAndScaleFill(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.shift.spr = 5,1\n" +
		"p1.warn.spr = 6,1\n" +
		"p1.warn.range = 30,10\n" +
		"p1.value.text = \"%d/%p\"\n" +
		"p1.value50.text = \"half\"\n" +
		"p1.valuex.text = \"no\"\n" +
		"p1.scalefill = 1\n")
	p1, p2 := lb.Life[0], lb.Life[1]
	if p1.Shift.Sprite != (SpriteRef{5, 1}) || p1.Warn.Sprite != (SpriteRef{6, 1}) {
		t.Errorf("shift/warn = %v %v", p1.Shift.Sprite, p1.Warn.Sprite)
	}
	if p1.WarnRange != [2]int{30, 10} {
		t.Errorf("WarnRange = %v", p1.WarnRange)
	}
	if p1.Value.Text != "%d/%p" || len(p1.ValueVariants) != 1 || p1.ValueVariants[0].From != 50 {
		t.Errorf("Value = %q, variants = %+v", p1.Value.Text, p1.ValueVariants)
	}
	if !p1.ScaleFill || p2.ScaleFill {
		t.Errorf("ScaleFill = %v %v, want true false", p1.ScaleFill, p2.ScaleFill)
	}
	if p2.Value.Text != "%d" || p2.RedValue.Text != "%d" {
		t.Errorf("default texts = %q %q, want %%d", p2.Value.Text, p2.RedValue.Text)
	}
}

// fightscreen.go:904-1022.
func TestLoad_ReadsPowerCounterAndValueVariants(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.shift.spr = 7,1\n" +
		"p1.counter.text = \"base\"\n" +
		"p1.counter1000.text = \"L1\"\n" +
		"p1.counter01000.text = \"dup\"\n" +
		"p1.COUNTERmax.text = \"M\"\n" +
		"p1.counterfoo.text = \"no\"\n" +
		"p1.value.text = \"%d\"\n" +
		"p1.value2000.text = \"V2\"\n" +
		"p1.valuemax.text = \"VM\"\n" +
		"p1.scalefill = 1\n")
	p1 := lb.Power[0]
	if p1.Shift.Sprite != (SpriteRef{7, 1}) || !p1.ScaleFill {
		t.Errorf("shift = %v scalefill = %v", p1.Shift.Sprite, p1.ScaleFill)
	}
	// Sorted by From like Variant: the max text, whose From is 0, comes first.
	if len(p1.CounterVariants) != 2 {
		t.Fatalf("CounterVariants = %+v, want max and 1000", p1.CounterVariants)
	}
	max, plain := p1.CounterVariants[0], p1.CounterVariants[1]
	if !max.Max || max.Text.Text != "M" {
		t.Errorf("max counter variant = %+v, want text M", max)
	}
	if plain.From != 1000 || plain.Max {
		t.Errorf("counter variant = %+v, want 1000", plain)
	}
	if len(p1.ValueVariants) != 2 || !p1.ValueVariants[0].Max || p1.ValueVariants[1].From != 2000 {
		t.Errorf("ValueVariants = %+v", p1.ValueVariants)
	}
}

func TestLoad_ReadsOneVariantForTwoSpellingsOfAPowerKeyNumber(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.counter1000.text = \"first\"\n" +
		"p1.counter01000.text = \"second\"\n")
	variants := lb.Power[0].CounterVariants
	if len(variants) != 1 || variants[0].From != 1000 {
		t.Fatalf("CounterVariants = %+v, want one at 1000", variants)
	}
}

// fightscreen.go:995-1003: a rounding below 1 is replaced, and the format
// keys are not variants.
func TestLoad_PowerRoundingDefaultsWhenBelowOne(t *testing.T) {
	cases := map[string]struct{ counter, value int }{
		"": {1000, 1},
		"p1.counter.format.rounding = 0\np1.value.format.power.rounding = -4\n":   {1000, 1},
		"p1.counter.format.rounding = 100\np1.value.format.power.rounding = 10\n": {100, 10},
	}
	for body, want := range cases {
		lb, _ := Parse("[Powerbar]\n" + body)
		p := lb.Power[0]
		if p.CounterRounding != want.counter || p.ValueRounding != want.value {
			t.Errorf("%q: rounding = %d %d, want %d %d", body, p.CounterRounding, p.ValueRounding, want.counter, want.value)
		}
		if len(p.CounterVariants) != 0 || len(p.ValueVariants) != 0 {
			t.Errorf("%q: variants = %+v %+v, want none", body, p.CounterVariants, p.ValueVariants)
		}
	}
}

// common.go:1568-1630.
func TestLoad_ReadsPalFXOfAnElementAndAText(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.front.palfx.time = 30\n" +
		"p1.front.palfx.add = 1,2,3\n" +
		"p1.front.palfx.mul = 100,110,120\n" +
		"p1.front.palfx.sinadd = 4,5,6,-60\n" +
		"p1.front.palfx.sinmul = 7,8,9,20\n" +
		"p1.front.palfx.sincolor = 10,-30\n" +
		"p1.front.palfx.sinhue = 11,40\n" +
		"p1.front.palfx.invertall = 1\n" +
		"p1.front.palfx.invertblend = 2\n" +
		"p1.front.palfx.color = 128\n" +
		"p1.front.palfx.hue = 256\n" +
		"p1.value.palfx.add = 9,9,9\n")
	got := lb.Life[0].Front.PalFX
	want := PalFX{
		Time: 30, Add: [3]int{1, 2, 3}, Mul: [3]int{100, 110, 120},
		SinAdd: [3]int{-4, -5, -6}, SinAddCycle: 60,
		SinMul: [3]int{7, 8, 9}, SinMulCycle: 20,
		SinColor: -10, SinColorCycle: 30, SinHue: 11, SinHueCycle: 40,
		InvertAll: true, InvertBlend: 2, Color: 0.5, Hue: 0.5,
	}
	if got != want {
		t.Errorf("front palfx = %+v, want %+v", got, want)
	}
	if lb.Life[0].Value.PalFX.Add != [3]int{9, 9, 9} {
		t.Errorf("value palfx = %+v, want add 9,9,9", lb.Life[0].Value.PalFX)
	}
}

func TestLoad_PalFXDefaultsToTheIdentityEffect(t *testing.T) {
	lb, _ := Parse("")
	want := PalFX{Time: -1, Mul: [3]int{256, 256, 256}, Color: 1}
	if got := lb.Life[0].Front.PalFX; got != want {
		t.Errorf("default palfx = %+v, want %+v", got, want)
	}
	if got := lb.Life[0].Value.PalFX; got != want {
		t.Errorf("default text palfx = %+v, want %+v", got, want)
	}
}

func TestLoad_PalFXKeepsDefaultsForEmptyValues(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.palfx.mul = ,300\np1.front.palfx.color = abc\n")
	got := lb.Life[0].Front.PalFX
	if got.Mul != [3]int{256, 300, 256} || got.Color != 0 {
		t.Errorf("palfx = %+v, want mul 256,300,256 and color 0 (an unparsable number reads as 0)", got)
	}
}

// common.go:1383-1394.
func TestLoad_ReadsAWindowAsPositionAndSize(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.window = 10,20,110,70\n")
	l := lb.Life[0].Front.Layout
	if !l.HasWindow || l.Window != [4]int{10, 20, 100, 50} {
		t.Errorf("window = %v %v, want 10,20,100,50", l.HasWindow, l.Window)
	}
}

func TestLoad_ReadsAWindowWithReversedCorners(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.window = 110,70,10,20\n")
	l := lb.Life[0].Front.Layout
	if !l.HasWindow || l.Window != [4]int{10, 20, 100, 50} {
		t.Errorf("window = %v %v, want 10,20,100,50", l.HasWindow, l.Window)
	}
}

func TestLoad_AWindowIsAbsentWhenNotWritten(t *testing.T) {
	lb, _ := Parse("[Lifebar]\np1.front.window =\n")
	l := lb.Life[0].Front.Layout
	if l.HasWindow || l.Window != [4]int{} {
		t.Errorf("window = %v %v, want none", l.HasWindow, l.Window)
	}
}

// fightscreen.go:4925-4929.
func TestLoad_ReadsDoubleResFromAnyInfoSection(t *testing.T) {
	cases := map[string]bool{
		"":                                false,
		"[Info]\ndoubleres = 1\n":         true,
		"[Info]\ndoubleres = 4\n":         true,
		"[Info]\ndoubleres = 0\n":         false,
		"[Info]\n[Info]\ndoubleres = 1\n": true,
		"[Info]\ndoubleres = 1\n[Info]\n": true,
		"[Info]\ndoubleres = 1\n[Info]\ndoubleres = 0\n": true,
	}
	for src, want := range cases {
		lb, _ := Parse(src)
		if lb.DoubleRes != want {
			t.Errorf("%q: DoubleRes = %v, want %v", src, lb.DoubleRes, want)
		}
	}
}

func TestLoad_ReadsTheRealFixtures(t *testing.T) {
	def, _ := Parse(fixture(t, "ikemen-default-fight.def"))
	if !def.Life[0].ScaleFill || !def.Life[1].ScaleFill {
		t.Errorf("default fight.def: ScaleFill = %v %v, want true", def.Life[0].ScaleFill, def.Life[1].ScaleFill)
	}
	tag := def.Tag.Life[2]
	if !tag.Red.HasSprite || tag.Red.Sprite != (SpriteRef{24, 1}) {
		t.Errorf("default fight.def: [Tag Lifebar] p3 red = %+v, want sprite 24,1", tag.Red)
	}
	if tag.Red.PalFX.SinMul != [3]int{64, 64, 64} || tag.Red.PalFX.SinMulCycle != 60 {
		t.Errorf("default fight.def: p3 red palfx = %+v, want sinmul 64,64,64 over 60", tag.Red.PalFX)
	}
	if def.Life[0].Mid.PalFX.Mul != [3]int{200, 200, 200} {
		t.Errorf("default fight.def: p1 mid palfx = %+v", def.Life[0].Mid.PalFX)
	}

	if got := def.Power[0].CounterVariants; len(got) == 0 || got[len(got)-1].From != 10000 {
		t.Errorf("default fight.def: p1 counter variants = %+v, want ending at 10000", got)
	}

	gms, _ := Parse(fixture(t, "gms-ikemen-go-fixture.def"))
	if !gms.DoubleRes {
		t.Error("gms fixture: DoubleRes = false, want true")
	}
	if got := gms.Guard[0].Front.PalFX.Add; got != [3]int{-256, 0, -256} {
		t.Errorf("gms fixture: p1 guard front palfx add = %v, want -256,0,-256", got)
	}
	if got := gms.Life[0].Shift.PalFX; got.Add != [3]int{40, -70, -200} || got.Color != 0 {
		t.Errorf("gms fixture: p1 shift palfx = %+v", got)
	}
}

// readPBKeys (fightscreen.go:911-935) stores a numeric suffix at its integer
// value and the max key at -1: a suffix reading -1 is the max text, unless a
// "max" spelling exists.
func TestLoad_ASuffixOfMinusOneIsTheMaxVariantOfAPowerBar(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.counter-1.text = \"neg\"\n" +
		"p1.front-1.spr = 2,7\n" +
		"p1.value-2.text = \"dropped\"\n" +
		"p2.counter-1.text = \"neg\"\n" +
		"p2.countermax.text = \"max\"\n" +
		"p2.front-1.spr = 2,7\n" +
		"p2.frontmax.spr = 2,8\n")
	p1, p2 := lb.Power[0], lb.Power[1]
	if len(p1.CounterVariants) != 1 || !p1.CounterVariants[0].Max || p1.CounterVariants[0].Text.Text != "neg" {
		t.Errorf("p1 CounterVariants = %+v, want the -1 text as max", p1.CounterVariants)
	}
	if len(p1.FrontVariants) != 1 || !p1.FrontVariants[0].Max || p1.FrontVariants[0].Element.Sprite.Image != 7 {
		t.Errorf("p1 FrontVariants = %+v, want front-1 as max", p1.FrontVariants)
	}
	if len(p1.ValueVariants) != 0 {
		t.Errorf("p1 ValueVariants = %+v, want none: -2 is dropped", p1.ValueVariants)
	}
	if len(p2.CounterVariants) != 1 || p2.CounterVariants[0].Text.Text != "max" {
		t.Errorf("p2 CounterVariants = %+v, want the max spelling", p2.CounterVariants)
	}
	if len(p2.FrontVariants) != 1 || p2.FrontVariants[0].Element.Sprite.Image != 8 {
		t.Errorf("p2 FrontVariants = %+v, want the max spelling", p2.FrontVariants)
	}
}

// fightscreen.go:378-396: the key counts the player number's digits, so
// p1.bg150.* is keyed 150 and read from p1.bg1150. (absent: empty), never
// shown; p1.bg230.* likewise. p2.bg1150.* is keyed 1150 and read from
// p2.bg11150., so no bg1 variant ever has an element.
func TestParse_LifeBgVariantsAreKeyedAsIkemenGO(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.bg1.spr = 1,0\n" +
		"p1.bg150.spr = 1,50\n" +
		"p1.bg2.spr = 2,0\n" +
		"p1.bg230.spr = 2,30\n" +
		"p2.bg1.spr = 3,0\n" +
		"p2.bg1150.spr = 3,7\n")
	p1 := lb.Life[0].Bar
	if len(p1.Bg1Variants) != 1 || p1.Bg1Variants[0].From != 150 || p1.Bg1Variants[0].Element.HasSprite {
		t.Errorf("p1 Bg1Variants = %+v, want one keyed 150 with an empty element", p1.Bg1Variants)
	}
	if len(p1.Bg2Variants) != 1 || p1.Bg2Variants[0].From != 230 || p1.Bg2Variants[0].Element.HasSprite {
		t.Errorf("p1 Bg2Variants = %+v, want one keyed 230 with an empty element", p1.Bg2Variants)
	}
	if got := Pick(p1.Bg1, p1.Bg1Variants, 1).Sprite; got != (SpriteRef{1, 0}) {
		t.Errorf("p1 bg1 at full life = %v, want the base 1,0", got)
	}
	p2 := lb.Life[1].Bar
	if len(p2.Bg1Variants) != 1 || p2.Bg1Variants[0].From != 1150 || p2.Bg1Variants[0].Element.HasSprite {
		t.Errorf("p2 Bg1Variants = %+v, want one keyed 1150 with an empty element", p2.Bg1Variants)
	}
}

// fightscreen.go:386-392: p1.front050. is keyed 50 and read from p1.front50.,
// so only front50.* gives it an element.
// fightscreen.go:378-396: p1.bg020. is keyed 20 and read from p1.bg020., so a
// bg0 variant has its element. (A bg1 or bg2 variant never does: the digit of
// the name joins the value, so the key read is always another one.)
func TestParse_ABg0VariantReadsItsOwnElement(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.bg020.spr = 7,20\n")
	got := lb.Life[0].Bg0Variants
	if len(got) != 1 || got[0].From != 20 || got[0].Element.Sprite != (SpriteRef{7, 20}) {
		t.Errorf("p1 Bg0Variants = %+v, want one keyed 20 reading bg020.", got)
	}
}

func TestParse_ALeadingZeroVariantIsReadFromTheUnpaddedKey(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.front050.spr = 1,99\n" +
		"p2.front050.spr = 2,99\n" +
		"p2.front50.spr = 2,50\n")
	p1 := lb.Life[0].FrontVariants
	if len(p1) != 1 || p1[0].From != 50 || p1[0].Element.HasSprite {
		t.Errorf("p1 FrontVariants = %+v, want one keyed 50 with an empty element", p1)
	}
	p2 := lb.Life[1].FrontVariants
	if len(p2) != 1 || p2[0].From != 50 || p2[0].Element.Sprite != (SpriteRef{2, 50}) {
		t.Errorf("p2 FrontVariants = %+v, want one keyed 50 reading front50.", p2)
	}
}

// fightscreen.go:385: a key without exactly 2 digit runs is ignored.
func TestParse_AVariantKeyWithThreeDigitRunsIsIgnored(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.front20.5.spr = 1,1\n" +
		"p1.front30x.spr = 1,2\n" +
		"p1.front40.spr = 1,40\n")
	got := lb.Life[0].FrontVariants
	if len(got) != 1 || got[0].From != 40 {
		t.Errorf("FrontVariants = %+v, want only front40", got)
	}
}

// fightscreen.go:358-375: a red key counts when its digit runs number exactly
// two (the player's included); the value is the second run, and the element
// is read from the value written without leading zeros.
func TestLoad_ReadsRedVariantsFromTheKeyOfTheirValue(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.red050.spr = 3,1\n" +
		"p1.red50.spr = 3,2\n" +
		"p1.red10.spr = 3,3\n" +
		"p1.red010.spr = 3,4\n" +
		"p1.red20.5.spr = 3,5\n")
	variants := lb.Life[0].RedVariants
	if len(variants) != 2 {
		t.Fatalf("RedVariants = %+v, want only 10 and 50", variants)
	}
	if variants[0].From != 10 || variants[1].From != 50 {
		t.Errorf("RedVariants From = %d %d, want 10 50", variants[0].From, variants[1].From)
	}
	if got := variants[1].Element.Sprite; got != (SpriteRef{3, 2}) {
		t.Errorf("variant 50 sprite = %v, want 3,2 read from red50 rather than red050", got)
	}
	if got := variants[0].Element.Sprite; got != (SpriteRef{3, 3}) {
		t.Errorf("variant 10 sprite = %v, want 3,3 read from red10", got)
	}
}

// fightscreen.go:399-415: a value text is keyed by the last digit run of its
// key and read from the value written without leading zeros.
func TestLoad_ReadsValueTextVariantsFromTheKeyOfTheirValue(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.value050.text = \"zero-padded\"\n" +
		"p1.value50.text = \"plain\"\n" +
		"p1.red.value070.text = \"red zero-padded\"\n" +
		"p1.red.value70.text = \"red plain\"\n")
	p1 := lb.Life[0]
	if len(p1.ValueVariants) != 1 || p1.ValueVariants[0].From != 50 || p1.ValueVariants[0].Text.Text != "plain" {
		t.Errorf("ValueVariants = %+v, want one from 50 reading value50", p1.ValueVariants)
	}
	if len(p1.RedValueVariants) != 1 || p1.RedValueVariants[0].From != 70 || p1.RedValueVariants[0].Text.Text != "red plain" {
		t.Errorf("RedValueVariants = %+v, want one from 70 reading red.value70", p1.RedValueVariants)
	}
}

func TestLoad_SortsValueTextVariantsAndPicksTheHighestReached(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.value.text = \"base\"\n" +
		"p1.value60.text = \"sixty\"\n" +
		"p1.value10.text = \"ten\"\n" +
		"p1.value30.text = \"thirty\"\n")
	p1 := lb.Life[0]
	var froms []int
	for _, v := range p1.ValueVariants {
		froms = append(froms, v.From)
	}
	if !reflect.DeepEqual(froms, []int{10, 30, 60}) {
		t.Fatalf("ValueVariants From = %v, want 10 30 60", froms)
	}
	for ratio, want := range map[float32]string{0.05: "base", 0.35: "thirty", 0.30: "thirty", 0.60: "sixty"} {
		if got := PickText(p1.Value, p1.ValueVariants, ratio).Text; got != want {
			t.Errorf("ratio %v: %q, want %q", ratio, got, want)
		}
	}
}

// fightscreen.go:911-935: readPBKeys keeps a single max entry.
func TestLoad_ReadsOneMaxVariantWhateverTheKeysOfItsText(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.countermax.font = 1\n" +
		"p1.countermax.text = \"M\"\n")
	variants := lb.Power[0].CounterVariants
	if len(variants) != 1 || !variants[0].Max {
		t.Fatalf("CounterVariants = %+v, want exactly one max", variants)
	}
}

// readPBKeys (fightscreen.go:911-935) keeps one key per integer; of two
// spellings the first in sorted key order stands in for Ikemen GO's map order.
func TestLoad_ReadsOnePowerElementVariantForTwoSpellingsOfANumber(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.front5.spr = 1,5\n" +
		"p1.front05.spr = 1,6\n")
	got := lb.Power[0].FrontVariants
	if len(got) != 1 || got[0].From != 5 || got[0].Element.Sprite != (SpriteRef{1, 6}) {
		t.Errorf("FrontVariants = %+v, want one from 5 reading front05 (first in key order)", got)
	}
}

// IsNumeric is ParseFloat and Atoi reads the leading digits: front1e2 is a
// variant from 1.
func TestLoad_ReadsAPowerElementKeyThatParsesAsAFloat(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.front1e2.spr = 1,9\n")
	got := lb.Power[0].FrontVariants
	if len(got) != 1 || got[0].From != 1 || got[0].Element.Sprite != (SpriteRef{1, 9}) {
		t.Errorf("FrontVariants = %+v, want one from 1 reading front1e2", got)
	}
}

// fightscreen.go:406-407: a value text takes the last digit run of its key.
func TestLoad_ValueTextWithThreeDigitRunsIsKeyedByTheLastRun(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.value20.5.text = \"x\"\n" +
		"p2.value20.5.text = \"x\"\n" +
		"p2.value5.text = \"five\"\n")
	p1 := lb.Life[0].ValueVariants
	if len(p1) != 1 || p1[0].From != 5 || p1[0].Text.Text != "%d" {
		t.Errorf("p1 ValueVariants = %+v, want one from 5 with the default text", p1)
	}
	p2 := lb.Life[1].ValueVariants
	if len(p2) != 1 || p2[0].From != 5 || p2[0].Text.Text != "five" {
		t.Errorf("p2 ValueVariants = %+v, want one from 5 reading value5", p2)
	}
}

func TestLoad_ZeroPaddedRedVariantAloneKeepsTheDefaultElement(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.red050.spr = 3,1\n")
	got := lb.Life[0].RedVariants
	if len(got) != 1 || got[0].From != 50 || got[0].Element.HasSprite {
		t.Errorf("RedVariants = %+v, want one keyed 50 with an empty element", got)
	}
}

func TestLoad_ZeroPaddedValueTextAloneKeepsTheDefaultText(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.value050.text = \"zero-padded\"\n")
	got := lb.Life[0].ValueVariants
	if len(got) != 1 || got[0].From != 50 || got[0].Text.Text != "%d" {
		t.Errorf("ValueVariants = %+v, want one from 50 with the default text", got)
	}
}

// fightscreen.go:2409-2412, 2435-2450: [Time] counterN. are texts that replace
// the counter when the seconds left reach N, the highest reached winning; the
// default fight.def shrinks its timer this way from 11 seconds up.
func TestLoad_ReadsTheTimeCounterVariants(t *testing.T) {
	lb, _ := Parse("[Time]\n" +
		"counter.scale = 2,2\n" +
		"counter10.scale = 3,3\n" +
		"counter11.scale = 4,4\n" +
		"counter1.offset = 0,5\n")
	var got []int
	for _, v := range lb.Time.CounterVariants {
		got = append(got, v.From)
	}
	if want := []int{1, 10, 11}; !slices.Equal(got, want) {
		t.Fatalf("variants from %v, want %v", got, want)
	}
	for points, want := range map[int]float32{0: 2, 1: 1, 9: 1, 10: 3, 11: 4, 97: 4} {
		if got := PickTextPoints(lb.Time.Counter, lb.Time.CounterVariants, points).Layout.Scale[0]; got != want {
			t.Errorf("seconds left %d: counter scale %v, want %v", points, got, want)
		}
	}
}

func TestParse_ReadsXShearOfAnElement(t *testing.T) {
	lb, _ := Parse("[Lifebar]\n" +
		"p1.bg0.xshear = 3\n" +
		"p2.bg0.xshear = -1.5\n")

	if got := lb.Life[0].Bg0.Layout.XShear; got != 3 {
		t.Errorf("p1 bg0 xshear = %v, want 3", got)
	}
	if got := lb.Life[1].Bg0.Layout.XShear; got != -1.5 {
		t.Errorf("p2 bg0 xshear = %v, want -1.5", got)
	}
	if got := lb.Life[0].Front.Layout.XShear; got != 0 {
		t.Errorf("p1 front xshear = %v, want 0 when the key is absent", got)
	}
}

func TestParse_ReadsXShearOfTheDefaultLifebarsBars(t *testing.T) {
	lb, _ := Parse(fixture(t, "ikemen-default-fight.def"))

	if got := lb.Life[0].Front.Layout.XShear; got != 3 {
		t.Errorf("p1 front xshear = %v, want 3 (p1.front.xshear = 3, line 87)", got)
	}
	if got := lb.Life[1].Front.Layout.XShear; got != -3 {
		t.Errorf("p2 front xshear = %v, want -3 (p2.front.xshear = -3, line 124)", got)
	}
}

const actionSource = "[Info]\nlocalcoord = 320,240\n[Begin Action 400]\n400,0, 0,0, -1\n" +
	"[Action]\n" +
	"team1.bg.anim = 400\nteam1.bg.offset = 25,1\nteam1.bg.scale = 0.5,0.5\nteam1.bg.layerno = 1\n" +
	"team1.front.spr = 9,9\nteam1.front.anim = 400\nteam1.front.offset = 3,4\n" +
	"team2.bg.spr = 7,1\n"

func TestParse_ReadsTheBackgroundAndFrontOfAMessage(t *testing.T) {
	lb, _ := Parse(actionSource)

	bg := lb.Action[0].Bg
	if !bg.HasAnim || bg.Anim != 400 || bg.Layout.Offset != [2]float32{25, 1} || bg.Layout.Scale != [2]float32{0.5, 0.5} || bg.Layout.LayerNo != 1 {
		t.Errorf("team 1 bg = %+v, want anim 400 at offset 25,1 scale 0.5 layer 1", bg)
	}
	if bg := lb.Action[1].Bg; !bg.HasSprite || bg.Sprite != (SpriteRef{Group: 7, Image: 1}) || bg.Layout.LayerNo != 2 {
		t.Errorf("team 2 bg = %+v, want sprite 7,1 on the default layer 2", bg)
	}
}

// Ikemen GO deletes the anim and spr keys of the front before it reads it
// (appendAction, fightscreen.go:6094-6095): the message gives them.
func TestParse_ReadsTheFrontOfAMessageWithoutItsSpriteOrAnim(t *testing.T) {
	lb, _ := Parse(actionSource)

	front := lb.Action[0].Front
	if front.HasSprite || front.HasAnim {
		t.Errorf("front = %+v, want neither a sprite nor an anim", front)
	}
	if front.Layout.Offset != [2]float32{3, 4} || front.Layout.LayerNo != 2 {
		t.Errorf("front layout = %+v, want offset 3,4 on the default layer 2", front.Layout)
	}
}

func TestParse_SaysWhetherTheFileHasAnActionSection(t *testing.T) {
	with, _ := Parse(actionSource)
	without, _ := Parse("[Info]\nlocalcoord = 320,240\n")

	if !with.HasAction {
		t.Error("HasAction = false for a file with [Action]")
	}
	if without.HasAction {
		t.Error("HasAction = true for a file without [Action]")
	}
}

const comboSource = "[Info]\nlocalcoord = 320,240\n[Combo]\nteam1.pos = 10,20\nteam1.counter.font = 6,0,0\nteam1.counter10.font = 7,1,0\n" +
	"team1.text.text = \"HITS!\\n%p%\"\nteam1.text.font = 8,0,0\nteam1.text20.text = \"MANY\"\nteam1.text20.font = 8,2,0\n" +
	"team1.text20.spr = 5,6\nteam1.text.anim = 9\nformat.decimal.places = 1\nformat.decimal.separator = \",\"\n" +
	"[Begin Action 9]\n9,0, 0,0, 1\n"

// A combo reads its counterN. and textN. texts (readMultipleFSText), the
// animation or sprite of its texts, and the decimal format of %p.
func TestParse_ReadsTheVariantsAndTheFormatOfAComboText(t *testing.T) {
	co := parseSource(t, comboSource).Combo[0]

	if len(co.CounterVariants) != 1 || co.CounterVariants[0].From != 10 || co.CounterVariants[0].Text.Font.No != 7 || co.CounterVariants[0].Text.Font.Bank != 1 || co.CounterVariants[0].Text.Layout.LayerNo != 2 {
		t.Errorf("counter variants = %+v, want counter10 in font 7 bank 1 on layer 2", co.CounterVariants)
	}
	if len(co.TextVariants) != 1 || co.TextVariants[0].From != 20 || co.TextVariants[0].Text.Text != "MANY" {
		t.Errorf("text variants = %+v, want text20 MANY", co.TextVariants)
	}
	if co.Text.Text != `HITS!\n%p%` {
		t.Errorf("text = %q, want the \\n and %%p kept as written", co.Text.Text)
	}
	if !co.TextAnim.HasAnim || co.TextAnim.Anim != 9 {
		t.Errorf("text anim = %+v, want anim 9", co.TextAnim)
	}
	if len(co.TextAnimVariants) != 1 || co.TextAnimVariants[0].From != 20 || co.TextAnimVariants[0].Element.Sprite != (SpriteRef{Group: 5, Image: 6}) {
		t.Errorf("text anim variants = %+v, want text20's sprite 5,6", co.TextAnimVariants)
	}
	if co.DecimalPlaces != 1 || co.DecimalSeparator != "," {
		t.Errorf("decimal format = %d %q, want 1 and \",\"", co.DecimalPlaces, co.DecimalSeparator)
	}
}

func parseSource(t *testing.T, src string) Lifebar {
	t.Helper()
	lb, _ := Parse(src)
	return lb
}

// A call is drawn over the layers bg0 to bg31 and under its top layer
// (fightscreen.go:3359-3374, 3376-3380, 3388-3414): the layers that name
// nothing are not kept, the others stay in order.
func TestParse_ReadsTheBackgroundLayersAndTheTopOfEachCall(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"fight.bg1.spr = 5,1\n" +
		"fight.bg3.spr = 5,3\n" +
		"fight.top.spr = 5,9\n" +
		"round.single.bg0.spr = 6,0\n" +
		"round.default.top.spr = 6,9\n" +
		"ko.bg31.spr = 7,31\n" +
		"p2.win.bg2.spr = 8,2\n" +
		"p2.win.text = \"%s\"\n")

	r := lb.Round
	if got := spritesOf(r.Fight.Bg); !slices.Equal(got, []SpriteRef{{5, 1}, {5, 3}}) {
		t.Errorf("fight layers = %v, want [{5 1} {5 3}]", got)
	}
	if !r.Fight.Top.HasSprite || r.Fight.Top.Sprite != (SpriteRef{5, 9}) {
		t.Errorf("fight top = %+v, want sprite 5,9", r.Fight.Top)
	}
	if got := spritesOf(r.RoundSingle.Bg); !slices.Equal(got, []SpriteRef{{6, 0}}) {
		t.Errorf("round.single layers = %v, want [{6 0}]", got)
	}
	if r.RoundDefault.Top.Sprite != (SpriteRef{6, 9}) {
		t.Errorf("round.default top = %+v, want sprite 6,9", r.RoundDefault.Top)
	}
	if got := spritesOf(r.Ko.Bg); !slices.Equal(got, []SpriteRef{{7, 31}}) {
		t.Errorf("ko layers = %v, want [{7 31}]", got)
	}
	if got := spritesOf(r.Win[1].Bg); !slices.Equal(got, []SpriteRef{{8, 2}}) {
		t.Errorf("player 2's win layers = %v, want [{8 2}]", got)
	}
	if len(r.Win[0].Bg) != 0 || len(r.Dko.Bg) != 0 {
		t.Errorf("layers where none are written: win 1 %v, dko %v", r.Win[0].Bg, r.Dko.Bg)
	}
}

func spritesOf(layers []Element) []SpriteRef {
	var out []SpriteRef
	for _, e := range layers {
		out = append(out, e.Sprite)
	}
	return out
}

// The power bar's level sounds: levelN.snd for N 1 to 9 and levelmax.snd, the
// player's own key first and the shared one when it has none, -1 for none
// (fightscreen.go:1006-1016). 17 of the 19 real lifebars of the corpus write them.
func TestParse_ReadsThePowerBarLevelSounds(t *testing.T) {
	lb, _ := Parse("[Powerbar]\n" +
		"p1.level1.snd = 11, 1\n" +
		"level1.snd = 5, 6\n" +
		"level2.snd = 7, 8\n" +
		"p2.level9.snd = 9, 99\n" +
		"p1.levelmax.snd = 20, 21\n" +
		"levelmax.snd = 30, 31\n")

	one, two := lb.Power[0], lb.Power[1]
	if one.LevelSnd[0] != (SoundRef{Group: 11, Number: 1}) || two.LevelSnd[0] != (SoundRef{Group: 5, Number: 6}) {
		t.Errorf("level1.snd = %+v and %+v, want the player's own, then the shared one", one.LevelSnd[0], two.LevelSnd[0])
	}
	if one.LevelSnd[1] != (SoundRef{Group: 7, Number: 8}) || two.LevelSnd[8] != (SoundRef{Group: 9, Number: 99}) {
		t.Errorf("level2.snd = %+v, level9.snd of player 2 = %+v", one.LevelSnd[1], two.LevelSnd[8])
	}
	if one.LevelSnd[2] != (SoundRef{Group: -1, Number: -1}) || one.LevelSnd[8] != (SoundRef{Group: -1, Number: -1}) {
		t.Errorf("a level with no sound = %+v, want -1, -1", one.LevelSnd[2])
	}
	if one.LevelMaxSnd != (SoundRef{Group: 20, Number: 21}) || two.LevelMaxSnd != (SoundRef{Group: 30, Number: 31}) {
		t.Errorf("levelmax.snd = %+v and %+v", one.LevelMaxSnd, two.LevelMaxSnd)
	}
}

// A fight screen with no [Info] localcoord takes the screenpack's (fightscreen.go:4879-4892);
// the library does not know the screenpack, the host says it, 320 x 240 when it does not.
func TestParseWith_GivesALifebarWithoutLocalcoordTheMotifs(t *testing.T) {
	motif := Options{MotifLocalcoord: [2]int{1280, 720}}

	for _, c := range []struct {
		name, src string
		opts      Options
		want      [2]int
	}{
		{"none given", "[Lifebar]\np1.pos = 1,1\n", Options{}, [2]int{320, 240}},
		{"the motif's", "[Lifebar]\np1.pos = 1,1\n", motif, [2]int{1280, 720}},
		{"its own beats the motif's", "[Info]\nlocalcoord = 640,480\n[Lifebar]\n", motif, [2]int{640, 480}},
		{"written before any section is not read", " Localcoord = 640,480\n[Lifebar]\n", motif, [2]int{1280, 720}},
		{"half given is none", "[Lifebar]\n", Options{MotifLocalcoord: [2]int{1280, 0}}, [2]int{320, 240}},
	} {
		lb, _ := ParseWith(c.src, c.opts)
		if lb.Localcoord != c.want {
			t.Errorf("%s: Localcoord = %v, want %v", c.name, lb.Localcoord, c.want)
		}
	}
	plain, _ := Parse("[Lifebar]\n")
	if plain.Localcoord != [2]int{320, 240} {
		t.Errorf("Parse: Localcoord = %v, want 320 x 240 as before", plain.Localcoord)
	}
}

// [WinCount] (fightscreen.go:4649): a text per player with %s for the wins, a
// background and a top, drawn in the game modes it lists as enabled.
func TestParse_ReadsTheWinCountOfEachPlayerAndTheModesItShowsIn(t *testing.T) {
	lb, _ := Parse("[WinCount]\n" +
		"p1.pos = 141,8\n" +
		"p1.text.font = 3,0,-1\n" +
		"p1.text.text = WINS %s\n" +
		"p1.enabled.versus = 1\n" +
		"p1.enabled.versuscoop = 0\n" +
		"p2.pos = 178,8\n" +
		"p2.text.font = 3,0,1\n" +
		"p2.text.text = WINS %s\n" +
		"p2.enabled.versus = 1\n" +
		"p2.enabled.watch = 1\n")

	one, two := lb.WinCount[0], lb.WinCount[1]
	if one.Pos != [2]int{141, 8} || one.Text.Font.No != 3 || one.Text.Text != "WINS %s" {
		t.Errorf("player 1 = %+v", one)
	}
	if !one.Enabled["versus"] || one.Enabled["versuscoop"] || one.Enabled["watch"] {
		t.Errorf("player 1 enabled = %v, want versus only", one.Enabled)
	}
	if two.Pos != [2]int{178, 8} || !two.Enabled["versus"] || !two.Enabled["watch"] {
		t.Errorf("player 2 = %+v", two)
	}
	plain, warnings := Parse("[Lifebar]\n")
	if plain.WinCount[0].Text.Font.No != -1 || len(warnings) != 0 {
		t.Errorf("no [WinCount]: %+v, warnings %v", plain.WinCount[0], warnings)
	}
}

// [Info] mugenversion and ikemenversion are exported as written, and the 10-tick
// delay Ikemen GO adds to the KO, double KO and time over calls is for a
// lifebar whose ikemenversion has a major and a minor number of 0, or is absent (fightscreen.go:3856-3860, 4159-4162).
func TestParse_ExportsTheVersionsAndTheDelayOfTheFinishCalls(t *testing.T) {
	for _, c := range []struct {
		name, src       string
		mugen, ikemen   string
		delay           int
		isIkemenLifebar bool
	}{
		{"none", "[Lifebar]\n", "", "", 10, false},
		{"mugen only", "[Info]\nmugenversion = 1.1\n", "1.1", "", 10, false},
		{"ikemen 0.98 has a minor version", "[Info]\nikemenversion = 0.98\n", "", "0.98", 0, true},
		{"ikemen 0.0.1", "[Info]\nikemenversion = 0.0.1\n", "", "0.0.1", 10, false},
		{"ikemen 1.0", "[Info]\nmugenversion = 1.0\nikemenversion = 1.0\n", "1.0", "1.0", 0, true},
		{"ikemen 0 alone", "[Info]\nikemenversion = 0\n", "", "0", 10, false},
		{"ikemen 0.0", "[Info]\nikemenversion = 0.0\n", "", "0.0", 10, false},
		{"ikemen 2", "[Info]\nikemenversion = 2\n", "", "2", 0, true},
		{"only the first [Info] counts", "[Info]\nikemenversion = 1.0\n[Info]\nikemenversion = 0.5\n", "", "1.0", 0, true},
	} {
		lb, _ := Parse(c.src)
		if lb.MugenVersion != c.mugen || lb.IkemenVersion != c.ikemen {
			t.Errorf("%s: versions = %q, %q; want %q, %q", c.name, lb.MugenVersion, lb.IkemenVersion, c.mugen, c.ikemen)
		}
		if lb.FinishCallDelay() != c.delay {
			t.Errorf("%s: FinishCallDelay = %d, want %d", c.name, lb.FinishCallDelay(), c.delay)
		}
	}
}

// [Timer], [Match] (one for both sides) and [Score], [AILevel] (one per player)
// with their formats and the modes they show in (fightscreen.go:4337-4650).
func TestParse_ReadsTheTimerMatchScoreAndAILevelSections(t *testing.T) {
	lb, _ := Parse("[Timer]\npos = 141,8\ntext.font = 3,0,-1\ntext.text = TIME:%m:%s.%x\nenabled.timeattack = 1\nenabled.timechallenge = 1\n" +
		"[Match]\npos = 100,9\ntext.text = STAGE %s\nenabled.survival = 1\n" +
		"[Score]\np1.pos = 10,11\np1.text.text = %s\np1.enabled.arcade = 1\np2.pos = 20,11\np2.enabled.training = 1\n" +
		"format.integer.separator = ,\nformat.decimal.separator = :\nformat.integer.pad = 6\nformat.decimal.places = 2\nscore.min = -5\nscore.max = 99999.5\n" +
		"[AILevel]\np1.pos = 1,2\np1.text.text = CPU-%s\np1.enabled.watch = 1\nformat.decimal.places = 1\n")

	if lb.Timer.Pos != [2]int{141, 8} || lb.Timer.Text.Text != "TIME:%m:%s.%x" || !lb.Timer.Enabled["timeattack"] || !lb.Timer.Enabled["timechallenge"] {
		t.Errorf("timer = %+v", lb.Timer)
	}
	if lb.Match.Pos != [2]int{100, 9} || !lb.Match.Enabled["survival"] || lb.Match.Enabled["arcade"] {
		t.Errorf("match = %+v", lb.Match)
	}
	one, two := lb.Score[0], lb.Score[1]
	if one.Pos != [2]int{10, 11} || !one.Enabled["arcade"] || one.Enabled["training"] || !two.Enabled["training"] {
		t.Errorf("scores = %+v, %+v", one, two)
	}
	if one.IntegerSeparator != "," || one.DecimalSeparator != ":" || one.IntegerPad != 6 || one.DecimalPlaces != 2 || one.Min != -5 || one.Max != 99999.5 {
		t.Errorf("score format = %+v", one)
	}
	if lb.AILevel[0].Pos != [2]int{1, 2} || !lb.AILevel[0].Enabled["watch"] || lb.AILevel[0].DecimalPlaces != 1 {
		t.Errorf("ailevel = %+v", lb.AILevel[0])
	}
	plain, warnings := Parse("[Lifebar]\n")
	if plain.Score[0].DecimalSeparator != "." || plain.Score[0].IntegerSeparator != "" || len(warnings) != 0 {
		t.Errorf("defaults: %+v, warnings %v", plain.Score[0], warnings)
	}
}

// [Round] fadein.* and fadeout.* are read as readLbFade does (fightscreen.go:3319):
// 30 ticks, black and no action when the lifebar says nothing, and an action only
// when the lifebar has it.
func TestParse_RoundFadesDefaultToThirtyTicksOfBlackAndReadTheirKeys(t *testing.T) {
	lb, _ := Parse("[Round]\nfadein.time = 12\nfadein.col = 10, 20, 30\nfadeout.anim = 7\nfadeout.time = 0\n\n[Begin Action 7]\n0,0, 0,0, 3\n")
	if got, want := lb.Round.FadeIn, (Fade{Time: 12, Col: [3]int{10, 20, 30}, Anim: -1}); got != want {
		t.Errorf("fade in = %+v, want %+v", got, want)
	}
	if got, want := lb.Round.FadeOut, (Fade{Time: 0, HasAnim: true, Anim: 7}); got != want {
		t.Errorf("fade out = %+v, want %+v", got, want)
	}
	plain, _ := Parse("[Round]\npos = 1, 2\n")
	if got, want := plain.Round.FadeIn, (Fade{Time: 30, Anim: -1}); got != want {
		t.Errorf("default fade in = %+v, want %+v", got, want)
	}
}

// Each part of a side's win call picks the side's own keys or the shared ones by
// itself (readATS and readLayout, fightscreen.go:3463-3484), and the layers are
// on layer 1 by default (fightscreen.go:3469).
func TestParse_TheLayersOfAWinCallComeFromTheSideOrFromTheSharedKeys(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"p1.win.text = \"%s!\"\n" +
		"win.bg0.spr = 8,0\n" +
		"win.bg1.spr = 8,1\n" +
		"p1.win.bg1.spr = 9,1\n" +
		"win.top.spr = 8,2\n" +
		"draw.bg0.spr = 8,3\n" +
		"ko.bg0.spr = 8,4\n")
	r := lb.Round
	if got := spritesOf(r.Win[0].Bg); !slices.Equal(got, []SpriteRef{{8, 0}, {9, 1}}) {
		t.Errorf("p1 win layers = %v, want win.bg0 then p1.win.bg1", got)
	}
	if got := r.Win[0].Top.Sprite; got != (SpriteRef{8, 2}) {
		t.Errorf("p1 win top = %v, want win.top", got)
	}
	if got := spritesOf(r.Win[1].Bg); !slices.Equal(got, []SpriteRef{{8, 0}, {8, 1}}) {
		t.Errorf("p2 win layers = %v, want the shared ones", got)
	}
	layers := [3]int{r.Win[0].Bg[0].Layout.LayerNo, r.Draw.Bg[0].Layout.LayerNo, r.Ko.Bg[0].Layout.LayerNo}
	if layers != [3]int{1, 1, 2} {
		t.Errorf("default layer of the win, draw and KO backgrounds = %v, want 1, 1, 2", layers)
	}
}

// The calls of three and four take the one of two when they are not written; the
// second side is read last and takes both sides of it (fightscreen.go:3498-3521).
func TestParse_TheWinCallsOfATeam(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"win.text = \"One\"\n" +
		"win2.text = \"Two\"\n" +
		"p1.win3.text = \"Three of the first side\"\n" +
		"p2.win4.text = \"Four of the second side\"\n")
	var got [3][2]string
	for size, calls := range lb.Round.WinTeam {
		for side := range calls {
			got[size][side] = calls[side].Text.Text
		}
	}
	want := [3][2]string{{"Two", "Two"}, {"Two", "Two"}, {"Two", "Four of the second side"}}
	if got != want {
		t.Errorf("win2, win3 and win4 = %q, want %q", got, want)
	}
	none, _ := Parse("[Round]\nwin.text = \"One\"\n")
	if got := none.Round.WinTeam[0][0].Text.Text; got != "" {
		t.Errorf("win2 not written = %q, want nothing: it does not take win", got)
	}
}

func TestParse_TheCallsAgainstTheComputerAreNilWhenNotWritten(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"p1.ai.win.text = \"Continue?\"\n" +
		"ai.lose2.spr = 4,0\n" +
		"p1.ai.lose3.displaytime = 9\n")
	r := lb.Round
	if r.AIWin[0][0] == nil || r.AIWin[0][0].Text.Text != "Continue?" {
		t.Errorf("p1.ai.win = %+v, want its text", r.AIWin[0][0])
	}
	if r.AIWin[0][1] != nil || r.AIWin[1][0] != nil || r.AILose[0][0] != nil {
		t.Errorf("calls nobody wrote are there: %v %v %v", r.AIWin[0][1], r.AIWin[1][0], r.AILose[0][0])
	}
	for size := 1; size < 4; size++ {
		if got := r.AILose[size][0]; got == nil || got.Element.Sprite != (SpriteRef{4, 0}) {
			t.Errorf("ai.lose of a team of %d = %+v, want ai.lose2", size+1, got)
		}
	}
}

func TestParse_ReadsTheCallsOfEachWinType(t *testing.T) {
	lb, _ := Parse("[Round]\n" +
		"p1.perfect.pos = 3,4\n" +
		"p1.perfect.text.text = \"Perfect\"\n" +
		"p1.perfect.text.font = 2,1\n" +
		"p1.perfect.bg.anim = 7\n" +
		"p1.perfect.time = 12\n" +
		"p1.perfect.displaytime = 125\n" +
		"p1.perfect.snd = 5,1\n" +
		"p2.teammate.bg.spr = 60,1\n" +
		"[Begin Action 7]\n1,0, 0,0, 5\n")
	perfect := lb.Round.WinTypes[0].Perfect
	if perfect.Pos != [2]int{3, 4} || perfect.Text.Text != "Perfect" || perfect.Text.Font.No != 2 || !perfect.Bg.HasAnim {
		t.Errorf("p1.perfect = %+v", perfect)
	}
	if perfect.Time != 12 || perfect.SndTime != 12 || perfect.DisplayTime != 125 || perfect.Sound != (SoundRef{5, 1}) {
		t.Errorf("p1.perfect times and sound = %d, %d, %d, %v; want 12, 12 (its time), 125, 5,1", perfect.Time, perfect.SndTime, perfect.DisplayTime, perfect.Sound)
	}
	if got := lb.Round.WinTypes[1].Teammate.Bg.Sprite; got != (SpriteRef{60, 1}) {
		t.Errorf("p2.teammate.bg = %v, want 60,1", got)
	}
	clutch := lb.Round.WinTypes[1].Clutch
	if clutch.Sound.Group != -1 || clutch.DisplayTime != 0 || clutch.Bg.Layout.LayerNo != 0 {
		t.Errorf("a type not written = %+v, want no sound, no display time, layer 0", clutch)
	}
}

func TestParse_SaysWhetherTheFirstLayerIsBg0(t *testing.T) {
	lb, _ := Parse("[Round]\nround.single.bg0.spr = 1,0\nround.final.bg1.spr = 1,0\n")
	if !lb.Round.RoundSingle.HasBg0 || lb.Round.RoundFinal.HasBg0 {
		t.Errorf("has bg0: single %v, final %v; want true and false", lb.Round.RoundSingle.HasBg0, lb.Round.RoundFinal.HasBg0)
	}
}
