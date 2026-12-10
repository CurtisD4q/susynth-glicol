# susynth-glicol

A terminal instrument for live-coding music in **[Glicol](https://glicol.org)**. It is
[susynth](https://github.com/CurtisD4q/susynth) with the Ruby sandbox taken out and
Glicol's own engine put in: Glicol, written in Rust, compiled to WebAssembly and run by
[wazero](https://github.com/tetratelabs/wazero) inside one standalone Go binary.

**Status: Glicol renders to a file; it does not play live yet.** `susynth-glicol render
song.glicol` writes Glicol's own sound to a WAV file, with no sound device needed. The live
editor is still susynth's and still runs Sonic Pi's language through Ruby; that is the next
step.

```sh
make build
./susynth-glicol render -seconds 8 examples/first.glicol
```

## Plan

1. **Scaffold** (done): susynth's code, renamed, building and tested.
2. **Glicol in WebAssembly, offline** (done): a small Rust shim around Glicol's engine, embedded
   as `glicol.wasm.gz`; `susynth-glicol render song.glicol -o out.wav`.
3. **Live playback**: each Glicol chain is a track in the mixer; changes land on a beat.
   Ruby (`internal/rubyvm`, `runtime.rb`) is removed.
4. **Screens**: Glicol in the editor, error lines, tracks, help, examples, the manual page.
5. **Samples and sync**: the bundled samples for Glicol's `sp`, Ableton Link.
6. **Release** and the pmin catalogue entry.

## Build

```sh
make build    # needs Go 1.25; the libraries are vendored
make test
```

Glicol's engine is the Rust crate in `glicol/`, around Glicol 0.13.5. The `glicol` workflow
tests it, builds it for WebAssembly and commits the result as
`internal/glicolvm/glicol.wasm.gz`, which the Go program embeds: building the program needs
no Rust.

## Built with pmin

susynth-glicol is a program built with [pmin](https://github.com/CurtisD4q/pmin) (tier
`example` in `pmin.json`), on min-base, min-contracts, min-kit, min-media, min-sys and
min-tools, vendored like the rest.

## Licence

MIT. Glicol is MIT; wazero is Apache-2.0.
