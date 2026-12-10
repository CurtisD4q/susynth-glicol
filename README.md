# susynth-glicol

A terminal instrument for live-coding music in **[Glicol](https://glicol.org)**. It is
[susynth](https://github.com/CurtisD4q/susynth) with the Ruby sandbox taken out and
Glicol's own engine put in: Glicol, written in Rust, compiled to WebAssembly and run by
[wazero](https://github.com/tetratelabs/wazero) inside one standalone Go binary.

**Status: Glicol plays, live and to a file; the screens still speak of Sonic Pi.** Ruby is
gone. The editor runs Glicol code: each chain that is heard (`bass: saw 55`) is a track in
the mixer, with its level, mute, solo, filter and meter, and a change is taken in at the
next bar, as Glicol does it. What is not done: the help pages, key hints, manual page and
colouring still describe Sonic Pi's language, the piano roll is empty (Glicol sends no
notes), and plug-ins, SFZ instruments and `sp` samples are not connected.

```sh
make build
./susynth-glicol examples/first.glicol                       # the live editor
./susynth-glicol render -seconds 8 examples/first.glicol     # to a WAV file, through the mixer
./susynth-glicol render -raw examples/first.glicol           # Glicol's own sound, no mixer
./susynth-glicol check examples/first.glicol
./susynth-glicol soak -seconds 30 -edit 4s examples/glass_circuit.glicol
```

A set's tempo is 120, Glicol's own, unless a comment says otherwise: `// bpm 140`.

Two things differ from Glicol alone. Code that makes Glicol itself fail is refused before
it is heard (Glicol 0.13.5 fails on `pan` with a number: use `pan ~p` with `~p: sig 0.5`).
And a sample that is not a number, which a note far out of range gives, is played as
silence and counted.

## Plan

1. **Scaffold** (done): susynth's code, renamed, building and tested.
2. **Glicol in WebAssembly, offline** (done): a small Rust shim around Glicol's engine, embedded
   as `glicol.wasm.gz`; `susynth-glicol render song.glicol -o out.wav`.
3. **Live playback** (done): each Glicol chain is a track in the mixer; a change lands on
   the bar. Ruby is removed.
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
