---
date: 2026-12-23
status: accepted
---
# The lifebar is composed once, in package `view`, from plain values

**Context:** Roadmap decision `053` (audit of 2026-12-22) found the match composed twice, in Go for the game's native painter and in TypeScript for the web, and the lifebar apps compose a third time, drawing nothing for a real Ikemen GO lifebar. Backlog item `012` asks this library for one composer. Until now the game's composer (`game/native/internal/lifebarview`, 2,700 lines with tests, measured at 96% of Ikemen GO's pixels in game item `132`) read a `game.Match`, a `game.Flow` and an engine round result, so nothing else could call it.

**Decision:** package `github.com/openkakutou/lifebar/view` turns a loaded lifebar and a `State` of plain values into a `List` of drawing ops. It draws nothing.

```mermaid
flowchart LR
  subgraph callers["Who gathers the values"]
    G["game<br/>match, announcer, combo counters"]
    V["lifebar-viewer-web<br/>sliders and a clock"]
    E["lifebar-editor<br/>the document being edited"]
  end
  callers -->|"State, tick"| W["view.View.Draw<br/>(Go, or WASM composeView)"]
  F["fight.def, sheet, fonts"] -->|"view.Open / openView"| W
  W -->|"List: sprite, face, glyph, text, clip ops"| P
  subgraph P["Who paints"]
    N["game native painter"]
    B["page painter (canvas)"]
  end
  P -.->|"sprite and glyph pixels by group,image / font,bank,rune"| W
```

The callers say what the screen shows; `view` says where and in what order; the painters turn ops into pixels. Pixels are never in the list: a painter asks for a sprite of the sheet (it holds the sheet's bytes), a glyph (`View.GlyphPixels`, `viewGlyph`) or a face (the character's own sprite, which only the caller has).

**The values.** `State` holds, for each side, its team (mode and size), the fighters shown (name, life and its cap, power and its cap, portrait sheet, guard and stun points, red life), the members of a Turns side and the one on the field, whether a Simul or Tag side shares its power; the size and axis of each portrait; the seconds left; the round number; the rounds each side won, how, and how many it needs; each side's combo counter as it stands; the calls on screen with the ticks they have played, the winning side and its team's names. Everything a `game.Match` gave the old composer is one of these; what stays in the game is gathering them (`collect`, the announcer's pacing, the combo counter's sliding, the winner's names), which depends on the match.

**The meters.** The trailing life is stepped inside `View`, once per tick since the previous `Draw`, from the lives the state holds, as the game's composer did; a tick that goes back, or `Reset`, starts them full. A match calls `Draw` every tick; a viewer calls it at the ticks of its clock after setting a value: the same stepping serves both, and a call that jumps N ticks is N single steps (a test pins it). A drop in life stands for Ikemen GO's `getHit`, which freezes the trailing fill. The meter's JSON state of decision `004` is no longer needed by the page for drawing; `stepMeters` stays.

**No dependency on the game or the engine.** The game's composer imported the engine for four things, each replaced: `match.MaxPlayers` (8) and `match.MaxTeamSize` (4) became constants of `view` (the same values); `evaluator.DefaultPowerMax` (3000), the power cap of the sample lifebar, became `view.DefaultPowerMax`; `round.RoundResult`, which picked a call's announcement and the winner's names, became the call kind (`Call`) and the winner the state gives. Its fonts (`bmfont`) are ported into `view` for what a lifebar needs, on `fnt` and `sff` only. The library reads the lifebar's files with `LoadFiles`, which gained `FontFile.SpritePath` (the sprite file of a bitmap v2 font, so the glyph pixels can be cut).

**Fonts and TrueType.** The game's lifebar composer never drew TrueType lifebar fonts: such a font fails to load as a bitmap font and its texts are printed in the built-in font (`OpText`). `view` does the same, so the lists are identical. Drawing them would take `golang/freetype` (FreeType License or GPLv2, to choose; it is the game's pick) and `golang.org/x/image` (BSD 3-clause); measured, a WASM that parses and rasterizes with them is 841 KB larger than an empty one (3.15 MB against 2.31 MB), on a library WASM of 5.6 MB. 6 of the 13 lifebars of the collection have a TrueType font, some only for names. Not added: it would grow the WASM by 15% for text that the game itself shows built in today, and Ikemen GO's rasterization (hinting, per-size atlas) is not something a page canvas reproduces from the same face anyway. A later item can send the page a text op with the font and size so that it draws with its own font engine.

**Op codes and fields are the game's.** `Kind` values 0 to 5 and the op fields are unchanged, and `List.AppendJSON` writes the arrays the game's web painter already reads (`[0,group,image,x,y,w,h,flip]`, `[1,portrait,...]`, `[2,font,bank,codepoint,...]`, `[3,index,x,y]`, `[4,x,y,w,h]`, `[5]`). There is no reason to change them: the painters exist and are tested. What the game changes is in the "what the game must change" part of the report of item `012`, and in its own item.

**Room for tints, slanted bars and blends (game item `150`).** `Op` only grows: a new field must read as "nothing special" at its zero value (no tint, no shear, normal blend), so a list built without it, and a painter that ignores it, stay right. For an effect that holds over several ops (a palette effect on an element, a blend), a state op in the manner of `OpClip` and `OpNoClip` is added after the last kind, with its own array (`[6,...]`), and the painters skip a code they do not know (`AppendJSON` documents it). A per-op effect that does not fit a flag goes in a trailing array element, which readers of the first fields never see. Nothing of this is built here: the lifebar's `PalFX` is already parsed and an `Element` carries it, so the composer has what it needs when the item comes.

**WebAssembly: handles, where decision `004` had none.** `openView(defPath, files)` takes the `.def` and the files it names as bytes by path (a lifebar of 17 MB to 40 MB is read once), `composeView(view, stateJSON, tick)` answers the compact JSON of the list, `viewGlyph` the pixels of a glyph, `closeView` forgets the view. Decision `004` made every call stateless so nothing leaks and replays are exact; that holds for placing an element or stepping one meter, but not here: re-reading and re-cutting the sheet and the fonts at each call is a second at open and cannot be done 60 times a second, and the meters must live between calls. So the view is held in Go under a handle the page must close (the leak `004` feared, accepted knowingly, with a closed or unknown handle an error and not a crash). The state crosses as JSON: `encoding/json` took 1.3 ms of a 1.7 ms call in WebAssembly, so `DecodeState`, a reader written for the `State` types and tested against `encoding/json`'s output, replaces it (about a fifth of the time, 0.9 ms at worst on the heaviest lifebar of the collection).

**What guard, stun and red life add.** A fighter's `Guard`, `Stun` and `RedLifeOn` draw the guard and stun bars and the red life only when the caller says the fighter has them (`On`), as Ikemen GO draws them for a fighter that has guard points, a dizzy or red life enabled; the game's composer drew none of the three, so a state without them gives its lists exactly. Not done: their trailing fill (it follows the front fill, as the power bar's does in the game's composer) and `shift` (an alpha blend, with game item `150`).

**One deliberate difference from the game's composer:** `View.Sample` shows full life bars (life equal to its cap) where the game's sample had a life of 0 over a cap of 0, which picked the variants of a life ratio of 0 and so showed the lowest-life front fill of a lifebar that has variants. A match draws the same.

**Verification.** The game's composer tests that do not need a match were brought over, with the same assertions (the ones that start a real match or read a character stay in the game, where `collect` stays). A comparison feeding the same values to the game's composer (at game `029316b`) and to `view` on the 16 lifebars of the collection (with the three SF6 sizes) and Ikemen GO's own `data/fight.def`, in 9 team layouts over 18 ticks each, gives identical lists: 2,754 frames, 183,523 ops, no difference.

**Rejected alternatives:**
- *Keeping the composer in the game and giving the apps WASM of the game:* the apps would pull the engine, and the lifebar's library owns the layout and meter it composes with (decision `002`).
- *A `State` that is a `game.Match`-shaped interface:* the viewer and the editor would implement the whole match to show a slider.
- *A viewer that steps meters itself with `stepMeters` and passes `top` and `mid`:* every consumer would redo the hit detection and the stepping order, which is what made the composition drift.
- *Making `Draw` stateless by passing the meters in and out:* the state would carry eight meters through JSON at each frame for no gain, the game wants the same object per match.
- *Golang/freetype for TrueType lifebar fonts:* see above.
