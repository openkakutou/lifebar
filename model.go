package lifebar

import "github.com/openkakutou/character/air"

// Lifebar is a parsed fight.def, as Ikemen GO's loadFightScreen reads it
// (src/fightscreen.go @ 54d4148a). Every modelled section is always filled:
// when the file has none, the section is read from empty text, so each field
// holds the default Ikemen GO gives it. Index 0 is player 1 (or team 1) and
// index 1 is player 2 (or team 2).
//
// The fields up to Name are the single layout; the team layouts are in
// Simul to Tag4P (see Layout). The sections listed in unmodelledSections are
// not read yet.
type Lifebar struct {
	// Localcoord is [Info] localcoord, 320x240 when absent.
	Localcoord [2]int
	// DoubleRes is [Info] doubleres (fightscreen.go:4925-4929), true when any
	// [Info] section says so. It halves the shift of a mirrored
	// element (see Lifebar.Screen).
	DoubleRes bool
	Files     Files
	Life      [2]PlayerLife
	Power     [2]PowerBar
	Face      [2]Face
	Name      [2]Name
	// Guard and Stun are [Guardbar] and [Stunbar].
	Guard [2]GaugeBar
	Stun  [2]GaugeBar
	// The team layouts: [Simul ...], [Turns ...], [Tag ...] and their _3P
	// and _4P forms. A team section the file lacks is read as Ikemen GO
	// reads it: see the comment on copyMissingTeamSections.
	Simul, Turns, Tag TeamLayout
	Simul3P, Simul4P  TeamLayout
	Tag3P, Tag4P      TeamLayout
	WinIcon           [2]WinIcon
	Time              Time
	Combo             [2]Combo
	Round             Round
	Action            [2]Action
	// Animations holds the [Begin Action N] blocks by number. A block that
	// does not parse is left out and reported as a Warning; the others are
	// kept. A block without frames holds the frames of the next block.
	Animations map[int]air.Animation
}

// Warning reports a section Ikemen GO's loader skips, or a [Begin Action N]
// block that could not be read.
type Warning struct {
	// Section is the text between the brackets, as written.
	Section string
	// Line is the 1-based line of the section header.
	Line int
	// Reason says why a [Begin Action N] block was dropped (the error of the
	// animation parser). It is empty for a section Ikemen GO's loader skips.
	Reason string
}

// Files lists the files [Files] references, as written. They are not loaded.
type Files struct {
	Sprites           string // sff
	Sounds            string // snd
	FightFxSprites    string // fightfx.sff
	FightFxAnimations string // fightfx.air
	FightFxSounds     string // common.snd
	FightFx           [3]string
	// Fonts is keyed by the font number of the fontN key.
	Fonts map[int]Font
}

// Font is a fontN entry of [Files].
type Font struct {
	File string
	// Height is fontN.height, 0 when absent.
	Height int
}

// SpriteRef names a sprite of an sff by group and image number.
type SpriteRef struct {
	Group int `json:"group"`
	Image int `json:"image"`
}

// SoundRef names a sound of a snd by group and sound number.
type SoundRef struct {
	Group  int `json:"group"`
	Number int `json:"number"`
}

// Layout is the placement every element key set shares.
type Layout struct {
	Offset  [2]float32
	Facing  int // 1 or -1
	VFacing int // 1 or -1
	// LayerNo is capped at 2, as Ikemen GO caps it.
	LayerNo int
	Scale   [2]float32
	// HasWindow reports whether the window key was written; Window is then its
	// x, y, width and height (common.go:1383-1394: Ikemen GO swaps reversed
	// corners, then subtracts the first corner from the second). Without one
	// Ikemen GO draws in the whole screen.
	HasWindow bool
	Window    [4]int
}

