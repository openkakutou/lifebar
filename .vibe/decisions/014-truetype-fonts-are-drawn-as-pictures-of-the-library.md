---
date: 2026-12-27
status: accepted
---
# The TrueType fonts of a lifebar are drawn by the library, as v1.0.0 draws them

**Context:** Decision 006 left the TrueType fonts of a lifebar to the built-in font, because the game did. Beside Ikemen GO v1.0.0 (81c6da71), the names of Infinite Dream and DBFZ and the names and timer of PROJECT_M were too large and over their plates; 6 of the 14 lifebars compared name such a font. The game draws TrueType texts in its storyboards since then, with `golang/freetype`, the library of Ikemen GO.

**Decision:** This replaces the paragraph "Fonts and TrueType" of decision 006.
- **The letters are rasterized by package `ttf` of `fnt`**, which the game's storyboards use too: one copy of the rules.
- **At the height of the font, then stretched**, as v1.0.0 does (`font_gl33.go:133-311`, `:437-594`). A later development version, 54d4148a, makes them again at the size they have on screen, sharper; the reference is v1.0.0 (roadmap decision 056).
- **A TrueType glyph is an `OpGlyph` like another.** No new op: a host asks its pixels with `GlyphPixels` and stretches them over the op's box.
- **The pixels are already smoothed.** Ikemen GO stretches these letters with a linear filter, where the hosts paint a list with the nearest pixel. The library gives 4 pixels for each of the glyph's own on each axis (2 over 64 pixels of height, 1 over 128), at the values of that filter: a host that takes the nearest of them is at most an eighth of a pixel of the font away.
- **A `.ttf` no folder holds is not reported**: Ikemen GO then looks in the fonts of the player's system. The texts stay in the built-in font.
- `Fonts` and `FontSample` keep to bitmap fonts: they describe a cell and banks.

**A difference left:** Ikemen GO gives the text's shader the width of the game cut to a whole number (`UpdateResolution(int(sys.gameWidth), ...)`, `font.go:697-699`), so its TrueType letters are spread by a few thousandths of the screen's width from the left edge: 2.5 pixels at x = 848 in the 960 pixels of a 4:3 fight in a 1280x720 window, 0.2 at x = 75 (PROJECT_M). Heights are equal. Not copied: it is a rounding that depends on the player's window.

**Rejected alternatives:**
- *An op that says "smooth":* four painters (the game's two, the viewer's, the editor's) would each have to learn it.
- *A text op the page draws with its own font engine:* its letters are not those of `golang/freetype`, and the native game has no such engine.

```mermaid
flowchart LR
  def["fight.def<br/>font1 = name.def"] --> load["lifebar.LoadFiles<br/>finds the .ttf"]
  load --> font["view: trueType<br/>places the letters"]
  ttf["fnt/ttf<br/>makes their pictures"] --> font
  font -- "OpGlyph (box)" --> host["game, viewer, editor"]
  font -- "GlyphPixels (smoothed)" --> host
```
The pieces a TrueType text goes through, from the lifebar's file to the program that paints it.
