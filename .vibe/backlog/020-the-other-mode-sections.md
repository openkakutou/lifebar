---
status: todo
---
# [Timer], [Score], [Match], [AILevel]: the mode sections a versus match does not show

## Description
Five sections of a fight.def draw something only in the game modes their `enabled.<mode>` keys list (`fightscreen.go:4337-4710`, drawn in `fightscreen.go:5909-5941` after the win icons, one `bgDraw`, then `draw`, each with a `top`). The library models [WinCount] (v0.20.0, `State.Mode`, `State.WinCounts`); the other four are listed as unmodelled and drawn by nothing. 7 of the 19 lifebars of the corpus write each of them.

| Section | What Ikemen GO shows | The modes it lists in Ikemen GO's own `data/fight.def` (`enabled.`) | A match shows it? |
|---|---|---|---|
| `[WinCount]` | per player `p1.text.text` with `%s` the wins in a row | versus, versuscoop, netplayversus | yes: a versus match (done) |
| `[Timer]` | `text.text` with `%m`, `%s`, `%x` the match's time so far (minutes, seconds, hundredths), `fightscreen.go:4386` | timeattack, timechallenge | no: modes of timed runs |
| `[Score]` | per player `p1.text.text` with `%s` the score (`format.integer.separator`, `format.decimal.places`, `format.integer.pad`, `score.min`, `score.max`) | arcade, bossrush, freebattle, netplayteamcoop, scorechallenge, teamcoop, training | no: modes with a score |
| `[Match]` | `text.text` with `%s` the match number (`STAGE 3`), `fightscreen.go:4561` | survival, survivalcoop, netplaysurvivalcoop, vs100kumite | no: survival modes |
| `[AILevel]` | per player `p1.text.text` with `%s` the AI level of the player (`format.decimal.places`), `fightscreen.go:4624` | watch (p1 and p2) | no: only when watching two AIs |

All five read `pos`, `text` (a font, bank, alignment, colour, the layout keys), `bg` and `top` like `[WinCount]`, and an `enabled.<mode>` per mode (per player for Score, AILevel and WinCount).

## What the library should take from the game
`State.Mode` (done), and per section its value: `State.Score [2]float32`, `State.ElapsedTicks` (the match's time), `State.MatchNo`, `State.AILevel [2]float32`. A host with none leaves the zero value, which draws "0" in a mode that lists the section.

## Acceptance Criteria
- [ ] Each of the four is parsed (position, text, bg, top, enabled modes, the formats) and written back unchanged
- [ ] Each is drawn in the modes it lists, with its value in place of its `%` code
- [ ] The editor's states offer the game mode and the values
