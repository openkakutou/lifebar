# Painting the draw list

`view.View.Draw` (Go) and `composeView` (WASM) give the lifebar at a tick as a flat list of things to draw, in the pixels of a 320x240 view. A painter resolves the pixels of what the list names and draws the ops in order; it knows nothing of a `fight.def`. This page says what a painter does with a sprite. The codes of the ops are in `view/wire.go`; the arithmetic of tints and blends, with a table of the passes, is in decision [`007`](../.vibe/decisions/007-effects-ride-the-draw-list-as-state-ops-and-trailing-numbers.md).

## What the library does and what the painter does

The library plays the actions: it steps the frames, moves the offset, scale, angle and alphas between two frames as the `Interpolate` lines say, and places the result. The painter gets one box, one blend and, for a sprite whose frame has an angle, one transform. It has no frame, time or `Interpolate` line to look at.

```mermaid
flowchart LR
  def["[Begin Action N]<br/>frames, Interpolate lines"] -->|"character/air reads"| pose["Lifebar.PoseAt(element, tick)<br/>sprite, offset, scale, angle, blend"]
  pose -->|"Screen.PlacePose"| op["the op: box, slant, turn<br/>between OpBlend and OpNoBlend"]
  op --> list["view.List / its JSON"]
  list --> painter["the painter: four corners,<br/>tint, blend passes"]
```

## A sprite op

In Go, an `Op` of kind `OpSprite` or `OpShift`; in the JSON:

```
[0, group, image, x, y, w, h, flip]
[0, group, image, x, y, w, h, flip, top, bottom]
[0, group, image, x, y, w, h, flip, top, bottom, a, b, c, d, e, f]
```

| Fields | Go | Meaning |
|---|---|---|
| `x, y, w, h` | `X, Y, W, H` | the upright box; the frame's scale is already in it |
| `flip` | `FlipX` | 1: the picture is read from its right |
| `top, bottom` | `ShearTop, ShearBottom` | the shift along x of the top and bottom edges of the box (`xshear`); absent is 0, 0 |
| `a, b, c, d, e, f` | `Turn`, `Turned()` | the turn; absent in the JSON and all 0 in Go for a sprite that is not turned |

Code 10 (`OpShift`) has the same fields. A glyph (2), a face (1) and a text (3) are never turned.

**The length of a sprite op is 8, 10 or 16.** A painter or a bridge that checks lengths must accept the three.

### Placing it

1. The corners of the slanted box: top left `(x+top, y)`, top right `(x+w+top, y)`, bottom right `(x+w+bottom, y+h)`, bottom left `(x+bottom, y+h)`.
2. When the sprite is turned, move each corner `px, py` to

   ```
   X = a*px + c*py + e
   Y = b*px + d*py + f
   ```

3. Texture the quad: top left of the picture to the first corner and so on, from its right with `flip`. The transform is affine, so two triangles interpolate it exactly.

On a canvas 2D: `ctx.save(); ctx.transform(a, b, c, d, e, f);`, draw the upright box as before, `ctx.restore()`. In OpenGL: apply step 2 to the four corners before they go in the batch.

The clip in force (code 4) is not turned: it stays a rectangle of the view. A culling or a "difference" rectangle worked out from the box must use the bounds of the four moved corners.

The clips of the fills of the bars fall on whole numbers of the view, or on a pixel of the picture when the host gave its size (`View.SetPixels`). Those are not whole numbers of the view: once scaled, round one that is within 1/512 of a whole number. The clip of a window (a portrait's) can have any fraction.

A painter that ignores the six numbers draws the sprite upright at its place, as it did before v0.25.0.

### Blending it

An interpolated blend is nothing new to paint: an `OpBlend` (`[8, type, src, dst]`) comes before the sprite with the alphas of that tick, whole numbers from 0 to 255, and `OpNoBlend` (`[9]`) after it. The alphas now change from one tick to the next, so a painter must not keep a picture made for one pair of alphas for ever. The pairs to expect:

- `src` 0 and `dst` 255 draws nothing (the start of a fade in);
- `src` and `dst` between draws two passes: the backdrop darkened under the sprite by `1 - dst/255`, then the sprite added times `src/255`;
- an add of 255 and 0 is a plain draw and the list writes no blend op for it.

## From Go without the view

`Lifebar.PoseAt(element, tick)` gives the `Pose` (sprite, offset, flips, scale, angle, blend) and `Screen.PlacePose` its box, with `AnchorX, AnchorY`, the point the sprite's axis lands on. A positive `Angle` turns the sprite counterclockwise around that point. `Screen.Place` is the same for a frame by itself: it takes the frame's own scale into account, and does not turn the box.
