# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.32.1] - 2026-12-30

### Fixed
- The `ko` layer of a fighter without a portrait is not drawn, as in Ikemen GO v1.0.0.

## [0.32.0] - 2026-12-30

### Added
- `PowerBar.LevelSound`: the sound a power bar plays when its fighter reaches a level or fills the bar, as Ikemen GO v1.0.0 chooses it. `LevelPower` is the power of one level.

## [0.31.0] - 2026-12-30

### Added
- `view.View.SetPixels`: the size of the picture the lifebar is drawn in. The fills of the bars are then cut at one of its pixels, as Ikemen GO v1.0.0 cuts them at one of its window's, instead of at a pixel of 320x240.

## [0.30.0] - 2026-12-30

### Added
- `view.Fighter.Hidden` and `view.State.Hidden` (`"hidden"`): the parts of the lifebar left out for a while, as the `AssertSpecial` flags of Ikemen GO v1.0.0 do. A fighter hides its own life bar, power bar, guard bar, stun bar, face, name, win icons, combo counter or messages (`view.PartLife`...); the match hides the clock (`PartTime`) or all but the combo counters, the messages and the calls (`PartBars`). What moves in them goes on moving.

## [0.29.0] - 2026-12-29

### Added
- `view.State.Printed`: texts the match writes over the screen in the fonts of the lifebar, as the `Text` controller of Ikemen GO v1.0.0 does: letter by letter, on several lines, spaced, slanted, turned, coloured, each over the rest of its layer. Their ops belong to the new section `printed`. A state read from JSON has none.

### Fixed
- A text with a negative scale turns each letter over at its place, as Ikemen GO v1.0.0 does, instead of writing them backwards.

## [0.28.1] - 2026-12-29

### Fixed
- A lifebar allocates nothing for the sections of a game mode (`[Timer]`, `[Score]`, `[Match]`, `[AILevel]`, `[WinCount]`) it does not show in it.

## [0.28.0] - 2026-12-28

### Added
- `view.State.BarsHidden` (`"barsHidden"`): only the calls and the fades are drawn, as Ikemen GO v1.0.0 does while a character dialogue plays.

## [0.27.0] - 2026-12-27

### Added
- The TrueType fonts of a lifebar are drawn, as Ikemen GO v1.0.0 draws them (decision `014`): the names and the timer that showed in the built-in font, too large, are in the lifebar's own. A host has nothing to change: they are `OpGlyph` ops, and `GlyphPixels` gives their pictures, which have more pixels than the op's box.
- `FontFile.TrueTypePath`: the `.ttf` a TrueType font names, found by `LoadFiles`.

### Fixed
- The names and the timer are drawn over the plates of the portraits (`[Face]` `bg0`...), as in Ikemen GO: a plate hid the name written on it.
- A portrait is cut to its `face.window` (and `teammate.face.window`): it was drawn whole.
- The palette effect of a timer counter starts when the counter takes over, as Ikemen GO steps it: the pulse of the last ten seconds followed the ticks of the round.

## [0.26.0] - 2026-12-25

### Added

- `view.Announcer`, with `View.StepCalls` and `View.StepOutro`: it paces the calls of a round as Ikemen GO does and gives `State.Calls` and the sounds due, the four skip flags included. On 17 real `fight.def` files its 1,776,500 frames are the ones Ikemen GO's own functions give. `docs/round-calls.md` says what a host gives and does, for the messages at the sides too.
- The way a round is won shows with the win call: `p1.perfect.*`, `p1.clutch.*` and `p1.n.*` to `p1.teammate.*` of `[Round]` (`Round.WinTypes`), from the new `State.RoundWin` (JSON `roundWin`).
- The win calls of a team (`win2`, `win3`, `win4`: `Round.WinTeam`) and of a player against the computer (`ai.win`, `ai.lose`: `Round.AIWin`, `Round.AILose`), chosen from the teams and `State.AILevels`; `State.LoserNames` (JSON `loserNames`) for `ai.win`.
- Win icons: the teammate type (`WinTeammate`), the clutch icon (`Win.Clutch`) and the `top` layer.
- `Announcement.HasBg0`.

### Changed

- The calls are drawn layer by layer, in Ikemen GO's order: a KO background on layer 2 comes after the KO text on layer 1.
- A call's text is formatted as in Ikemen GO: `%02i`, `%d` for the player's number, several lines at each `\n`. A win call with fewer names than `%s` prints `%!s(MISSING)`, as the game does; with no name at all the `%s` are dropped as before.

