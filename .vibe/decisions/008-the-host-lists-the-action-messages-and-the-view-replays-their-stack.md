---
date: 2026-12-23
status: accepted
---
# The host lists the [Action] messages as events, and the view replays their stack

**Context:** Backlog item `014`. Ikemen GO shows a message (`LifebarAction` controller, "First attack", "Counter hit") as a box that slides in from the side, holds, slides out, and stacks under the others (`FightScreenAction`, `fightscreen.go:3064-3200`, `FightScreen.appendAction`, `fightscreen.go:6048-6180`, `lifebarAction.Run`, `bytecode.go:13003-13062`). The library read the `[Action]` section's position, speeds and text but composed nothing from it. The engine will report each message as an event (side, text or sprite, tick, what the controller gave); the host must fill the state without knowing the lifebar.

**Decision:** `State.Messages` holds, for each side, the messages of the round so far **in the order they came**, each with its `Start` tick and what the controller gave. The host never keeps a list alive: `view` replays the side's stack from the first message to the tick drawn, so the list is a function of the state and the tick, as the rest of the view is.

```mermaid
flowchart LR
  ctrl["controller lifebarAction<br/>(side, text or sprite, time, ...)"] -->|"one event"| host["host appends a Message<br/>to State.Messages[side], Start = its tick"]
  host --> state["State"]
  state --> replay["view: replay the stack<br/>tick by tick from the first message"]
  replay --> stack["stack at the tick:<br/>slot, counter x, time left"]
  stack --> list["List: background, front, text<br/>per layer, side, slot"]
```

What the replay does each tick, in Ikemen GO's order (`charUpdate`, then `fightScreen.step`, `system.go:2936-2942`): the messages whose `Start` is this tick are put in the stack (`appendAction`), then every message steps once (`FightScreenAction.step`). A message drawn at its `Start` tick has therefore been stepped once.

