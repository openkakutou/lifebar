---
status: in_progress
depends_on: []
---
# The draw list carries the tints, the slanted bars and the blends

## Description
The list of package `view` has no field for three things real lifebars ask for (decision 006 leaves room): a tint (`palfx.*` of an element: GMS writes 200, its grey boxes are black in Ikemen GO; Ikemen GO's own lifebar has a dark counter box), a slant (`xshear`, SFZ3; not read by the library at all), a blend (`S`, `A`, `A1`, `AS..D..` of an animation frame: MFJ2's empty bars). The three painters (game native and web, viewer, editor) must be able to skip what they do not know.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] GMS, MFJ2, SFZ3 and Ikemen GO's own lifebar, painted by a reference painter of the tests, match the real program's captures on these three points
- [ ] A painter of v0.12 still draws what it drew