### Fixed

- The background and top layers of the KO, double KO, time over, win and draw calls play while the call waits: the default lifebar's "WINNER!" was 60 ticks late.
- A side's win call takes each of its layers from its own keys or from the shared ones, one by one; the layers of the win and draw calls are on layer 1 by default, not 2.
- `CallTimes`: a KO, win or draw call that is a sprite with no `displaytime` is over after a tick, it was held for ever; a round call waits for the `displaytime` of a `roundN` with nothing to draw.
- The single or final round's call shows only what Ikemen GO plays of it: nothing but its text without its sound, no layer without its `bg0`.
- The palette effect of a call starts at the first tick it shows, a tick earlier than before.
- The fight call's text shows during its `fight.time` (a negative `Shown.Elapsed`).

## [0.25.0] - 2026-12-25

### Added

- The frames of an action are drawn at their own scale and angle, and move to the next frame's as the action's `Interpolate Scale`, `Interpolate Angle` and `Interpolate Blend` lines say: the "1" of VHD's round call turns in, the FIGHT! of Citrix and Infinite Dream grows and fades. On 17 real `fight.def` files the sprite, offset, scale, angle and alphas of 1,116,000 ticks are the ones Ikemen GO's own functions give.
- A turned sprite's op ends with a transform, `Op.Turn` in Go and six numbers after the slant in the WASM answer (`[0,group,image,x,y,w,h,flip,top,bottom,a,b,c,d,e,f]`). A painter that ignores them draws the sprite upright, as before; a bridge that checks the length of an op must accept 16. `docs/draw-list.md` says what a painter does.
- `Lifebar.PoseAt`, what an element shows at a tick (sprite, offset, flips, scale, angle, blend), and `Screen.PlacePose`, its box. `Placement` gains `AnchorX` and `AnchorY`, the point the sprite's axis lands on (`anchorX`, `anchorY` in the answer of `place`).

### Changed

- `Screen.Place` (and `place` in WASM) takes the frame's own scale into account.
- An interpolated offset is drawn between two whole units, as in Ikemen GO, not at the nearest.

### Removed

- `Lifebar.FrameAt`, replaced by `PoseAt`.

### Fixed

- A mirrored frame (`H`, `V`) with an offset is drawn where the frame writes it, as in Ikemen GO, not on the other side of its place (`Under Night In Birth` has some).
- A frame whose scale is 0 draws nothing.
- A round, fight, KO or win call draws its picture or its text, not both; a text with no font (`font = -1`) is not printed, and does not count as a call of the lifebar (`HasCalls`, `calls`); a call leaves after its `displaytime` when another one goes on. Infinite Dream showed a "Round 1" in the built-in font over its own.

## [0.24.0] - 2026-12-24

### Added

- An animated sprite follows the `Interpolate Offset` lines of its action (character v0.42.0, `air.Interpolate`): the default lifebar's FIGHT! (action 520) flies in from (-640,-640) in Ikemen GO and now moves in the view too (`Lifebar.FrameAt`). The scale, angle and blend interpolations are computed by the library but not drawn yet (an op has no angle or per-frame scale).
- `DocumentSection.Lines`: lines of a section to add that are no `key = value`, written as they are after its keys, so a host can add an action (`[Begin Action 9]` and its frames `3,0, 0,0, 20`). A line break, a header-looking line, or lines on a section of the original are refused; the frames read back as the action Ikemen GO reads.
- A lifebar that names one of the fonts Ikemen GO keeps in its own font folder (`font/default-3x5.def`, `default-3x5-bold.def`, `debug.def`) and has no copy is no longer told its font is missing: the game finds it (`LoadFile` searches the engine's folders after the lifebar's). `FontFile.Engine` says which. The view draws `default-3x5.def` and `default-3x5-bold.def` with a font of the library's own of the same cell (3x5, spacing 1,1; 5x8, spacing -1,0, offset -1,0), flagged `standIn` in `FontInfo` / `viewFonts`: the two fonts of the game carry a Creative Commons Attribution 3.0 notice in their `.def` and none on their sprite files, so they are not shipped; `debug.def` is TrueType (Open Sans) and draws nothing, like any TrueType font. A copy beside the lifebar still wins.

