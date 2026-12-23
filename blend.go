package lifebar

import "strings"

// Trans is how a frame's sprite mixes with what is behind it, Ikemen GO's
// TransType for the types an animation frame can ask for.
type Trans uint8

const (
	// TransNone draws the sprite as it is.
	TransNone Trans = iota
	// TransAdd adds the sprite to the backdrop (frame tokens A, A1, AS..D..).
	TransAdd
	// TransSub subtracts the sprite from the backdrop (S, SS..D..).
	TransSub
	// TransSubAdd subtracts the sprite's grey, then adds the sprite (SA, SAS..D..).
	TransSubAdd
)

// Blend is a frame's blend: its type and the source and destination alphas,
// 0 to 255, as Ikemen GO's renderer receives them (Animation.alphaToBlend,
// anim.go:972-1000). The weight of the sprite is Src/255 and what is kept of
// the backdrop under it is 1 - (1 - Dst/255) * alpha of the sprite.
type Blend struct {
	Trans Trans
	Src   uint8
	Dst   uint8
}

// Plain reports a blend that draws the sprite as it is: no type, or an add of
// full source and no destination (renderWithBlending, render.go:1121).
func (b Blend) Plain() bool {
	if b.Src != 255 || b.Dst != 0 {
		return false
	}
	return b.Trans == TransNone || b.Trans == TransAdd
}

// ParseBlend is the blend of the sixth field of an animation frame, as
// ReadAnimFrame reads it (anim.go:118-170) and alphaToBlend hands it to the
// renderer: only the text from the first A or S counts, A1 is an add of
// 255 and 128, the alphas of AS, SS and SAS are read as numbers (cut to 255)
// after the letters and after a D, and a pair that adds up to 256 is read as
// 255 (anim.go:990-993). A field that is empty or has no type is TransNone.
func ParseBlend(token string) Blend {
	token = strings.TrimSpace(token)
	if i := strings.IndexAny(token, "ASas"); i >= 0 {
		token = token[i:]
	}
	b := parseBlendToken(token)
	if int(b.Src)+int(b.Dst) == 256 {
		b.Dst = 255 - b.Src
	}
	return b
}

// parseBlendToken reads the token from its first A or S, without telling
// capitals from small letters, as Ikemen GO lower-cases it first.
func parseBlendToken(token string) Blend {
	switch {
	case strings.EqualFold(token, "a1"):
		return Blend{TransAdd, 255, 128}
	case hasPrefixFold(token, "sas"):
		return alphaBlend(TransSubAdd, token[3:], 255)
	case hasPrefixFold(token, "sa"):
		return Blend{TransSubAdd, 255, 255}
	case hasPrefixFold(token, "as"):
		return alphaBlend(TransAdd, token[2:], 0)
	case hasPrefixFold(token, "ss"):
		return alphaBlend(TransSub, token[2:], 255)
	case hasPrefixFold(token, "a"):
		return Blend{TransAdd, 255, 255}
	case hasPrefixFold(token, "s"):
		return Blend{TransSub, 255, 255}
	}
	return Blend{TransNone, 255, 0}
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// alphaBlend reads the numbers of "128d64": the source alpha (0 when there is
// no digit), then, after a d with digits, the destination alpha, which stays
// dst otherwise (parseAlphaNumbers, anim.go:91-117).
func alphaBlend(trans Trans, numbers string, dst uint8) Blend {
	src, rest, _ := leadingAlpha(numbers)
	if !hasPrefixFold(rest, "d") {
		return Blend{trans, src, dst}
	}
	value, _, hasDigits := leadingAlpha(rest[1:])
	if hasDigits {
		dst = value
	}
	return Blend{trans, src, dst}
}

// leadingAlpha reads the decimal digits that start s, cut to 255 as Ikemen
// GO cuts them, and returns what follows them and whether there were any.
func leadingAlpha(s string) (alpha uint8, rest string, found bool) {
	n := 0
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = (n*10 + int(s[i]-'0')) & 0x3fff
		i++
	}
	return uint8(min(n, 255)), s[i:], i > 0
}

// ShiftBlend is the blend of a bar's shift element at fill, how full the bar
// is: an add whose source alpha is what the bar lacks and whose destination
// alpha is what it holds, 255 times each, cut to whole numbers
// (LifeBar.step, fightscreen.go:566-568 and the same in the power, guard and
// stun bars). A fill past the bar's ends is cut to them (anim.go:1003-1004).
func ShiftBlend(fill float32) Blend {
	const full = float32(255)
	src := int(full * (1 - fill))
	dst := int(full * fill)
	return Blend{TransAdd, uint8(min(max(src, 0), 255)), uint8(min(max(dst, 0), 255))}
}
