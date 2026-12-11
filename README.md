# susynth-glicol

A terminal instrument for live-coding music in **[Glicol](https://glicol.org)**. It is
[susynth](https://github.com/CurtisD4q/susynth) with the Ruby sandbox taken out and
Glicol's own engine put in: Glicol, written in Rust, compiled to WebAssembly and run by
[wazero](https://github.com/tetratelabs/wazero) inside one standalone Go binary.

**Status: plays Glicol, live and to a file.** Ruby is gone. Each chain that is heard
(`bass: saw 55`) is a track in the mixer, with its level, mute, solo, filter and meter, and
a change is taken in at the next bar, as Glicol does it. The editor colours Glicol, says what
is wrong with code in plain words, and its Sounds, Help and Settings pages are Glicol's.

Glicol's `sp` plays Sonic Pi's samples, which come with the program (`sp \bd_haus`), and
the banks in your samples folder (`sp \mybank`, `sp \mybank_2` for its third file). With
Link on, the first run starts on the session's bar line. Not there yet: a release. The piano roll, plug-ins and the
Perform page are put away, because Glicol sends no notes; their code is still in the tree.

```sh
make build
./susynth-glicol examples/first.glicol                       # the live editor
./susynth-glicol render -seconds 8 examples/first.glicol     # to a WAV file, through the mixer
./susynth-glicol render -raw examples/first.glicol           # Glicol's own sound, no mixer
./susynth-glicol check examples/first.glicol
./susynth-glicol soak -seconds 30 -edit 4s examples/glass_circuit.glicol
```

A set's tempo is the one in Settings (120 to begin with), unless a comment says otherwise:
`// bpm 140`.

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
4. **Screens** (done): Glicol in the editor, errors in plain words, the Sounds, Help and
   Settings pages, the manual page; the pages that need notes put away.
5. **Samples and sync** (done): Sonic Pi's samples and your banks for Glicol's `sp`; the
   first run starts on a Link session's bar line.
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
