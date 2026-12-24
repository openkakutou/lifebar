---
status: done
---
# The final round's call needs the game's draw limit

## Description
`round.final` is parsed (`Rounds.RoundFinal`) but never chosen: the library cannot say that a round is Ikemen GO's "final". The engine decides it from state a lifebar host holds and `view.State` does not carry (`src/system.go:1997`, `roundIsFinal`, in the same Ikemen GO source as `fightscreen.go`):

```go
func (s *System) roundIsFinal() bool {
	if s.sel.gameParams.PersistRounds { return false }
	if s.roundNo <= 1 { return false }                       // the first round is never final
	if !s.decisiveRound[0] || !s.decisiveRound[1] { return false } // both sides one win from the match
	return s.maxDrawsReached(0) && s.maxDrawsReached(1)      // both sides at their limit of draw games
}
func (s *System) maxDrawsReached(team int) bool { limit := s.maxDraws[team]; return limit >= 0 && s.draws >= limit }
```
and `roundIsSingle` is `!PersistRounds && roundNo == 1 && decisiveRound[0] && decisiveRound[1]` (already done from `WinsNeeded`, v0.19.0).

## What the library should take from the game
- `State.Draws` (int): the draw games played so far in the match.
- `State.MaxDraws` ([2]int): each side's limit of draw games, -1 for none (Ikemen GO's `maxDraws[team]`).
- `State.PersistRounds` (bool) or a way to say the rule does not apply (the game's `PersistRounds` parameter).
- "Decisive round" is already derivable: a side is on its decisive round when `len(Wins[side]) == WinsNeeded[side]-1`. Say in the decision whether the host or the library derives it (the engine's `decisiveRound[]` also counts a side that cannot lose a draw round, which the state cannot know; asking the host for `Decisive [2]bool` is the faithful option).

`View.Draw` then picks `round.final` (its sound, its layers `bg0`..`bg31` and `top`, drawn over the default call as `round.single` is) when the round is final and a single round when it is single, as `fightscreen.go:3673-3721` orders it.

## Acceptance Criteria
- [x] A state that is final (round 2 or later, both sides one win from the match, both at their limit of draws) draws the `round.final` call over the default one
- [x] A state that is not (a limit of -1, a side not decisive, round 1) does not
- [x] The editor offers the final call once the state can say it (its "States to try")
