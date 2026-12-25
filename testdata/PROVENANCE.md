# Fixtures

Real lifebar definition files, committed unmodified as reference fixtures
(roadmap decision `044`: reference content is committed as downloaded,
licence notwithstanding). Plain text only: no sprites, fonts or sounds.

| File | Source | Origin |
|---|---|---|
| `ikemen-default-fight.def` | `~/.cache/kakutou-fidelity/work/ikemen/data/fight.def` | The default fight screen of an Ikemen GO release build (motif IKEMEN1, 1280x720). The build's commit is unknown. |
| `vhd-ikemen-go-fixture.def` | `lifebar-viewer-web/src/lifebar/testdata/` | V-HD Bars community pack, trimmed (see below). |
| `gms-ikemen-go-fixture.def` | same | GMS community pack, trimmed. Has `[Guardbar]`, `[Stunbar]` and `[Simul_3P Lifebar]`. |
| `mfj2-classic-mugen-fixture.def` | same | MFJ2 community pack, trimmed. MUGEN section naming, CRLF and LF mixed, comments already corrupted to U+FFFD. |
| `truncated-real-fixture.def` | same | Excerpt of the GMS fixture with a section header's closing `]` cut off. |
| `game-default-fight.def` | `game/native/testdata/content/lifebars/default/fight.def` | OpenKakutou's own test lifebar (solid bars); original work, MIT. |
| `interpolated-actions.def` | written for `pose_test.go` | OpenKakutou's own: actions that scale, turn, move and blend between their frames. |
| `interpolated-actions.json` | made from `interpolated-actions.def` | For each action, one row per tick from 0 to 59: group, image, x, y, x scale, y scale, angle, blend type, source and destination alpha, drawn nothing (1), and the signs of the frame's H and V flips. Given by Ikemen GO's own functions (`Animation.Action`, `UpdateInterpolation`, `alphaToBlend`, `src/anim.go` at 54d4148a), copied into a program that steps an action and prints what it would draw. |

The four fixtures from `lifebar-viewer-web` were trimmed from lifebar packs of
a personal reference collection, informally distributed as freeware in the
MUGEN/Ikemen GO community with no formal licence. Their provenance is
described in `lifebar-viewer-web/src/lifebar/testdata/README.md`; the files
are copied here unchanged.

## `files/`

Small binary files for the tests that resolve `[Files]` references, copied
from the sibling repos' fixtures (one edit noted below).

| File | Source |
|---|---|
| `tiny.snd` | `snd/testdata/files/v1-8bit.snd` (one 8-bit sound, group 40) |
| `tiny.sff` | `sff/testdata/files/v2-rle8.sff` |
| `num1.fnt` | `fnt/testdata/elecbyte/num1.fnt` (v1 font) |
| `truetype-font.def` | `fnt/testdata/elecbyte/msgothic-tt36.def` (v2 font with no sprite file) |
| `bitmap-font.def` | `fnt/testdata/elecbyte/num1.def` (v2 font that needs its sprite file); only its `File` line is changed, to `bitmap-font.sff` |
| `bitmap-font.sff` | `fnt/testdata/elecbyte/num1.sff` |

`../view/testdata/full-fight.def`: the OpenKakutou game's own test lifebar (`native/testdata/content/lifebars/full/fight.def`), original work, MIT.

`../view/testdata/round-calls.def`: original work, written for the tests. `../view/testdata/round-calls.json`: what Ikemen GO's functions drew and played with it (decision 013); it holds no content of a third party.