// PalFX is the palette effect of an element or a text, as Ikemen GO's
// ReadPalFX leaves it (common.go:1568-1630) over the defaults of newPalFXDef
// (image.go:50-57): time -1, mul 256 on each channel, color 1. A negative
// sin cycle is read as its absolute value, with the sin amplitudes negated.
type PalFX struct {
	Time int
	Add  [3]int
	Mul  [3]int
	// SinAdd and SinMul are the amplitudes of the sine-wave add and mul;
	// SinColor and SinHue those of the color and hue. Each has the length of
	// its period, in ticks, in its Cycle field.
	SinAdd        [3]int
	SinAddCycle   int
	SinMul        [3]int
	SinMulCycle   int
	SinColor      int
	SinColorCycle int
	SinHue        int
	SinHueCycle   int
	InvertAll     bool
	InvertBlend   int
	// Color is the color key divided by 256 and Hue the hue key divided by
	// 512.
	Color float32
	Hue   float32
}

// Element is a sprite or animation with its layout (Ikemen GO's AnimLayout).
type Element struct {
	// HasSprite reports whether the spr key was written; Sprite is its group
	// and number.
	HasSprite bool
	Sprite    SpriteRef
	// HasAnim reports whether the anim key names an action of Animations;
	// Ikemen GO ignores an anim key whose action does not exist. An
	// animation replaces the sprite when both are set.
	HasAnim bool
	Anim    int
	Layout  Layout
	PalFX   PalFX
}

// TextFont is the font key of a text: font number, bank, alignment, then
// the optional color and alpha.
type TextFont struct {
	No    int // -1 when unset
	Bank  int
	Align int
	Color [3]int // -1 when unset
	Alpha int
}

// Text is a text element (Ikemen GO's FSText).
type Text struct {
	Font TextFont
	// Text is the text key with its quotes removed.
	Text   string
	Layout Layout
	PalFX  PalFX
}

// Bar holds what the life and power bars share.
type Bar struct {
	Pos             [2]int
	RangeX, RangeY  [2]int
	Bg0, Bg1, Bg2   Element
	Mid, Front, Top Element
	LeaderOnTop     bool
	// Bg0Variants, Bg1Variants, Bg2Variants and FrontVariants are the
	// per-value elements (p1.front50.*, p1.frontmax.*), in rising order:
	// see Pick and PickPower.
	Bg0Variants, Bg1Variants, Bg2Variants, FrontVariants []Variant
}

// Variant is an element shown from a value on: a life percentage for a
// life bar, a power for a power bar, or, Max, once the power is full.
type Variant struct {
	From    int
	Max     bool
	Element Element
}

// reaches is Ikemen GO's life, guard and stun test, ratio >= k/100 with k
// and ratio in float32 (fightscreen.go:607, 614, 621, 651, 833, 1368, 1380,
// 1643). Ikemen GO starts every choice at key 0, so a From 0 variant is
// reached whatever the ratio.
func reaches(ratio float32, from int) bool {
	return from == 0 || ratio >= float32(from)/100
}

// Pick is the element a life, guard or stun bar shows at ratio (life over
// max life, 1 when full): the variant with the highest From (a percentage)
// the ratio reaches, else base (fightscreen.go:640-655). Max variants are
// ignored: use PickPower for a power bar.
func Pick(base Element, variants []Variant, ratio float32) Element {
	picked := base
	for _, v := range variants {
		if !v.Max && reaches(ratio, v.From) {
			picked = v.Element
		}
	}
	return picked
}

// PickPoints is the element shown at points, an int amount (red life points,
// as redLife - life): the variant with the highest From the points reach,
// else base (k > rv && redVal >= k, fightscreen.go:632-641, int compare). A
// From 0 variant replaces base whatever the points. Max variants are ignored.
func PickPoints(base Element, variants []Variant, points int) Element {
	picked := base
	for _, v := range variants {
		if !v.Max && (v.From == 0 || points >= v.From) {
			picked = v.Element
		}
	}
	return picked
}

// PickPower is the element a power bar shows at power (of max): PickPoints,
// but a Max variant once power reaches max (resolvePBKey,
// fightscreen.go:1025-1041).
func PickPower(base Element, variants []Variant, power, max int) Element {
	for _, v := range variants {
		if v.Max && power >= max {
			return v.Element
		}
	}
	return PickPoints(base, variants, power)
}

