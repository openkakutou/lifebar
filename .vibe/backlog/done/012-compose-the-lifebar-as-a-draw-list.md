---
status: done
depends_on: []
---
# The library composes the lifebar into a list of drawing operations

## Description
The game composes a match's lifebar in Go into a flat list (sprites, faces, glyphs, clips) that its native and web painters paint (game: `native/internal/lifebarview`, its fonts in `native/internal/bmfont`). lifebar-viewer-web and lifebar-editor have their own composition in TypeScript, which draws nothing for a real Ikemen GO lifebar (lifebar-viewer-web#017). One composer, here, used by the three (roadmap decision 053: composed once, in Go).
It takes what a match shows as plain values, not a match: for each fighter its life, its maximum, its power, its maximum, its name, its guard and stun points; the teams; the seconds left; the rounds won and how; the combos; the call being made; the tick.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] A package of this library gives the list from a loaded lifebar and those values, without a dependency on the game or the engine; the game's tests of its composer pass on it
- [x] The WebAssembly build opens a lifebar from its files, fonts included, and answers the list for given values, fast enough for 60 calls a second
- [x] The lists are those of the game's composer for the same values on real lifebars, shown by a comparison
- [x] The game can replace its own composer by it (game item written)

## Result (2026-12-23)
Package `view`, decision 006, v0.12.0. Compared with the game's composer on 16 lifebars and Ikemen GO's own, 9 team layouts, 18 ticks each: 2,754 frames, 183,523 operations, no difference. One list in WebAssembly: 0.93 ms (median) on the heaviest, 0.34 to 0.53 ms one against one. The guard, stun and red life bars are new here and were not compared with Ikemen GO. The game's item to use it: game#153.
