---
date: 2026-12-23
status: accepted
---
# Palette effects, blends and slants ride the draw list as state ops and trailing numbers

**Context:** Backlog item `013`, which decision `006` prepared ("`Op` only grows, a state op after the last kind, a trailing element"). Game item `150` measured three differences between the lists and Ikemen GO's pictures: the palette effect of an element (`palfx.*`: GMS writes 200 of them, on its `shift` elements; Ikemen GO's own lifebar tints its timer), the blend of the animation frame shown (`S`, `A`, `A1`, `AS..D..`: MFJ2's empty bars are black), and the slant (`xshear`: Ikemen GO's own bars). The painters that exist (game native and web, lifebar viewer, lifebar editor) must go on drawing what they draw.

**Decision:** the list says what Ikemen GO's renderer is given, in the fields and the order of the game's `Tint` (game decision `058`: hue, invert, grey, add, multiply), and a painter that knows nothing of them draws the list as before.

```mermaid
flowchart TD
  op["an op of the list"] --> kind{"its code"}
  kind -->|"0 sprite, 2 glyph"| quad["box x,y,w,h<br/>+ trailing top,bottom: the slant"]
  kind -->|"6 tint, 8 blend"| state["set the state: effect n, or blend type,src,dst"]
  kind -->|"7, 9"| lift["lift the state"]
  kind -->|"10 shift sprite"| shift["a sprite that only makes sense blended"]
  kind -->|"a code it does not know"| skip["skip"]
  quad --> pixel["for each pixel: hue, invert, grey, add, multiply<br/>(the tint set, else none)"]
  shift --> pixel
  pixel --> mix["mix with the backdrop by the blend set<br/>(none: plain)"]
```

What each painter does with an op is a pipeline: the box and its slant place the pixels, the tint changes their colours, the blend mixes them with what is behind. A painter of 0.12 stops after the box, as it does today.