// PickText is the text shown at ratio: Pick for texts. Ikemen GO picks a
// life bar's value text this way (fightscreen.go:833-838).
func PickText(base Text, variants []TextVariant, ratio float32) Text {
	picked := base
	for _, v := range variants {
		if !v.Max && reaches(ratio, v.From) {
			picked = v.Text
		}
	}
	return picked
}

// PickTextPoints is the text shown at points: PickPoints for texts.
func PickTextPoints(base Text, variants []TextVariant, points int) Text {
	picked := base
	for _, v := range variants {
		if !v.Max && (v.From == 0 || points >= v.From) {
			picked = v.Text
		}
	}
	return picked
}

// TeamLayout is one team layout's elements, one slot per player: slot i is
// player i+1 (the pN. keys), so even slots are team 1 and odd slots team 2.
// Turns has 2 slots, Simul3P and Tag3P 6, the others 8.
type TeamLayout struct {
	Life  []PlayerLife
	Power []PowerBar
	Guard []GaugeBar
	Stun  []GaugeBar
	Face  []Face
	Name  []Name
}

// TeamMode is how a side fights: Ikemen GO's TeamMode (src/system.go:208-215
// @ 54d4148a), which has no separate ratio mode.
type TeamMode int

const (
	Single TeamMode = iota
	Simul
	Turns
	Tag
)

// Layout is the team layout a side draws with, for its mode and number of
// fighters, as Ikemen GO picks it (FightScreen.reset, fightscreen.go:5648-5670).
// Simul and Tag use their _3P layout for three fighters and their _4P layout
// for four or more.
func (lb Lifebar) Layout(mode TeamMode, fighters int) TeamLayout {
	switch mode {
	case Simul:
		return lb.bySize(fighters, lb.Simul, lb.Simul3P, lb.Simul4P)
	case Tag:
		return lb.bySize(fighters, lb.Tag, lb.Tag3P, lb.Tag4P)
	case Turns:
		return lb.Turns
	}
	return TeamLayout{
		Life: lb.Life[:], Power: lb.Power[:], Guard: lb.Guard[:],
		Stun: lb.Stun[:], Face: lb.Face[:], Name: lb.Name[:],
	}
}

func (lb Lifebar) bySize(fighters int, two, three, four TeamLayout) TeamLayout {
	if fighters == 3 {
		return three
	}
	if fighters >= 4 {
		return four
	}
	return two
}

// GaugeBar is a [Guardbar] or [Stunbar] player (Ikemen GO's GuardBar and
// StunBar, fightscreen.go:1270 and :1545, which read the same keys). Its
// front variants have no max form.
type GaugeBar struct {
	Bar
	Shift, Warn Element
	WarnRange   [2]int
	// Value is the value. text, "%d" by default; ValueVariants are the
	// pN.valueN. texts, in rising order of From, a percentage of the gauge.
	Value         Text
	ValueVariants []TextVariant
	InvertFill    bool
	ScaleFill     bool
}

// TextVariant is a text shown from a value on, or, Max, once the value is
// full. A life or gauge bar has no Max text variant.
type TextVariant struct {
	From int
	Max  bool
	Text Text
}

// PlayerLife is a [Lifebar] player.
type PlayerLife struct {
	Bar
	// The trailing meter settings are read without a player prefix.
	MidShift  bool
	MidFreeze bool // true by default
	MidDelay  int  // 30 by default
	MidMult   float32
	MidSteps  float32 // at least 1
	// Red is the red life element (pN.red.*) and RedVariants its per-value
	// elements (pN.redN.*). Their values are red life points, as
	// redLife - life (fightscreen.go:557, 632, 641, 777, 788), not a percentage: pass that
	// amount to PickPoints. An explicit red0 replaces Red.
	Red         Element
	RedVariants []Variant
	Shift, Warn Element
	// WarnRange is warn.range: see WarnShown.
	WarnRange [2]int
	// Value is the value. text, "%d" by default, and ValueVariants the
	// pN.valueN. texts, picked by PickText with the life ratio (life over max
	// life).
	Value         Text
	ValueVariants []TextVariant
	// RedValue and RedValueVariants are the same for pN.red.value. and
	// pN.red.valueN., picked by PickTextPoints with the red life points like Red.
	RedValue         Text
	RedValueVariants []TextVariant
	ScaleFill        bool
}

