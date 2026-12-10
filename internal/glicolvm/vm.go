// Package glicolvm runs Glicol's engine (Rust, compiled to WebAssembly from
// the crate in glicol/) inside a wazero sandbox. Glicol makes the sound
// itself: Go hands it code and takes back blocks of stereo audio.
//
// The sandbox has no network, no file system and no clock of its own, so
// the same code, tempo and seed always give the same sound.
package glicolvm

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unsafe"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// The glicol workflow builds this file from glicol/ and commits it.
//
//go:embed glicol.wasm.gz
var glicolGz []byte

// Error is code Glicol refused. What was playing carries on.
type Error struct {
	Line, Col int // from 1; 0 when the error has no place in the code
	Text      string
}

func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Col, e.Text)
	}
	return e.Text
}

// VM is one Glicol engine. It is not safe for use from several goroutines
// at once.
type VM struct {
	ctx context.Context
	rt  wazero.Runtime
	mod api.Module

	alloc, free, update, errPtr, process, setBPM, addSample api.Function

	block int       // frames in one of Glicol's blocks
	held  []float32 // the part of the last block not yet taken

	notNumbers int64
}

// Options are what an engine starts with.
type Options struct {
	SampleRate int     // frames a second
	BPM        float64 // beats a minute; Glicol's seq plays one bar of four beats
	Seed       uint32  // for noise and choose
	// CacheDir, when set, keeps the compiled engine so later starts are
	// quick.
	CacheDir string
}

// New starts an engine with no code and no samples.
func New(ctx context.Context, o Options) (*VM, error) {
	zr, err := gzip.NewReader(bytes.NewReader(glicolGz))
	if err != nil {
		return nil, err
	}
	wasm, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	cfg := wazero.NewRuntimeConfig()
	if o.CacheDir != "" {
		if cache, err := wazero.NewCompilationCacheWithDir(o.CacheDir); err == nil {
			cfg = cfg.WithCompilationCache(cache)
		}
	}
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	// No arguments, environment, files, or real clock or randomness: wazero's
	// defaults for those are fixed, which is what keeps renders the same.
	mod, err := rt.InstantiateWithConfig(ctx, wasm, wazero.NewModuleConfig().WithName("glicol"))
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	v := &VM{ctx: ctx, rt: rt, mod: mod}
	for name, f := range map[string]*api.Function{
		"gl_alloc": &v.alloc, "gl_free": &v.free, "gl_update": &v.update, "gl_error": &v.errPtr,
		"gl_process": &v.process, "gl_set_bpm": &v.setBPM, "gl_add_sample": &v.addSample,
	} {
		if *f = mod.ExportedFunction(name); *f == nil {
			rt.Close(ctx)
			return nil, fmt.Errorf("glicol engine has no %s", name)
		}
	}
	if _, err := mod.ExportedFunction("gl_init").Call(ctx, uint64(o.SampleRate), api.EncodeF32(float32(o.BPM)), uint64(o.Seed)); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	r, err := mod.ExportedFunction("gl_block").Call(ctx)
	if err != nil || r[0] == 0 {
		rt.Close(ctx)
		return nil, errors.Join(errors.New("glicol engine gave no block size"), err)
	}
	v.block = int(r[0])
	return v, nil
}

// Close ends the engine.
func (v *VM) Close() error { return v.rt.Close(v.ctx) }

// Block is how many frames Glicol renders at a time. A change of code or
// tempo is heard from the start of the next block.
func (v *VM) Block() int { return v.block }

// put copies b into the engine's memory. The caller frees it.
func (v *VM) put(b []byte) (ptr uint32, err error) {
	r, err := v.alloc.Call(v.ctx, uint64(len(b)))
	if err != nil {
		return 0, err
	}
	ptr = uint32(r[0])
	if !v.mod.Memory().Write(ptr, b) {
		return 0, errors.New("glicol engine is out of memory")
	}
	return ptr, nil
}

