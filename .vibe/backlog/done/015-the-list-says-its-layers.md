---
status: done
---
# The list says its layers

## Description
Ikemen GO draws the fight screen in four passes between the match's sprites: `fightScreen.draw(-1)` and `draw(0)` before the sprites of layer 0, `draw(1)` after them, then the sprites of layer 1, then `draw(2)` (system.go:3754, 3807, 3825-3843 @ 54d4148a). An element of layerno 0 is under the characters. The view's list has the right order and no mark between its layers, so a host paints it whole over the match: at tick 810 of the Kira film the bars are over her where they are behind her in Ikemen GO (game item 158).
Seen on the same film: "Counter hit" is gone at frame 920 where the real program still slides it out (it came at 816 and again at 849).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] A host can paint the operations of each layer (-1, 0, 1, 2) apart, in Go and over the wire; a host that ignores it gets the same picture as before
- [x] The end of the "Counter hit" message is that of the real program on the Kira film, or the cause of the difference is named

## Result (2026-12-24)
v0.15.0, decision 009: `List.Layers` (wire key `layers`) cuts the list into runs of one layer; the operations are unchanged (990 frames of 18 lifebars). The view draws "Counter hit" to its right end (the pictures of the real program fit a start at 849): the game's film shows only the message of 816, so the cause is in what the game gives. Layer -1 is not drawn: item 016.
