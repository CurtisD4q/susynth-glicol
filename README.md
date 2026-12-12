# susynth-glicol

A terminal instrument for live-coding music in **[Glicol](https://glicol.org)**. It is
[susynth-sonicpi](https://github.com/CurtisD4q/susynth-sonicpi) (once susynth) with the Ruby sandbox taken out and
Glicol's own engine put in: Glicol, written in Rust, compiled to WebAssembly and run by
[wazero](https://github.com/tetratelabs/wazero) inside one standalone Go binary.

**Install:** `curl -fsSL https://raw.githubusercontent.com/CurtisD4q/susynth-glicol/main/install.sh | sh` (Linux; there are macOS builds too, which are not tested; [more ways below](#install)).

**Status: plays Glicol, live and to a file.** Ruby is gone. Each chain that is heard
(`bass: saw 55`) is a track in the mixer, with its level, mute, solo, filter and meter, and
a change is taken in at the next bar, as Glicol does it. The editor colours Glicol, says what
is wrong with code in plain words, and its Sounds, Help and Settings pages are Glicol's.

Glicol's `sp` plays Sonic Pi's samples, which come with the program (`sp \bd_haus`), and
the banks in your samples folder (`sp \mybank`, `sp \mybank_2` for its third file). With
Link on, the first run starts on the session's bar line. The piano roll shows every note
Glicol's `seq` nodes play, and `susynth-glicol midi` writes them to a MIDI file. The
same notes can go to a MIDI output and to SuperDirt as they play; `~input` brings live
audio into the code; and OSC messages (`/glicol/amp 0.2`) move numbers in the code as
it plays. CLAP and VST3 plug-ins play a chain's notes or take its sound, named in a
comment: `// lead plays Surge XT`, `// lead through Valhalla Room`. They run in a helper
program, `susynth-glicol-plughost`, so one that crashes cannot take the music down. Free sampled
instruments play on the built-in player with no plug-in: `susynth-glicol instruments install
piano`, then `// keys plays sfz piano`. The Perform page keeps a set list for a show: go
live with the next set, or mix it in beside the one playing and fade the old one out.
Alt+w writes the faders, filters and mutes moved live into the set as `// move` comments
that make them again.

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

## Install

```
curl -fsSL https://raw.githubusercontent.com/CurtisD4q/susynth-glicol/main/install.sh | sh
```

That is all it takes: no Go, no Rust and no source checkout. It downloads the newest release for your machine (while there are only pre-releases, the newest pre-release) and puts `susynth-glicol` in `~/.local/bin`. If that folder is not on your PATH, the installer prints the line to add. Installing ends by compiling Glicol's engine for this computer, which takes a moment once, so the first launch starts at once. After that, run `susynth-glicol` from anywhere; `man susynth-glicol` has its manual.

- **For everyone:** add `-s -- --system` after `sh` to install in `/usr/local`.
- **A given release:** put `VERSION=1.0.0` before `sh`.
- **On Windows:** unpack the `windows-amd64` archive and put `susynth-glicol.exe` in a folder on your PATH.

Before installing anything, the script makes two checks. The checksum shows the download arrived whole. The build attestation shows the archive came out of this repository's release workflow. The second check needs the [GitHub CLI](https://cli.github.com), logged in; without it the script says so and goes by the checksum alone. Put `ATTEST=require` before `sh` to refuse the install unless both checks pass.

You can also install by hand, which works on a machine with no internet:

1. Download your machine's archive and `SHA256SUMS` from Releases, and carry them over.
2. Run `sha256sum -c --ignore-missing SHA256SUMS`.
3. Where the GitHub CLI is available, `gh attestation verify susynth-glicol-*.tar.gz --repo CurtisD4q/susynth-glicol --signer-repo CurtisD4q/pmin` checks who built it.
4. Unpack it and run `./susynth-glicol install`. The download can be deleted afterwards.

`susynth-glicol version` says which release you have. `susynth-glicol uninstall` removes the program and its manual page, and keeps your sets, recordings, samples and settings.

susynth-glicol installs beside susynth-sonicpi without touching it: its own name, helper,
folders, settings and environment variables (`SUSYNTH_GLICOL_*`).

## Plan

1. **Scaffold** (done): susynth's code (now susynth-sonicpi), renamed, building and tested.
2. **Glicol in WebAssembly, offline** (done): a small Rust shim around Glicol's engine, embedded
   as `glicol.wasm.gz`; `susynth-glicol render song.glicol -o out.wav`.
3. **Live playback** (done): each Glicol chain is a track in the mixer; a change lands on
   the bar. Ruby is removed.
4. **Screens** (done): Glicol in the editor, errors in plain words, the Sounds, Help and
   Settings pages, the manual page; the pages that need notes put away.
5. **Samples and sync** (done): Sonic Pi's samples and your banks for Glicol's `sp`; the
   first run starts on a Link session's bar line.
6. **Release** (done) and the pmin catalogue entry.

Then what susynth-sonicpi has and the first release did not, now done too:

1. **Notes out of Glicol**: every note a `seq` plays, read from Glicol's engine; the piano
   roll, and `susynth-glicol midi`.
2. **Other gear**: the notes to a MIDI output and SuperDirt, OSC messages that set numbers
   in the code (`/glicol/amp 0.2`), and live input through `~input`.
3. **Plug-ins**: CLAP and VST3, played by a chain (`// lead plays Surge XT`) or taking its
   sound (`// lead through Valhalla Room`).
4. **SFZ instruments** on the built-in player (`// keys plays sfz piano`).
5. **Perform**: the set list, mixing a set in, and live moves written as `// move` comments.
6. **bench**: `susynth-glicol bench` times Glicol's side of a set.
7. **Native tools**: Rust `bench` and `events` for the crate, with kept events for a few
   sets (below). Late effects on a chain are compensated, and SFZ chains go through effects.

## Build from source

```sh
make build    # needs Go 1.25; the libraries are vendored
make test
```

Glicol's engine is the Rust crate in `glicol/`, around Glicol 0.13.5. The `glicol` workflow
tests it, builds it for WebAssembly and commits the result as
`internal/glicolvm/glicol.wasm.gz`, which the Go program embeds: building the program needs
no Rust.

Two tools run the crate natively, for work on it:

```sh
cd glicol
cargo run --release --example bench -- set.glicol    # Glicol's own speed; beside
                                                     # susynth-glicol bench, the sandbox's cost
cargo run --example events -- set.glicol 8 then.glicol  # every note and chain change the
                                                     # host is told (then.glicol: given halfway)
```

The sets in `glicol/testdata/events` are kept with what `events` says of them, and `cargo
test` compares: a change to the shim, or a newer Glicol, that changes what the host is told
shows as a difference (`UPDATE_EVENTS=1 cargo test` keeps the new).

## Built with pmin

susynth-glicol is a program built with [pmin](https://github.com/CurtisD4q/pmin) (tier
`example` in `pmin.json`), on min-base, min-contracts, min-kit, min-media, min-sys and
min-tools, vendored like the rest.

## Licence

MIT. Glicol is MIT; wazero is Apache-2.0.
