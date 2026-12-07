---
date: 2026-12-07
status: accepted
---
# `LoadFiles` resolves and parses the referenced files with the shared libraries
**Context:** Item 005 had to turn the names in `[Files]` into files, as Ikemen GO's fight screen loader does (`fightscreen.go:4931-5050`, `common.go:646-776`, @54d4148a); each consumer would otherwise search the folders and read the formats itself.
**Decision:** `LoadFiles` searches the def's folder then the caller's folders, ignoring case and never leaving the `fs.FS`, and returns each file's path with its content parsed by `sff`, `snd`, `air` and `fnt`, plus a `FileError` per file that is missing or does not parse (flagged when Ikemen GO refuses the whole lifebar for it).
**Reason:** One implementation of the search and one error report serve every consumer, and the parsed content proves the file is usable, as Ikemen GO's load does.
**Rejected alternatives:** Returning paths only, so each consumer would parse again and re-check the same files; decoding pixels and sounds eagerly, which costs memory and time that a consumer showing only the layout does not need.
