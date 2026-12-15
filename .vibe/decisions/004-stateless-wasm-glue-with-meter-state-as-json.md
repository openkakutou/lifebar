---
date: 2026-12-15
status: accepted
---
# Stateless WASM glue, the meter's state crosses as JSON

**Context:** Backlog item 007 exposes reading, layout and the trailing life meter to JavaScript. Layout is a pure function, but the meter keeps state from one tick to the next, and the viewer drives life live from sliders.

**Decision:** Every exported call is stateless, as in `stage` and `sff`. Layout requests carry the lifebar's localcoord and doubleres with the game and view sizes, and the glue rebuilds the screen for each request. The meter's state is sent back to JavaScript as an opaque JSON value through a private wire form, so its Go fields stay unexported, and JavaScript passes it back on the next step.

**Reason:** This matches the sibling contracts and holds both for live input and for replayed sequences. Nothing is retained in Go, so nothing can leak.

**Rejected alternatives:** *Go-side handles* (an id per meter, with an explicit free): they leak when JavaScript forgets the free, and `stage` decision 007 deferred them on purpose. *Replaying the whole tick sequence on each call*: the cost grows with the round's length, and it does not fit live input.
