package engine

import (
	"math"
	"testing"
)

// toneFeed plays one chain: a steady value, so levels are easy to read.
type toneFeed struct {
	names []string
	level float32
	bufs  [][]float32
}

func (f *toneFeed) Chains(_ int64, n int) ([]string, [][]float32) {
	f.bufs = f.bufs[:0]
	for range f.names {
		b := make([]float32, 2*n)
		for i := range b {
			b[i] = f.level
		}
		f.bufs = append(f.bufs, b)
	}
	return f.names, f.bufs
}

func last(s []float32) float64 { return float64(s[len(s)-1]) }

func TestChainsReachTheMixAtGlicolsLevel(t *testing.T) {
	e := New()
	f := &toneFeed{names: []string{"lead"}, level: 0.25}
	e.SetChains(f)
	e.Play()
	var out []float32
	for i := 0; i < 20; i++ { // past the limiter's look-ahead
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.25) > 0.002 {
		t.Fatalf("a chain at 0.25 leaves the master at %v", got)
	}
	v := e.Snapshot()
	if len(v.Tracks) != 1 || v.Tracks[0].Name != "lead" {
		t.Fatalf("tracks: %+v", v.Tracks)
	}
	id := v.Tracks[0].ID

	// Muting the track silences the chain; the gain glides, so give it time.
	e.ToggleMute(id)
	for i := 0; i < 20; i++ {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got) > 1e-4 {
		t.Fatalf("a muted chain still sounds: %v", got)
	}
	e.ToggleMute(id)

	// A second chain is a second track, and the two add up.
	f.names = []string{"lead", "bass"}
	for i := 0; i < 20; i++ {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.5) > 0.004 {
		t.Fatalf("two chains at 0.25 leave the master at %v", got)
	}
	if v := e.Snapshot(); len(v.Tracks) != 2 {
		t.Fatalf("tracks: %+v", v.Tracks)
	}

	// A chain that is gone ends its track, once a bar has passed.
	f.names = []string{"bass"}
	for i := 0; i < 1000; i++ {
		e.Render(480)
	}
	if v := e.Snapshot(); len(v.Tracks) != 1 || v.Tracks[0].Name != "bass" {
		t.Fatalf("tracks after lead ended: %+v", v.Tracks)
	}
}
