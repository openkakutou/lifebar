package view

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/openkakutou/lifebar"
)

// bitmap is a sprite, glyph or face as the reference painter reads it:
// straight-alpha pixels, and for a face its axis, for sizing nothing else.
type bitmap struct {
	w, h int
	px   []color.RGBA
}

// source resolves what a list names: the sprites of the lifebar's sheet, the
// glyphs of its fonts and the faces of the match, none when it lacks it.
type source struct {
	sprite func(group, image int) *bitmap
	glyph  func(font, bank int, r rune) *bitmap
	face   func(portrait int) *bitmap
}

// painter is the software reference painter of the tests: it paints a List
// into an RGBA image scale times the view, the way Ikemen GO's renderer does
// for the ops of a lifebar, so that a picture of it can be compared with the
// real program's. It is not meant to be fast.
type painter struct {
	img    *image.RGBA
	scale  int
	src    source
	tint   *lifebar.Tint
	blend  lifebar.Blend
	clip   image.Rectangle
	inClip bool
}

func newPainter(scale int, src source) *painter {
	img := image.NewRGBA(image.Rect(0, 0, Width*scale, Height*scale))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return &painter{img: img, scale: scale, src: src, blend: lifebar.Blend{Src: 255}}
}

// paint draws l over what the image holds.
func (p *painter) paint(l *List) {
	for i := range l.Ops {
		op := &l.Ops[i]
		switch op.Kind {
		case OpSprite, OpShift:
			p.quad(op, p.src.sprite(op.Group, op.Image), true)
		case OpGlyph:
			p.quad(op, p.src.glyph(op.Font, op.Bank, op.Rune), true)
		case OpFace:
			p.quad(op, p.src.face(op.Face), false)
		case OpClip:
			s := float32(p.scale)
			p.clip = image.Rect(int(op.X*s), int(op.Y*s), int((op.X+op.W)*s), int((op.Y+op.H)*s))
			p.inClip = true
		case OpNoClip:
			p.inClip = false
		case OpTint:
			p.tint = &l.Tints[op.Effect]
		case OpNoTint:
			p.tint = nil
		case OpBlend:
			p.blend = op.Blend
		case OpNoBlend:
			p.blend = lifebar.Blend{Src: 255}
		}
	}
}

// tieBias moves the sample point a hair up and left of the pixel's centre, so
// that a pixel whose centre lies on an edge of the box is decided as GL does:
// by the edge it lies under or to the right of.
const tieBias = 1e-6

// quad draws b into the op's box, slanted by its shear and moved by its turn,
// sampling the nearest texel at the centre of each pixel, as a GL quad does.
// effects says whether the tint and the blend apply.
func (p *painter) quad(op *Op, b *bitmap, effects bool) {
	if b == nil || op.W <= 0 || op.H <= 0 {
		return
	}
	s := float64(p.scale)
	turn := [6]float64{1, 0, 0, 1, 0, 0}
	if op.Turned() {
		for i, v := range op.Turn {
			turn[i] = float64(v)
		}
	}
	x, y, w, h := float64(op.X), float64(op.Y), float64(op.W), float64(op.H)
	top, bottom := float64(op.ShearTop), float64(op.ShearBottom)
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range [4][2]float64{{x + top, y}, {x + w + top, y}, {x + bottom, y + h}, {x + w + bottom, y + h}} {
		cx, cy := turn[0]*c[0]+turn[2]*c[1]+turn[4], turn[1]*c[0]+turn[3]*c[1]+turn[5]
		x0, y0, x1, y1 = min(x0, cx), min(y0, cy), max(x1, cx), max(y1, cy)
	}
	det := turn[0]*turn[3] - turn[1]*turn[2]
	for py := max(int(math.Floor(y0*s)), 0); py < min(int(math.Ceil(y1*s)), p.img.Rect.Dy()); py++ {
		for px := max(int(math.Floor(x0*s)), 0); px < min(int(math.Ceil(x1*s)), p.img.Rect.Dx()); px++ {
			if p.inClip && !(image.Point{px, py}.In(p.clip)) {
				continue
			}
			// The point of the slanted box that the turn brings to the pixel's centre.
			dx := (float64(px)+0.5-tieBias)/s - turn[4]
			dy := (float64(py)+0.5-tieBias)/s - turn[5]
			cx, cy := (turn[3]*dx-turn[2]*dy)/det, (turn[0]*dy-turn[1]*dx)/det
			v := (cy - y) / h
			if v < 0 || v >= 1 {
				continue
			}
			u := (cx - x - top - (bottom-top)*v) / w
			if u < 0 || u >= 1 {
				continue
			}
			if op.FlipX {
				u = 1 - u
			}
			texel := b.px[min(int(v*float64(b.h)), b.h-1)*b.w+min(int(u*float64(b.w)), b.w-1)]
			if texel.A == 0 {
				continue
			}
			p.put(px, py, texel, effects)
		}
	}
}

