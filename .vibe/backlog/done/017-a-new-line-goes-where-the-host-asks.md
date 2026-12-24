---
status: done
---
# A new line goes where the host asks

## Description
`Write` puts a new key after the last key line of its section and refuses anything else ("would not read back as written", write.go:16). The lifebar editor adds a key among those of the same part ("p1.bg0.window" after "p1.bg0.spr"), so it can only put it at the end (its decision 021).

## Acceptance Criteria
- [x] A new entry names the entry it follows, and is written after that line, comments and blank lines kept; without one, as today
- [x] The five lifebars of the editor's proof, read back the same

## Result (2026-12-24)
v0.17.0: `DocumentEntry.After` (wire key `after`) names the line the new one follows; without it, the end of the section as before. Tried on five lifebars.
