package lifebar

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func textAt(s string) Text { return Text{Text: s} }

// fightscreen.go:833-838: the highest variant the value reaches.
func TestPickText_ShowsTheHighestVariantTheValueReaches(t *testing.T) {
	variants := []TextVariant{{From: 20, Text: textAt("b")}, {From: 60, Text: textAt("c")}}
	for ratio, want := range map[float32]string{0.10: "base", 0.20: "b", 0.599: "b", 1: "c"} {
		if got := PickText(textAt("base"), variants, ratio).Text; got != want {
			t.Errorf("ratio %v: %q, want %q", ratio, got, want)
		}
	}
}

func TestPickText_IgnoresAMaxVariant(t *testing.T) {
	variants := []TextVariant{{From: 50, Text: textAt("b")}, {Max: true, Text: textAt("max")}}
	if got := PickText(textAt("base"), variants, 1).Text; got != "b" {
		t.Errorf("full ratio: %q, want b", got)
	}
}

func TestPickText_ReplacesTheBaseWithAVariantZero(t *testing.T) {
	variants := []TextVariant{{From: 0, Text: textAt("zero")}}
	if got := PickText(textAt("base"), variants, 0).Text; got != "zero" {
		t.Errorf("got %q, want zero", got)
	}
	if got := PickText(textAt("base"), nil, 0.5).Text; got != "base" {
		t.Errorf("without variants: got %q, want base", got)
	}
}

// fightscreen.go:1252: the value text is chosen with the counter's keys.
func TestValueText_FollowsTheCounterKeys(t *testing.T) {
	p := PowerBar{
		Value:           textAt("v"),
		CounterVariants: []TextVariant{{From: 1000}, {From: 2000}, {Max: true}},
		ValueVariants: []TextVariant{
			{From: 1000, Text: textAt("v1")}, {From: 2000, Text: textAt("v2")}, {Max: true, Text: textAt("vm")},
		},
	}
	for power, want := range map[int]string{0: "v", 999: "v", 1000: "v1", 2500: "v2", 3000: "vm"} {
		if got := p.ValueText(power, 3000).Text; got != want {
			t.Errorf("power %d: %q, want %q", power, got, want)
		}
	}
}

func TestValueText_KeepsTheValueWhenItHasNoTextAtTheCountersKey(t *testing.T) {
	p := PowerBar{
		Value:           textAt("v"),
		CounterVariants: []TextVariant{{From: 1000}, {Max: true}},
		ValueVariants:   []TextVariant{{From: 500, Text: textAt("v5")}},
	}
	for _, power := range []int{1500, 3000} {
		if got := p.ValueText(power, 3000).Text; got != "v" {
			t.Errorf("power %d: %q, want the base v (Ikemen GO would crash)", power, got)
		}
	}
	if got := p.ValueText(600, 3000).Text; got != "v" {
		t.Errorf("below the counter's first key: %q, want v", got)
	}
}

func TestValueText_UsesValueVariantZeroAtTheBaseKey(t *testing.T) {
	p := PowerBar{Value: textAt("v"), ValueVariants: []TextVariant{{From: 0, Text: textAt("v0")}}}
	if got := p.ValueText(10, 3000).Text; got != "v0" {
		t.Errorf("got %q, want v0", got)
	}
}

// fightscreen.go:854.
func TestWarnShown_BetweenTheRangeBounds(t *testing.T) {
	l := PlayerLife{WarnRange: [2]int{30, 10}}
	for life, want := range map[float32]bool{0.05: false, 0.10: true, 0.2: true, 0.30: true, 0.31: false, 1: false} {
		if got := l.WarnShown(life); got != want {
			t.Errorf("life %v: %v, want %v", life, got, want)
		}
	}
}

// Ikemen GO compares in float32: life 300/1000 is float32(0.3), the same value
// as the range bound 30/100, so it is on the upper bound (a float64 bound
// 0.3 sits below float32(0.3) = 0.300000011...).
func TestWarnShown_ShowsAtABoundTheLifeIsExactlyOn(t *testing.T) {
	l := PlayerLife{WarnRange: [2]int{30, 10}}
	if !l.WarnShown(float32(300) / float32(1000)) {
		t.Error("life 300/1000 on the upper bound 30: false, want true")
	}
	if !l.WarnShown(float32(100) / float32(1000)) {
		t.Error("life 100/1000 on the lower bound 10: false, want true")
	}
	if l.WarnShown(float32(301) / float32(1000)) {
		t.Error("life 301/1000 above the range: true, want false")
	}
	if l.WarnShown(float32(99) / float32(1000)) {
		t.Error("life 99/1000 below the range: true, want false")
	}
}