// put mixes texel into the pixel as Ikemen GO's renderWithBlending does
// (render.go:994-1167), the effect first (sprite_lib.frag.glsl:139-150).
// shortcut: the invertblend key and the interpolation of a palfx are not read.
func (p *painter) put(px, py int, texel color.RGBA, effects bool) {
	c := [3]float32{float32(texel.R) / 255, float32(texel.G) / 255, float32(texel.B) / 255}
	alpha := float32(texel.A) / 255
	blend := lifebar.Blend{Src: 255}
	tint := lifebar.Tint{Mul: [3]float32{1, 1, 1}}
	if effects {
		blend = p.blend
		if p.tint != nil {
			tint = *p.tint
		}
	}
	i := p.img.PixOffset(px, py)
	dst := [3]float32{float32(p.img.Pix[i]) / 255, float32(p.img.Pix[i+1]) / 255, float32(p.img.Pix[i+2]) / 255}
	dst = mix(dst, c, alpha, tint, blend)
	for k := range dst {
		p.img.Pix[i+k] = uint8(math.Round(float64(min(max(dst[k], 0), 1)) * 255))
	}
}

// mix is the backdrop after drawing a pixel of colour c and alpha a over it
// with the effect and the blend, in the passes renderWithBlending makes.
func mix(dst, c [3]float32, a float32, t lifebar.Tint, b lifebar.Blend) [3]float32 {
	src := float32(b.Src) / 255
	dstAlpha := float32(b.Dst) / 255
	if b.Trans == lifebar.TransNone {
		dstAlpha = 0
	}
	switch b.Trans {
	case lifebar.TransSub:
		return mixSub(dst, c, a, t, src, dstAlpha)
	case lifebar.TransSubAdd:
		return mixSubAdd(dst, c, a, t, src, dstAlpha)
	}
	switch {
	case src == 0 && dstAlpha == 1:
		return dst
	case src == 1 && dstAlpha == 0:
		return over(dst, applyTint(c, t), a)
	case src == 1 && dstAlpha == 1:
		return plus(dst, applyTint(c, t), a, 1)
	}
	if dstAlpha < 1 {
		dst = darken(dst, a, 1-dstAlpha)
	}
	if src > 0 {
		dst = plus(dst, applyTint(c, t), a, src)
	}
	return dst
}

func mixSub(dst, c [3]float32, a float32, t lifebar.Tint, src, dstAlpha float32) [3]float32 {
	switch {
	case src == 0 && dstAlpha == 1:
		return dst
	case src == 1 && dstAlpha == 1:
		return plus(dst, applyTint(c, t), a, -1)
	}
	if dstAlpha < 1 {
		dst = darken(dst, a, 1-dstAlpha)
	}
	if src > 0 {
		dst = plus(dst, applyTint(c, t), a, -src)
	}
	return dst
}

