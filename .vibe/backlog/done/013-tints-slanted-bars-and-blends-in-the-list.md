---
status: done
depends_on: []
---
# The draw list carries the tints, the slanted bars and the blends

## Description
The list of package `view` has no field for three things real lifebars ask for (decision 006 leaves room): a tint (`palfx.*` of an element: GMS writes 200, its grey boxes are black in Ikemen GO; Ikemen GO's own lifebar has a dark counter box), a slant (`xshear`, SFZ3; not read by the library at all), a blend (`S`, `A`, `A1`, `AS..D..` of an animation frame: MFJ2's empty bars). The three painters (game native and web, viewer, editor) must be able to skip what they do not know.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] GMS, MFJ2, SFZ3 and Ikemen GO's own lifebar, painted by a reference painter of the tests, match the real program's captures on these three points
- [x] A painter of v0.12 still draws what it drew

## Result (2026-12-23)
Decision 007, v0.13.0. The lifebar's zone, equal pixels (8/255) with the real program, before and after: GMS 84% then 99%, MFJ2 84% then 97%, Ikemen GO's own 96% then 97%, SFZ3 99% and 99.6% (it has no slant, against what this item said: the slanted bars are those of Ikemen GO's own lifebar). A painter of v0.12 gets the same list, new operations left out: 990 frames of 18 lifebars. Not compared on a picture: guard, stun and red life bars, an animated palfx.