// Update gives Glicol new code. Code it cannot play is refused with an
// *Error, and what was playing carries on.
func (v *VM) Update(code string) error {
	ptr, err := v.put([]byte(code))
	if err != nil {
		return err
	}
	defer v.free.Call(v.ctx, uint64(ptr), uint64(len(code)))
	r, err := v.update.Call(v.ctx, uint64(ptr), uint64(len(code)))
	if err != nil {
		return err
	}
	n := uint32(r[0])
	if n == 0 {
		return nil
	}
	p, err := v.errPtr.Call(v.ctx)
	if err != nil {
		return err
	}
	msg, ok := v.mod.Memory().Read(uint32(p[0]), n)
	if !ok {
		return errors.New("glicol refused the code and gave no reason")
	}
	parts := strings.SplitN(string(msg), "\t", 3)
	if len(parts) != 3 {
		return &Error{Text: string(msg)}
	}
	line, _ := strconv.Atoi(parts[0])
	col, _ := strconv.Atoi(parts[1])
	return &Error{Line: line, Col: col, Text: parts[2]}
}

// SetBPM changes the tempo from the next block.
func (v *VM) SetBPM(bpm float64) error {
	_, err := v.setBPM.Call(v.ctx, api.EncodeF32(float32(bpm)))
	return err
}

// AddSample makes a sample playable by name (`sp \name`). data is
// interleaved when channels is 2.
func (v *VM) AddSample(name string, data []float32, channels, sampleRate int) error {
	if len(data) == 0 || (channels != 1 && channels != 2) {
		return fmt.Errorf("sample %s: need one or two channels of sound", name)
	}
	np, err := v.put([]byte(name))
	if err != nil {
		return err
	}
	defer v.free.Call(v.ctx, uint64(np), uint64(len(name)))
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), 4*len(data)) // wasm is little-endian, as every target of ours is
	dp, err := v.put(raw)
	if err != nil {
		return err
	}
	defer v.free.Call(v.ctx, uint64(dp), uint64(len(raw)))
	r, err := v.addSample.Call(v.ctx, uint64(np), uint64(len(name)), uint64(dp), uint64(len(data)), uint64(channels), uint64(sampleRate))
	if err != nil {
		return err
	}
	if r[0] != 0 {
		return fmt.Errorf("glicol would not take the sample %s", name)
	}
	return nil
}

// next renders one block into v.held.
func (v *VM) next() error {
	r, err := v.process.Call(v.ctx)
	if err != nil {
		return err
	}
	raw, ok := v.mod.Memory().Read(uint32(r[0]), uint32(8*v.block))
	if !ok {
		return errors.New("glicol engine gave no sound")
	}
	if cap(v.held) < 2*v.block {
		v.held = make([]float32, 2*v.block)
	}
	v.held = v.held[:2*v.block]
	for i := range v.held {
		x := math.Float32frombits(uint32(raw[4*i]) | uint32(raw[4*i+1])<<8 | uint32(raw[4*i+2])<<16 | uint32(raw[4*i+3])<<24)
		// Glicol can give a sample that is not a number (a note far out of
		// range does it). That must never reach a mixer or a loudspeaker.
		if x != x || x > math.MaxFloat32 || x < -math.MaxFloat32 {
			x = 0
			v.notNumbers++
		}
		v.held[i] = x
	}
	return nil
}

// NotNumbers is how many samples so far Glicol gave that were not numbers
// (infinite, or NaN) and were played as silence.
func (v *VM) NotNumbers() int64 { return v.notNumbers }

// Read fills dst with interleaved stereo, as many frames as it holds.
// Glicol renders whole blocks; what dst does not take is kept for the next
// call.
func (v *VM) Read(dst []float32) error {
	for len(dst) > 0 {
		if len(v.held) == 0 {
			if err := v.next(); err != nil {
				return err
			}
		}
		n := copy(dst, v.held)
		dst, v.held = dst[n:], v.held[n:]
	}
	return nil
}

// Pending is how many frames of the last block Read has not taken yet: a
// change made now is heard that many frames from now.
func (v *VM) Pending() int { return len(v.held) / 2 }