// mixSubAdd subtracts the sprite in grey, then adds it (render.go:1068-1117).
func mixSubAdd(dst, c [3]float32, a float32, t lifebar.Tint, src, dstAlpha float32) [3]float32 {
	if dstAlpha > 0 {
		grey := lifebar.Tint{
			Gray: 1,
			Add:  [3]float32{avg(t.Add), avg(t.Add), avg(t.Add)},
			Mul:  [3]float32{avg(t.Mul), avg(t.Mul), avg(t.Mul)},
		}
		dst = plus(dst, applyTint(c, grey), a, -dstAlpha)
	}
	if src > 0 {
		dst = plus(dst, applyTint(c, t), a, src)
	}
	return dst
}

func avg(v [3]float32) float32 { return (v[0] + v[1] + v[2]) / 3 }

// over is the normal blend of a pixel of coverage a.
func over(dst, c [3]float32, a float32) [3]float32 {
	for i := range dst {
		dst[i] = c[i]*a + dst[i]*(1-a)
	}
	return dst
}

// plus adds factor times the pixel, of coverage a, to the backdrop; a negative
// factor subtracts it.
func plus(dst, c [3]float32, a, factor float32) [3]float32 {
	for i := range dst {
		dst[i] += c[i] * a * factor
	}
	return dst
}

// darken keeps what a pixel of coverage a at weight leaves of the backdrop.
func darken(dst [3]float32, a, weight float32) [3]float32 {
	for i := range dst {
		dst[i] *= 1 - a*weight
	}
	return dst
}

// applyTint is the sprite shader's effect: hue, invert, grey, add, then multiply.
func applyTint(c [3]float32, t lifebar.Tint) [3]float32 {
	if t.Hue != 0 {
		c = hsvToRGB(shiftHue(rgbToHSV(c), t.Hue))
	}
	if t.Invert {
		c = [3]float32{1 - c[0], 1 - c[1], 1 - c[2]}
	}
	grey := avg(c)
	for i := range c {
		c[i] = grey + (c[i]-grey)*(1-t.Gray)
		c[i] += t.Add[i]
		c[i] *= t.Mul[i]
		c[i] = min(max(c[i], 0), 1)
	}
	return c
}

func shiftHue(hsv [3]float32, d float32) [3]float32 {
	h := float64(hsv[0]) + float64(d)
	hsv[0] = float32(h - math.Floor(h))
	return hsv
}

// rgbToHSV and hsvToRGB are the shader's (ikemenRgbToHsv, ikemenHsvToRgb).
func rgbToHSV(c [3]float32) [3]float32 {
	r, g, b := c[0], c[1], c[2]
	px, py, pz, pw := b, g, float32(-1), float32(2.0/3.0)
	if b <= g {
		px, py, pz, pw = g, b, 0, -1.0/3.0
	}
	qx, qy, qz, qw := px, py, pw, r
	if px <= r {
		qx, qy, qz, qw = r, py, pz, px
	}
	d := qx - min(qw, qy)
	const e = 1e-10
	return [3]float32{float32(math.Abs(float64(qz + (qw-qy)/(6*d+e)))), d / (qx + e), qx}
}

func hsvToRGB(c [3]float32) [3]float32 {
	var out [3]float32
	for i, k := range [3]float64{1, 2.0 / 3, 1.0 / 3} {
		x := float64(c[0]) + k
		x -= math.Floor(x)
		p := math.Abs(x*6 - 3)
		out[i] = c[2] * float32(1+float64(c[1])*(math.Min(math.Max(p-1, 0), 1)-1))
	}
	return out
}

// solid is a w x h bitmap of one colour.
func solid(w, h int, c color.RGBA) *bitmap {
	px := make([]color.RGBA, w*h)
	for i := range px {
		px[i] = c
	}
	return &bitmap{w: w, h: h, px: px}
}

func at(p *painter, x, y int) color.RGBA {
	return p.img.RGBAAt(x, y)
}

func sheetOfBitmaps(sprites map[spriteID]*bitmap) source {
	return source{sprite: func(group, image int) *bitmap { return sprites[spriteID{group, image}] }}
}