**The list.** `Op` gains `ShearTop`, `ShearBottom` (the shift along x of the top and of the bottom corners of a sprite or glyph box, in view pixels), `Effect` (the index in `List.Tints` of an `OpTint`) and `Blend` (an `OpBlend`'s `lifebar.Blend`); all zero is "nothing special". `List` gains `Tints []lifebar.Tint`, emptied and reused like `Ops` and `Texts`, so nothing allocates once warm (a test pins it with every effect on). New kinds, after `OpNoClip`:

| Code | Kind | Wire |
|---|---|---|
| 0 | `OpSprite` | `[0,group,image,x,y,w,h,flip(,top,bottom)]` |
| 2 | `OpGlyph` | `[2,font,bank,codepoint,x,y,w,h(,top,bottom)]` |
| 6 | `OpTint` | `[6,hue,invert,gray,addR,addG,addB,mulR,mulG,mulB]` |
| 7 | `OpNoTint` | `[7]` |
| 8 | `OpBlend` | `[8,type,src,dst]`, type 1 add, 2 subtract, 3 subtract the grey then add |
| 9 | `OpNoBlend` | `[9]` |
| 10 | `OpShift` | `[10,group,image,x,y,w,h,flip(,top,bottom)]` |

`top,bottom` are written only when one of them is not 0. A tint and a blend hold for the sprite and glyph ops between them and their lifting op (an element is bracketed by its own, so there is never more than one of each at a time); faces and built-in texts are drawn outside any. A neutral tint (nothing changes) and a plain blend (no type, or an add of 255 over 0) are not written. The existing codes and fields do not move. I checked on 18 real lifebars (the 16 of the collection, GMS as modified for the captures, and Ikemen GO's own `data/fight.def`), 55 frames each, 990 frames in all, that the list of 0.12.1 and the new list with the new ops taken out and the trailing numbers cut are equal, in the WASM build; `game/src/rendering/lifebar-painter.ts` and `lifebar-viewer-web/src/preview/list-painter.ts` read `op[1]` to `op[7]` of a known code and have no case for the others.

**The shift element has a code of its own.** A bar's `shift` element (GMS's gradient over its front fill; `pN.shift.*`) is drawn at alphas the fill gives it (`ShiftBlend`: source alpha 255 times what the bar lacks, destination alpha 255 times what it holds, cut: `LifeBar.step`, `fightscreen.go:566-568`, the same for the power, guard and stun bars), over the front fill and, with `mid.shift`, over the trailing fill. A painter that ignores blends would paint it opaque over the bar, which 0.12 never did, so it is an `OpShift`, which such a painter skips as an unknown code. A bar that is full gives it nothing to add and the list does not carry it.

**Ages.** An element's palfx is stepped with its animation (`AnimLayout.Action`, `common.go:1556`) and a text's with its owner (`FSText.step`, `fightscreen.go:288`), so the lifebar's tick is the number of steps: `PalFX.Tint(age)`. The effect is refreshed before its timers tick, so the n-th step shows the sine at phase n-1 (`PalFX.step`, `image.go:353`); it shows from the first step for `time` steps, for ever when `time` is negative, never when it is 0, and a palfx that was never stepped is the identity (`image.go:84-90`). A zero `PalFX` (time 0) is therefore neutral, which a list built by hand relies on. The sines are cut to whole numbers and a cycle of 2 starts a quarter on, as in the game.

**Blends.** `lifebar.ParseBlend` reads a frame's sixth field as `ReadAnimFrame` does (`anim.go:118-170`: from the first A or S, `A1` is 255/128, `AS`, `SS` and `SAS` take the numbers after the letters and after a `D`, a pair that adds up to 256 is read as 255) without allocating. A frame's own blend is the only one a lifebar element has: no element reads a `trans` key (grep of `fightscreen.go` and `common.go`), so there is none to carry. A text's `font = n,bank,align,r,g,b,alpha` reads its colour and alpha only when all three channels are given (`readFSText`, `fightscreen.go:274-276`); the colour is stacked on the palfx's multiply, cut to a whole number of 256ths (`withStackedColor`, `image.go:444-461`), and an alpha under 255 is an add of that alpha over its complement (`Fnt.DrawText`, `font.go:700-707`).

**Slants.** `xshear` is read into `Layout.XShear`. `Screen.Shear` gives, for a box `Place` made, the shift of its top and bottom edges: the bottom moves by `-xshear` times the lifebar scale times the drawn height (`rxadd` in `Animation.Draw`, `anim.go:1178`, moved by `renderSpriteQuad`, `render.go:856-858`), the whole sprite by `+xshear * axis row * scale[1] * scale²` so that the row of its axis stays (`Layout.DrawAnim`, `common.go:1468-1475`). The lifebar scale appears twice for a localcoord that is not 320 wide (once in the height, once in the slope, as Ikemen GO writes it); a sprite drawn upside down has the moved edge on top. A glyph is slanted by `-xshear` times its own drawn height, with no lifebar scale (`Fnt.DrawText` passes `rxadd` as it is, `font.go:743`), corrected by the font's offset (`Layout.DrawText`, `common.go:1496-1498`): `Screen.ShearGlyph`. `angle` is a field of Ikemen GO's layout (`common.go:1368`); none of the 17 lifebars above and none of Ikemen GO's own sets it (grep), and a rotated box needs its four corners, so it is not read.

**What a painter does.** For a box and its slant: the top corners are `(x+top, y)` and `(x+w+top, y)`, the bottom ones `(x+bottom, y+h)` and `(x+w+bottom, y+h)`; with `flip` the texture is read from the right. For each opaque pixel of the sprite, in floats from 0 to 1, with the tint `t` set (none: the identity):

```
if t.hue != 0: c = hsv_to_rgb(hue_shifted(rgb_to_hsv(c), t.hue))   // Ikemen GO's functions, sprite_lib.frag.glsl:60-82
if t.invert:   c = 1 - c
c = mix(avg(c), c, 1 - t.gray)
c = (c + t.add) * t.mul                                            // add first, then multiply
```

and then, with `s = src/255`, `d = dst/255`, `a` the pixel's alpha (0 or 1 for a paletted sprite) and `b` the backdrop (`renderWithBlending`, `render.go:994-1167`; no blend set: the plain draw `c*a + b*(1-a)`):

| Blend | passes |
|---|---|
| add (type 1) | `s=0, d=1`: nothing. `s=1, d=0`: plain. `s=1, d=1`: `b += c*a`. Else: if `d<1` then `b *= 1 - a*(1-d)`; if `s>0` then `b += c*a*s` |
| subtract (type 2) | `s=0, d=1`: nothing. `s=1, d=1`: `b -= c*a`. Else: if `d<1` then `b *= 1 - a*(1-d)`; if `s>0` then `b -= c*a*s` |
| subtract then add (type 3) | if `d>0`: `b -= grey(c)*a*d`, the grey being the colour taken with `gray=1` and the mean of the add and multiply of the tint; if `s>0`: `b += c*a*s` |

Canvas 2D: a slanted sprite is one `transform(w/iw, 0, (bottom-top)/ih, h/ih, x+top, y)` and a `drawImage` at 0,0 (for `flip`, `-w/iw` and `x+top+w`); a tint is not a canvas operation, so the painter keeps a canvas per (sprite, effect) and fills it with `getImageData` and the formula (an effect with sines is a new one every tick: cap the cache); a plain blend is `source-over`; an add of 255/255 is `globalCompositeOperation = "lighter"`; the darken pass is the sprite drawn black at `globalAlpha = a*(1-d)`, then the add pass `lighter` at `globalAlpha = s`; a subtract has no canvas operation and needs the backdrop's pixels or WebGL. Shader: the four corners above as the vertices; the fragment shader takes `hue, invert, gray, add, mul` and a pass alpha, runs the formula above on the texel and writes `vec4(c, texel.a * alpha)`; the passes of the table are `glBlendFunc(SRC_ALPHA, ONE)` with `FUNC_ADD` (or `FUNC_REVERSE_SUBTRACT` to subtract) at `alpha = s` for the sprite pass, and `glBlendFunc(ZERO, ONE_MINUS_SRC_ALPHA)` at `alpha = 1-d` for the darken pass; the plain draw is `(SRC_ALPHA, ONE_MINUS_SRC_ALPHA)`. The game's `native/internal/game/palfx.go` `Tint` has the same fields in the same units (`Add` over 255, `Mul` over 256, `Gray` one less the colour, `Hue` a share of the wheel), so its shader mode can take `lifebar.Tint` as it is.

**Verification.** `view/paint_test.go` is a software painter (RGBA, nearest texel at the pixel's centre, the formulas above) with unit tests whose values are worked out by hand; `view/capture_test.go` paints a lifebar with it over the real program's picture of the same fight without a lifebar and counts the pixels of the lifebar's rows (the first 140 of the 720, as game item `132` did) that are within 8/255 of the real picture's, leaving out the face sprites, which are the characters'. It runs only when `LIFEBAR_CAPTURES` names a list of cases, the pictures not being in the repository. Ikemen GO is the nightly in the `ikemen-record` image, the same replay (a hit and a three-hit combo of Kung Fu Man against himself, one round), one capture per lifebar and tick, plus one with a lifebar that draws nothing for the background. The shares, a painter of 0.12 against the list of this change (the former being the new list with the new ops taken out):

| Lifebar | Ticks | 0.12 | now |
|---|---|---|---|
| GMS (a copy without its missing files) | 410 to 540 | 83.2 to 84.1% | 98.0 to 99.2% |
| MFJ2 | 430, 540 | 84.4, 84.4% | 96.3, 96.7% |
| SFZ3 | 430, 540 | 99.4, 99.3% | 99.4, 99.6% |
| Ikemen GO's own | 410 to 540 | 94.4 to 95.6% | 95.8 to 97.2% |

SFZ3 sets none of the three keys, so it does not move; what is left on the others is the edge of the sprites, where a pixel of the picture takes the next texel of the sprite (the painter's resampling, not the list). The combo counter of GMS, which slides out after its display time, was compared in its own zone while sliding out (ticks 516 and 524): 99.1 and 99.6% when it slides by `fnt_scale * hidespeed * localcoord / 320` per tick as Ikemen GO does (`fightscreen.go:2645`), 83.4 and 90.1% by `hidespeed * localcoord / 320`, which is what `game/native/internal/game/combo.go:152` does.

**Known limits (`shortcut:` in the code):**
- `invertblend` and the interpolation of a palfx are not read (they matter only under an add or subtract blend and when a key asks for them), nor is the stage's `AllPalFX` that Ikemen GO stacks on an element's palfx: a lifebar has none.
- A face takes no palfx and no blend (`face.palfxshare`, `face_darkenshare`), and a built-in text none either.
- `angle`, `xangle`, `yangle`, `projection` and `focallength` are not read.
- `FlipY` (`vfacing` or a vertical flip of a frame) is not on the wire: the slant of such a sprite is right, its picture is not flipped, as in 0.12.
- A text with a negative scale is slanted as a positive one.
- The palfx of a variant of a bar (`front50`, ...) ages with the lifebar's tick, where Ikemen GO steps only the variant in use.
- A warn element is drawn with its frame's blend only.

**Rejected alternatives:**
- *A tint and a blend as fields of every op:* nine more numbers per op for the many that have none, and a wire in which every op has a different length.
- *One op per effect on a sprite, with the sprite's fields inside it:* a painter of 0.12 would skip the sprite itself.
- *A shift as a plain sprite under a blend:* a painter that ignores blends covers the bar with it.
- *Blending in the library (pixels in the list):* decision `006` keeps pixels out; the sheet's bytes stay with the painter.