// WarnShown reports whether Warn is drawn at life, a ratio from 0 to 1:
// within WarnRange as percentages, upper bound first, compared in float32
// (fightscreen.go:854).
func (l PlayerLife) WarnShown(life float32) bool {
	upper := float32(l.WarnRange[0]) / 100
	lower := float32(l.WarnRange[1]) / 100
	return life <= upper && life >= lower
}

// PowerBar is a [Powerbar] player.
type PowerBar struct {
	Bar
	Shift Element
	// Counter is the counter. text, "%i" by default, and CounterVariants the
	// pN.counterN. and pN.countermax. texts: see CounterText.
	Counter         Text
	CounterVariants []TextVariant
	// Value is the value. text, "%d" by default, and ValueVariants its
	// pN.valueN. and pN.valuemax. texts: see ValueText.
	Value         Text
	ValueVariants []TextVariant
	// CounterRounding is counter.format.rounding and ValueRounding
	// value.format.power.rounding; a value below 1 is read as 1000 and 1.
	CounterRounding int
	ValueRounding   int
	LevelBars       bool
	ScaleFill       bool
}

// CounterText is the counter text shown at power (of max): the counter
// variant resolvePBKey chooses (fightscreen.go:1225-1240), else Counter.
func (p PowerBar) CounterText(power, max int) Text {
	from, atMax := counterKey(p.CounterVariants, power, max)
	for _, v := range p.CounterVariants {
		if v.From == from && v.Max == atMax {
			return v.Text
		}
	}
	return p.Counter
}

// ValueText is the value text shown at power (of max). Ikemen GO chooses it
// with the counter's keys, not the value's own (fightscreen.go:1252:
// resolvePBKey(pb.counter, ...)), then reads the value text at that key; it
// would dereference nil for a key the value has no text at, so Value is
// returned there.
func (p PowerBar) ValueText(power, max int) Text {
	from, atMax := counterKey(p.CounterVariants, power, max)
	for _, v := range p.ValueVariants {
		if v.From == from && v.Max == atMax {
			return v.Text
		}
	}
	return p.Value
}

// counterKey is resolvePBKey (fightscreen.go:1025-1041): the key of the
// counter variant shown at power, 0 when none is reached, or the max key
// once power is full.
func counterKey(variants []TextVariant, power, max int) (from int, atMax bool) {
	for _, v := range variants {
		if v.Max && power >= max {
			return 0, true
		}
		if !v.Max && v.From > from && power >= v.From {
			from = v.From
		}
	}
	return from, false
}

// Face is a [Face] player.
type Face struct {
	Pos                        [2]int
	Bg, Bg0, Bg1, Bg2, Top, Ko Element
	FaceSprite                 SpriteRef // face.spr, -1,0 by default
	FaceLayout                 Layout
	FacePalShare               bool // true by default
	FacePalFxShare             bool
	FaceDarkenShare            bool
	LeaderOnTop                bool
	Teammate                   FaceTeammate
}

// FaceTeammate is the teammate part of a Face.
type FaceTeammate struct {
	Pos, Spacing               [2]int
	Bg, Bg0, Bg1, Bg2, Top, Ko Element
	FaceSprite                 SpriteRef // -1,0 by default
	FaceLayout                 Layout
	KoHide                     bool
	FacePalShare               bool // true by default
}

// Name is a [Name] player.
type Name struct {
	Pos         [2]int
	LeaderOnTop bool
	Name        Text
	Bg, Top     Element
	Teammate    NameTeammate
}

// NameTeammate is the teammate part of a Name.
type NameTeammate struct {
	Pos, Spacing [2]int
	Name         Text
	Bg           Element
	KoHide       bool
}

