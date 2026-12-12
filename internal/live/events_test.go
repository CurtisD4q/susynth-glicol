package live

import (
	"strings"
	"testing"

	"github.com/susynth/susynth-glicol/internal/engine"
)

// Events tells what a set does: its chains, each note and where it lights,
// a section starting, a change run halfway and what the log says.
func TestEvents(t *testing.T) {
	code := "// bpm 120\n// section a 1 bar: kick\nkick: seq 60 _ 60 _ >> bd 0.1\nhat: seq 60 60 60 60 >> hh 0.02"
	then := code + "\n// bus space revrb"
	lines, err := Events(engine.New(), testCache, code, 2, then)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(lines, "\n")
	for _, want := range []string{"0 ran lines 1-4", "chains kick hat", "section a", "note kick 60.00 bd lights 3:10-12 60",
		"ran lines 1-5", "log line 5: bus space: there is no effect called revrb (did you mean reverb?)"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in\n%s", want, all)
		}
	}
}
