---
status: done
---
# The [Action] messages in the draw list

## Description
The library reads `[Action]` (position, spacing, start, text, display time, show and hide speeds, max) and `view` composes nothing from it. Ikemen GO slides a box per message in from each side and stacks them (fightscreen.go, LifeBarAction). The game needs it for "First attack", "Counter hit" and the like (game item 158).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Given the messages by side (text or sprite, when each came, what it replaces), the list holds what Ikemen GO draws at the tick, slide in and out, stack and max included
- [x] Compared on pictures with the real program for the stock lifebar and one of the collection that has an [Action] section
- [x] The WASM view takes the messages in its state; a host that gives none gets the same list as before

## Result (2026-12-23)
v0.14.0, decision 008. The host lists the messages of the round (`State.Messages`), the view replays their stack: slide in and out, spacing, max, refresh. Against the real program: 90% of the changed pixels equal and 95 to 96% within a pixel on the stock lifebar and GMS, the rest being sprite edges and hit sparks. Without messages the list of 18 lifebars is that of v0.13.0 (990 frames). Not carried: a message's own palfx and sound, a front animation of the character.
