---
status: done
depends_on: []
---
# Actions that scale, turn and blend between their frames

## Description
A frame's own scale and angle, and the `Interpolate Scale`, `Interpolate Angle` and `Interpolate Blend` lines of an action, were read but not drawn: VHD's "1" of "Round 1" did not turn in, the FIGHT! of Citrix and Infinite Dream did not grow, and the fades of their calls jumped.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The sprite, offset, scale, angle and blend of each tick are Ikemen GO's, on every action of the real lifebars that use them
- [x] The Go list and the WASM answer say what a painter needs, and `docs/draw-list.md` says what it does with it
- [x] A painter that ignores the turn draws what it drew
- [x] A save keeps the lines byte for byte
- [ ] Released, and drawn by the viewer, the editor and the game

See decision 012.
