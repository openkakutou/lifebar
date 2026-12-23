---
status: todo
---
# The elements of layer -1 are drawn

## Description
Ikemen GO draws the fight screen's layer -1 before the match's sprites (`fightScreen.draw(-1)`, system.go:3754 @ 54d4148a). The view draws the layers 0 to 2 only, and three lifebars of the collection write `layerno = -1`: Z-S Green, EVE_remaster and PROJECT_M. What they lose is not known: no picture was compared.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The three lifebars are compared with the real program, before and after
- [ ] Layer -1 comes in `List.Layers`, first