func TestPainter_DrawsASpriteScaledUpFromItsBox(t *testing.T) {
	p := newPainter(3, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: solid(2, 2, color.RGBA{200, 100, 50, 255})}))

	p.paint(&List{Ops: []Op{sprite(1, 0, 2, 1, 2, 2)}})

	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{
		{6, 3, color.RGBA{200, 100, 50, 255}},  // the box's top left pixel
		{11, 8, color.RGBA{200, 100, 50, 255}}, // its bottom right pixel
		{5, 3, color.RGBA{0, 0, 0, 255}},       // one pixel left of it
		{12, 8, color.RGBA{0, 0, 0, 255}},      // one pixel right
		{6, 2, color.RGBA{0, 0, 0, 255}},       // one pixel above
		{6, 9, color.RGBA{0, 0, 0, 255}},       // one pixel under
	} {
		if got := at(p, c.x, c.y); got != c.want {
			t.Errorf("pixel %d,%d = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestPainter_SkipsTheTransparentPixelsAndHonoursTheClip(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	bm := &bitmap{w: 2, h: 1, px: []color.RGBA{{}, red}}
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: bm}))

	p.paint(&List{Ops: []Op{
		{Kind: OpClip, X: 0, Y: 0, W: 5, H: 240},
		sprite(1, 0, 4, 0, 4, 1),
		{Kind: OpNoClip},
		sprite(1, 0, 10, 0, 4, 1),
	}})

	for x, want := range map[int]color.RGBA{4: {0, 0, 0, 255}, 5: {0, 0, 0, 255}, 6: {0, 0, 0, 255}, 10: {0, 0, 0, 255}, 12: red, 13: red} {
		if got := at(p, x, 0); got != want {
			t.Errorf("pixel %d = %v, want %v", x, got, want)
		}
	}
}

// The top row is where the box is and the bottom row has moved by ShearBottom
// (sampled at the centre of the row, 1/2 pixel off its edge).
func TestPainter_ShiftsTheBottomOfASlantedSpriteAlongX(t *testing.T) {
	green := color.RGBA{0, 255, 0, 255}
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: solid(4, 4, green)}))
	op := sprite(1, 0, 10, 0, 4, 4)
	op.ShearTop, op.ShearBottom = 0, -8

	p.paint(&List{Ops: []Op{op}})

	// Row 0 is 1/8 down: the shift there is -1, so it covers 9..12; row 3 is 7/8: -7, so 3..6.
	for _, c := range []struct {
		x, y int
		on   bool
	}{{9, 0, true}, {12, 0, true}, {13, 0, false}, {8, 0, false}, {3, 3, true}, {6, 3, true}, {7, 3, false}, {2, 3, false}} {
		if got := at(p, c.x, c.y) == green; got != c.on {
			t.Errorf("pixel %d,%d painted = %v, want %v", c.x, c.y, got, c.on)
		}
	}
}

// Derived by hand: (51,102,153) is (0.2,0.4,0.6); adding 0.1 on red then
// multiplying by (0.5, 1, 0.5) gives (0.15, 0.4, 0.3) = (38.25, 102, 76.5).
func TestPainter_AppliesTheTintAddThenMul(t *testing.T) {
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: solid(1, 1, color.RGBA{51, 102, 153, 255})}))
	l := &List{
		Ops:   []Op{{Kind: OpTint, Effect: 0}, sprite(1, 0, 0, 0, 1, 1), {Kind: OpNoTint}, sprite(1, 0, 1, 0, 1, 1)},
		Tints: []lifebar.Tint{{Add: [3]float32{0.1, 0, 0}, Mul: [3]float32{0.5, 1, 0.5}}},
	}

	p.paint(l)

	if got, want := at(p, 0, 0), (color.RGBA{38, 102, 77, 255}); got != want {
		t.Errorf("tinted = %v, want %v", got, want)
	}
	if got, want := at(p, 1, 0), (color.RGBA{51, 102, 153, 255}); got != want {
		t.Errorf("after the tint = %v, want the sprite as it is %v", got, want)
	}
}

