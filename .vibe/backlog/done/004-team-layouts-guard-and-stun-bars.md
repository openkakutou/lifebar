---
status: done
depends_on: [001]
---
# Team layouts, guard and stun bars

## Description
From `game` 059 and `lifebar-viewer-web` decision 006: `Simul`, `Turns`, `Tag` sections (and `_3P`/`_4P` forms) with the prefix scope real files use, Ikemen GO guard and stun bars, ratio and other team-mode elements.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, validated against real lifebar packs; every rule grounded in Ikemen GO's source (`fightscreen.go`, cited by file:line and commit).

## Acceptance Criteria
- [x] A real Ikemen GO lifebar with team sections parses every team layout

## Done (2026-12-02)
- The seven team layouts (`Lifebar.Simul` … `Lifebar.Tag4P`) hold life, power, guard and stun bars, faces and names for every player slot, read with the `p*` / `p1|p3` prefix scope; a missing team section is copied from another layout as Ikemen GO does (`copyMissingTeamSections`, fightscreen.go:4850-4876 and 5410-5497 @ 54d4148a), the header being tested in the text as Ikemen GO tests it.
- `[Guardbar]` and `[Stunbar]` read into `GaugeBar` (fightscreen.go:1302, :1577).
- Ratio: Ikemen GO at the reference commit has no ratio team mode (`TeamMode`, system.go:208-215) and no ratio fight screen element; `Lifebar.Layout` picks the layout of the four modes it has.
- Not covered: Ikemen GO leaves `[Simul]` / `[Turns]` life bars, faces and names unset when the file lacks them; Parse reads them from empty text.
