---
date: 2026-12-24
status: accepted
---
# The fighter's hit state, the whole combo text, the owners of the ops, and layer -1

**Context:** The game's agent compared four lifebars with Ikemen GO on screen and four differences were in this library (backlog `016` for the last). Each is a field the host fills or a key it reads, additive on the Go API and the wire.

## 1. The trailing life reads the engine's getHit

`LifeBar.step` takes `getHit = (receivedHits != 0 || moveType == H) && !over_ko` (`fightscreen.go:558`), freezes the trailing fill while it holds (`mid.freeze`) and counts `mid.delay` from its end. `view` took a drop in life for it, which ends the tick after the drop. `Fighter.Hit` (`HitState`, JSON `hit`) now carries it: `HitYes` and `HitNot` are what the host's engine says, every tick; the zero value `HitFromLife` keeps today's inference, so a viewer's slider that gives nothing is unchanged and "not hit" is told apart from "not given". Nothing else reads it: the power, guard, stun and red life bars are drawn from values the state already holds, and `fightscreen.go` has no other `receivedHits` or `moveType` read in a bar (grep). **A host passes**, for each fighter drawn, `Hit: HitYes` while its `receivedHits` is not 0 or it is in a hit reaction (movetype H) and it is not KO'd over, `HitNot` otherwise.

Compared on MFJ2 (the lifebar whose trailing fill the pictures showed melting; the kfm hit replay, background without lifebar, `LIFEBAR_CAPTURES`, the dump's move type H as getHit, start offset -20): 430, 436, 442: 96.27, 96.29, 96.21% without the hit given, 96.61, 96.63, 96.63% with it; 500 to 540 are the same either way (96.65 to 96.69%).

## 2. The combo text as Ikemen GO writes it

`addCombos` is `FightScreenCombo.draw` (`fightscreen.go:2735-2830`): the background, the text as an animation or sprite (`text.spr`, `text.anim`), the text, then the counter over it (the old order was the counter first), then the top. The text takes `%i`, `%d` and `%p` (the damage in percent, cut to `format.decimal.places` and written with `format.decimal.separator`, both read from `[Combo]`), and is split at each `\n` into lines `(font size + spacing) * scale` apart. `counterN.` and `textN.` (and the animation or sprite of `textN.`) replace the base once the hits reach N. **autoalign** (the default): the first team's text and background move right by the width of the counter, the counter staying at pos; the second team's counter moves left by the width of the text's widest line. The counter and the text **shake** (`Shake`, `counter.shake` old keys, `counter.shake.*`, `text.shake.*`: `ComboShake.update`, `fightscreen.go:2857-2905`): offset along `dir` with the wave `sin(phase + freq * elapsed)`, scale `exp(ln(scale) * decay * wave)`, the text printed at `(position + shake) / scale` with the scale times the shake's, so its own offset scales with it and the shake's does not. The palette effects of the variants (`counter10.palfx.mul`, `sinmul`) already ride on the text.

`Combo` (the state) gains `Percent` (the combo's damage over the life of what it hit, in percent) and `Changed` (the ticks since the hit count last changed, that tick being 1; 0 means no shake): the shakes restart, and the texts' palette effects start again, when the hit count changes or a new combo begins (`co.newCombo || co.shownHits != trueHits`). **A host passes** `Percent`, and `Changed` counted by itself from the tick the hit count changed; the counter's slide (`X`) stays the host's.

The `shortcut:` of `addCombos` (autoalign, the hit-count variants, `%p` and the shakes) is gone with this; `3 HIT` apart on SFZ3 is autoalign: its counter font is aligned left at pos and the text `H` (a glyph that prints HIT) starts where the counter ends. Compared on the kfm replay (the first 130 to 330 rows of the 960x720 picture, ticks 436 to 540):

| Lifebar | Ticks | before | now |
|---|---|---|---|
| Ikemen GO's `data/fight.def` (HITS! / %p%) | 436, 442 | 85.4, 85.4% | 89.5, 89.3% |
| | 500 to 524 | 94.4 to 94.6% | 98.3 to 98.4% |
| SFZ3 | 436 to 524 | 98.4% | 99.9 to 100% |
| GMS | all | unchanged | unchanged |

The pictures at 516 (`3 / HITS! / 6%` and `3 HIT`) are equal to the real program's by eye. What is left at 436 and 442 on Ikemen GO's lifebar (89%) was not examined.

## 3. The owners of the ops

`List.Owners []OwnerSpan{Section, Side, From, To}` cuts `Ops` into runs, in order and without a gap, each of one element; the wire's last key is `"owners":[[section,side,from,to],...]`. This is the shape the lifebar editor asked for (its decision 018), taken as it is: sections `lifebar`, `powerbar`, `guardbar`, `stunbar`, `face`, `name`, `time`, `winicon`, `combo`, `action`, `round`; side 0 or 1, -1 for what both sides share (`time`, `round`); runs of one owner that follow each other are one run. Built-in texts belong to their section too (the editor allowed an empty kind for them). Each component marks its owner before its ops (`View.beginOwner`), as the layers are marked. A painter that ignores the key draws what it drew. It costs, on the 18 `fight.def` files of the working collection (990 frames, a 3 hit combo shown): 77 ops and 1,555 bytes of ops and texts a frame, `layers` adding 41 bytes and `owners` 320 bytes (1,916 bytes in all, 23% more).

## 4. Layer -1

`FirstLayer` is -1: every component's pass over the layers starts at -1, as `fightScreen.draw(-1)` does, so the elements of layerno -1 are drawn, first in `List.Layers`. Only elements that write it change: on the 18 `fight.def` files of the working collection (no combo shown, 55 frames each) 935 of 990 lists equal those of 0.15.0 and the 55 that differ are EVE_remaster's (its `bg0` and `face` on layer -1); Z-S Green writes it for its combo counter and text and PROJECT_M for its round calls, which this state does not show. The red life's layer is only read when the bar has red life, which had made every bar open a clip for layer -1.

Compared with the real program on Z-S Green (localcoord 640x480, its `[Round]` times given to the background run; the dumps of the two runs equal over 540 ticks; kfm hit replay, 3 hit combo ticks 500 to 516, the combo counter and text being on layer -1): 97.2, 97.4, 97.4% in 0.15.0, 96.5, 96.7, 96.7% with the combo as of point 2 but without layer -1 (the combo drawn nowhere), 98.2, 98.3, 98.3% with both. EVE_remaster and PROJECT_M are localcoord 1280x720: the real program fills the 16:9 window with them, where the painter's view is the 4:3 picture (as SF6-LIFEBARS in decision 008), so they are not compared here.

**Known limits:** `Changed` and `Percent` are the host's to count; the combo text of the first team is shifted by the width of its counter whatever its alignment key (as the engine does); the player slot is not in `owners` (the editor did not ask for it: a team's bars of several fighters are one run).