func TestWarnShown_HoldsOnlyAtZeroWithoutARange(t *testing.T) {
	if !(PlayerLife{}).WarnShown(0) {
		t.Error("life 0 without range: false, want true (0 <= 0 and 0 >= 0)")
	}
	if (PlayerLife{}).WarnShown(0.5) {
		t.Error("life 0.5 without range: true, want false")
	}
}

func TestPickText_StartsFromAVariantZeroWhateverTheValue(t *testing.T) {
	variants := []TextVariant{{From: 0, Text: textAt("zero")}, {From: 20, Text: textAt("b")}}
	if got := PickText(textAt("base"), variants, -0.05).Text; got != "zero" {
		t.Errorf("negative value: %q, want zero", got)
	}
}

// Ikemen GO compares float32 ratios: life 290/1000 is float32(0.29) exactly
// as the key 29 gives it, so it reaches front29 (a float64 percentage would
// read 28.999...).
func TestPick_ReachesAThresholdTheLifeIsExactlyOn(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	front29 := Element{Sprite: SpriteRef{1, 29}}
	front33 := Element{Sprite: SpriteRef{1, 33}}
	variants := []Variant{{From: 29, Element: front29}, {From: 33, Element: front33}}
	cases := []struct {
		name  string
		ratio float32
		want  int
	}{
		{"290 of 1000", float32(290) / float32(1000), 29},
		{"just under 29", 0.289, 0},
		{"33 of 100", float32(33) / float32(100), 33},
		{"330 of 1000", float32(330) / float32(1000), 33},
		{"329 of 1000", float32(329) / float32(1000), 29},
	}
	for _, c := range cases {
		if got := Pick(base, variants, c.ratio).Sprite.Image; got != c.want {
			t.Errorf("%s: image %d, want %d", c.name, got, c.want)
		}
	}
}

func TestPick_StartsFromAVariantZeroWhateverTheValue(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	zero := Element{Sprite: SpriteRef{1, 9}}
	got := Pick(base, []Variant{{From: 0, Element: zero}, {From: 20}}, -0.05)
	if got.Sprite != zero.Sprite {
		t.Errorf("negative value: %v, want the variant 0", got.Sprite)
	}
	if got := Pick(base, nil, -0.05); got.Sprite != base.Sprite {
		t.Errorf("no variants: %v, want the base", got.Sprite)
	}
}

func TestPick_IgnoresAMaxVariantAndKeepsTheBaseWithoutVariants(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	if got := Pick(base, []Variant{{Max: true, Element: Element{Sprite: SpriteRef{1, 9}}}}, 1); got.Sprite != base.Sprite {
		t.Errorf("max variant at full life: %v, want the base", got.Sprite)
	}
	if got := Pick(base, nil, 1); got.Sprite != base.Sprite {
		t.Errorf("no variants: %v, want the base", got.Sprite)
	}
}

func TestPickPower_ComparesIntegerPowersAndShowsMaxOnceFull(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	variants := []Variant{
		{From: 1000, Element: Element{Sprite: SpriteRef{1, 1}}},
		{Max: true, Element: Element{Sprite: SpriteRef{1, 9}}},
	}
	for power, want := range map[int]int{0: 0, 999: 0, 1000: 1, 2999: 1, 3000: 9} {
		if got := PickPower(base, variants, power, 3000).Sprite.Image; got != want {
			t.Errorf("power %d: image %d, want %d", power, got, want)
		}
	}
	zero := []Variant{{From: 0, Element: Element{Sprite: SpriteRef{1, 5}}}}
	if got := PickPower(base, zero, 0, 3000).Sprite.Image; got != 5 {
		t.Errorf("variant 0 at power 0: image %d, want 5", got)
	}
}

// fightscreen.go:557, 632, 641: red life points are compared as ints,
// k > rv && redVal >= k, so a red20 shows from 20 points, not 20 %.
func TestPickPoints_ComparesIntegerPoints(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	variants := []Variant{
		{From: 20, Element: Element{Sprite: SpriteRef{1, 20}}},
		{From: 100, Element: Element{Sprite: SpriteRef{1, 100}}},
	}
	for points, want := range map[int]int{5: 0, 19: 0, 20: 20, 99: 20, 100: 100} {
		if got := PickPoints(base, variants, points).Sprite.Image; got != want {
			t.Errorf("points %d: image %d, want %d", points, got, want)
		}
	}
}

