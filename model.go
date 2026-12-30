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
	Localcoord [2]int `json:"localcoord"`
	// DoubleRes is [Info] doubleres (fightscreen.go:4925-4929), true when any
	// [Info] section says so. It halves the shift of a mirrored
	// element (see Lifebar.Screen).
	DoubleRes bool `json:"doubleRes"`
	// MugenVersion and IkemenVersion are [Info] mugenversion and ikemenversion
	// as written in the first [Info] section, "" when absent.
	MugenVersion  string        `json:"mugenVersion"`
	IkemenVersion string        `json:"ikemenVersion"`
	Files         Files         `json:"files"`
	Life          [2]PlayerLife `json:"life"`
	Power         [2]PowerBar   `json:"power"`
	Face          [2]Face       `json:"face"`
	Name          [2]Name       `json:"name"`
	// Guard and Stun are [Guardbar] and [Stunbar].
	Guard [2]GaugeBar `json:"guard"`
	Stun  [2]GaugeBar `json:"stun"`
	// The team layouts: [Simul ...], [Turns ...], [Tag ...] and their _3P
	// and _4P forms. A team section the file lacks is read as Ikemen GO
	// reads it: see the comment on copyMissingTeamSections.
	Simul   TeamLayout `json:"simul"`
	Turns   TeamLayout `json:"turns"`
	Tag     TeamLayout `json:"tag"`
	Simul3P TeamLayout `json:"simul3P"`
	Simul4P TeamLayout `json:"simul4P"`
	Tag3P   TeamLayout `json:"tag3P"`
	Tag4P   TeamLayout `json:"tag4P"`
	WinIcon [2]WinIcon `json:"winIcon"`
	Time    Time       `json:"time"`
	Combo   [2]Combo   `json:"combo"`
	// WinCount is the [WinCount] of each player: the wins of the side in a
	// versus match.
	WinCount [2]WinCount `json:"winCount"`
	// Timer and Match are [Timer] and [Match]; Score and AILevel [Score] and
	// [AILevel] for each player.
	Timer   ModeText    `json:"timer"`
	Match   ModeText    `json:"match"`
	Score   [2]ModeText `json:"score"`
	AILevel [2]ModeText `json:"aiLevel"`
	Round   Round       `json:"round"`
	Action  [2]Action   `json:"action"`
	// HasAction says the file has an [Action] section: without one, Ikemen GO
	// drops every message (appendAction, fightscreen.go:6052).
	HasAction bool `json:"hasAction"`
	// Animations holds the [Begin Action N] blocks by number. A block that
	// does not parse is left out and reported as a Warning; the others are
	// kept. A block without frames holds the frames of the next block.
	Animations map[int]air.Animation `json:"animations"`
}

// Warning reports a section Ikemen GO's loader skips, or a [Begin Action N]
// block that could not be read.
type Warning struct {
	// Section is the text between the brackets, as written.
	Section string `json:"section"`
	// Line is the 1-based line of the section header.
	Line int `json:"line"`
	// Reason says why a [Begin Action N] block was dropped (the error of the
	// animation parser). It is empty for a section Ikemen GO's loader skips.
	Reason string `json:"reason"`
}

// Files lists the files [Files] references, as written. They are not loaded.
type Files struct {
	Sprites           string    `json:"sprites"`           // sff
	Sounds            string    `json:"sounds"`            // snd
	FightFxSprites    string    `json:"fightFxSprites"`    // fightfx.sff
	FightFxAnimations string    `json:"fightFxAnimations"` // fightfx.air
	FightFxSounds     string    `json:"fightFxSounds"`     // common.snd
	FightFx           [3]string `json:"fightFx"`
	// Fonts is keyed by the font number of the fontN key.
	Fonts map[int]Font `json:"fonts"`
}

