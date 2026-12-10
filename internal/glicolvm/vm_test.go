package glicolvm

import (
	"context"
	"errors"
	"math"
	"testing"
)

func start(t *testing.T) *VM {
	t.Helper()
	v, err := New(context.Background(), Options{SampleRate: 48000, BPM: 120, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.Close() })
	return v
}

func peak(s []float32) (p float64) {
	for _, x := range s {
		p = math.Max(p, math.Abs(float64(x)))
	}
	return p
}

func TestSine(t *testing.T) {
	v := start(t)
	if err := v.Update("o: sin 440 >> mul 0.5"); err != nil {
		t.Fatal(err)
	}
	// A length that is not a whole number of blocks, read in two parts.
	out := make([]float32, 2*48000)
	if err := v.Read(out[:2*1000]); err != nil {
		t.Fatal(err)
	}
	if err := v.Read(out[2*1000:]); err != nil {
		t.Fatal(err)
	}
	if p := peak(out); math.Abs(p-0.5) > 0.01 {
		t.Fatalf("peak %v, want 0.5", p)
	}
	ups := 0
	for i := 2; i < len(out); i += 2 {
		if out[i-2] < 0 && out[i] >= 0 {
			ups++
		}
	}
	if ups < 439 || ups > 441 {
		t.Fatalf("%d cycles in a second, want 440", ups)
	}
	for i := 0; i < len(out); i += 2 {
		if out[i] != out[i+1] {
			t.Fatalf("left and right differ at frame %d", i/2)
		}
	}
}

func TestSeqPlaysEveryStep(t *testing.T) {
	v := start(t)
	if err := v.Update("o: seq 60 72 60 67"); err != nil {
		t.Fatal(err)
	}
	out := make([]float32, 2*96000) // one bar at 120 BPM
	if err := v.Read(out); err != nil {
		t.Fatal(err)
	}
	var hits []int
	for i := 0; i < len(out); i += 2 {
		if out[i] != 0 {
			hits = append(hits, i/2)
		}
	}
	if len(hits) != 4 {
		t.Fatalf("triggers at %v, want four", hits)
	}
	for k, at := range hits {
		if d := at - k*24000; d < -1 || d > 1 {
			t.Fatalf("step %d at frame %d, want %d", k, at, k*24000)
		}
	}
}

func TestBadCodeIsRefusedAndTheMusicCarriesOn(t *testing.T) {
	v := start(t)
	if err := v.Update("o: sin 220 >> mul 0.25"); err != nil {
		t.Fatal(err)
	}
	out := make([]float32, 2*4800)
	v.Read(out)
	err := v.Update("o: sin 220 >> mul 0.25\nb: sin 110 >> nosuchnode 3")
	var ge *Error
	if !errors.As(err, &ge) || ge.Line != 2 || ge.Col < 2 || ge.Text == "" {
		t.Fatalf("got %#v", err)
	}
	if err := v.Read(out); err != nil {
		t.Fatal(err)
	}
	if p := peak(out); math.Abs(p-0.25) > 0.01 {
		t.Fatalf("peak %v after a refused change, want 0.25", p)
	}
}

func TestSamples(t *testing.T) {
	v := start(t)
	err := v.Update(`o: seq 60 >> sp \click`)
	var ge *Error
	if !errors.As(err, &ge) || ge.Line != 0 {
		t.Fatalf("a missing sample: got %#v", err)
	}
	click := make([]float32, 64)
	for i := range click {
		click[i] = 0.5
	}
	if err := v.AddSample("click", click, 1, 48000); err != nil {
		t.Fatal(err)
	}
	if err := v.Update(`o: seq 60 >> sp \click`); err != nil {
		t.Fatal(err)
	}
	out := make([]float32, 2*512)
	v.Read(out)
	if peak(out) < 0.1 {
		t.Fatalf("the sample made no sound: peak %v", peak(out))
	}
}

func TestTempo(t *testing.T) {
	v := start(t)
	if err := v.SetBPM(240); err != nil {
		t.Fatal(err)
	}
	if err := v.Update("o: seq 60 60"); err != nil {
		t.Fatal(err)
	}
	out := make([]float32, 2*48000) // one bar at 240 BPM
	v.Read(out)
	var hits []int
	for i := 0; i < len(out); i += 2 {
		if out[i] != 0 {
			hits = append(hits, i/2)
		}
	}
	if len(hits) != 2 || hits[1] < 23999 || hits[1] > 24001 {
		t.Fatalf("triggers at %v, want 0 and 24000", hits)
	}
}

func TestSameSeedSameSound(t *testing.T) {
	render := func() []float32 {
		v := start(t)
		if err := v.Update("o: noiz 42 >> mul 0.1"); err != nil {
			t.Fatal(err)
		}
		out := make([]float32, 2*2048)
		v.Read(out)
		return out
	}
	a, b := render(), render()
	if peak(a) == 0 {
		t.Fatal("no noise")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("differs at %d", i)
		}
	}
}

func TestNotANumberIsSilence(t *testing.T) {
	v := start(t)
	// Note 6060 is far beyond hearing; Glicol's hi-hat answers with
	// infinities.
	if err := v.Update("o: seq 6060 >> hh 0.03"); err != nil {
		t.Fatal(err)
	}
	out := make([]float32, 2*4800)
	if err := v.Read(out); err != nil {
		t.Fatal(err)
	}
	for i, x := range out {
		if x != x || math.IsInf(float64(x), 0) {
			t.Fatalf("sample %d is %v", i, x)
		}
	}
	if v.NotNumbers() == 0 {
		t.Skip("this Glicol gave numbers for note 6060")
	}
}
