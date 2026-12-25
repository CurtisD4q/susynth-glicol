# susynth-glicol-module

Glicol as a module for [susynth](https://github.com/CurtisD4q/susynth): the language as a
folder you add to susynth and take away again, without building susynth.

**Where this is.** This is version 0.4.0 and holds all of Glicol: its reader, what runs a
set's JavaScript, its engine, its samples, and the source of each. susynth still has Glicol
built in and plays with that unless it is told otherwise; started with
`SUSYNTH_GLICOL=module` in the environment, it asks this module for everything and nothing of
the Glicol built in.

**What you need it for today: the samples.** susynth holds none of Glicol's samples itself.
A set that plays one (`sp \808bd`) is not played until this module is added, and susynth
says so, on the set's line, with this repository's address.

## Add it

```sh
git clone https://github.com/CurtisD4q/susynth-glicol-module
susynth modules add susynth-glicol-module
susynth modules                                # lists glicol 0.3.0
susynth modules check glicol my-set.glicol     # its parts and mistakes, read by the module
susynth modules remove glicol                  # takes it away
```

`add` copies `module.json` and the files it names into susynth's modules folder and nothing
else, and refuses the module if a file is not the one `module.json` says it is. The folder
you cloned can then be deleted.

## What is in it

| File | What it is |
| --- | --- |
| `module.json` | what the module says of itself, and the SHA-256 of each file |
| `reader.wasm` | Glicol's reader: it reads a set, checks it, answers what the editor and the commands ask of a language, and makes a set ready for the engine. A WebAssembly file susynth runs shut in a sandbox |
| `expander.wasm` | what runs a set's JavaScript (between `##` and `#`), as glicol.org does. It is apart from the reader because most of it is a JavaScript engine, and susynth loads it only for a set that has any |
| `engine.wasm` | Glicol 0.13.4's engine, which makes the sound |
| `engine-0-13-5.wasm` | Glicol 0.13.5's engine, for a set that asks for it (`// glicol: 0.13.5`) |
| `samples.zip` | Glicol's 54 samples, the ones glicol.org loads, as FLAC files: `sp \808bd` plays what it plays there |
| `glicol/`, `glicoljs/`, `reader/`, `expander/` | the Go source of the reader and of what runs JavaScript |
| `engine/` | the Rust source of the engine: a plain C interface over Glicol (`engine/src`), Glicol 0.13.4 with the changes `engine/vendor/PATCHES.md` lists, and the crates for 0.13.5 and for Glicol's own repository |
| `build.sh` | builds the four `.wasm` files from that source, and writes their sums into `module.json` |
| `THIRD-PARTY.md` | the Rust crates Glicol's engine is built with, and their licences |

susynth gives the reader and the expander no files, no network, no arguments and no
environment, bounds their memory and the time they may take, and checks what they answer. The
engine is on the path the sound takes, and is not bounded that way; susynth loads it only if
`module.json` gives its SHA-256 and the file has it.

## How the files are built

```sh
./build.sh
```

It needs `go`, `rustup`, `jq` and `sha256sum`, and fetches Go 1.26.12 and Rust 1.97.0 itself.
It was checked on Linux, x86-64.

The build repeats: the same source gives the same four files, byte for byte. CI builds them
twice, on two machines, on every push, and fails if either build is not the files that are
here (`.github/workflows/ci.yml`). The files here were themselves built by a workflow from the
source beside them (`.github/workflows/build.yml`), not on anyone's own machine.

What it takes to make them repeat is said at the top of `build.sh`. Two things are worth
knowing:

- **The engines are built in one fixed folder** (`/tmp/susynth-glicol-module-build`), because
  cargo writes the folder into what it builds.
- **The engines' hash tables are keyed by the build.** One of the engine's crates, aHash,
  picked random keys for every hash table while it was compiled. So no two builds were ever
  the same file; and since Glicol adds up its nodes' sound in the order a hash table gives
  them, no two sounded the same to the last bit either (about one part in ten million, in 19
  of the 76 sets susynth keeps the sound of). The copy of aHash in `engine/vendor/ahash`
  takes the keys from `build.sh` instead. They are the keys of the two engine files susynth
  carried before this source came here, read out of those files, so each engine here sounds
  as that file did.

The Go source is susynth's `internal/glicol` and `internal/glicoljs` as they were at susynth
commit `b040900`, with only the paths it is imported by changed. susynth still holds its own
copy, which it builds in: until Glicol is taken out of susynth, a change to one has to be made
to the other.

The Go source is built on susynth's kit (`github.com/CurtisD4q/susynth/kit/...`, the version
`go.mod` names): the kit is what a language is written against, and holds no Glicol.

## What was tested

- **The sound.** With `SUSYNTH_GLICOL=module` and this module, susynth's own tests render the
  76 sets whose sound it keeps (`internal/live/testdata/sound.txt`) and every one is the same,
  sample for sample, as with the Glicol built in. That is on Linux, x86-64. Nobody has
  listened to it.
- **The editor and the commands.** susynth's tests of its editor and of its commands pass
  with this module in place of the Glicol built in.
- **The source's own tests** run here on every push: the Go tests, and the engine's tests on
  each of the three Glicols.
- Not tested: any system but Linux on x86-64, and a build of these files on another system.

## The samples

`samples.zip` holds the samples glicol.org loads, with the names Glicol gives them, kept as
FLAC, losslessly. They are from the Glicol repository (https://github.com/chaosprint/glicol,
`js/assets`, at commit 36873c2), where they come from chaosprint's copy of the Dirt-Samples
(https://github.com/chaosprint/Dirt-Samples).

**Their licence is not stated.** The Glicol repository is under the MIT licence
(Copyright (c) 2020-present Qichao Lan), but the Dirt-Samples repository gives no licence of
its own for the sounds. They are here because they are Glicol's own set and a Glicol set
is written with them; the MIT licence below covers this repository's code, and does not
settle what the sounds may be used for.

The archive is made so that it is the same file every time: the files in order of name,
stored as they are, with one fixed date.

## Licence

MIT, the licence Glicol itself has: see `LICENSE`. Glicol is by its own authors, under
their MIT licence.
