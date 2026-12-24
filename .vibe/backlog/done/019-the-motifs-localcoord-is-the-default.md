---
status: done
---
# A lifebar without `[Info] localcoord` takes the motif's, not always 320 x 240

## Description
Ikemen GO gives a fight screen without `[Info] localcoord` the localcoord of the screenpack (motif) in use (`fightscreen.go:4879-4892`: "If fight screen doesn't have localcoord assigned we're using screenpack localcoord"; the motif's own defaults to 320,240, `motif.go:60`). The library takes 320,240 for every such lifebar (`defaultLocalcoord`, parse.go:17), which is right for `data/system.def` of the engine pinned in the corpus (`.engine/Ikemen_GO/data/system.def`) and wrong for a 1280 x 720 motif such as `data/ikemen1/system.def`.

Seen on the real corpus (decision 011): 2 of 19 lifebars write no `[Info] localcoord`, BBCF writes `Localcoord = 1280,720` before any section, which Ikemen GO does not read either (its pre-scan only looks into `[info]`). The real Ikemen GO of the `ikemen1` motif drew BBCF at 1280 x 720; this library, and so the editor, draws it at 320 x 240, 4 times too large.

## What the library should take from the host
The motif's localcoord, once: `Parse` and `view.Open` take it as an option (the zero value meaning 320 x 240 as today) and use it where the lifebar has no `[Info] localcoord`. The editor then offers the motif's size (a setting of the preview, 320 x 240 or 1280 x 720, remembered) for the lifebars that need it.

## Acceptance Criteria
- [x] A lifebar with no `[Info] localcoord` is read at the motif's localcoord the host gives, 320 x 240 when none
- [x] One with `[Info] localcoord` is read at its own, whatever the host gives
- [x] BBCF of the corpus drawn at 1280 x 720 next to the real program with the `ikemen1` motif