func TestPickPoints_StartsFromAVariantZeroAndIgnoresMax(t *testing.T) {
	base := Element{Sprite: SpriteRef{1, 0}}
	zero := []Variant{{From: 0, Element: Element{Sprite: SpriteRef{1, 5}}}, {Max: true, Element: Element{Sprite: SpriteRef{1, 9}}}}
	if got := PickPoints(base, zero, 0).Sprite.Image; got != 5 {
		t.Errorf("variant 0 at 0 points: image %d, want 5", got)
	}
	if got := PickPoints(base, zero, 100000).Sprite.Image; got != 5 {
		t.Errorf("max variant at many points: image %d, want 5", got)
	}
}

func TestPickTextPoints_ComparesIntegerPoints(t *testing.T) {
	variants := []TextVariant{{From: 20, Text: textAt("r20")}, {From: 100, Text: textAt("r100")}}
	for points, want := range map[int]string{5: "base", 19: "base", 20: "r20", 99: "r20", 100: "r100"} {
		if got := PickTextPoints(textAt("base"), variants, points).Text; got != want {
			t.Errorf("points %d: %q, want %q", points, got, want)
		}
	}
	zero := []TextVariant{{From: 0, Text: textAt("zero")}}
	if got := PickTextPoints(textAt("base"), zero, 0).Text; got != "zero" {
		t.Errorf("variant 0: %q, want zero", got)
	}
}

// fightscreen.go:1225-1240: the counter text is chosen with resolvePBKey on
// the counter's own keys.
func TestCounterText_FollowsTheCounterKeys(t *testing.T) {
	p := PowerBar{
		Counter: textAt("counter"),
		CounterVariants: []TextVariant{
			{From: 1000, Text: textAt("counter1000")}, {From: 2000, Text: textAt("counter2000")}, {Max: true, Text: textAt("countermax")},
		},
	}
	for power, want := range map[int]string{500: "counter", 1500: "counter1000", 2000: "counter2000", 3000: "countermax", 4000: "countermax"} {
		if got := p.CounterText(power, 3000).Text; got != want {
			t.Errorf("power %d: %q, want %q", power, got, want)
		}
	}
}

// fightscreen.go:386: a float32 key reaches its threshold exactly: life
// 290/1000 reaches a text variant 29.
func TestPickText_ReachesAThresholdTheLifeIsExactlyOn(t *testing.T) {
	variants := []TextVariant{{From: 29, Text: textAt("t29")}}
	if got := PickText(textAt("base"), variants, float32(290)/float32(1000)).Text; got != "t29" {
		t.Errorf("290 of 1000: %q, want t29", got)
	}
}

var camelCase = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)

// jsonTagProblems lists the exported, non-embedded fields of t and of the
// struct types below it that have no camelCase json tag.
func jsonTagProblems(t reflect.Type, path string, seen map[reflect.Type]bool) []string {
	for t.Kind() == reflect.Slice || t.Kind() == reflect.Array || t.Kind() == reflect.Map || t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] || t.PkgPath() != reflect.TypeOf(Lifebar{}).PkgPath() {
		return nil
	}
	seen[t] = true
	var problems []string
	for i := range t.NumField() {
		f := t.Field(i)
		where := path + "." + f.Name
		if f.Anonymous {
			problems = append(problems, jsonTagProblems(f.Type, where, seen)...)
			continue
		}
		if !f.IsExported() {
			continue
		}
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if !camelCase.MatchString(name) {
			problems = append(problems, where+` json tag "`+name+`"`)
		}
		problems = append(problems, jsonTagProblems(f.Type, where, seen)...)
	}
	return problems
}

func TestJSONTags_EveryExportedFieldCrossingTheBoundaryIsCamelCase(t *testing.T) {
	seen := map[reflect.Type]bool{}
	for _, v := range []any{Lifebar{}, Warning{}, Rect{}, SpriteBox{}, Placement{}, LifeTick{}, Document{}} {
		typ := reflect.TypeOf(v)
		for _, p := range jsonTagProblems(typ, typ.Name(), seen) {
			t.Error(p)
		}
	}
}
