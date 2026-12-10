package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/susynth/susynth-glicol/internal/engine"
	"github.com/susynth/susynth-glicol/internal/glicolvm"
	"github.com/susynth/susynth-glicol/internal/paths"
)

// renderGlicol renders a Glicol file to a WAV file: Glicol's own sound,
// straight from its engine, with nothing of the mixer in the way. Louder
// than full scale is clipped.
func renderGlicol(in, out string, secs, bpm float64, seed uint) int {
	src, err := os.ReadFile(paths.Expand(in))
	if err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol:", err)
		return 1
	}
	if out == "" {
		out = in[:len(in)-len(filepath.Ext(in))] + ".wav"
	}
	ctx := context.Background()
	vm, err := glicolvm.New(ctx, glicolvm.Options{SampleRate: engine.SampleRate, BPM: bpm, Seed: uint32(seed), CacheDir: glicolCache()})
	if err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol: starting Glicol:", err)
		return 1
	}
	defer vm.Close()
	if err := vm.Update(string(src)); err != nil {
		var ge *glicolvm.Error
		if errors.As(err, &ge) && ge.Line > 0 {
			fmt.Fprintf(os.Stderr, "%s:%d:%d: %s\n", in, ge.Line, ge.Col, ge.Text)
		} else {
			fmt.Fprintf(os.Stderr, "%s: %v\n", in, err)
		}
		return 1
	}
	w, err := engine.NewWavWriter(paths.Expand(out), engine.SampleRate)
	if err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol:", err)
		return 1
	}
	block := make([]float32, 2*engine.SampleRate/100)
	for left := int(secs * engine.SampleRate); left > 0 && err == nil; {
		n := min(left, len(block)/2)
		if err = vm.Read(block[:2*n]); err == nil {
			err = w.Write(block[:2*n])
		}
		left -= n
	}
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "susynth-glicol:", err)
		return 1
	}
	fmt.Printf("wrote %s (%.1fs, %.0f bpm)\n", out, float64(w.Frames())/engine.SampleRate, bpm)
	return 0
}

// glicolCache is where the compiled engine is kept between runs ("" when
// there is nowhere: it is then compiled each time, which takes a second).
func glicolCache() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "susynth-glicol", "glicol")
}
