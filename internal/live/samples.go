package live

import (
	"fmt"

	"github.com/susynth/susynth-glicol/internal/engine"
	"github.com/susynth/susynth-glicol/internal/glicol"
	"github.com/susynth/susynth-glicol/internal/glicolvm"
	"github.com/susynth/susynth-glicol/internal/synth"
)

// sample is a sound for Glicol's sp, ready to hand to an engine.
type sample struct {
	name        string
	left, right []float32
	rate        int
}

// samplesFor finds every sample the code names (sp \name). A name with no
// sound is the note for the person, on the line it is first used.
func (s *Seq) samplesFor(code string) ([]sample, *Note) { return findSamples(code) }

// AddSamples gives a Glicol engine of its own every sample the code names,
// as a Seq gives the one it plays: for a raw render, or a bench.
func AddSamples(vm *glicolvm.VM, code string) error {
	samples, missing := findSamples(code)
	if missing != nil {
		return fmt.Errorf("line %d: %s", missing.Line, missing.Text)
	}
	for _, sm := range samples {
		if err := vm.AddSample(sm.name, sm.left, sm.right, sm.rate); err != nil {
			return err
		}
	}
	return nil
}

func findSamples(code string) ([]sample, *Note) {
	var out []sample
	for _, use := range glicol.Samples(code) {
		sm, err := synth.GlicolSample(use.Name)
		if err != nil {
			return nil, &Note{Kind: "err", Line: use.Line, Text: err.Error()}
		}
		if sm == nil || len(sm.Data) == 0 {
			return nil, &Note{Kind: "err", Line: use.Line, Text: fmt.Sprintf(
				"there is no sample called \\%s: the Sounds page lists Sonic Pi's samples, and a bank in your samples folder is \\bank, or \\bank_2 for its third file", use.Name)}
		}
		rate := sm.Rate
		if rate <= 0 {
			rate = engine.SampleRate
		}
		out = append(out, sample{name: use.Name, left: sm.Data, right: sm.Right, rate: rate})
	}
	return out, nil
}
