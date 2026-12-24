# 011 — The real lifebar corpus: every lifebar opens and saves; what the library does not read

## Context
Backlog item 008. `corpus_test.go` reads every lifebar of `~/workspace/ikemen-quick-versus/lifebars` (the folder every sibling repository uses; `LIFEBAR_CORPUS_DIR` points elsewhere; skipped when absent). A throwaway run (a copy of the test that changes the value of each key and sees whether `Parse` answers differently) counted the keys the library does not read, by lifebar, on the corpus and on three more: `Blazblue Central Fiction Extend Lifebar.7z` (extracted into the scratch folder, no sound), `Under Night In-Birth` and `Sega VS Capcom S1` (their `data/` of `~/retrogaming/Ikemen/pending-chars` and `SEGA vs CAPCOM`). `~/retrogaming/Ikemen/Lifebars` is an empty folder: those three archives' lifebars are all the machine holds beyond the corpus.

## What the test checks, on each of the 16 lifebars (19 with the three more)
- `Parse` reads it; the sections Ikemen GO skips come back as warnings (1 each in Citrix, EVE_remaster, GMS, PROJECT_M, the three SF6 files and Z-S Green: `[Ratio]`, which Ikemen GO does not read either, `[Animation]`, `[Tag_2P Name]`).
- `Write` with no edit returns the original bytes, on all 19.
- One edit of each kind changes only its own lines: a value changed (1 line replaced), a key added after another (1 line added, `After`), a key removed (1 line removed), on all 19.
- `view.Open` opens it with the engine's `data/` as a root and draws a frame, on all 19. With the engine's `common.snd` and `fightfx.*` found, no file refuses a lifebar. Without the engine's files (the three more, whose sounds were not extracted) the sounds are "not found", which refuses the lifebar by design; the fonts of the three SF6 files' sub-folders (`fight 1280x720`) are in the folder above, where Ikemen GO does not look (`font/` of the same folder, then `data/`): the pack is meant to be copied over.

## What the library does not read, by count (19 lifebars)
Share of keys no change of value moves (the perturbation also hides keys read as a flag or a sign that the perturbed values left at their default: `face.facing`, `vfacing`, which `readLayout` does read, so those are not gaps):

| lifebar | keys | not read |
|---|---|---|
| PROJECT_M | 967 | 24.2 % |
| EVE_remaster | 1217 | 21.9 % |
| DBFZ | 399 | 16.5 % |
| SF6 (one file, three copies) | 928 | 15.2 % |
| Z-S Green | 694 | 14.4 % |
| MFJ2 | 583 | 11.5 % |
| GMS | 1438 | 11.1 % |
| BBCF | 288 | 10.4 % |
| data/fight.def of SVC | 2684 | 10.0 % |
| SFZ3 | 405 | 9.9 % |
| the others (SF EX4, VHD, XIVI, Infinite Dream, Under Night, Citrix, UNIB's data) | | 2.1 to 8.2 % |

By count the keys are, in this order:
1. `[Round] match.wins`, `match.maxdrawgames` (18 lifebars): not a gap. Ikemen GO no longer reads them (`fightscreen.go:3294-3348`, "Replaced by ingame options"): the limit of draw games comes from the game (backlog 018).
2. `[Powerbar] pN.levelN.snd` and `levelmax.snd` (17 lifebars, 96 keys): **corrected here**: `PowerBar.LevelSnd` and `LevelMaxSnd` (`fightscreen.go:1006-1016`).
3. `[FightFx] scale` (17 lifebars): read by Ikemen GO (`fightscreen.go:5053`) for the scale of the hit effects; the library has no `[FightFx]` model and a lifebar view draws none. Left.
4. `[Round] winN.*` (`win2.offset`, `win2.displaytime`, `win2.anim`..., 10-16 lifebars): not read by Ikemen GO (only `win.time`, `win.sndtime`, and the `win.` announcement of each player): MUGEN 1.1's keys, ignored by both here.
5. `[Score]`, `[Ailevel]`, `[Match]`, `[Timer]`, `[Wincount]` (7 of the 19 each): sections of the modes (arcade score, survival, time challenge, win counts). Ikemen GO reads them; the library lists them as unmodelled (`unmodelledSections`) and a view of a fight draws none. A backlog item if the editor is to show them.

## What the editor shows differently from the real program
- BBCF (and any lifebar with no `[Info] localcoord`) is drawn at 320 x 240 where the `ikemen1` motif of the real runs makes it 1280 x 720: backlog 019.

## The five drawn beside the real program
See the run's report: GMS, MFJ2 and SFZ3 (pictures of the replay `g132/hit.ik.replay` with the real Ikemen GO, ticks 430) and BBCF and Citrix (real runs of the same replay) against the editor's preview with the same hits.