// WinIcon is a [WinIcon] player.
type WinIcon struct {
	Pos, IconOffset [2]int
	UseIconUpTo     int // 4 by default, read without a player prefix
	Counter         Text
	Bg0, Top        Element
	Icons           WinIcons
}

// WinIcons holds one element per win type.
type WinIcons struct {
	Normal, Special, Hyper, Cheese, Time Element
	Throw, Suicide, Teammate             Element
	Perfect, Clutch                      Element
}

// Time is the [Time] section.
type Time struct {
	Pos            [2]int
	Counter        Text
	Bg, Top        Element
	FramesPerCount int // 60 by default
}

// Combo is a [Combo] team.
//
// Team 2 is mirrored across Localcoord as Ikemen GO derives it at load
// (fightscreen.go:2519-2531), depending on the keys it was read from. From
// team2. keys (always with an ikemenversion; in MUGEN syntax when team2.pos
// is written), StartX becomes Localcoord[0] - start.x, or, when that is not
// negative, min(Pos[0] - start.x, 0), and Pos is left as written. From the
// keys shared by both teams (MUGEN syntax without team2.pos), StartX is left
// as written and Pos[0] becomes Localcoord[0] - pos.x.
type Combo struct {
	Pos         [2]int
	StartX      float32
	Counter     Text
	Text        Text
	Bg, Top     Element
	DisplayTime int     // 90 by default
	ShowSpeed   float32 // at least 1, 8 by default
	HideSpeed   float32 // 4 by default
	AutoAlign   bool    // true by default
}

// Action is an [Action] team. Its message definitions are not read yet.
//
// The second team's StartX is mirrored across Localcoord as Ikemen GO derives
// it at load (fightscreen.go:3094-3100).
type Action struct {
	Pos, Spacing [2]int
	StartX       float32
	Text         Text
	DisplayTime  int     // 90 by default
	ShowSpeed    float32 // at least 1, 8 by default
	HideSpeed    float32 // 4 by default
	Max          int     // 8 by default
}

// Announcement is a sound, text or animation shown at a round step (Ikemen
// GO's AnimTextSnd).
type Announcement struct {
	Sound       SoundRef // -1,0 by default
	Text        Text
	Element     Element
	DisplayTime int // -2 by default
}

// Round is the [Round] section. Times are in ticks. Its win2-4, ai.win and
// ai.lose announcements, fade and shutter colors, per-win-type texts and
// bg0-31 layers are not read yet.
type Round struct {
	Pos           [2]int
	StartWaitTime int // at least 1, 30 by default
	RoundTime     int
	RoundSndTime  int // RoundTime by default
	Round         [9]Announcement
	RoundDefault  Announcement
	RoundSingle   Announcement
	RoundFinal    Announcement
	FightTime     int
	FightSndTime  int // FightTime by default
	Fight         Announcement
	CtrlTime      int // at least 1, 30 by default
	KoTime        int
	KoSndTime     int // KoTime by default
	Ko            Announcement
	DkoTime       int // KoTime by default
	DkoSndTime    int // KoSndTime by default
	DkoShowDraw   bool
	Dko           Announcement
	ToTime        int // KoTime by default
	ToSndTime     int // KoSndTime by default
	To            Announcement
	Draw          Announcement
	// Win is each side's win call (p1.win.* over win.*); its text's %s is
	// the winner's name.
	Win      [2]Announcement
	SlowTime int // 60 by default
	// SlowFadeTime is 75% of SlowTime by default and never above it.
	SlowFadeTime int
	// SlowSpeed is kept within 0.01 and 1.
	SlowSpeed        float32 // 0.25 by default
	OverHitTime      int     // at least 1, 10 by default
	OverWaitTime     int     // at least 1, 45 by default
	OverWinTime      int     // at least 1, 45 by default
	OverForceWinTime int     // at least 1, 900 by default
	OverTime         int     // at least 1, 210 by default
	WinTime          int
	WinSndTime       int // WinTime by default
	ShutterTime      int // 15 by default
	ClutchThreshold  int // 10 by default
	CallFightTime    int // 60 by default
}
