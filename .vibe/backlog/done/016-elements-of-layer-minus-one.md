---
status: done
---
# The elements of layer -1 are drawn

## Description
Ikemen GO draws the fight screen's layer -1 before the match's sprites (`fightScreen.draw(-1)`, system.go:3754 @ 54d4148a). The view draws the layers 0 to 2 only, and three lifebars of the collection write `layerno = -1`: Z-S Green, EVE_remaster and PROJECT_M. What they lose is not known: no picture was compared.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The three lifebars are compared with the real program, before and after
- [x] Layer -1 comes in `List.Layers`, first

## Result (2026-12-24)
v0.16.0, decision 010: layer -1 is drawn, first in `List.Layers`. Z-S Green is compared with the real program (97.2 to 98.4% before, 98.2 to 98.6% now); EVE_remaster and PROJECT_M are not: Ikemen GO fills a 16:9 window with them, where the view is the 4:3 picture (the limit of decision 008), so the first criterion is met for one of the three. With it: the host gives the fighter's hit state (the trailing life waits as in Ikemen GO), the combo's text with its damage, lines, variants, autoalign and shakes (the shakes are tested by hand-derived figures only), and the owner of each operation.
