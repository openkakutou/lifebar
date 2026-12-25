package lifebar

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
)

// defaultLocalcoord is the coordinate space of Ikemen GO's default motif,
// which a fight.def without [Info] localcoord inherits.
var defaultLocalcoord = [2]int{320, 240}

// modelledSections reads the sections Parse models into a Lifebar, by their
// lowercased header name. [Info] is read by Parse itself.
var modelledSections = map[string]func(r reader, lb *Lifebar, s iniSection){
	"files": func(_ reader, lb *Lifebar, s iniSection) {
		lb.Files = readFiles(s)
	},
	"lifebar": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Life {
			lb.Life[i] = r.playerLife(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"powerbar": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Power {
			lb.Power[i] = r.powerBar(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"face": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Face {
			lb.Face[i] = r.face(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"name": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Name {
			lb.Name[i] = r.name(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"guardbar": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Guard {
			lb.Guard[i] = r.gaugeBar(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"stunbar": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Stun {
			lb.Stun[i] = r.gaugeBar(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"winicon": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.WinIcon {
			lb.WinIcon[i] = r.winIcon(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"timer": func(r reader, lb *Lifebar, s iniSection) {
		lb.Timer = r.modeText(s.keys, "", ".", "")
	},
	"match": func(r reader, lb *Lifebar, s iniSection) {
		lb.Match = r.modeText(s.keys, "", ".", "")
	},
	"score": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Score {
			lb.Score[i] = r.modeText(s.forPlayer("p", i+1), playerPrefix(i), ".", "")
		}
	},
	"ailevel": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.AILevel {
			lb.AILevel[i] = r.modeText(s.forPlayer("p", i+1), playerPrefix(i), ".", "")
		}
	},
	"wincount": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.WinCount {
			lb.WinCount[i] = r.winCount(s.forPlayer("p", i+1), playerPrefix(i))
		}
	},
	"time": func(r reader, lb *Lifebar, s iniSection) {
		lb.Time = r.time(s.keys)
	},
	"combo": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Combo {
			lb.Combo[i] = r.combo(s, i+1)
		}
	},
	"action": func(r reader, lb *Lifebar, s iniSection) {
		for i := range lb.Action {
			lb.Action[i] = r.action(s.forPlayer("team", i+1), i+1)
		}
	},
	"round": func(r reader, lb *Lifebar, s iniSection) {
		lb.Round = r.round(s.keys)
	},
}

// unmodelledSections are the sections Ikemen GO's loader reads that Parse
// does not model yet. They are not reported as ignored.
var unmodelledSections = map[string]bool{
	"fightfx": true, "mode": true,
}

// Parse reads a fight.def as Ikemen GO's loadFightScreen does (src/fightscreen.go
// @ 54d4148a). It never fails on content: malformed lines are read the way
// Ikemen GO reads them, and the sections its loader skips come back as
// warnings. Only the first section of each kind is read; a modelled section
// the file lacks keeps the defaults of an empty one.
func Parse(src string) (Lifebar, []Warning) {
	return ParseWith(src, Options{})
}

// Options is what the host knows that a fight.def does not say.
type Options struct {
	// MotifLocalcoord is the localcoord of the screenpack (the motif) the
	// lifebar runs under: a fight screen with no [Info] localcoord takes it
	// (fightscreen.go:4879-4892), 320 x 240 for the default motif of the engine
	// the corpus is pinned to, 1280 x 720 for `ikemen1`. Zero, or a width or a
	// height not above 0, is 320 x 240.
	MotifLocalcoord [2]int
}

func (o Options) motif() [2]int {
	if o.MotifLocalcoord[0] > 0 && o.MotifLocalcoord[1] > 0 {
		return o.MotifLocalcoord
	}
	return defaultLocalcoord
}

// ParseWith is Parse for a lifebar run under the screenpack o describes.
func ParseWith(src string, o Options) (Lifebar, []Warning) {
	sections := tokenize(src)
	lb := Lifebar{Localcoord: readLocalcoord(sections, o.motif()), DoubleRes: readDoubleRes(sections)}
	lb.MugenVersion, lb.IkemenVersion = readVersions(sections)
	var warnings []Warning
	lb.Animations, warnings = readAnimations(sections)
	// Ikemen GO picks the combo syntax from the [Info] ikemenversion seen so far.
	r := reader{animations: lb.Animations, localcoordWidth: lb.Localcoord[0], legacyCombo: true}

	read := map[string]bool{}
	for _, s := range sections {
		if s.name == "info" {
			r.legacyCombo = isVersionZero(s.keys["ikemenversion"])
			continue
		}
		if l, team := layoutByPrefix(s.name); team {
			// A subname that selects no element is skipped silently, as
			// Ikemen GO does.
			kind, ok := teamKind(s.subname)
			if ok && !read[s.name+kind] {
				read[s.name+kind] = true
				r.readTeamSection(l.field(&lb), l.slots, kind, s)
			}
			continue
		}
		readSection, modelled := modelledSections[s.name]
		if !modelled {
			if !unmodelledSections[s.name] && !isBeginAction(s) {
				warnings = append(warnings, Warning{Section: s.inner, Line: s.line})
			}
			continue
		}
		if !read[s.name] {
			read[s.name] = true
			readSection(r, &lb, s)
		}
	}
	for name, readSection := range modelledSections {
		if !read[name] {
			readSection(r, &lb, iniSection{keys: iniKeys{}})
		}
	}
	lb.HasAction = read["action"]
	r.fillTeamLayouts(&lb, read, src)
	slices.SortFunc(warnings, func(a, b Warning) int { return a.Line - b.Line })
	return lb, warnings
}

func playerPrefix(index int) string {
	return fmt.Sprintf("p%d.", index+1)
}

// readDoubleRes reads [Info] doubleres from every [Info] section: Ikemen GO
// reads it in its section loop (fightscreen.go:4900-4929), and a later false
// never resets a true.
func readDoubleRes(sections []iniSection) bool {
	for _, s := range sections {
		if s.name != "info" {
			continue
		}
		doubleRes := false
		s.keys.flag("doubleres", &doubleRes)
		if doubleRes {
			return true
		}
	}
	return false
}

// readVersions reads [Info] mugenversion and ikemenversion from the first [Info]
// section only.
func readVersions(sections []iniSection) (mugen, ikemen string) {
	for _, s := range sections {
		if s.name == "info" {
			return s.keys["mugenversion"], s.keys["ikemenversion"]
		}
	}
	return "", ""
}

// readLocalcoord reads [Info] localcoord from the first [Info] section only
// (fightscreen.go:4883-4893).
func readLocalcoord(sections []iniSection, motif [2]int) [2]int {
	localcoord := motif
	for _, s := range sections {
		if s.name == "info" {
			s.keys.ints("localcoord", &localcoord[0], &localcoord[1])
			break
		}
	}
	return localcoord
}

// isVersionZero reports whether an ikemenversion value has a major and a
// minor number of 0, or stops parsing before a non-zero one (Ikemen GO
// ParseIkemenVersion, common.go:931).
func isVersionZero(version string) bool {
	parts := strings.Split(version, ".")
	for i := 0; i < len(parts) && i < 2; i++ {
		number, err := strconv.ParseUint(strings.TrimSpace(parts[i]), 10, 16)
		if err != nil {
			return true
		}
		if number != 0 {
			return false
		}
	}
	return true
}

func isBeginAction(s iniSection) bool {
	return s.name == "begin " && strings.HasPrefix(strings.ToLower(s.subname), "action")
}

// readAnimations parses each [Begin Action N] block alone, so a corrupt block
// costs only itself and comes back as a warning. The first block of a number
// wins, as in Ikemen GO (anim.go:1334). A block without frames takes the
// frames of the next block in file order, chained, as Ikemen GO's
// compileAction does (anim.go:1344); one still empty at the end of the file
// stays empty. A "Copy Action N" block takes action N's frames, through up to
// 8 copies, and is dropped when it cannot (resolveCopyAction,
// anim.go:1386-1424).
func readAnimations(sections []iniSection) (map[int]air.Animation, []Warning) {
	var warnings []Warning
	var blocks []animBlock
	for _, s := range sections {
		if !isBeginAction(s) {
			continue
		}
		if b, ok := copyBlock(s); ok {
			blocks = append(blocks, b)
			continue
		}
		parsed, err := air.Parse(strings.NewReader(strings.Join(s.lines, "\n")))
		if err != nil {
			warnings = append(warnings, Warning{Section: s.inner, Line: s.line, Reason: err.Error()})
			continue
		}
		for _, a := range parsed {
			blocks = append(blocks, animBlock{anim: a, copyOf: -1})
		}
	}
	compiled := map[int]animBlock{}
	var compile func(i int) animBlock
	compile = func(i int) animBlock {
		b := blocks[i]
		if existing, taken := compiled[b.anim.Number]; taken {
			return existing
		}
		if len(b.anim.Frames) == 0 && b.copyOf < 0 && i+1 < len(blocks) {
			next := compile(i + 1)
			b.anim.Frames, b.anim.LoopStart, b.copyOf = next.anim.Frames, next.anim.LoopStart, next.copyOf
		}
		compiled[b.anim.Number] = b
		return b
	}
	for i := range blocks {
		compile(i)
	}
	return resolveCopies(compiled), warnings
}

// animBlock is a [Begin Action N] block: its animation, or the action it
// copies (-1 for none).
type animBlock struct {
	anim   air.Animation
	copyOf int
}

// copyBlock reads a block whose first line is "Copy Action N".
func copyBlock(s iniSection) (animBlock, bool) {
	for _, line := range s.lines {
		line = strings.ToLower(strings.TrimSpace(strings.SplitN(line, ";", 2)[0]))
		if line == "" || strings.HasPrefix(line, "[") {
			continue // blank, or the block's header
		}
		if !strings.HasPrefix(line, "copy action ") {
			return animBlock{}, false
		}
		number, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(strings.ToLower(s.subname), "action")))
		if err != nil {
			return animBlock{}, false
		}
		target, err := strconv.Atoi(strings.TrimSpace(line[len("copy action "):]))
		if err != nil {
			target = -1 // an invalid number copies nothing
		}
		return animBlock{anim: air.Animation{Number: number}, copyOf: target}, true
	}
	return animBlock{}, false
}

// resolveCopies gives each copy block its target's frames, dropping those
// whose target is missing, itself or more than 8 copies away.
func resolveCopies(blocks map[int]animBlock) map[int]air.Animation {
	animations := make(map[int]air.Animation, len(blocks))
	for number, b := range blocks {
		target := b.copyOf
		for range 8 {
			if target < 0 {
				break
			}
			t, ok := blocks[target]
			if !ok || target == number {
				break
			}
			if t.copyOf >= 0 {
				target = t.copyOf
				continue
			}
			b.anim.Frames, b.anim.LoopStart = t.anim.Frames, t.anim.LoopStart
			target = -1
		}
		if b.copyOf >= 0 && target >= 0 {
			continue // unresolved: Ikemen GO drops it
		}
		animations[number] = b.anim
	}
	return animations
}

// readFiles reads the file references of [Files] (fightscreen.go:4931).
// Ikemen GO iterates a map for the fontN keys, so with both font1 and font01
// the result there is random; the last one in the file wins here.
func readFiles(s iniSection) Files {
	files := Files{
		Sprites:           s.keys["sff"],
		Sounds:            s.keys["snd"],
		FightFxSprites:    s.keys["fightfx.sff"],
		FightFxAnimations: s.keys["fightfx.air"],
		FightFxSounds:     s.keys["common.snd"],
		Fonts:             map[int]Font{},
	}
	for i := range files.FightFx {
		files.FightFx[i] = s.keys[fmt.Sprintf("fx%d", i+1)]
	}
	declared := map[int]Font{}
	for _, key := range s.order {
		rest, found := strings.CutPrefix(key, "font")
		digits := len(rest) - len(strings.TrimLeft(rest, "0123456789"))
		if !found || digits == 0 {
			continue
		}
		number := atoi(rest[:digits])
		font := declared[number]
		switch rest[digits:] {
		case "":
			font.File = s.keys[key]
		case ".height":
			font.Height = atoi(s.keys[key])
		}
		declared[number] = font
	}
	for number, font := range declared {
		if font.File != "" {
			files.Fonts[number] = font
		}
	}
	return files
}

// reader builds the model elements from the keys of a section.
type reader struct {
	animations      map[int]air.Animation
	localcoordWidth int
	legacyCombo     bool
}

func newLayout(layerNo int) Layout {
	return Layout{Facing: 1, VFacing: 1, LayerNo: layerNo, Scale: [2]float32{1, 1}}
}

// readLayout is Ikemen GO's Layout.Read (common.go:1348) for the keys modelled.
func readLayout(k iniKeys, pre string, layerNo int) Layout {
	l := newLayout(layerNo)
	k.floats(pre+"offset", &l.Offset[0], &l.Offset[1])
	if k[pre+"facing"] != "" {
		l.Facing = signOf(atoi(k[pre+"facing"]))
	}
	if k[pre+"vfacing"] != "" {
		l.VFacing = signOf(atoi(k[pre+"vfacing"]))
	}
	k.ints(pre+"layerno", &l.LayerNo)
	l.LayerNo = min(2, max(l.LayerNo, math.MinInt16))
	k.floats(pre+"scale", &l.Scale[0], &l.Scale[1])
	k.floats(pre+"xshear", &l.XShear)
	l.HasWindow = k.ints(pre+"window", &l.Window[0], &l.Window[1], &l.Window[2], &l.Window[3])
	if l.HasWindow {
		l.Window = normalizeWindow(l.Window)
	}
	return l
}

// normalizeWindow turns the corners x1, y1, x2, y2 of a window into its
// x, y, width and height, swapping a corner that is reversed first
// (common.go:1383-1394).
func normalizeWindow(w [4]int) [4]int {
	if w[2] < w[0] {
		w[0], w[2] = w[2], w[0]
	}
	if w[3] < w[1] {
		w[1], w[3] = w[3], w[1]
	}
	w[2] -= w[0]
	w[3] -= w[1]
	return w
}

// readPalFX is Ikemen GO's ReadPalFX (common.go:1568-1630) for the keys
// pre+"palfx.". Like Ikemen GO, sinadd and sinmul share one buffer, and
// sincolor and sinhue another: a value left empty keeps what the key read
// before it left.
func readPalFX(k iniKeys, pre string) PalFX {
	pre += "palfx."
	p := PalFX{Time: -1, Mul: [3]int{256, 256, 256}, Color: 1}
	k.ints(pre+"time", &p.Time)
	k.ints(pre+"add", &p.Add[0], &p.Add[1], &p.Add[2])
	k.ints(pre+"mul", &p.Mul[0], &p.Mul[1], &p.Mul[2])
	var s [4]int
	if k.ints(pre+"sinadd", &s[0], &s[1], &s[2], &s[3]) {
		p.SinAdd, p.SinAddCycle = sinAmplitudes(s)
	}
	if k.ints(pre+"sinmul", &s[0], &s[1], &s[2], &s[3]) {
		p.SinMul, p.SinMulCycle = sinAmplitudes(s)
	}
	var c [2]int
	if k.ints(pre+"sincolor", &c[0], &c[1]) {
		p.SinColor, p.SinColorCycle = sinAmplitude(c)
	}
	if k.ints(pre+"sinhue", &c[0], &c[1]) {
		p.SinHue, p.SinHueCycle = sinAmplitude(c)
	}
	k.flag(pre+"invertall", &p.InvertAll)
	k.ints(pre+"invertblend", &p.InvertBlend)
	var n float32
	if k.floats(pre+"color", &n) {
		p.Color = n / 256
	}
	if k.floats(pre+"hue", &n) {
		p.Hue = n / 512
	}
	return p
}

// sinAmplitudes splits three amplitudes and a cycle; a negative cycle
// negates the amplitudes and the cycle.
func sinAmplitudes(s [4]int) (amplitudes [3]int, cycle int) {
	sign := 1
	if s[3] < 0 {
		sign = -1
	}
	return [3]int{sign * s[0], sign * s[1], sign * s[2]}, sign * s[3]
}

// sinAmplitude is sinAmplitudes for one amplitude.
func sinAmplitude(c [2]int) (amplitude, cycle int) {
	if c[1] < 0 {
		return -c[0], -c[1]
	}
	return c[0], c[1]
}

func signOf(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}

// element is Ikemen GO's ReadAnimLayout (common.go:1521): an anim key counts
// only when the action exists.
func (r reader) element(k iniKeys, pre string, layerNo int) Element {
	e := Element{}
	e.HasSprite = k.ints(pre+"spr", &e.Sprite.Group, &e.Sprite.Image)
	var anim int
	if k.ints(pre+"anim", &anim) {
		if _, exists := r.animations[anim]; exists {
			e.HasAnim, e.Anim = true, anim
		}
	}
	e.Layout = readLayout(k, pre, layerNo)
	e.PalFX = readPalFX(k, pre)
	return e
}

// text is Ikemen GO's readFSText (fightscreen.go:245). fallback is the text
// when the text key is missing; align is the alignment when the font key does
// not give one.
func text(k iniKeys, pre, fallback string, layerNo, align int) Text {
	t := Text{
		Font:   TextFont{No: -1, Align: align, Color: [3]int{-1, -1, -1}, Alpha: 255},
		Text:   fallback,
		Layout: readLayout(k, pre, layerNo),
		PalFX:  readPalFX(k, pre),
	}
	f := &t.Font
	k.ints(pre+"font", &f.No, &f.Bank, &f.Align, &f.Color[0], &f.Color[1], &f.Color[2], &f.Alpha)
	if value, ok := k.quoted(pre + "text"); ok {
		t.Text = value
	}
	return t
}

// bar reads what [Lifebar] and [Powerbar] share (fightscreen.go:490, :904).
func (r reader) bar(k iniKeys, pre string) Bar {
	var b Bar
	k.ints(pre+"pos", &b.Pos[0], &b.Pos[1])
	k.ints(pre+"range.x", &b.RangeX[0], &b.RangeX[1])
	k.ints(pre+"range.y", &b.RangeY[0], &b.RangeY[1])
	b.Bg0 = r.element(k, pre+"bg0.", 0)
	b.Bg1 = r.element(k, pre+"bg1.", 0)
	b.Bg2 = r.element(k, pre+"bg2.", 0)
	b.Mid = r.element(k, pre+"mid.", 0)
	b.Front = r.element(k, pre+"front.", 0)
	b.Top = r.element(k, pre+"top.", 0)
	k.flag("leaderontop", &b.LeaderOnTop)
	return b
}

// keyDigitRuns is, for every key starting with pre+name+digits+".", the digit
// runs of the whole key, the player number's included: the shared first step
// of Ikemen GO's readMultipleValues, readMultipleValuesF and
// readMultipleFSText (fightscreen.go:358-415).
func keyDigitRuns(k iniKeys, pre, name string) [][]string {
	start := regexp.MustCompile("^" + regexp.QuoteMeta(pre+name) + "[0-9]+\\.")
	digits := regexp.MustCompile("[0-9]+")
	var out [][]string
	for key := range k {
		if start.MatchString(key) {
			out = append(out, digits.FindAllString(key, -1))
		}
	}
	return out
}

// floatVariants reads the per-value elements of a life, guard or stun bar as
// readMultipleValuesF does (fightscreen.go:378-396): a key counts only if its
// digit runs number exactly 2, the second one being the value v. The
// variant is keyed float32(v), the first key found per key wins, and its
// element is read from pre+name+v+".": p1.bg150.* is keyed 150 and read from
// p1.bg1150., p1.front050.* is keyed 50 and read from p1.front50..
// shortcut: From is int(v), imprecise beyond 2^24 (float32 key), and a run of
// ~309 digits overflows to +Inf as Ikemen GO's Atof does, never in a real file.
func (r reader) floatVariants(k iniKeys, pre, name string) []Variant {
	seen := map[float32]bool{}
	var out []Variant
	for _, runs := range keyDigitRuns(k, pre, name) {
		if len(runs) != 2 {
			continue
		}
		v, _ := strconv.ParseFloat(runs[1], 64)
		key := float32(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		suffix := fmt.Sprintf("%v", v)
		element := r.element(k, pre+name+suffix+".", 0)
		out = append(out, Variant{From: int(v), Element: element})
	}
	slices.SortFunc(out, func(a, b Variant) int { return a.From - b.From })
	return out
}

// redVariants reads the per-value red life elements as readMultipleValues
// does (fightscreen.go:358-375): floatVariants' rule, with an integer value:
// p1.red050.* is keyed 50 and read from p1.red50..
func (r reader) redVariants(k iniKeys, pre string) []Variant {
	seen := map[int]bool{}
	var out []Variant
	for _, runs := range keyDigitRuns(k, pre, "red") {
		if len(runs) != 2 {
			continue
		}
		v := atoi(runs[1])
		if seen[v] {
			continue
		}
		seen[v] = true
		element := r.element(k, pre+"red"+strconv.Itoa(v)+".", 0)
		out = append(out, Variant{From: v, Element: element})
	}
	slices.SortFunc(out, func(a, b Variant) int { return a.From - b.From })
	return out
}

// withVariants is b with its per-value elements, read by read.
func withVariants(b Bar, k iniKeys, pre string, read func(iniKeys, string, string) []Variant) Bar {
	b.Bg0Variants = read(k, pre, "bg0")
	b.Bg1Variants = read(k, pre, "bg1")
	b.Bg2Variants = read(k, pre, "bg2")
	b.FrontVariants = read(k, pre, "front")
	return b
}

// powerVariants reads a power bar's per-value elements pre+name+N.* and its
// max form pre+name+max.* (powerKeys), in rising order, the max one first.
func (r reader) powerVariants(k iniKeys, pre, name string) []Variant {
	var out []Variant
	for _, key := range powerKeys(k, pre, name) {
		element := r.element(k, pre+name+key.suffix+".", 0)
		out = append(out, Variant{From: key.from, Max: key.max, Element: element})
	}
	return out
}

func (r reader) playerLife(k iniKeys, pre string) PlayerLife {
	l := PlayerLife{Bar: withVariants(r.bar(k, pre), k, pre, r.floatVariants), MidFreeze: true, MidDelay: 30, MidMult: 1, MidSteps: 8}
	k.flag("mid.shift", &l.MidShift)
	k.flag("mid.freeze", &l.MidFreeze)
	k.ints("mid.delay", &l.MidDelay)
	k.floats("mid.mult", &l.MidMult)
	k.floats("mid.steps", &l.MidSteps)
	l.MidSteps = max(1, l.MidSteps)
	l.Red = r.element(k, pre+"red.", 0)
	l.RedVariants = r.redVariants(k, pre)
	l.Shift = r.element(k, pre+"shift.", 0)
	l.Warn = r.element(k, pre+"warn.", 0)
	k.ints(pre+"warn.range", &l.WarnRange[0], &l.WarnRange[1])
	l.Value = text(k, pre+"value.", "%d", 0, 0)
	l.ValueVariants = textVariants(k, pre, "value", "%d")
	l.RedValue = text(k, pre+"red.value.", "%d", 0, 0)
	l.RedValueVariants = textVariants(k, pre, "red.value", "%d")
	k.flag(pre+"scalefill", &l.ScaleFill)
	return l
}

func (r reader) powerBar(k iniKeys, pre string) PowerBar {
	p := PowerBar{
		Bar:             withVariants(r.bar(k, pre), k, pre, r.powerVariants),
		Shift:           r.element(k, pre+"shift.", 0),
		Counter:         text(k, pre+"counter.", "%i", 0, 0),
		CounterVariants: powerTextVariants(k, pre, "counter", "%i"),
		Value:           text(k, pre+"value.", "%d", 0, 0),
		ValueVariants:   powerTextVariants(k, pre, "value", "%d"),
	}
	k.ints(pre+"counter.format.rounding", &p.CounterRounding)
	if p.CounterRounding < 1 {
		p.CounterRounding = 1000
	}
	k.ints(pre+"value.format.power.rounding", &p.ValueRounding)
	if p.ValueRounding < 1 {
		p.ValueRounding = 1
	}
	k.flag(pre+"levelbars", &p.LevelBars)
	k.flag(pre+"scalefill", &p.ScaleFill)
	// Level sounds (fightscreen.go:1006-1016): the player's key, else the shared one.
	for i := range p.LevelSnd {
		p.LevelSnd[i] = SoundRef{Group: -1, Number: -1}
		if !k.ints(fmt.Sprintf("%slevel%d.snd", pre, i+1), &p.LevelSnd[i].Group, &p.LevelSnd[i].Number) {
			k.ints(fmt.Sprintf("level%d.snd", i+1), &p.LevelSnd[i].Group, &p.LevelSnd[i].Number)
		}
	}
	p.LevelMaxSnd = SoundRef{Group: -1, Number: -1}
	if !k.ints(pre+"levelmax.snd", &p.LevelMaxSnd.Group, &p.LevelMaxSnd.Number) {
		k.ints("levelmax.snd", &p.LevelMaxSnd.Group, &p.LevelMaxSnd.Number)
	}
	return p
}

// powerKey is a key of a power bar's pre+name keys: its spelling, and either
// the max form or the integer it is keyed by.
type powerKey struct {
	suffix string
	max    bool
	from   int
}

// powerKeys is readPBKeys (fightscreen.go:911-935), shared by the power bar's
// elements and texts: for each key pre+name+suffix+"." (suffix not empty), a
// "max" suffix is the max key, and a suffix IsNumeric (ParseFloat) is keyed by
// its integer value (atoi), the one stored at -1 being the max key too. A
// "max" spelling wins over a number; of several spellings of one key the
// first in sorted key order wins (Ikemen GO's depends on its map order).
// Keys below -1 are dropped. The result is the max key if any, then the
// others in rising order.
func powerKeys(k iniKeys, pre, name string) []powerKey {
	maxKey, hasMax, maxIsWord := "", false, false
	spellings := map[int]string{}
	for _, key := range slices.Sorted(maps.Keys(k)) {
		rest, ok := strings.CutPrefix(key, pre+name)
		if !ok {
			continue
		}
		suffix, _, found := strings.Cut(rest, ".")
		if !found || suffix == "" {
			continue
		}
		if strings.EqualFold(suffix, "max") {
			if !maxIsWord {
				maxKey, hasMax, maxIsWord = suffix, true, true
			}
			continue
		}
		if _, err := strconv.ParseFloat(strings.TrimSpace(suffix), 64); err != nil {
			continue
		}
		n := atoi(suffix)
		if n == -1 && !hasMax {
			maxKey, hasMax = suffix, true
			continue
		}
		_, taken := spellings[n]
		if n >= 0 && !taken {
			spellings[n] = suffix
		}
	}
	var out []powerKey
	if hasMax {
		out = append(out, powerKey{suffix: maxKey, max: true})
	}
	for _, n := range slices.Sorted(maps.Keys(spellings)) {
		out = append(out, powerKey{suffix: spellings[n], from: n})
	}
	return out
}

// powerTextVariants reads the per-value texts pre+name+N.* and pre+name+max.*
// of a power bar (powerKeys), in rising order of From, the max text first.
func powerTextVariants(k iniKeys, pre, name, fallback string) []TextVariant {
	var out []TextVariant
	for _, key := range powerKeys(k, pre, name) {
		t := text(k, pre+name+key.suffix+".", fallback, 0, 0)
		out = append(out, TextVariant{From: key.from, Max: key.max, Text: t})
	}
	return out
}

// face is readFightScreenFace (fightscreen.go:1870).
func (r reader) face(k iniKeys, pre string) Face {
	f := Face{
		FaceSprite:   SpriteRef{Group: -1},
		FacePalShare: true,
		Teammate:     FaceTeammate{FaceSprite: SpriteRef{Group: -1}, FacePalShare: true},
	}
	k.ints(pre+"pos", &f.Pos[0], &f.Pos[1])
	f.Bg = r.element(k, pre+"bg.", 0)
	f.Bg0 = r.element(k, pre+"bg0.", 0)
	f.Bg1 = r.element(k, pre+"bg1.", 0)
	f.Bg2 = r.element(k, pre+"bg2.", 0)
	f.Top = r.element(k, pre+"top.", 0)
	f.Ko = r.element(k, pre+"ko.", 0)
	k.ints(pre+"face.spr", &f.FaceSprite.Group, &f.FaceSprite.Image)
	f.FaceLayout = readLayout(k, pre+"face.", 0)
	k.flag(pre+"face.palshare", &f.FacePalShare)
	k.flag(pre+"face.palfxshare", &f.FacePalFxShare)
	k.flag(pre+"face.darkenshare", &f.FaceDarkenShare)
	k.flag("leaderontop", &f.LeaderOnTop)

	t := &f.Teammate
	k.ints(pre+"teammate.pos", &t.Pos[0], &t.Pos[1])
	k.ints(pre+"teammate.spacing", &t.Spacing[0], &t.Spacing[1])
	t.Bg = r.element(k, pre+"teammate.bg.", 0)
	t.Bg0 = r.element(k, pre+"teammate.bg0.", 0)
	t.Bg1 = r.element(k, pre+"teammate.bg1.", 0)
	t.Bg2 = r.element(k, pre+"teammate.bg2.", 0)
	t.Top = r.element(k, pre+"teammate.top.", 0)
	t.Ko = r.element(k, pre+"teammate.ko.", 0)
	k.ints(pre+"teammate.face.spr", &t.FaceSprite.Group, &t.FaceSprite.Image)
	t.FaceLayout = readLayout(k, pre+"teammate.face.", 0)
	k.flag(pre+"teammate.ko.hide", &t.KoHide)
	k.flag(pre+"teammate.face.palshare", &t.FacePalShare)
	return f
}

// name is readFightScreenName (fightscreen.go:2125).
func (r reader) name(k iniKeys, pre string) Name {
	n := Name{
		Name: text(k, pre+"name.", "", 0, 0),
		Bg:   r.element(k, pre+"bg.", 0),
		Top:  r.element(k, pre+"top.", 0),
		Teammate: NameTeammate{
			Name: text(k, pre+"teammate.name.", "", 0, 0),
			Bg:   r.element(k, pre+"teammate.bg.", 0),
		},
	}
	k.ints(pre+"pos", &n.Pos[0], &n.Pos[1])
	k.flag("leaderontop", &n.LeaderOnTop)
	k.ints(pre+"teammate.pos", &n.Teammate.Pos[0], &n.Teammate.Pos[1])
	k.ints(pre+"teammate.spacing", &n.Teammate.Spacing[0], &n.Teammate.Spacing[1])
	k.flag(pre+"teammate.ko.hide", &n.Teammate.KoHide)
	return n
}

// winIcon is readFightScreenWinIcon (fightscreen.go:2238).
func (r reader) winIcon(k iniKeys, pre string) WinIcon {
	w := WinIcon{
		UseIconUpTo: 4,
		Counter:     text(k, pre+"counter.", "%i", 0, 0),
		Bg0:         r.element(k, pre+"bg0.", 0),
		Top:         r.element(k, pre+"top.", 0),
		Icons: WinIcons{
			Normal:   r.element(k, pre+"n.", 0),
			Special:  r.element(k, pre+"s.", 0),
			Hyper:    r.element(k, pre+"h.", 0),
			Cheese:   r.element(k, pre+"c.", 0),
			Time:     r.element(k, pre+"t.", 0),
			Throw:    r.element(k, pre+"throw.", 0),
			Suicide:  r.element(k, pre+"suicide.", 0),
			Teammate: r.element(k, pre+"teammate.", 0),
			Perfect:  r.element(k, pre+"perfect.", 0),
			Clutch:   r.element(k, pre+"clutch.", 0),
		},
	}
	k.ints(pre+"pos", &w.Pos[0], &w.Pos[1])
	k.ints(pre+"iconoffset", &w.IconOffset[0], &w.IconOffset[1])
	k.ints("useiconupto", &w.UseIconUpTo)
	return w
}

// winCount is readFightScreenWinCount (fightscreen.go:4649) for one player.
func (r reader) winCount(k iniKeys, pre string) WinCount {
	return r.modeText(k, pre, ".", "")
}

// modeText reads what the mode sections share (fightscreen.go:4350-4690):
// the position, text, bg, top and enabled keys under pre, and the format keys
// (always unprefixed) with the separators the section starts from.
func (r reader) modeText(k iniKeys, pre, decimalSeparator, integerSeparator string) ModeText {
	w := ModeText{
		Text:    text(k, pre+"text.", "", 0, 0),
		Bg:      r.element(k, pre+"bg.", 0),
		Top:     r.element(k, pre+"top.", 0),
		Enabled: map[string]bool{},

		IntegerSeparator: integerSeparator,
		DecimalSeparator: decimalSeparator,
	}
	if value, ok := k.quoted("format.integer.separator"); ok {
		w.IntegerSeparator = value
	}
	if value, ok := k.quoted("format.decimal.separator"); ok {
		w.DecimalSeparator = value
	}
	k.ints("format.integer.pad", &w.IntegerPad)
	k.ints("format.decimal.places", &w.DecimalPlaces)
	k.floats("score.min", &w.Min)
	k.floats("score.max", &w.Max)
	k.ints(pre+"pos", &w.Pos[0], &w.Pos[1])
	for key := range k {
		if mode, ok := strings.CutPrefix(key, pre+"enabled."); ok {
			var on bool
			k.flag(key, &on)
			w.Enabled[mode] = on
		}
	}
	return w
}

// time is readFightScreenTime (fightscreen.go:2405).
func (r reader) time(k iniKeys) Time {
	t := Time{
		Counter:         text(k, "counter.", "", 0, 0),
		CounterVariants: textVariants(k, "", "counter", ""),
		Bg:              r.element(k, "bg.", 0),
		Top:             r.element(k, "top.", 0),
		FramesPerCount:  60,
	}
	k.ints("pos", &t.Pos[0], &t.Pos[1])
	k.ints("framespercount", &t.FramesPerCount)
	return t
}

// combo is readFightScreenCombo (fightscreen.go:2514) for team 1 or 2. Without
// an Ikemen GO version, MUGEN syntax applies: team N reads the teamN. keys when
// teamN.pos is written and the unprefixed keys otherwise; Ikemen GO reads
// teamN. keys with selectors (fightscreen.go:5332-5353).
func (r reader) combo(s iniSection, team int) Combo {
	prefix := fmt.Sprintf("team%d.", team)
	k := s.keys
	if !r.legacyCombo {
		k = s.forPlayer("team", team)
	} else if _, ok := k[prefix+"pos"]; !ok {
		prefix = ""
	}
	align := 0
	if prefix == "" {
		align = 1
		if team == 2 {
			align = -1
		}
	}
	c := Combo{
		Counter:          text(k, prefix+"counter.", "%i", 2, align),
		CounterVariants:  textVariantsAt(k, prefix, "counter", "%i", 2, align),
		Text:             text(k, prefix+"text.", "", 2, align),
		TextVariants:     textVariantsAt(k, prefix, "text", "", 2, align),
		TextAnim:         r.element(k, prefix+"text.", 2),
		TextAnimVariants: r.textAnimVariants(k, prefix),
		Bg:               r.element(k, prefix+"bg0.", 2),
		Top:              r.element(k, prefix+"top.", 2),
		CounterShake:     counterShake(k, prefix),
		TextShake:        textShake(k, prefix),
		DisplayTime:      90,
		ShowSpeed:        8,
		HideSpeed:        4,
		AutoAlign:        true,
	}
	// The decimal format is shared by both teams and has no team prefix.
	s.keys.ints("format.decimal.places", &c.DecimalPlaces)
	if separator, ok := s.keys.quoted("format.decimal.separator"); ok {
		c.DecimalSeparator = separator
	}
	k.ints(prefix+"pos", &c.Pos[0], &c.Pos[1])
	k.floats(prefix+"start.x", &c.StartX)
	k.ints(prefix+"displaytime", &c.DisplayTime)
	k.floats(prefix+"showspeed", &c.ShowSpeed)
	c.ShowSpeed = max(1, c.ShowSpeed)
	k.floats(prefix+"hidespeed", &c.HideSpeed)
	k.flag(prefix+"autoalign", &c.AutoAlign)
	if team == 2 && prefix == "" {
		// MUGEN 1.0 shares the keys between teams; team 2 is the mirror.
		c.Pos[0] = r.localcoordWidth - c.Pos[0]
	}
	if team == 2 && prefix != "" {
		c.StartX = r.mirrorStartX(c.Pos[0], c.StartX)
	}
	return c
}

// textAnimVariants reads the animation or sprite of each textN. of a combo, as
// the text variants are keyed (fightscreen.go:2565-2572).
func (r reader) textAnimVariants(k iniKeys, prefix string) []Variant {
	var out []Variant
	for _, v := range textVariantsAt(k, prefix, "text", "", 2, 0) {
		element := r.element(k, prefix+"text"+strconv.Itoa(v.From)+".", 2)
		out = append(out, Variant{From: v.From, Element: element})
	}
	return out
}

// counterShake reads a combo counter's shake: the old keys counter.shake,
// counter.time and counter.mult, then the new counter.shake.* ones over them
// (fightscreen.go:2536-2562).
func counterShake(k iniKeys, prefix string) Shake {
	s := defaultShake()
	var old bool
	k.flag(prefix+"counter.shake", &old)
	if old {
		s.Time, s.Phase, s.Scale = 8, 90, 1.35
	}
	k.ints(prefix+"counter.time", &s.Time)
	var mult float32
	if k.floats(prefix+"counter.mult", &mult) {
		s.Scale = 1 + float32(s.Time)*mult
	}
	return readShake(k, prefix+"counter.shake.", s)
}

// textShake reads a combo text's shake, the new keys only (fightscreen.go:2574-2582).
func textShake(k iniKeys, prefix string) Shake {
	return readShake(k, prefix+"text.shake.", defaultShake())
}

// readShake reads the keys pre+time, freq, phase, ampl, scale, dir, diradd and
// decay over s; a freq sets the phase to 90 when it is 90 or more and 0 otherwise
// before phase is read (ComboShake.setDefaultPhase).
func readShake(k iniKeys, pre string, s Shake) Shake {
	k.ints(pre+"time", &s.Time)
	if k.floats(pre+"freq", &s.Freq) {
		s.Phase = 0
		if s.Freq >= 90 {
			s.Phase = 90
		}
	}
	k.floats(pre+"phase", &s.Phase)
	k.floats(pre+"ampl", &s.Ampl)
	k.floats(pre+"scale", &s.Scale)
	k.floats(pre+"dir", &s.Dir)
	k.floats(pre+"diradd", &s.DirAdd)
	k.floats(pre+"decay", &s.Decay)
	return s
}

// action is readFightScreenAction (fightscreen.go:3088) for team 1 or 2.
func (r reader) action(k iniKeys, team int) Action {
	pre := fmt.Sprintf("team%d.", team)
	a := Action{
		Text:        text(k, pre+"text.", "", 2, 0),
		Bg:          r.element(k, pre+"bg.", 2),
		Front:       r.element(k, pre+"front.", 2),
		DisplayTime: 90,
		ShowSpeed:   8,
		HideSpeed:   4,
		Max:         8,
	}
	// The front is the message's sprite or animation (appendAction,
	// fightscreen.go:6094-6095).
	a.Front.HasSprite, a.Front.Sprite = false, SpriteRef{}
	a.Front.HasAnim, a.Front.Anim = false, 0
	k.ints(pre+"pos", &a.Pos[0], &a.Pos[1])
	k.ints(pre+"spacing", &a.Spacing[0], &a.Spacing[1])
	k.floats(pre+"start.x", &a.StartX)
	k.ints(pre+"displaytime", &a.DisplayTime)
	k.floats(pre+"showspeed", &a.ShowSpeed)
	a.ShowSpeed = max(1, a.ShowSpeed)
	k.floats(pre+"hidespeed", &a.HideSpeed)
	k.ints(pre+"max", &a.Max)
	if team == 2 {
		a.StartX = r.mirrorStartX(a.Pos[0], a.StartX)
	}
	return a
}

// mirrorStartX is how Ikemen GO turns the start.x of the second team into the
// side it slides in from. A mirror at or right of the left edge keeps the
// movement enabled by sliding from the distance to the team's position.
func (r reader) mirrorStartX(posX int, startX float32) float32 {
	mirrored := float32(r.localcoordWidth) - startX
	if mirrored >= 0 {
		return min(float32(posX)-startX, 0)
	}
	return mirrored
}

// written reports a call or a layer of prefix pre: one whose text, spr or anim
// key is there, whatever its value (sectionExists, fightscreen.go:3457).
func written(k iniKeys, pre string) bool {
	for _, key := range []string{"text", "spr", "anim"} {
		if _, ok := k[pre+key]; ok {
			return true
		}
	}
	return false
}

// ownOrShared is the prefix a side's part of a call is read from: the side's
// own when it is written, the shared one otherwise (readATS and readLayout,
// fightscreen.go:3463-3474). The keys of the two are never merged.
func ownOrShared(k iniKeys, own, shared string) string {
	if written(k, own) {
		return own
	}
	return shared
}

// announcement is Ikemen GO's ReadAnimTextSnd (common.go:1648) and the layers
// read with it, the bg ones on layer bgLayerNo by default.
func (r reader) announcement(k iniKeys, pre string, layerNo, bgLayerNo int) Announcement {
	a := r.callBody(k, pre, layerNo)
	for i := range announcementLayers {
		a.addBg(i, r.element(k, layerPrefix(pre, i), bgLayerNo))
	}
	a.Top = r.element(k, pre+"top.", layerNo)
	return a
}

// callBody is an announcement without its layers.
func (r reader) callBody(k iniKeys, pre string, layerNo int) Announcement {
	a := Announcement{
		Sound:       SoundRef{Group: -1},
		Text:        text(k, pre, "", layerNo, 0),
		Element:     r.element(k, pre, layerNo),
		DisplayTime: -2,
	}
	k.ints(pre+"snd", &a.Sound.Group, &a.Sound.Number)
	k.ints(pre+"displaytime", &a.DisplayTime)
	return a
}

// layerPrefix is the prefix of the i-th background layer of the call pre.
func layerPrefix(pre string, i int) string { return fmt.Sprintf("%sbg%d.", pre, i) }

// addBg adds the layer bg i, unless it shows nothing.
func (a *Announcement) addBg(i int, layer Element) {
	if !layer.HasAnim && !layer.HasSprite {
		return
	}
	a.Bg = append(a.Bg, layer)
	if i == 0 {
		a.HasBg0 = true
	}
}

// sideCall is the call name ("win.", "ai.win2."...) of a side: its text, each
// of its layers and its top come each from the side's own keys or from the
// shared ones (fightscreen.go:3463-3484, 3516-3518).
func (r reader) sideCall(k iniKeys, player, name string) Announcement {
	own := player + name
	a := r.callBody(k, ownOrShared(k, own, name), resultLayer)
	for i := range announcementLayers {
		a.addBg(i, r.element(k, ownOrShared(k, layerPrefix(own, i), layerPrefix(name, i)), resultLayer))
	}
	a.Top = r.element(k, ownOrShared(k, own+"top.", name+"top."), resultLayer)
	return a
}

// resultLayer is the default layer of the win and draw calls and of their
// layers.
const resultLayer = 1

// resultCalls are the four calls of a result (name "win", "ai.win" or
// "ai.lose"), by team size then side, and which ones are written. Those of three
// and four that are not take the one of two, in Ikemen GO's order: the second
// side is read last and takes both sides of it (fightscreen.go:3508-3513), which
// drops a call written for the first side alone.
func (r reader) resultCalls(k iniKeys, name string) (calls [4][2]Announcement, exists [2][4]bool) {
	for side := range 2 {
		player := playerPrefix(side)
		for size, suffix := range []string{"", "2", "3", "4"} {
			call := name + suffix + "."
			found := written(k, player+call) || written(k, call)
			if size >= 2 && !found {
				calls[size] = calls[1]
				exists[side][size] = exists[side][1]
				continue
			}
			exists[side][size] = found
			calls[size][side] = r.sideCall(k, player, call)
		}
	}
	return calls, exists
}

// aiCalls are resultCalls, nil for those not written.
func (r reader) aiCalls(k iniKeys, name string) (out [4][2]*Announcement) {
	calls, exists := r.resultCalls(k, name)
	for size := range calls {
		for side := range calls[size] {
			if exists[side][size] {
				call := calls[size][side]
				out[size][side] = &call
			}
		}
	}
	return out
}

// winTypeCall is readFSBgTextSnd (fightscreen.go:313).
func (r reader) winTypeCall(k iniKeys, pre string) WinTypeCall {
	c := WinTypeCall{
		Text:  text(k, pre+"text.", "", 0, 0),
		Bg:    r.element(k, pre+"bg.", 0),
		Sound: SoundRef{Group: -1},
	}
	k.ints(pre+"pos", &c.Pos[0], &c.Pos[1])
	k.ints(pre+"time", &c.Time)
	k.ints(pre+"displaytime", &c.DisplayTime)
	k.ints(pre+"snd", &c.Sound.Group, &c.Sound.Number)
	c.SndTime = c.Time
	k.ints(pre+"sndtime", &c.SndTime)
	return c
}

func (r reader) winTypeCalls(k iniKeys, player string) WinTypeCalls {
	return WinTypeCalls{
		Normal:   r.winTypeCall(k, player+"n."),
		Special:  r.winTypeCall(k, player+"s."),
		Hyper:    r.winTypeCall(k, player+"h."),
		Cheese:   r.winTypeCall(k, player+"c."),
		Time:     r.winTypeCall(k, player+"t."),
		Throw:    r.winTypeCall(k, player+"throw."),
		Suicide:  r.winTypeCall(k, player+"suicide."),
		Teammate: r.winTypeCall(k, player+"teammate."),
		Perfect:  r.winTypeCall(k, player+"perfect."),
		Clutch:   r.winTypeCall(k, player+"clutch."),
	}
}

// announcementLayers is how many background layers an announcement reads,
// bg0 to bg31 (ReadAnimLayout over a [32]AnimLayout, fightscreen.go:3359).
const announcementLayers = 32

// round is readFightScreenRound (fightscreen.go:3342).
func (r reader) round(k iniKeys) Round {
	ro := Round{
		StartWaitTime: 30, CtrlTime: 30, SlowTime: 60, SlowSpeed: 0.25,
		OverHitTime: 10, OverWaitTime: 45, OverWinTime: 45, OverForceWinTime: 900,
		OverTime: 210, ShutterTime: 15, ClutchThreshold: 10, CallFightTime: 60,
		FadeIn: Fade{Time: 30, Anim: -1}, FadeOut: Fade{Time: 30, Anim: -1},
	}
	k.ints("pos", &ro.Pos[0], &ro.Pos[1])
	k.ints("start.waittime", &ro.StartWaitTime)
	ro.StartWaitTime = max(1, ro.StartWaitTime)
	k.ints("round.time", &ro.RoundTime)
	ro.RoundSndTime = ro.RoundTime
	k.ints("round.sndtime", &ro.RoundSndTime)
	for i := range ro.Round {
		ro.Round[i] = r.announcement(k, fmt.Sprintf("round%d.", i+1), 2, 2)
	}
	ro.RoundDefault = r.announcement(k, "round.default.", 2, 2)
	ro.RoundSingle = r.announcement(k, "round.single.", 2, 2)
	ro.RoundFinal = r.announcement(k, "round.final.", 2, 2)

	k.ints("fight.time", &ro.FightTime)
	ro.FightSndTime = ro.FightTime
	k.ints("fight.sndtime", &ro.FightSndTime)
	ro.Fight = r.announcement(k, "fight.", 2, 2)
	k.ints("ctrl.time", &ro.CtrlTime)
	ro.CtrlTime = max(1, ro.CtrlTime)

	k.ints("ko.time", &ro.KoTime)
	ro.KoSndTime = ro.KoTime
	k.ints("ko.sndtime", &ro.KoSndTime)
	ro.Ko = r.announcement(k, "ko.", 1, 2)
	ro.DkoTime, ro.DkoSndTime = ro.KoTime, ro.KoSndTime
	k.ints("dko.time", &ro.DkoTime)
	k.ints("dko.sndtime", &ro.DkoSndTime)
	k.flag("dko.showdraw", &ro.DkoShowDraw)
	ro.Dko = r.announcement(k, "dko.", 1, 2)
	ro.ToTime, ro.ToSndTime = ro.KoTime, ro.KoSndTime
	k.ints("to.time", &ro.ToTime)
	k.ints("to.sndtime", &ro.ToSndTime)
	ro.To = r.announcement(k, "to.", 1, 2)
	ro.Draw = r.announcement(k, "draw.", resultLayer, resultLayer)
	wins, _ := r.resultCalls(k, "win")
	ro.Win = wins[0]
	copy(ro.WinTeam[:], wins[1:])
	ro.AIWin = r.aiCalls(k, "ai.win")
	ro.AILose = r.aiCalls(k, "ai.lose")
	for i := range ro.WinTypes {
		ro.WinTypes[i] = r.winTypeCalls(k, playerPrefix(i))
	}

	k.ints("slow.time", &ro.SlowTime)
	ro.SlowFadeTime = int(float32(ro.SlowTime) * 0.75)
	k.ints("slow.fadetime", &ro.SlowFadeTime)
	ro.SlowFadeTime = min(ro.SlowFadeTime, ro.SlowTime)
	k.floats("slow.speed", &ro.SlowSpeed)
	ro.SlowSpeed = min(max(ro.SlowSpeed, 0.01), 1)
	k.ints("over.hittime", &ro.OverHitTime)
	ro.OverHitTime = max(1, ro.OverHitTime)
	k.ints("over.waittime", &ro.OverWaitTime)
	ro.OverWaitTime = max(1, ro.OverWaitTime)
	k.ints("over.wintime", &ro.OverWinTime)
	ro.OverWinTime = max(1, ro.OverWinTime)
	k.ints("over.forcewintime", &ro.OverForceWinTime)
	ro.OverForceWinTime = max(1, ro.OverForceWinTime)
	k.ints("over.time", &ro.OverTime)
	ro.OverTime = max(1, ro.OverTime)
	k.ints("win.time", &ro.WinTime)
	ro.WinSndTime = ro.WinTime
	k.ints("win.sndtime", &ro.WinSndTime)
	k.ints("shutter.time", &ro.ShutterTime)
	k.ints("clutch.threshold", &ro.ClutchThreshold)
	k.ints("callfight.time", &ro.CallFightTime)
	r.fade(k, "fadein.", &ro.FadeIn)
	r.fade(k, "fadeout.", &ro.FadeOut)
	return ro
}

// fade reads a fade of [Round] (readLbFade, fightscreen.go:3319): its time,
// colour, and the action that replaces the colour when the lifebar has it.
func (r reader) fade(k iniKeys, prefix string, f *Fade) {
	k.ints(prefix+"time", &f.Time)
	k.ints(prefix+"col", &f.Col[0], &f.Col[1], &f.Col[2])
	f.Anim = -1
	k.ints(prefix+"anim", &f.Anim)
	_, f.HasAnim = r.animations[f.Anim]
}
