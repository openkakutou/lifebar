---
date: 2026-12-25
status: accepted
---
# A frame is drawn scaled, turned and blended between two frames, the turn as a transform at the end of the op

**Context:** Backlog item `023`. An action may move its offset, scale, angle and blend from one frame to the next (`Interpolate Offset`, `Scale`, `Angle`, `Blend`), and a frame has a scale and an angle of its own. v0.24.0 drew the offset only, cut to whole units, and ignored the frame's own scale and angle. Lifebars that use them, found by a search of `~/workspace/ikemen-quick-versus` and `~/retrogaming/Ikemen` (the `Interpolate` lines, counted with `grep -ic`): Citrix (55 lines: offset, scale, blend), VHD (46: scale, angle, blend), Infinite Dream (26: scale, blend), XIVI (48, offset only), Sega VS Capcom S1 (140) and Ikemen GO's own `data/mugen1/fight.def` (4: scale, angle, blend).

**Decision:**
- **One reader.** The actions are read by `character/air`, as before, and `air.Interpolate` gives what the lines add at a tick. `Lifebar.PoseAt` puts it on the frame: `FrameAt` is gone. The library keeps `ParseBlend`, because `air` does not say whether a blend adds or subtracts; a test holds the two to the same alphas.
- **`Pose` holds the offset as Ikemen GO does**, negated for a flipped frame (`anim.go:75-86`). `Placement` gains the anchor, the point the axis lands on.
- **The turn is a transform.** `Op.Turn` is `a, b, c, d, e, f` in the order of a canvas's `transform`, written after the slant: `[0,group,image,x,y,w,h,flip,top,bottom,a,b,c,d,e,f]`. The box stays the upright one.
- A frame whose scale is 0 on an axis draws nothing (`Animation.isBlank`).

**A fault corrected on the way.** A frame with the H flip and an X that is not 0 was drawn on the wrong side of its place: `-X` instead of `X`. Ikemen GO negates the offset as it reads the frame, then multiplies it by the flipped scale, so the sprite is where the frame writes it. `Under Night In Birth` has such frames (`30,0, -1,6, 3, H`, lines 671 and after).

**Another, seen on Infinite Dream.** A call was drawn with its picture and its text; Ikemen GO draws the picture, or the text when there is none and it has a font, for `displaytime` ticks (`AnimTextSnd.Draw`, `common.go:1677-1701`).

**A turned sprite that is also slanted** takes another path of Ikemen GO's renderer (`applyShear`, `render.go:474-486`): it is slanted after it is turned, by the opposite slope, from the bottom of its box. `Op.turn` follows the source. No lifebar of the collection has both.

**Verification:** Ikemen GO's own functions (`src/anim.go` and what it calls in `src/common.go`, commit 54d4148a) were copied into a scratch program that gives, after each step, the sprite, offset, scale, angle and alphas. `PoseAt` was compared with it on every action of 17 `fight.def` files (the 14 lifebars of the collection, Ikemen GO's two and Sega VS Capcom S1), 3000 ticks each: 1,116,000 ticks, no difference (alphas and sprites equal, the rest within 0.0001). `testdata/interpolated-actions.json` is what the same program gives for five actions written for the tests.

In the real program (the nightly of the `ikemen-record` image, 1280x720), the viewer's painter drew the list over the same fight filmed without a lifebar. The share of the pixels a call changes that are the real ones within 8/255, then those equal to it or to a neighbour of it within 24/255 (what is left is the texel an edge takes), at the elapsed tick that fits:

| Picture | Equal | With the neighbours | One tick off |
|---|---|---|---|
| VHD, "Round 1", tick 300 (the "1" turned by 85.5 degrees) | 85.5% | 99.0% | 74.3% |
| Citrix, "ROUND ONE" fading under "FIGHT", tick 340 | 86.7% | 98.6% | 15.9% |
| Infinite Dream, "FIGHT", tick 335 | 93.7% | 99.8% | 28.7% |

A lifebar written for the check (mirrored frames with an offset, a negative scale, turns with and without `xshear`, a subtraction, a call with a picture and a text) was compared by eye: each sprite is where the real program draws it, the slant of the turned ones included, and the text is not printed.

**Rejected alternatives:**
- *The angle and its centre in the op*, the painter doing the trigonometry: three painters to agree on a sign, and the slant of a turned sprite could not be said.
- *The four corners in place of the box*: a painter of an earlier version would read nonsense where it reads `x, y, w, h`.
- *A state op ("turn on", "turn off") as for tints:* an op per sprite for no gain, and the game's web bridge refuses an unknown code.

**Known limits:**
- The element's own keys `angle`, `xangle`, `yangle`, `projection` and `focallength` are still not read: no lifebar of the collection sets them.
- A vertical flip (`V`, `vfacing = -1`, a negative Y scale) is still not in the list: the box is right, the picture is not flipped. No lifebar of the collection has one.
