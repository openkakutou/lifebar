---
date: 2026-12-25
status: accepted
---
# The library paces the calls of a round, and works out alone where their layers are

**Context:** Backlog item `024`. With the default lifebar the game showed "WINNER!" 60 ticks late and never "PERFECT!!". The view drew the background layers of a call at the tick of its picture, where Ikemen GO plays them from the moment the call starts to wait; and the calls for the way a round is won were not read. The game paces the calls itself (`announce.go`, a port of `fightscreen.go`) with a copy of the rules `View.CallTimes` holds, and its copy leaves out the final round, the team and computer calls and the win types.

**Decision:**
- **The wait is added by the view.** `Shown.Elapsed` stays the tick of the picture; the view adds the wait of the call to its layers. A host or a preview that already gives `Elapsed` draws them right without a change.
- **The pacing is in the library**: `view.Announcer`, stepped by `View.StepCalls` and `View.StepOutro`, is `FightScreenRound.act`, `handleRoundIntro` and `handleRoundOutro`, sounds included. `CallTimes` and the `Announcer` ask the same function when a call ends.
- **How the round was won is one field**, `State.RoundWin`, of the type of the win icons.
- **Whether a side has a player is read from `AILevels`**, 0 being a player, as in Ikemen GO (`sys.aiLevel[i] == 0`).
- **The calls are drawn layer by layer**, all of them on a layer before the next, as Ikemen GO passes over the fight screen: a KO background on layer 2 (its default) covers the KO text on layer 1 (its default).
- **No new op.** The lists of the viewer and the editor hold the ops they held.

**Differences from Ikemen GO kept:**
- A text whose font is not in `[Files]` is printed in the built-in font (decision 006); Ikemen GO prints nothing.
- A win call with `%s` and no name given drops the `%s`. With fewer names than `%s`, it prints what Ikemen GO prints (`%!s(MISSING)`).
- When a KO becomes a double KO on the next tick, the layers of the double KO call are a tick ahead.
- An animated win icon plays from the start of the lifebar's clock; Ikemen GO starts it again when the win is added, at twice its speed. No lifebar of the collection has one.
- A side of several members is taken as a player's or the computer's as a whole.

**Verification:** Ikemen GO's own functions (`readFightScreenRound`, `act`, `handleRoundIntro`, `handleRoundOutro`, `reset`, `draw` of `src/fightscreen.go`, and what they call in `common.go` and `anim.go`, commit 54d4148a) were copied into a scratch program that notes what they draw and the sounds they start. It played 95 rounds of 1100 frames (round numbers, single, final and kept rounds; the 8 win types, plain, perfect and clutch, of each side; teams of 1 to 4 with and without players; double KO, time over with no winner; the four skip flags; with and without slow motion). The `Announcer` and the view were compared with it frame by frame, on every op, text, tint and sound:
- On 17 real `fight.def` files (those of decision 012): 1,776,500 frames, 973,903 of them with a call on screen, 4,862 sounds: no difference. With the layers as v0.25.0 played them, 15,399 frames differ (Sega VS Capcom S1 13,639, GMS 960, EVE 800).
- On 150 generated `[Round]` sections that mix every key: 15,675,000 frames, 24,923 sounds: 95 differ, by 1 of 255 in the alpha of an interpolated blend (`air.Interpolate`).
`view/testdata/round-calls.json` is what the same program gives for eight rounds of a lifebar written for the tests.

In the real program (the nightly of the `ikemen-record` image, 1280x720, the default lifebar of the 1280x720 `fight.def`), four rounds of Kung Fu Man against himself were filmed tick by tick beside a scratch copy of the game that steps this `Announcer` and shows this list:
- *A win by KO, no life lost* (511 ticks): 492 ticks have 95% or more of their pixels within 8/255, the 19 others being in the slow motion (ticks 268 to 311, where the camera's height differs). The winner's name shows at tick 366, "PERFECT!!" starts at 446 and stops moving at 458 in both; the ticks before and after fit less well. "WINNER!", the K.O. letters, the win icon and the messages "PERFECT", "FIRST ATTACK" and "DANGER" are at the same places.
- *The same, the pose skipped*: "WINNER!" slides in under the fade out in both.
- *A time over nobody wins* and *a time over won with 9% of life left*: "TIME UP!", "DRAW GAME!", "WINNER!" and "CLOSE ONE..." (`p1.clutch`) are the same pictures, one tick late in the game (the pictures of the second film are besides one frame ahead of their number from its start, the fighters included): its engine starts the end of a time over one tick after Ikemen GO (`roundState()` 3 at tick 447 in the real program, the engine's clock at 0 until 448). A host whose `Intro` is right has no such tick.

**Rejected alternatives:**
- *Two ticks in `Shown`*, the picture's and the layers': every host would have to work out what the lifebar already says.
- *Leaving the pacing to each host:* the game's copy had already drifted.
- *An op or a call of its own for "Perfect":* it never shows without the win call.
