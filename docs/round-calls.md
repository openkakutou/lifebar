# The calls of a round and the messages at the sides

What a host gives the library, and does, so that a round's calls ("Round 1", "Fight", "K.O.", "Time over", the winner, "Perfect") and the messages on the edges of the screen ("First attack", "Danger") show as in Ikemen GO. Source lines are those of Ikemen GO's commit 54d4148a, folder `src`. How to paint the list is in [draw-list.md](draw-list.md): this page adds no op to it.

## Who asks for what

"Perfect" can show twice, for two reasons: a win call of the lifebar's `[Round]` (`p1.perfect.*`), in the middle, and a message of a state file (sprite 415,0 of the lifebar's sheet), on the winner's side.

| On screen | Asked by | In `State` |
|---|---|---|
| Round, fight, KO, double KO, time over, win, draw | the program, from `[Round]` | `Calls`, given by an `Announcer` |
| Perfect, clutch, win by special, hyper, throw... in the middle | the program, with the win call, from `p1.perfect.*`, `p1.s.*`... | `RoundWin` |
| The win icons under the bars | the program, from `[WinIcon]`, `over.wintime` ticks after the win call may start | `Wins` |
| First attack, counter hit, danger, combos, perfect... at the sides | `data/action.zss`, run by each fighter, from `[Action]` | `Messages` |

```mermaid
flowchart LR
  match["the match:<br/>round clock, how it ends, who won"] -->|"RoundClock and State"| announcer["view.Announcer<br/>StepCalls, StepOutro"]
  announcer -->|"Calls()"| state["view.State"]
  announcer -->|"DrainSounds()"| sound["the lifebar's .snd"]
  match -->|"RoundWin, Wins, names"| state
  zss["data/action.zss in state -4<br/>of each fighter"] -->|"lifebarAction"| messages["State.Messages<br/>of the side"]
  messages --> state
  state --> draw["View.Draw"]
```

## The calls

Keep one `view.Announcer` a match. Set it to its zero value when a round starts, and call it with the view and the state that is drawn:

```go
// Once a displayed frame, the frames that the KO slow motion holds included.
v.StepOutro(&announcer, &state, clock)
if !matchAdvances {
	return
}
// Once a tick, with the clock and the result as they were before the tick.
v.StepCalls(&announcer, &state, clock)
stepTheMatch()

// Before drawing.
state.Calls = announcer.Calls()
sounds = announcer.DrainSounds(sounds[:0]) // of the lifebar's own .snd
```

Neither is called while the match is paused, while the flag `RoundFreeze` is on, or while a dialogue or the shutter of a skipped intro runs (`act`, `fightscreen.go:3563-3632`).

The clock (`view.RoundClock`):

| Field | What it is |
|---|---|
| `Intro` | Ikemen GO's `sys.intro` before this tick counts it: above `ctrl.time` before the calls, 0 during the fight, -1 on the first tick that finds the round decided, then one less each tick. The win call waits for it to be under `-over.waittime`. A tick late here is a win call a tick late. |
| `Finish` | how the round was decided, `FinishNone` until it is |
| `SkipRound`, `SkipFight`, `SkipFinish`, `SkipWin` | the flags `SkipRoundDisplay`, `SkipFightDisplay`, `SkipKODisplay`, `SkipWinDisplay` of `AssertSpecial`, for the ticks they are on. With `SkipFight` the game also brings an intro above 1 down to 1. |

What the calls read of `State`, besides what the bars read:

| Field | Rule |
|---|---|
| `Round`, `Wins`, `WinsNeeded`, `Draws`, `MaxDraws`, `PersistRounds` | say whether the round is a single or a final one |
| `Winner` | the side that won, once `Finish` is `FinishKO` or `FinishTO` |
| `RoundWin` | how it won, before `Intro` goes under `-over.waittime`, so earlier than the win icon |
| `WinnerNames`, `LoserNames` | the names of the members of the two teams, in slot order. The losers' are for `ai.win` |
| `AILevels` | 0 for a side with a player. A side the computer plays needs its level, or the calls `ai.win` and `ai.lose` never show |
| `Sides[].Team` | its size picks `win`, `win2`, `win3` or `win4`. A Turns team counts as one |

`RoundWin` (`lifeSet`, `char.go:8968-8992`; `roundEndDecision`, `system.go:3541-3643`):

- **Type**, set by the blow that takes the last life. Not in a hit state: `WinSuicide` in its own states, `WinTeammate` in those of a member of its team, else what it was. In a hit state: `WinSuicide` or `WinTeammate` when the hit is its own or its team's, then `WinCheese` for a guarded one, `WinHyper`, `WinSpecial`, `WinThrow` by the attribute, else `WinNormal`. A round that ends in time is `WinTime`.
- **Perfect**: every member of the winning team has its full life.
- **Clutch**: not perfect, and no member has more than `clutch.threshold` percent of its life (`Lifebar.Round.ClutchThreshold`, 10 by default).

`State.Wins` takes the same value, `over.wintime` ticks after the win call may start.

A host with a clock of its own (a preview that shows one call) needs no `Announcer`: `CallTimes` gives when a call starts and its length, and `Shown.Elapsed` counts from that start.

## What the library works out alone

- The background and top layers of the KO, double KO, time over, win and draw calls play while the call waits. `Elapsed` is that of the picture, and the view adds the wait to the layers.
- `Perfect`, `Clutch` and the call of the win type have their own wait and length, counted from the start of the win call's wait, and show only while the win call does.
- A fight call with a text shows it during its `fight.time`: `Elapsed` is then negative.
- A call that is a sprite with no `displaytime` is over after a tick (the KO, win and draw calls) or before it shows (the round and fight calls).

## The messages at the sides

They come from the state files, not from the program. `data/action.zss` holds a `[StateDef -4]` that Ikemen GO adds to every character (`States` of `config.ini`); each tick it asks functions of `data/functions.zss` whether something has just happened and calls the controller `lifebarAction` with a sprite of the lifebar's sheet. The sprite numbers and `Default.Enable.Action` are in `data/common.const`.

| Sprite | Message | When |
|---|---|---|
| 401 | first attack | the first hit of the round |
| 402, 403, 404 | counter hit, technical, reversal | |
| 405 | danger | a quarter of the life or less |
| 406, 422 | dizzy, guard break | |
| 407 to 412 | combos of 3, 5, 10, 15, 20, 25 | as the combo ends |
| 413, 414, 415, 425 | win by special, by hyper, perfect, clutch | one of them, the tick after the round is decided |
| 417, 418 | partner change (from `data/tag.zss`), partner down | |
| 423, 424 | parry, just defended | |

A host must:

1. load `action.zss`, `functions.zss` and `common.const` with the common states of each fighter, and run state -4 even in a pause. **Without the three files nothing is asked for and nothing shows, and it is not an error**: say so in the log;
2. for each `lifebarAction`, add a `view.Message` to `State.Messages` of the side of the fighter it is for (`redirectid` changes it), with `Start` the tick given to `Draw`. `Message` says what each parameter becomes;
3. play the controller's `snd`, if it has one (`action.zss` has none): from the lifebar's `.snd`, or the common one with a prefix;
4. empty the two lists when a round starts;
5. give an empty list while the first fighter of the side asserts `NoLifebarAction`. The messages go on meanwhile, so give the whole list again after.
