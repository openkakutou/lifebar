---
status: in_progress
depends_on: []
---
# The library composes the lifebar into a list of drawing operations

## Description
The game composes a match's lifebar in Go into a flat list (sprites, faces, glyphs, clips) that its native and web painters paint (game: `native/internal/lifebarview`, its fonts in `native/internal/bmfont`). lifebar-viewer-web and lifebar-editor have their own composition in TypeScript, which draws nothing for a real Ikemen GO lifebar (lifebar-viewer-web#017). One composer, here, used by the three (roadmap decision 053: composed once, in Go).
It takes what a match shows as plain values, not a match: for each fighter its life, its maximum, its power, its maximum, its name, its guard and stun points; the teams; the seconds left; the rounds won and how; the combos; the call being made; the tick.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] A package of this library gives the list from a loaded lifebar and those values, without a dependency on the game or the engine; the game's tests of its composer pass on it
- [ ] The WebAssembly build opens a lifebar from its files, fonts included, and answers the list for given values, fast enough for 60 calls a second
- [ ] The lists are those of the game's composer for the same values on real lifebars, shown by a comparison
- [ ] The game can replace its own composer by it (game item written)
