package live

import (
	"testing"

	"github.com/susynth/susynth-glicol/internal/engine"
)

func levels(s *Seq) map[string]float64 {
	out := map[string]float64{}
	for _, tr := range s.Eng.Snapshot().Tracks {
		out[tr.Name] = tr.Meter.RMS
	}
	return out
}

// A song plays its sections in turn, each with its own chains, and stops
// after the last; Alt+j goes to the next at the end of this one, Alt+} at
// the next bar, Alt+h holds.
func TestSong(t *testing.T) {
	code := "// bpm 120\n// section intro 1 bar: drums\n// section verse 1 bar: pad\n" +
		"drums: seq 60 60 60 60 >> bd 0.1 >> mul 0.6\npad: saw 110 >> lpf 800.0 1.0 >> mul 0.2"
	s := New(engine.New(), testCache)
	defer s.Close()
	<-s.Ready()
	s.Run(code, 1)
	play(s, 1.2)
	l := levels(s)
	if l["drums"] < 0.01 || l["pad"] > 0.005 {
		t.Fatalf("intro: %v", l)
	}
	if v := s.Song(); v.Current != "intro" || len(v.Sections) != 2 {
		t.Errorf("song %+v", v)
	}
	play(s, 1.8) // into the verse, at 2 s
	l = levels(s)
	if l["pad"] < 0.01 || l["drums"] > 0.02 {
		t.Fatalf("verse: %v", l)
	}
	if v := s.Song(); v.Current != "verse" {
		t.Errorf("song %+v", v)
	}
	play(s, 0.6) // a beat from its end: what comes next is known
	if v := s.Song(); v.Next != "the end" {
		t.Errorf("song %+v", v)
	}
	play(s, 0.6) // past its end at 4 s
	if s.Running() {
		t.Error("the song did not stop after its last section")
	}

	// held, it stays; Alt+} goes on at the next bar
	s.Run("// song repeat\n"+code, 2)
	play(s, 0.5)
	if err := s.HoldSection(); err != nil {
		t.Fatal(err)
	}
	play(s, 2.5) // past the intro's end
	if v := s.Song(); v.Current != "intro" || !v.Hold {
		t.Fatalf("held: %+v", v)
	}
	s.HoldSection()
	if err := s.GotoSection("verse", true); err != nil {
		t.Fatal(err)
	}
	play(s, 2.1)
	if v := s.Song(); v.Current != "verse" {
		t.Fatalf("Alt+} to the verse: %+v", v)
	}
	if err := s.GotoSection("bridge", false); err == nil {
		t.Error("a section that is not there")
	}
	play(s, 2)
	if v := s.Song(); v.Current != "intro" || !s.Running() {
		t.Errorf("song repeat goes round: %+v", v)
	}
}
