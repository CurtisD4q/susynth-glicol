package ui

import (
	"testing"

	"github.com/susynth/susynth-glicol/internal/engine"
	"github.com/susynth/susynth-glicol/internal/live"
)

// Every example on the Sounds page is Glicol that plays, and makes sound.
func TestEverySoundsExamplePlays(t *testing.T) {
	if testing.Short() {
		t.Skip("starts Glicol for each example")
	}
	cache := t.TempDir()
	for _, n := range glicolNodes {
		var peak float32
		notes, err := live.Render(engine.New(), cache, n.example, 2, func(b []float32) error {
			for _, x := range b {
				peak = max(peak, x, -x)
			}
			return nil
		})
		if err != nil {
			t.Errorf("%s: %v", n.name, err)
			continue
		}
		for _, note := range notes {
			if note.Kind == "err" || note.Warn {
				t.Errorf("%s: %s\n%s", n.name, note.Text, n.example)
			}
		}
		if peak < 0.01 {
			t.Errorf("%s makes no sound (peak %v):\n%s", n.name, peak, n.example)
		}
	}
}