## [0.23.0] - 2026-12-24

### Added

- `[Round]` `fadein.*` and `fadeout.*` (time, col, anim) are read with Ikemen GO's defaults (30 ticks, black, no action; `readLbFade`, `Fade.init`) and exported as `Round.FadeIn` and `Round.FadeOut`. The view draws them over everything (a new `OpFill` op: box, colour, alpha, written `[11,x,y,w,h,r,g,b,alpha]`, or the action when the lifebar has it) from two new state fields, `roundTicks` and `fadeOutTicks` (-1 when absent: no fade), so the game and the previews draw the same dark start of a round. The fade out's action is drawn but its `overlayDelay` and sound are not.

## [0.22.0] - 2026-12-24

### Added
- `View.CallTimes(call, state)` and the WASM call `viewCallTimes(view, call, stateJSON)`: when a call shows and for how long, from Ikemen GO's source (`AnimTextSnd.End`, `common.go:1718`; the call timers of `fightscreen.go:3684-3840`): the wait (`round.time`, `fight.time`, `ko.time` plus the finish call delay, `win.time`), then a `displaytime` of 0 or more in ticks, a negative one by the action (played once; a held last frame ends the round and fight calls as it is reached, never the KO and win calls). From the source, not measured on the real program: the one tick between a call that moves its action before it asks (the fight call) and one that asks first is the least certain part.

## [0.21.0] - 2026-12-24

### Added
- `[Timer]`, `[Match]`, `[Score]` and `[AILevel]` (`Lifebar.Timer`, `Match`, `Score`, `AILevel`; one `ModeText` type, which `WinCount` now is too): their position, text, background, top, the modes they list and the format of a score or an AI level, drawn in the game modes that list them with the values the state gives (`State.ElapsedTicks`, `MatchNo`, `Scores`, `AILevels`; JSON `elapsedTicks`, `matchNo`, `scores`, `aiLevels`), in Ikemen GO's order (`fightscreen.go:5909-5941`). `[Mode]` and `[FightFx]` stay unmodelled.
- `Lifebar.MugenVersion` and `Lifebar.IkemenVersion` ([Info] `mugenversion` and `ikemenversion` as written, first [Info] only), `Lifebar.FinishCallDelay()` and the same three in what `openView` tells (`mugenVersion`, `ikemenVersion`, `finishCallDelay`): the 10 ticks Ikemen GO adds before it draws the KO, double KO and time over calls is for a lifebar whose `ikemenversion` has a major and a minor number of 0 or is absent (`fightscreen.go:3856-3860, 4159-4162`; a version such as 0.98 has a minor number and gets no delay). The view draws the call it is told to; the host that times the calls adds the delay.

## [0.20.0] - 2026-12-24

### Added
- `Options.MotifLocalcoord`, `ParseWith` and `view.OpenWith` (WASM `openViewWith(defPath, files, optionsJSON)`): a fight screen with no `[Info] localcoord` takes the localcoord of the screenpack it runs under, which the host says, 320 x 240 when it does not (Ikemen GO, `fightscreen.go:4879-4892`). `Parse` and `view.Open` are unchanged. A `Localcoord` written before any section is still not read, as in Ikemen GO.
- The final round: `State.Draws`, `State.MaxDraws` (`NoDrawLimit`, what a JSON state with none says) and `State.PersistRounds` (JSON `draws`, `maxDraws`, `persistRounds`); with the wins they decide `roundIsFinal` (`system.go:1997`) and `round.final`, its layers and its top are drawn over the default call as the single round's are. A single round is not one when the game persists its rounds.

- `[WinCount]` (`Lifebar.WinCount`, `State.Mode`, `State.WinCounts`; JSON `mode`, `winCounts`): the wins in a row of each side, drawn in the game modes its `enabled.` keys list (a versus match), as Ikemen GO draws it (`fightscreen.go:4649-4709`, 5937-5941). The other four mode sections stay unmodelled (backlog 020).
- `PowerBar.LevelSnd` (levels 1 to 9) and `LevelMaxSnd`: the power bar's `levelN.snd` and `levelmax.snd`, the player's own key before the shared one, as Ikemen GO reads them (`fightscreen.go:1006-1016`); 17 of the 19 real lifebars of the corpus write them.
- `corpus_test.go`: reads every lifebar of `~/workspace/ikemen-quick-versus/lifebars` (`LIFEBAR_CORPUS_DIR` for another folder; skipped when absent): it parses, a save with no edit gives its bytes, a value changed, a key added and a key removed each change their own line only, and it opens and draws a frame (decision 011).

