#!/bin/sh
# Builds the module's files from the source beside this script, the same
# byte for byte each time:
#
#   reader.wasm            Glicol's reader (glicol/, reader/), Go
#   expander.wasm          what runs a set's JavaScript (glicoljs/, expander/), Go
#   engine.wasm            Glicol 0.13.4's engine (engine/), Rust
#   engine-0-13-5.wasm     Glicol 0.13.5's engine (engine/v0135), Rust
#
# and writes the SHA-256 of each, and of samples.zip, into module.json.
# samples.zip is not built: it is kept as it is.
#
#   ./build.sh          build all four
#   ./build.sh go       only the two Go files
#   ./build.sh engine   only the two engines
#
# What makes the files the same each time:
#   - Go and Rust are the versions named below, and no other.
#   - Go builds with -trimpath, no build id and no version-control stamp,
#     from the versions go.sum holds.
#   - The engines are built in a folder that is the same on every machine
#     ($ENGINE_BUILD), with a cargo home of their own inside it, from
#     Cargo.lock; cargo writes the folder into what it builds, so another
#     folder gives other bytes. The random numbers one of their crates
#     picks while it is compiled (the keys of its hash tables) are fixed
#     with CONST_RANDOM_SEED.
# It needs: go (any; it fetches the one named), rustup, jq, sha256sum.
# Checked on Linux, x86-64.
set -eu

GO_VERSION=go1.26.12
RUST_VERSION=1.97.0
ENGINE_BUILD=/tmp/susynth-glicol-module-build
SEED=susynth-glicol-module

here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
what=${1:-all}

build_go() {
	for f in reader expander; do
		GOTOOLCHAIN=$GO_VERSION GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 GOFLAGS=-mod=readonly GOWORK=off \
			go build -buildmode=c-shared -trimpath -buildvcs=false -ldflags='-s -w -buildid=' \
			-o "$f.wasm" "./$f"
		rm -f "$f.h"
	done
}

build_engine() {
	rm -rf "$ENGINE_BUILD"
	mkdir -p "$ENGINE_BUILD"
	cp -R engine "$ENGINE_BUILD/engine"
	rm -rf "$ENGINE_BUILD/engine/target" "$ENGINE_BUILD/engine/v0135/target" "$ENGINE_BUILD/engine/next/target"
	rustup toolchain install "$RUST_VERSION" --profile minimal --target wasm32-wasip1 >/dev/null
	for dir in . v0135; do
		(cd "$ENGINE_BUILD/engine/$dir" &&
			env -u RUSTFLAGS -u CARGO_ENCODED_RUSTFLAGS -u CARGO_TARGET_DIR -u CARGO_BUILD_TARGET_DIR \
				CARGO_HOME="$ENGINE_BUILD/cargo" CONST_RANDOM_SEED="$SEED" RUSTUP_TOOLCHAIN="$RUST_VERSION" \
				cargo build --locked --release --target wasm32-wasip1)
	done
	cp "$ENGINE_BUILD/engine/target/wasm32-wasip1/release/glicol_host.wasm" engine.wasm
	cp "$ENGINE_BUILD/engine/v0135/target/wasm32-wasip1/release/glicol_host.wasm" engine-0-13-5.wasm
}

case "$what" in
all) build_go; build_engine ;;
go) build_go ;;
engine) build_engine ;;
*) echo "usage: ./build.sh [go|engine]" >&2; exit 2 ;;
esac

# module.json: the sha256 of each file it names that is here
tmp=$(mktemp)
cp module.json "$tmp"
for role in $(jq -r '.files | keys[]' module.json); do
	name=$(jq -r --arg r "$role" '.files[$r].name' module.json)
	[ -f "$name" ] || continue
	sum=$(sha256sum "$name" | cut -d' ' -f1)
	jq --arg r "$role" --arg s "$sum" '.files[$r].sha256 = $s' "$tmp" > "$tmp.new" && mv "$tmp.new" "$tmp"
done
cp "$tmp" module.json
rm -f "$tmp"
jq -r '.files | to_entries[] | "\(.value.sha256 // "-")  \(.value.name)"' module.json