// Grey mixes toward the average, 0.5 of (0.8, 0.2, 0.2) and its average 0.4
// being (0.6, 0.3, 0.3); invert is 1 minus: (0.2, 0.8, 0.8) = (51, 204, 204).
func TestPainter_AppliesGreyAndInvert(t *testing.T) {
	px := color.RGBA{204, 51, 51, 255}
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: solid(1, 1, px)}))
	l := &List{
		Ops: []Op{
			{Kind: OpTint, Effect: 0}, sprite(1, 0, 0, 0, 1, 1), {Kind: OpNoTint},
			{Kind: OpTint, Effect: 1}, sprite(1, 0, 1, 0, 1, 1), {Kind: OpNoTint},
		},
		Tints: []lifebar.Tint{
			{Gray: 0.5, Mul: [3]float32{1, 1, 1}},
			{Invert: true, Mul: [3]float32{1, 1, 1}},
		},
	}

	p.paint(l)

	if got, want := at(p, 0, 0), (color.RGBA{153, 77, 77, 255}); got != want {
		t.Errorf("grey = %v, want %v", got, want)
	}
	if got, want := at(p, 1, 0), (color.RGBA{51, 204, 204, 255}); got != want {
		t.Errorf("invert = %v, want %v", got, want)
	}
}

// A hue turned by 1/3 of the wheel takes pure red to pure green.
func TestPainter_TurnsTheHue(t *testing.T) {
	p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{{1, 0}: solid(1, 1, color.RGBA{255, 0, 0, 255})}))
	l := &List{
		Ops:   []Op{{Kind: OpTint, Effect: 0}, sprite(1, 0, 0, 0, 1, 1), {Kind: OpNoTint}},
		Tints: []lifebar.Tint{{Hue: 1.0 / 3, Mul: [3]float32{1, 1, 1}}},
	}

	p.paint(l)

	if got, want := at(p, 0, 0), (color.RGBA{0, 255, 0, 255}); got != want {
		t.Errorf("hue = %v, want %v", got, want)
	}
}

// Over a backdrop of (100,100,100), a sprite of (50,60,70) is added in full
// by A: 150,160,170; subtracted by S: 50,40,30; by AS128D64 the backdrop is
// first kept at 64/255 of itself (25.1) and the sprite added at 128/255 of
// itself: (50.2, 55.2, 60.3); the plain draw covers it.
func TestPainter_MixesWithTheBackdropAsTheBlendSays(t *testing.T) {
	for _, c := range []struct {
		name  string
		blend lifebar.Blend
		want  color.RGBA
	}{
		{"add", lifebar.Blend{Trans: lifebar.TransAdd, Src: 255, Dst: 255}, color.RGBA{150, 160, 170, 255}},
		{"sub", lifebar.Blend{Trans: lifebar.TransSub, Src: 255, Dst: 255}, color.RGBA{50, 40, 30, 255}},
		{"add alpha", lifebar.Blend{Trans: lifebar.TransAdd, Src: 128, Dst: 64}, color.RGBA{50, 55, 60, 255}},
		{"none", lifebar.Blend{Trans: lifebar.TransNone, Src: 255}, color.RGBA{50, 60, 70, 255}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := newPainter(1, sheetOfBitmaps(map[spriteID]*bitmap{
				{1, 0}: solid(1, 1, color.RGBA{100, 100, 100, 255}),
				{2, 0}: solid(1, 1, color.RGBA{50, 60, 70, 255}),
			}))

			p.paint(&List{Ops: []Op{sprite(1, 0, 0, 0, 1, 1), {Kind: OpBlend, Blend: c.blend}, sprite(2, 0, 0, 0, 1, 1), {Kind: OpNoBlend}}})

			if got := at(p, 0, 0); got != c.want {
				t.Errorf("pixel = %v, want %v", got, c.want)
			}
		})
	}
}