## [0.19.0] - 2026-12-24

### Added
- The layers of a call: `Announcement.Bg` (the layers `bg0` to `bg31` that name a sprite or an action, in order) and `Announcement.Top` are read for the round, fight, KO, double KO, time over, draw and win calls, and `View.Draw` draws them under and over the call as Ikemen GO does (`fightscreen.go:4036-4160`). A lifebar that draws its FIGHT! in four pieces (`fight.bg1` to `fight.bg3`) shows all four.
- `round.single`: in the first round of a match each side wins with one round (`State.WinsNeeded` of 1 on both sides) the round call is the single round's, drawn over the default one, as Ikemen GO's `roundIsSingle` (`system.go:1986`); the default call's text gives way to the text of the call over it.

### Changed
- A round's own call (`round1.` to `round9.`) is drawn over the default call, not instead of it, as Ikemen GO draws it.

## [0.18.0] - 2026-12-24

### Added
- `View.Fonts` and `View.FontSample`, and the WASM calls `viewFonts(view)` and `viewSample(view, font, bank, text)`: the fonts a view draws (number, size, spacing, offset, banks, glyphs) and where each glyph of any text goes in any of them, laid out as the lifebar prints a text (one line, left aligned, an unknown character a space), so a host can draw a font's sample with `viewGlyph` without laying text out itself.

## [0.17.0] - 2026-12-24

### Added
- `DocumentEntry.After` (wire key `"after"`, absent when 0): an entry to add is written after the key line it names, with the comments and blank lines after that line kept after it, instead of only after the last key line of its section; `Write` refuses a line that is not a key line of that section in the original. Without it, as before.

## [0.16.1] - 2026-12-24

### Fixed
- Sprite sheets of version 1 are read as Ikemen GO reads them (sff v0.12.0, fnt v0.4.1): a sprite that links to another shows that one, with its palette, and not the sprite before it. Two lifebars of a real collection change.

## [0.16.0] - 2026-12-24

