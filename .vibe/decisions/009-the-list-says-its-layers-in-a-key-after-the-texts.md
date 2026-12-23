---
date: 2026-12-23
status: accepted
---
# The list says its layers in runs after the ops, not in marker ops

**Context:** Backlog item `015`. Ikemen GO draws the fight screen in passes between the match's sprites (`draw(-1)`, `draw(0)`, then layer 0 of the match, `draw(1)`, layer 1, `draw(2)`, `system.go:3754-3843`), so an element of layerno 0 is under the characters. The list has the passes' order inside each component but no mark, and it is not ordered by layer across components (bars layers 0 to 2, then texts, then faces layers 0 to 2, ...), so a host cannot paint "layer 0" from a slice of it.

**Decision:** `List.Layers []LayerSpan{Layer, From, To}` cuts `Ops` into runs, in order and without a gap, each on one layer (0 to 2). The wire gains a last key, `"layers":[[layer,from,to],...]`, written when the list has any. A host that paints the match's sprites between the layers paints every run of layer 0, the match's layer 0, every run of layer 1, and so on; the ops inside a layer keep the list's order. `Ops` and `Texts` are unchanged.

```mermaid
flowchart LR
  ops["ops, in the list's order"] --> runs["runs: layer 0 | 2 | 0 | 1 | 2 | 0 ..."]
  runs --> pass0["pass 0: the runs of layer 0"]
  runs --> pass1["pass 1: the runs of layer 1"]
  runs --> pass2["pass 2: the runs of layer 2"]
  pass0 --> match0["match's layer 0 sprites"]
  match0 --> pass1
  pass1 --> match1["match's layer 1 sprites"]
  match1 --> pass2
```

**Why a key and not marker ops:** the game's web bridge validates every op code and refuses an unknown one (`game/src/wasm/core-bridge.ts`, `lifebarOpFault`), where the viewer's and the editor's painters skip it. A key is ignored by all of them, so no painter changes to keep drawing what it draws, and `Ops` is bit for bit the list of 0.14.0 (checked on the 18 `fight.def` files of the working collection, 55 frames each, 990 frames, in the WASM build: 990 of 990 lists equal). Nothing allocates once warm (a test pins it). A run is closed by the next one, so a host reads three numbers a run.

**How the runs are cut:** each component's loop over the layers marks its layer (`View.beginLayer`) before it adds that layer's ops, so a bar's clip and its sprites are in one run; a text marks its own layerno and gives back the layer it interrupted. Runs of the same layer that follow each other are one run, an empty run is dropped.

**Known limit:** an element on layer -1 is not in the list (the view has always drawn layers 0 to 2): the three lifebars of the collection that write `layerno = -1` would change their lists if it were, which the criterion of an unchanged list forbids. A host that wants Ikemen GO's pass `draw(-1)` has none to paint. Recommended follow-up: a separate item that draws them, with its own comparison.
