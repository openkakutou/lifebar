---
status: todo
---
# Read the screenpack size from system.def

## Description
A lifebar without [Info] localcoord takes its screenpack's (fightscreen.go:4879-4892). Both apps read system.def themselves. Expose the size reading (and whether a lifebar names its own size) as a library call and a WASM call.

## Acceptance Criteria
- [ ] A function reads localcoord of a system.def\n- [ ] A WASM call exposes it\n- [ ] The apps drop their copies

## Notes
Found on 2026-12-24 by building a small lifebar with the editor alone and opening it in the real Ikemen GO.