| Rule | Source |
|---|---|
| A message with no text, sprite or animation is a sound only: not stacked | `appendAction`, `fightscreen.go:6070` |
| A copy of a message not yet gone (same font, colour, animation, sprite, text) is refreshed instead of added: its time starts again, and with `refreshtype` 2 (the default) it slides in again from its start | `fightscreen.go:6078-6097` |
| With `max` messages not gone, the oldest one that holds or slides in has its time cut to 0 (it slides out from where it is) | `fightscreen.go:6099-6119` |
| `top` (the default) puts the message in slot 0; `top = 0` in the first slot whose message is gone, else after the last. A message that is gone keeps its slot until the one after it is gone too (only the last slot is dropped); one gone message is removed when a new one is inserted | `insertFSMsg`, `fightscreen.go:2997-3028` |
| Counter: starts at twice `start.x`, loses `1/showspeed` of itself a tick while the message has time, loses `fnt_scale * hidespeed * localcoord / 320` a tick when it has none, and the message is gone below twice `start.x`. The time counts down only once the counter is less than a unit from 0 | `step`, `fightscreen.go:3111-3138` |
| Drawn at `pos + counter` (team 1) or `pos - counter` (team 2) when `start.x <= 0`, plus `slot * spacing`; not drawn while it has no time and sits at its start. A message that is gone but not dropped is still drawn, further out | `draw`, `fightscreen.go:3145-3200` |
| Background, then front (the message's sprite, or its animation of the lifebar's own `[Begin Action]`, with the section's `front` layout), then text; for each layer, each side, each slot | `draw` |
| Text: the section's font where `text.font` is set, with the message's font, bank, alignment and colour over it; the section's palfx is not used, the message's own is | `draw`, `fightscreen.go:3163-3195` |
| A lifebar without an `[Action]` section drops every message | `fightscreen.go:6052` (`Lifebar.HasAction`) |

**The state.** `Message` (package `view`, JSON keys camel case) holds:

| Field | Meaning | The controller's |
|---|---|---|
| `Start` | the tick it came at, in the clock `Draw` is given | when it ran |
| `Text` | the text | `text` |
| `HasSprite`, `Sprite` | a sprite of the lifebar's sheet | `spr` |
| `HasAnim`, `Anim` | an animation of the lifebar's own `[Begin Action N]` | `anim` |
| `NotTop` | after the others | `top = 0` |
| `Time`, `TimeMul` | ticks to hold (the section's `displaytime` when not above 0); the factor, 0 reading 1 | `time`, `timemul` |
| `HasFontNo`/`FontNo`, `HasFontBank`/`FontBank`, `HasFontAlign`/`FontAlign` | the font, bank and alignment given | `fontno`, `fontbank`, `fontalign` |
| `HasColor`, `Color` | red, green, blue, alpha | `fontcolor` |
| `Refresh` | `RefreshReappear` (0, the default), `RefreshTimer`, `RefreshNone` | `refreshtype` 2, 1, 0 |

Every field's zero value is "the controller did not give it", so a host fills what the controller gave and nothing else. The host drops the messages when a round ends (`FightScreenAction.reset`). The JSON is `{"messages":[[...left...],[...right...]]}`; a state without the key, or with empty lists, gives the list of 0.13.0 (the 18 `fight.def` files of the 16 lifebar folders of the working collection, GMS as modified for the captures and Ikemen GO's own included, 55 frames each, 990 frames in all, built with 0.13.0 and with this change, in the WASM build, the state carrying `"messages":[[],[]]`: 990 of 990 lists equal, ops and texts).

**The model.** `Action` gains `Bg` and `Front` (`ReadAnimLayout(team1.bg.)` and `team1.front.`, layer 2 by default; the front's `spr` and `anim` keys are cleared because Ikemen GO deletes them before it reads it, `fightscreen.go:6094-6095`), and `Lifebar` gains `HasAction`.

**Cost.** The replay starts at the first message and skips the ticks the stack is empty with nothing coming, so it costs the ticks messages are on screen (about 150 for a message of 60 ticks of display, times at most `max` messages). The view keeps the stack's memory between draws; a draw with every kind of message allocates nothing once warm (a test pins it).

**Verification.** `view/actions_test.go` pins the counters, slots, max, refreshes and times worked out by hand from the rules above (for instance a counter of -40, -20, -10, -5, -2.5, -1.25, -0.625 on the first 7 ticks, then held for 3, then out by 8 a tick). `view/actions_capture_test.go` paints the messages over the real program's picture of the same fight with a lifebar that draws nothing, and counts, among the pixels that either picture changes, those where the painted one is within 8/255 of the real one (`LIFEBAR_MESSAGE_CAPTURES` names the cases; the pictures are not in the repository). The fight is Kira against Kung Fu Man, the same replay for each lifebar, the nightly in `ikemen-record`; each lifebar has a background run whose `[Round]` times are its own (for each pair the tick dumps of the two runs are equal over 940 ticks: positions, lives and states of both fighters), one picture every 4 ticks from slide in to slide out. The start ticks are the ones whose peak is sharpest over a scan of 5 to 14 values (the share falls by 2 to 5 points one tick away), as the engine's event is not in the dump; they are the tick of the hit the dump shows or the next:

| Lifebar | Message | Ticks | Pixels changed | Equal | Within one pixel |
|---|---|---|---|---|---|
| Ikemen GO's own `data/fight.def`, left | "First attack", start 597 (hit at 596) | 556 to 668, 29 pictures | 63,617 | 90.2% | 95.3% |
| the same, right | "Counter hit", start 849 (hit at 849) | 856 to 940, 22 pictures | 60,390 | 89.9% | 95.4% |
| GMS (`doubleres`, as the captures of decision `007` have it), left, two messages in the same tick, the second above the first | "Counter hit" then "First attack", start 480 (hit at 480) | 476 to 560, 22 pictures | 103,860 | 89.2% | 96.1% |

What is left is the edge of the sprites, where a pixel of the real picture takes the next texel (the painter's resampling, as in decision `007`), and the hit sparks the real program draws from the lifebar's `[FightFx]`, which the picture without a lifebar lacks. The pictures of the session (painted, real, without the lifebar, from top to bottom) are not in the repository. The first try on GMS, with "First attack" alone, matched 3%: the real program had a second message in the stack, which the slot order of the table above explains and the fit then confirmed. SF6-LIFEBARS (localcoord 1280x720) was tried too and not kept: its lifebar fills the 16:9 window, where the painter's 320x240 view is the 4:3 picture in its middle, so its left message is outside the compared picture.

**Known limits (`shortcut:` in the code where it applies):**
- The controller's own palfx and `snd` are not in `Message`; the section's text palfx is dropped as Ikemen GO does.
- A front animation of the character (`anim = s,n`) or of the common effects is not drawn: the lifebar holds neither sheet.
- A message font that is not loaded prints in the built-in font where Ikemen GO prints nothing (as every text of the view does).
- A `time` of exactly 0 (a message that never holds) and a `timemul` of 0 cannot be given.
- The messages are drawn after the combo counters and before the calls, each element on its own layer 0 to 2, as the other components of the view are, not on one pass per layer over all components as Ikemen GO has it.
- The start tick of a message in the real program is the host's own; the clock is the one `Draw` is given, and a paused match must not advance it (the lifebar's `step` does not run then).

**Rejected alternatives:**
- *The view keeps the list (`Add(message)`):* the view would hold a match's history, a viewer's slider could not go back, and a state could not be tested alone.
- *The host keeps the list alive and gives the stack (slot, counter, time left):* the host would implement refresh, max and the slots, which is the lifebar's knowledge.
- *The host gives each message's age and slot only:* a message's slot depends on the ones that came before and on which of them have left, so the host would need the lifebar's speeds to know it.
