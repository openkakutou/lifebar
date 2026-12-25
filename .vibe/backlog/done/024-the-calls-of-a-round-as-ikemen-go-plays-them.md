---
status: done
depends_on: []
---
# The calls of a round as Ikemen GO plays them

## Description
At the end of a round of the game with the default lifebar, "WINNER!" came 60 ticks late, "PERFECT!!" and the other ways to win never showed, and the messages at the sides were missing. The calls need Ikemen GO's timing, layer by layer, and the library must say what a host gives for each.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Every call of `[Round]` is read: win by team size, against the computer, by win type, with its layers and sounds
- [x] The library paces them, and gives on every real lifebar what Ikemen GO's own functions give
- [x] Win icons: teammate, clutch and the top layer
- [x] `docs/round-calls.md` says what a host gives and does, the messages at the sides included
- [ ] Released, and used by the game in place of its own `Announcer`

See decision 013.
