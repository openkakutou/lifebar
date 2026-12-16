---
date: 2026-12-16
status: accepted
---
# Format-preserving write reconciles an edited document with the original by line

**Context:** Backlog item 006 writes a `fight.def` back for `lifebar-editor`, keeping comments, key order and unknown keys, and a lifebar saved unmodified must stay unchanged. The editor edits a generic list of sections and `key = value` entries in place and builds new lifebars from scratch.
**Decision:** `ReadDocument` exports that generic list, one entry per key line with its line number, read by the same tokenizer as `Parse`. `Write(original, doc)` keeps every original line except the ones the document changes: a changed value is replaced on its own line, entries and sections without a line are inserted, original key lines and sections missing from the document are removed, and an empty original gives fresh text. `Write` reads its own output back and returns an error unless it gives the document again, and a line number that is not a key line or header of the original is an error. Over WASM it stays stateless, as decision 004: the caller passes the original bytes with the document.
**Reason:** It fits how the editor already edits, mirrors `stage`'s `SerializeDef` and its decision 011, and the read-back check refuses any edit that would not read as meant instead of writing a file that reads differently. Decision 001 anticipated exporting the tokenizer for this item.
**Rejected alternatives:** A lossless syntax tree carrying comments and blank lines as trivia: opaque fields across JSON and lists the editor would have to filter. A list of edit commands applied to the original: the editor would need a second representation of its edits, and writing from scratch would still need its own path.
