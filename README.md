# susynth-glicol-module

Glicol as a module for [susynth](https://github.com/CurtisD4q/susynth): the language as a
folder you add to susynth and take away again, without building susynth.

**Where this is.** This is version 0.1.0 and holds the reader only: the half of the language
that reads a set's text (its parts, its comments, its samples, what is wrong in it). The
engine, which makes the sound, is not here yet, and susynth does not play a set with a
module yet. Glicol is still built into susynth, and stays there until this module plays
every set exactly as the built-in one does.

## Add it

```sh
git clone https://github.com/CurtisD4q/susynth-glicol-module
susynth modules add susynth-glicol-module
susynth modules                                # lists glicol 0.1.0
susynth modules check glicol my-set.glicol     # its parts and mistakes, read by the module
susynth modules remove glicol                  # takes it away
```

`add` copies `module.json` and `reader.wasm` into susynth's modules folder and nothing else,
and refuses the module if `reader.wasm` is not the file `module.json` says it is.

## What is in it

| File | What it is |
| --- | --- |
| `module.json` | what the module says of itself, and the SHA-256 of each file |
| `reader.wasm` | Glicol's reader, a WebAssembly file susynth runs shut in a sandbox |
| `THIRD-PARTY.md` | the Rust crates Glicol's engine is built with, and their licences, ahead of the engine's arrival here |

susynth gives the reader no files, no network, no arguments and no environment, bounds its
memory and the time it may take, and checks what it answers.

## How reader.wasm was built

From susynth at commit `31f5d40`, with Go 1.26.8. The build repeats: the same commit and Go
version give the same file, byte for byte.

```sh
git clone https://github.com/CurtisD4q/susynth && cd susynth && git checkout 31f5d40
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-mod=vendor \
  go build -buildmode=c-shared -trimpath -ldflags='-s -w -buildid=' \
  -o reader.wasm ./internal/glicol/glicolmod
sha256sum reader.wasm
# 7ac3ee1b2d8d42d64eef2e8ae0fe30c153efb98760837ea811928d27297fa5e5
```

The reader's source is in susynth for now (`internal/glicol`). It moves here when Glicol is
taken out of susynth.

## What was tested

In susynth's own tests, this reader, run as a module, reads and checks 105 Glicol sets,
whole and cut short, exactly as the Glicol built into susynth does. Nothing here has been
listened to: there is no sound in it yet.

## Licence

MIT, the licence Glicol itself has: see `LICENSE`. Glicol is by its own authors, under
their MIT licence.
