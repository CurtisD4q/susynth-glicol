package live

import (
	"testing"

	"github.com/susynth/susynth-glicol/internal/engine"
)

// Collect gives every note a set's seqs play, on the engine's clock, and
// the chains in the order the code has them.
func TestCollect(t *testing.T) {
	code := "// bpm 120\nlead: seq 60 _ 64 _ >> sawsynth 0.01 0.1 >> mul 0.3\nkick: seq 60 60 60 60 >> bd 0.2"
	played, order, notes, err := Collect(engine.New(), t.TempDir(), code, 4)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		if n.Kind == "err" {
			t.Fatalf("refused: %+v", n)
		}
	}
	if len(order) != 2 || order[0] != "lead" || order[1] != "kick" {
		t.Errorf("order %v", order)
	}
	var lead, kick []int64
	for _, p := range played {
		if p.At >= 4*engine.SampleRate {
			continue // the render may run on to the end of a block
		}
		switch p.Chain {
		case "lead":
			lead = append(lead, p.At)
		case "kick":
			kick = append(kick, p.At)
		}
	}
	// two bars of 2 s: the lead twice a bar, the kick four times
	if len(lead) != 4 || len(kick) != 8 {
		t.Fatalf("lead %v, kick %v", lead, kick)
	}
	if lead[1]-lead[0] != engine.SampleRate || kick[1]-kick[0] != engine.SampleRate/2 {
		t.Errorf("the notes are not a beat apart: lead %v, kick %v", lead, kick)
	}
}
