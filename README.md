# lifebar

OpenKakutou `lifebar` is a read/write Go library for MUGEN/Ikemen GO lifebar files (`fight.def` and the files its `[Files]` section references), decided in roadmap decision `046`. Consumers: `game` (native and web, through its shared core), `lifebar-viewer-web`, `lifebar-editor`. It compiles to WASM and has no rendering dependency, like `stage`, `sff` and `fnt`.

Part of [OpenKakutou](https://github.com/openkakutou). Early stage: see `.vibe/backlog/` for the planned work.

How to paint what the library composes: [docs/draw-list.md](docs/draw-list.md). What a host gives for the calls of a round and the messages at the sides: [docs/round-calls.md](docs/round-calls.md).

## License

MIT, see [LICENSE](LICENSE).