// Font is a fontN entry of [Files].
type Font struct {
	File string `json:"file"`
	// Height is fontN.height, 0 when absent.
	Height int `json:"height"`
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
	Offset  [2]float32 `json:"offset"`
	Facing  int        `json:"facing"`  // 1 or -1
	VFacing int        `json:"vFacing"` // 1 or -1
	// LayerNo is capped at 2, as Ikemen GO caps it.
	LayerNo int        `json:"layerNo"`
	Scale   [2]float32 `json:"scale"`
	// XShear slants the sprite: its lower edge moves by -XShear times the
	// lifebar scale times the sprite's drawn height, about the row of its
	// axis (Layout.DrawAnim, common.go:1468-1475). 0 is not slanted.
	XShear float32 `json:"xShear"`
	// HasWindow reports whether the window key was written; Window is then its
	// x, y, width and height (common.go:1383-1394: Ikemen GO swaps reversed
	// corners, then subtracts the first corner from the second). Without one
	// Ikemen GO draws in the whole screen.
	HasWindow bool   `json:"hasWindow"`
	Window    [4]int `json:"window"`
}

// PalFX is the palette effect of an element or a text, as Ikemen GO's
// ReadPalFX leaves it (common.go:1568-1630) over the defaults of newPalFXDef
// (image.go:50-57): time -1, mul 256 on each channel, color 1. A negative
// sin cycle is read as its absolute value, with the sin amplitudes negated.
type PalFX struct {
	Time int    `json:"time"`
	Add  [3]int `json:"add"`
	Mul  [3]int `json:"mul"`
	// SinAdd and SinMul are the amplitudes of the sine-wave add and mul;
	// SinColor and SinHue those of the color and hue. Each has the length of
	// its period, in ticks, in its Cycle field.
	SinAdd        [3]int `json:"sinAdd"`
	SinAddCycle   int    `json:"sinAddCycle"`
	SinMul        [3]int `json:"sinMul"`
	SinMulCycle   int    `json:"sinMulCycle"`
	SinColor      int    `json:"sinColor"`
	SinColorCycle int    `json:"sinColorCycle"`
	SinHue        int    `json:"sinHue"`
	SinHueCycle   int    `json:"sinHueCycle"`
	InvertAll     bool   `json:"invertAll"`
	InvertBlend   int    `json:"invertBlend"`
	// Color is the color key divided by 256 and Hue the hue key divided by
	// 512.
	Color float32 `json:"color"`
	Hue   float32 `json:"hue"`
}

// Element is a sprite or animation with its layout (Ikemen GO's AnimLayout).
type Element struct {
	// HasSprite reports whether the spr key was written; Sprite is its group
	// and number.
	HasSprite bool      `json:"hasSprite"`
	Sprite    SpriteRef `json:"sprite"`
	// HasAnim reports whether the anim key names an action of Animations;
	// Ikemen GO ignores an anim key whose action does not exist. An
	// animation replaces the sprite when both are set.
	HasAnim bool   `json:"hasAnim"`
	Anim    int    `json:"anim"`
	Layout  Layout `json:"layout"`
	PalFX   PalFX  `json:"palFX"`
}

// TextFont is the font key of a text: font number, bank, alignment, then
// the optional color and alpha.
type TextFont struct {
	No    int    `json:"no"` // -1 when unset
	Bank  int    `json:"bank"`
	Align int    `json:"align"`
	Color [3]int `json:"color"` // -1 when unset
	Alpha int    `json:"alpha"`
}

// Text is a text element (Ikemen GO's FSText).
type Text struct {
	Font TextFont `json:"font"`
	// Text is the text key with its quotes removed.
	Text   string `json:"text"`
	Layout Layout `json:"layout"`
	PalFX  PalFX  `json:"palFX"`
}

