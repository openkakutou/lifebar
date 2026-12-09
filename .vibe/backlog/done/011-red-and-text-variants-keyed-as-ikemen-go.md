---
status: done
---
# Red life and text variants keyed as Ikemen GO

## Description
Found by the review of backlog 010 (2026-12-09), checked against fightscreen.go @ 54d4148a. Three readers still diverge from Ikemen GO. Each predates 010:
- **Red life elements** (`pN.redN.*`) are read with the suffix as written (`intVariants`, `parse.go`). Ikemen GO's `readMultipleValues` (fightscreen.go:358-375) differs in two ways:
  - it keeps a key only when its digit runs number exactly 2;
  - it keys the variant by the integer and reads the element from `pre+name+%v+"."`.
  So `p1.red050.*` is keyed 50 and read from `p1.red50.`, `p1.red20.5.*` is ignored, and `red10` with `red010` makes one variant, not two.
- **Value texts** (`pN.valueN.`, `pN.red.valueN.`, guard/stun `valueN.`) are read with the suffix as written (`textVariants`, `team.go`). Ikemen GO's `readMultipleFSText` (fightscreen.go:399-415) reads them from the re-spelled key, so `p1.value050.*` is read from `p1.value50.`.
- **Power max texts**: `powerTextVariants` (`parse.go`) adds one Max text per `countermax.`/`valuemax.` key. Ikemen GO's `readPBKeys` keeps one `-1` entry (fightscreen.go:925-926). So `p1.countermax.font` plus `p1.countermax.text` give two Max variants.
- No test parses several value variants, so the rising order `textVariants` sorts into is unchecked.

🔒 MUST: Ikemen GO behaviour (roadmap decision `038`).

## Acceptance Criteria
- [x] Red variants follow `readMultipleValues`: tests on a leading zero, two spellings of one number, and a key with 3 digit runs
- [x] Value texts are read from the re-spelled key, as `readMultipleFSText` does, with a test on a leading zero
- [x] A power max text read from several keys gives one Max variant
- [x] A test parses three value variants out of order and checks the order and the text picked

## Done
2026-12-09: red, value-text and power keys follow readMultipleValues, readMultipleFSText and readPBKeys; power elements and texts now share one readPBKeys reader (two spellings of a number gave two element variants). On the real corpus the only change is one max counter text instead of five duplicates (Sega vs Capcom S1).