### Added
- `Fighter.Hit` (`HitYes`, `HitNot`, the zero `HitFromLife` as before): the engine's getHit, which freezes the trailing life fill while the fighter is in its hit reaction and for `mid.delay` after, where a drop in life froze it for the tick after the drop.
- The combo text as Ikemen GO writes it: `%p` (with `format.decimal.places` and `.separator`), several lines (`\n`), `counterN.` and `textN.` by hit count, the text as a sprite or animation, autoalign, and the counter and text shakes; `Combo.Percent` and `Combo.Changed` in the state; the counter is drawn over the text (decision 010).
- `List.Owners` and the wire key `"owners":[[section,side,from,to],...]` name the element each run of ops belongs to, for the lifebar editor.
- The elements on layer -1 are drawn, first in `List.Layers` (Z-S Green's combo, EVE_remaster's backgrounds and faces, PROJECT_M's round calls).

## [0.15.0] - 2026-12-24

### Added
- The list says its layers: `List.Layers` cuts `Ops` into runs, each on one layer 0 to 2 of Ikemen GO's passes over the fight screen, and the wire gains a last key `"layers":[[layer,from,to],...]`, so a host can paint a layer between the match's sprites. A host that ignores it paints `Ops` whole as before; `Ops` is unchanged (decision 009).

## [0.14.0] - 2026-12-23

### Added
- The draw list carries the `[Action]` messages ("First attack", "Counter hit"): `State.Messages` holds, for each side, the messages the `lifebarAction` controller sent in the order they came (`view.Message`: start tick, text or sprite or animation, time, font, colour, refresh type), and `view` replays their stack to the tick drawn as Ikemen GO steps it: slide in, hold, slide out, stacking by `spacing`, `max`, copies refreshed, background, front and text. The state JSON gains `messages`; a state without messages gives the same list as before (decision 008).
- `Action.Bg` and `Action.Front` (the layouts of a message's background and front) and `Lifebar.HasAction` (a lifebar without an `[Action]` section drops every message).

## [0.13.0] - 2026-12-23

### Added
- The draw list carries the palette effects (`palfx.*`), the blends and the slants (`xshear`) of a real lifebar, which a painter of 0.12 skips or ignores and so draws what it drew: `OpTint` and `OpNoTint` bracket the sprites and glyphs of an element or text with its palfx at the tick (`List.Tints`, `PalFX.Tint`), `OpBlend` and `OpNoBlend` those of a frame whose blend is not a plain draw (`S`, `A`, `A1`, `AS..D..`, `SA`) or of a text with a font alpha (`ParseBlend`), `Op.ShearTop` and `Op.ShearBottom` slant a sprite or glyph (`Layout.XShear`, `Screen.Shear`). The wire gains `[6..9]` and two trailing numbers (decision 007).
- A bar's `shift` element (GMS) is drawn over the front fill, and over the trailing fill with `mid.shift`, added at the alphas the fill gives it (`OpShift`, `ShiftBlend`): life, power, guard and stun bars.
- The text's `font` colour and alpha are read as Ikemen GO does: the colour multiplies the text's palfx, the alpha under 255 is an add blend.

### Fixed
- The glyphs of a text take the vertical scale of its layout (`scale[1]`) on their height and their baseline, where `scale[0]` was used for both.

## [0.12.1] - 2026-12-23

### Fixed
- The texts of a lifebar with `[Info] doubleres` are drawn at half the size of their font, as in Ikemen GO (`Screen.TextScale`): the timer and the names of GMS were twice too large and cut by the top of the screen.

## [0.12.0] - 2026-12-23

### Added
- Package `view` composes a lifebar into a flat draw list (sprites, faces, glyphs, built-in texts, clips) from plain values (`State`): bars with their trailing life, power, guard and stun bars, red life, names, faces, win icons, combo counters, calls, timer. It is the game's composer without the game or the engine; the same lists on 17 real lifebars.
- The web build opens a lifebar from its files (`openView`), answers the draw list of a state as compact JSON (`composeView`), the pixels of a glyph (`viewGlyph`) and forgets it (`closeView`).
- `FontFile.SpritePath`: the sprite file a bitmap v2 font was loaded with.

## [0.11.0] - 2026-12-23

### Added
- The timer's texts for a number of seconds left (`counterN.` of `[Time]`) are read: the default lifebar of Ikemen GO shrinks its timer this way from 11 seconds up.

## [0.10.1] - 2026-12-22

### Fixed
- The sprites of an SFF v2 sheet that reuse another sprite's image are read (sff v0.10.4).

## [0.10.0] - 2026-12-22

### Added
- The web build lists the sprites of a sheet (`loadSpriteSheet`) and decodes them (`resolveSprites`), with the same results as the `sff` library's own web build, so an app that shows lifebars needs only this one.

### Changed
- Built with character v0.31.0: an animation file with an empty animation, or a loop start after its last frame, is read as Ikemen GO reads it. The 20 lifebars of a real collection read the same as before.

## [0.9.0] - 2026-12-16

### Added
- Lifebars can now be saved back: an editor reads a `fight.def` as its list of sections and settings, changes values, adds or removes settings and sections, or builds a lifebar from scratch, and writes the file back. Comments, spacing, key order, unknown keys and sections, and every line the edit does not touch stay as they were, and a lifebar saved without changes comes back unchanged. An edit that Ikemen GO would read differently, such as a value holding a `;`, is refused with an error. Web apps reach both through the WebAssembly module.

## [0.8.0] - 2026-12-15

### Added
- Web apps can now use the library through its WebAssembly module, published with each release: read a lifebar with its warnings, place its elements on screen, work out how full each bar is drawn, pick the team layout, and step the life bar's trailing red part tick by tick, as Ikemen GO does. Invalid input gets an error message instead of breaking the page, and a release is not published when the module fails its smoke test.

## [0.7.1] - 2026-12-09

### Fixed
- Red life elements, value texts and power bar elements and texts are now read from the keys Ikemen GO reads them from. A number written with a leading zero (`p1.red050`, `p1.value050`) is read from its plain spelling, two spellings of one number make one variant, a value text key holding several numbers is keyed by its last one, and a power bar gets a single max text and one element per number, whatever its spelling.

## [0.7.0] - 2026-12-09

### Changed
- Life, guard and stun elements and value texts are now chosen from the life ratio (life over max life), computed as Ikemen GO does. Power bars, red life and the power counter text each have their own choice, made on whole points.

### Fixed
- Life, guard and stun bars now pick their per-value elements and texts as Ikemen GO does. A life exactly on a threshold shows that threshold's element: 290 life out of 1000 shows the 29 % one. The warn element shows at a life exactly on its range bound. Numbered background layers are keyed as in Ikemen GO, so a `bg150` written for the second layer stays hidden there too.

## [0.6.0] - 2026-12-07

### Added
- `LoadFiles` finds and loads the files `[Files]` references (sprites, sounds, fightfx files, fonts) the way Ikemen GO searches them: beside the `fight.def`, then in the folders you give, ignoring case. It returns each file's path with its parsed content, and a `FileError` naming the key and the exact written name for any file it cannot find or read; `FileError.RefusesLifebar` tells whether Ikemen GO would reject the whole lifebar for it, and a file that is not found has `ErrFileNotFound` as its cause. A bitmap v2 font also loads its sprite file.

## [0.5.0] - 2026-12-07

### Added
- Life bars read their red life (`Red`, `RedVariants`), shift, warn element and range, value texts (`Value`, `RedValue` and their per-value variants) and `ScaleFill`; `PlayerLife.WarnShown` says when the warn element shows.
- Power bars read their shift, counter and value texts per level (`CounterVariants`, `Value`, `ValueVariants`, `PowerBar.ValueText`), the counter and value rounding and `ScaleFill`.
- `PickText` picks a text variant for a value, like `Pick` does for elements.
- Every element and text reads its palette effect (`PalFX`), and every layout its `window` (`HasWindow`, `Window`).
- `[Info] doubleres` (`Lifebar.DoubleRes`), from any `[Info]` section: it halves the shift of a mirrored element in `Screen.Place`.
- A power bar's `-1` suffix (`counter-1.`, `front-1.`) is its max variant when no `max` one is written, as Ikemen GO keys it.

### Changed
- `Pick` and `PickText` start from an explicit variant 0 whatever the value, a negative one included, as Ikemen GO does.

## [0.4.0] - 2026-12-02

### Added
- Team layouts: `[Simul ...]`, `[Turns ...]`, `[Tag ...]` and their `_3P` / `_4P` forms, each with its life, power, guard and stun bars, faces and names for every player slot (`Lifebar.Simul` to `Lifebar.Tag4P`). A team section the file lacks takes another layout's elements, as Ikemen GO copies them.
- `[Guardbar]` and `[Stunbar]` (`Lifebar.Guard`, `Lifebar.Stun`): bar elements, shift, warn, value texts and their per-value variants, fill flags.
- `Lifebar.Layout`: the layout a side draws with, for its team mode and number of fighters, as Ikemen GO picks it.

## [0.3.1] - 2026-11-22

### Fixed
- A side's win call is read wholly from its own `p1.win.*` / `p2.win.*` keys when one of its text, spr or anim is written, otherwise wholly from `win.*`, as Ikemen GO does; the two sets are no longer merged key by key.

## [0.3.0] - 2026-11-21

### Added
- Per-value bar elements, as Ikemen GO reads and picks them: a life bar's `bg0N` / `bg1N` / `bg2N` / `frontN` from N % of life on, a power bar's from power N on and `…max` once full (`Bar.FrontVariants` and siblings, `Pick`).

## [0.2.0] - 2026-11-21

### Added
- `Round.Win`: each side's win call (`p1.win.*` / `p2.win.*` over `win.*`), as Ikemen GO reads it.
- `Copy Action N` blocks take action N's frames (through up to 8 copies), dropped when they cannot, as Ikemen GO's resolveCopyAction does.

### Changed
- character v0.23.0: a `.air` line that is not a frame is skipped, as Ikemen GO does, instead of dropping its action with a warning.

## [0.1.0] - 2026-11-21

### Added
- Read a MUGEN or Ikemen GO lifebar (fight.def) the way Ikemen GO reads it: screen size, referenced files, life and power bars, faces, names, timer, win icons, combo counter, round announcements, action messages and their animations, with Ikemen GO's defaults and its tolerance of damaged files. Sections Ikemen GO ignores, and animations that cannot be read, are reported with their line number.
- Work out what a lifebar shows the way Ikemen GO does: where each element lands on the screen (mirroring and sprite offsets included), which animation frame is showing at a given moment, how much of a life or power bar is filled for a given life, the screen scale and offset for any game size, and the fading trailing part of the life bar after a hit, following each lifebar's own settings.