// Bar holds what the life and power bars share.
type Bar struct {
	Pos         [2]int  `json:"pos"`
	RangeX      [2]int  `json:"rangeX"`
	RangeY      [2]int  `json:"rangeY"`
	Bg0         Element `json:"bg0"`
	Bg1         Element `json:"bg1"`
	Bg2         Element `json:"bg2"`
	Mid         Element `json:"mid"`
	Front       Element `json:"front"`
	Top         Element `json:"top"`
	LeaderOnTop bool    `json:"leaderOnTop"`
	// Bg0Variants, Bg1Variants, Bg2Variants and FrontVariants are the
	// per-value elements (p1.front50.*, p1.frontmax.*), in rising order:
	// see Pick and PickPower.
	Bg0Variants   []Variant `json:"bg0Variants"`
	Bg1Variants   []Variant `json:"bg1Variants"`
	Bg2Variants   []Variant `json:"bg2Variants"`
	FrontVariants []Variant `json:"frontVariants"`
}

// Variant is an element shown from a value on: a life percentage for a
// life bar, a power for a power bar, or, Max, once the power is full.
type Variant struct {
	From    int     `json:"from"`
	Max     bool    `json:"max"`
	Element Element `json:"element"`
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
	Life  []PlayerLife `json:"life"`
	Power []PowerBar   `json:"power"`
	Guard []GaugeBar   `json:"guard"`
	Stun  []GaugeBar   `json:"stun"`
	Face  []Face       `json:"face"`
	Name  []Name       `json:"name"`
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
// for four or more. It allocates nothing: a host may ask at each tick.
func (lb *Lifebar) Layout(mode TeamMode, fighters int) TeamLayout {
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

func (lb *Lifebar) bySize(fighters int, two, three, four TeamLayout) TeamLayout {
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
	Shift     Element `json:"shift"`
	Warn      Element `json:"warn"`
	WarnRange [2]int  `json:"warnRange"`
	// Value is the value. text, "%d" by default; ValueVariants are the
	// pN.valueN. texts, in rising order of From, a percentage of the gauge.
	Value         Text          `json:"value"`
	ValueVariants []TextVariant `json:"valueVariants"`
	InvertFill    bool          `json:"invertFill"`
	ScaleFill     bool          `json:"scaleFill"`
}

// TextVariant is a text shown from a value on, or, Max, once the value is
// full. A life or gauge bar has no Max text variant.
type TextVariant struct {
	From int  `json:"from"`
	Max  bool `json:"max"`
	Text Text `json:"text"`
}

// PlayerLife is a [Lifebar] player.
type PlayerLife struct {
	Bar
	// The trailing meter settings are read without a player prefix.
	MidShift  bool    `json:"midShift"`
	MidFreeze bool    `json:"midFreeze"` // true by default
	MidDelay  int     `json:"midDelay"`  // 30 by default
	MidMult   float32 `json:"midMult"`
	MidSteps  float32 `json:"midSteps"` // at least 1
	// Red is the red life element (pN.red.*) and RedVariants its per-value
	// elements (pN.redN.*). Their values are red life points, as
	// redLife - life (fightscreen.go:557, 632, 641, 777, 788), not a percentage: pass that
	// amount to PickPoints. An explicit red0 replaces Red.
	Red         Element   `json:"red"`
	RedVariants []Variant `json:"redVariants"`
	Shift       Element   `json:"shift"`
	Warn        Element   `json:"warn"`
	// WarnRange is warn.range: see WarnShown.
	WarnRange [2]int `json:"warnRange"`
	// Value is the value. text, "%d" by default, and ValueVariants the
	// pN.valueN. texts, picked by PickText with the life ratio (life over max
	// life).
	Value         Text          `json:"value"`
	ValueVariants []TextVariant `json:"valueVariants"`
	// RedValue and RedValueVariants are the same for pN.red.value. and
	// pN.red.valueN., picked by PickTextPoints with the red life points like Red.
	RedValue         Text          `json:"redValue"`
	RedValueVariants []TextVariant `json:"redValueVariants"`
	ScaleFill        bool          `json:"scaleFill"`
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
	Shift Element `json:"shift"`
	// Counter is the counter. text, "%i" by default, and CounterVariants the
	// pN.counterN. and pN.countermax. texts: see CounterText.
	Counter         Text          `json:"counter"`
	CounterVariants []TextVariant `json:"counterVariants"`
	// Value is the value. text, "%d" by default, and ValueVariants its
	// pN.valueN. and pN.valuemax. texts: see ValueText.
	Value         Text          `json:"value"`
	ValueVariants []TextVariant `json:"valueVariants"`
	// CounterRounding is counter.format.rounding and ValueRounding
	// value.format.power.rounding; a value below 1 is read as 1000 and 1.
	CounterRounding int  `json:"counterRounding"`
	ValueRounding   int  `json:"valueRounding"`
	LevelBars       bool `json:"levelBars"`
	ScaleFill       bool `json:"scaleFill"`
	// LevelSnd are the sounds of the power levels 1 to 9 and LevelMaxSnd that
	// of the full bar (levelN.snd, levelmax.snd), the player's own key before
	// the shared one; -1, -1 for none.
	LevelSnd    [9]SoundRef `json:"levelSnd"`
	LevelMaxSnd SoundRef    `json:"levelMaxSnd"`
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
	Pos             [2]int       `json:"pos"`
	Bg              Element      `json:"bg"`
	Bg0             Element      `json:"bg0"`
	Bg1             Element      `json:"bg1"`
	Bg2             Element      `json:"bg2"`
	Top             Element      `json:"top"`
	Ko              Element      `json:"ko"`
	FaceSprite      SpriteRef    `json:"faceSprite"` // face.spr, -1,0 by default
	FaceLayout      Layout       `json:"faceLayout"`
	FacePalShare    bool         `json:"facePalShare"` // true by default
	FacePalFxShare  bool         `json:"facePalFxShare"`
	FaceDarkenShare bool         `json:"faceDarkenShare"`
	LeaderOnTop     bool         `json:"leaderOnTop"`
	Teammate        FaceTeammate `json:"teammate"`
}

// FaceTeammate is the teammate part of a Face.
type FaceTeammate struct {
	Pos          [2]int    `json:"pos"`
	Spacing      [2]int    `json:"spacing"`
	Bg           Element   `json:"bg"`
	Bg0          Element   `json:"bg0"`
	Bg1          Element   `json:"bg1"`
	Bg2          Element   `json:"bg2"`
	Top          Element   `json:"top"`
	Ko           Element   `json:"ko"`
	FaceSprite   SpriteRef `json:"faceSprite"` // -1,0 by default
	FaceLayout   Layout    `json:"faceLayout"`
	KoHide       bool      `json:"koHide"`
	FacePalShare bool      `json:"facePalShare"` // true by default
}

// Name is a [Name] player.
type Name struct {
	Pos         [2]int       `json:"pos"`
	LeaderOnTop bool         `json:"leaderOnTop"`
	Name        Text         `json:"name"`
	Bg          Element      `json:"bg"`
	Top         Element      `json:"top"`
	Teammate    NameTeammate `json:"teammate"`
}

// NameTeammate is the teammate part of a Name.
type NameTeammate struct {
	Pos     [2]int  `json:"pos"`
	Spacing [2]int  `json:"spacing"`
	Name    Text    `json:"name"`
	Bg      Element `json:"bg"`
	KoHide  bool    `json:"koHide"`
}

// FinishCallDelay is the ticks Ikemen GO waits after the time of the KO, double KO
// and time over calls before it draws them: 10 for a lifebar whose ikemenversion
// has a major and a minor number of 0 or is absent (a MUGEN lifebar), 0 for the
// others (fightscreen.go:3856-3860, 4159-4162). The library draws the call it is
// told to; the host that times the calls adds this to their start.
func (lb *Lifebar) FinishCallDelay() int {
	if isVersionZero(lb.IkemenVersion) {
		return 10
	}
	return 0
}

// ModeText is what [Timer], [Match], [Score], [AILevel] and [WinCount] draw
// (fightscreen.go:4337-4709): a text with a % code for its value, a background
// and a top, shown in the game modes it lists. [Score] and [AILevel] also read
// the format of their number.
type ModeText struct {
	Pos  [2]int  `json:"pos"`
	Text Text    `json:"text"`
	Bg   Element `json:"bg"`
	Top  Element `json:"top"`
	// Enabled are the game modes (`p1.enabled.versus = 1`) it shows in.
	Enabled map[string]bool `json:"enabled"`
	// The format of a score or an AI level: the separators of the integer part
	// ("" by default) and of the decimals ("." by default), the zeros the
	// integer is padded to, the decimals shown, and the range of a score.
	IntegerSeparator string  `json:"integerSeparator"`
	DecimalSeparator string  `json:"decimalSeparator"`
	IntegerPad       int     `json:"integerPad"`
	DecimalPlaces    int     `json:"decimalPlaces"`
	Min              float32 `json:"min"`
	Max              float32 `json:"max"`
}

// WinCount is a [WinCount] player.
type WinCount = ModeText

// WinIcon is a [WinIcon] player.
type WinIcon struct {
	Pos         [2]int   `json:"pos"`
	IconOffset  [2]int   `json:"iconOffset"`
	UseIconUpTo int      `json:"useIconUpTo"` // 4 by default, read without a player prefix
	Counter     Text     `json:"counter"`
	Bg0         Element  `json:"bg0"`
	Top         Element  `json:"top"`
	Icons       WinIcons `json:"icons"`
}

// WinIcons holds one element per win type.
type WinIcons struct {
	Normal   Element `json:"normal"`
	Special  Element `json:"special"`
	Hyper    Element `json:"hyper"`
	Cheese   Element `json:"cheese"`
	Time     Element `json:"time"`
	Throw    Element `json:"throw"`
	Suicide  Element `json:"suicide"`
	Teammate Element `json:"teammate"`
	Perfect  Element `json:"perfect"`
	Clutch   Element `json:"clutch"`
}

// Time is the [Time] section.
type Time struct {
	Pos            [2]int  `json:"pos"`
	Counter        Text    `json:"counter"`
	Bg             Element `json:"bg"`
	Top            Element `json:"top"`
	FramesPerCount int     `json:"framesPerCount"` // 60 by default
	// CounterVariants are the counterN. texts, in rising order: the one of the
	// highest N the seconds left reach replaces Counter (see PickTextPoints).
	CounterVariants []TextVariant `json:"counterVariants"`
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
	Pos     [2]int  `json:"pos"`
	StartX  float32 `json:"startX"`
	Counter Text    `json:"counter"`
	// CounterVariants and TextVariants are the counterN. and textN. texts, in
	// rising order of From: the one with the highest From the hit count reaches
	// is shown instead of the base (fightscreen.go:399-415, 2754-2767).
	CounterVariants []TextVariant `json:"counterVariants"`
	Text            Text          `json:"text"`
	TextVariants    []TextVariant `json:"textVariants"`
	// TextAnim is the text. element: the combo text can also be an animation or
	// a sprite (fightscreen.go:2565-2572), with its variants by hit count.
	TextAnim         Element   `json:"textAnim"`
	TextAnimVariants []Variant `json:"textAnimVariants"`
	Bg               Element   `json:"bg"`
	Top              Element   `json:"top"`
	// CounterShake and TextShake shake the counter and the text when the hit
	// count changes.
	CounterShake Shake   `json:"counterShake"`
	TextShake    Shake   `json:"textShake"`
	DisplayTime  int     `json:"displayTime"` // 90 by default
	ShowSpeed    float32 `json:"showSpeed"`   // at least 1, 8 by default
	HideSpeed    float32 `json:"hideSpeed"`   // 4 by default
	AutoAlign    bool    `json:"autoAlign"`   // true by default
	// DecimalPlaces and DecimalSeparator format the %p of the text (the
	// [Combo] format.decimal.places and format.decimal.separator).
	DecimalPlaces    int    `json:"decimalPlaces"`
	DecimalSeparator string `json:"decimalSeparator"`
}

// Action is an [Action] team: where its messages stack, how they slide, and
// the background, front and text each one is drawn with. A message gives the
// front's sprite or animation, and its text, font and time (view.Message).
//
// The second team's StartX is mirrored across Localcoord as Ikemen GO derives
// it at load (fightscreen.go:3094-3100).
type Action struct {
	Pos     [2]int  `json:"pos"`
	Spacing [2]int  `json:"spacing"`
	StartX  float32 `json:"startX"`
	Text    Text    `json:"text"`
	// Bg is drawn under each message. Front is the layout of its sprite or
	// animation; it holds neither, since Ikemen GO ignores the spr and anim
	// keys of the front and reads the message's.
	Bg          Element `json:"bg"`
	Front       Element `json:"front"`
	DisplayTime int     `json:"displayTime"` // 90 by default
	ShowSpeed   float32 `json:"showSpeed"`   // at least 1, 8 by default
	HideSpeed   float32 `json:"hideSpeed"`   // 4 by default
	Max         int     `json:"max"`         // 8 by default
}

// Announcement is a sound, text or animation shown at a round step (Ikemen
// GO's AnimTextSnd).
type Announcement struct {
	Sound       SoundRef `json:"sound"` // -1,0 by default
	Text        Text     `json:"text"`
	Element     Element  `json:"element"`
	DisplayTime int      `json:"displayTime"` // -2 by default
	// Bg are the layers drawn under the call, from bg0 to bg31, those that
	// name a sprite or an action; Top is the layer drawn over it.
	Bg []Element `json:"bg,omitempty"`
	// HasBg0 says that the first of Bg is bg0: Ikemen GO asks for that one to
	// choose the layers of the round call (fightscreen.go:3696, 4052).
	HasBg0 bool    `json:"hasBg0,omitempty"`
	Top    Element `json:"top"`
}

// WinTypeCall is what [Round] shows with a win call for the way the round was
// won ("Perfect!"): a background and a text (Ikemen GO's FSBgTextSnd). It has a
// place of its own, not the one of [Round].
type WinTypeCall struct {
	Pos  [2]int  `json:"pos"`
	Text Text    `json:"text"`
	Bg   Element `json:"bg"`
	// Time is the ticks it waits from the start of the win call's wait, not of
	// the win call, and DisplayTime the ticks it shows: none by default.
	Time        int      `json:"time"`
	DisplayTime int      `json:"displayTime"`
	Sound       SoundRef `json:"sound"`   // -1,0 by default
	SndTime     int      `json:"sndTime"` // Time by default
}

// WinTypeCalls holds one WinTypeCall per win type (pN.n. to pN.clutch.).
// Perfect and Clutch show with the one of the way the round was won.
type WinTypeCalls struct {
	Normal   WinTypeCall `json:"normal"`
	Special  WinTypeCall `json:"special"`
	Hyper    WinTypeCall `json:"hyper"`
	Cheese   WinTypeCall `json:"cheese"`
	Time     WinTypeCall `json:"time"`
	Throw    WinTypeCall `json:"throw"`
	Suicide  WinTypeCall `json:"suicide"`
	Teammate WinTypeCall `json:"teammate"`
	Perfect  WinTypeCall `json:"perfect"`
	Clutch   WinTypeCall `json:"clutch"`
}

// Round is the [Round] section. Times are in ticks. Its shutter color is not
// read.
type Round struct {
	Pos           [2]int          `json:"pos"`
	StartWaitTime int             `json:"startWaitTime"` // at least 1, 30 by default
	RoundTime     int             `json:"roundTime"`
	RoundSndTime  int             `json:"roundSndTime"` // RoundTime by default
	Round         [9]Announcement `json:"round"`
	RoundDefault  Announcement    `json:"roundDefault"`
	RoundSingle   Announcement    `json:"roundSingle"`
	RoundFinal    Announcement    `json:"roundFinal"`
	FightTime     int             `json:"fightTime"`
	FightSndTime  int             `json:"fightSndTime"` // FightTime by default
	Fight         Announcement    `json:"fight"`
	CtrlTime      int             `json:"ctrlTime"` // at least 1, 30 by default
	KoTime        int             `json:"koTime"`
	KoSndTime     int             `json:"koSndTime"` // KoTime by default
	Ko            Announcement    `json:"ko"`
	DkoTime       int             `json:"dkoTime"`    // KoTime by default
	DkoSndTime    int             `json:"dkoSndTime"` // KoSndTime by default
	DkoShowDraw   bool            `json:"dkoShowDraw"`
	Dko           Announcement    `json:"dko"`
	ToTime        int             `json:"toTime"`    // KoTime by default
	ToSndTime     int             `json:"toSndTime"` // KoSndTime by default
	To            Announcement    `json:"to"`
	Draw          Announcement    `json:"draw"`
	// Win is each side's win call (p1.win.* over win.*); its text's %s is
	// the winner's name.
	Win [2]Announcement `json:"win"`
	// WinTeam are the win calls of a team of two, three and four (win2, win3 and
	// win4), by team size less 2, then side. Those of three and four are the one
	// of two when they are not written; that of two is empty when it is not.
	WinTeam [3][2]Announcement `json:"winTeam"`
	// AIWin and AILose replace the win call when a player loses to the computer
	// (ai.win, of the player's side) and when one beats it (ai.lose), by team
	// size less 1, then side; nil when not written.
	AIWin  [4][2]*Announcement `json:"aiWin"`
	AILose [4][2]*Announcement `json:"aiLose"`
	// WinTypes are each side's calls for the way it won.
	WinTypes [2]WinTypeCalls `json:"winTypes"`
	SlowTime int             `json:"slowTime"` // 60 by default
	// SlowFadeTime is 75% of SlowTime by default and never above it.
	SlowFadeTime int `json:"slowFadeTime"`
	// SlowSpeed is kept within 0.01 and 1.
	SlowSpeed        float32 `json:"slowSpeed"`        // 0.25 by default
	OverHitTime      int     `json:"overHitTime"`      // at least 1, 10 by default
	OverWaitTime     int     `json:"overWaitTime"`     // at least 1, 45 by default
	OverWinTime      int     `json:"overWinTime"`      // at least 1, 45 by default
	OverForceWinTime int     `json:"overForceWinTime"` // at least 1, 900 by default
	OverTime         int     `json:"overTime"`         // at least 1, 210 by default
	WinTime          int     `json:"winTime"`
	WinSndTime       int     `json:"winSndTime"`      // WinTime by default
	ShutterTime      int     `json:"shutterTime"`     // 15 by default
	ClutchThreshold  int     `json:"clutchThreshold"` // 10 by default
	CallFightTime    int     `json:"callFightTime"`   // 60 by default
	// FadeIn is the screen's fade from a colour at the start of a round and
	// FadeOut its fade to a colour at the end (fadein.* and fadeout.*,
	// readLbFade, fightscreen.go:3319).
	FadeIn  Fade `json:"fadeIn"`
	FadeOut Fade `json:"fadeOut"`
}

// Fade is a screen fade of [Round]: over Time ticks (30 by default, newFade) a
// colour Col covers the screen or leaves it. An action Anim that exists
// replaces the colour and sets the fade's length (Fade.init, rect.go:78).
type Fade struct {
	Time    int    `json:"time"`
	Col     [3]int `json:"col"`
	HasAnim bool   `json:"hasAnim"`
	Anim    int    `json:"anim"`
}
