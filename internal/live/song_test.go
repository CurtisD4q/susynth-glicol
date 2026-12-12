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

// A render plays a song's sections too.
func TestRenderPlaysTheSong(t *testing.T) {
	code := "// bpm 240\n// section a 1 bar: tone\n// section b 1 bar: other\n" +
		"tone: sin 440 >> mul 0.3\nother: sin 660 >> mul 0.3"
	var out []float32
	if _, err := Render(engine.New(), testCache, code, 2.5, func(b []float32) error { out = append(out, b...); return nil }); err != nil {
		t.Fatal(err)
	}
	// a bar is a second: a tone for one, the other for one, then silence
	peak := func(from, to float64) (p float32) {
		for _, x := range out[int(from*engine.SampleRate)*2 : int(to*engine.SampleRate)*2] {
			p = max(p, x, -x)
		}
		return p
	}
	if peak(0.2, 0.8) < 0.05 || peak(1.2, 1.8) < 0.05 || peak(2.2, 2.5) > 0.01 {
		t.Errorf("peaks %v %v %v", peak(0.2, 0.8), peak(1.2, 1.8), peak(2.2, 2.5))
	}
}

// A song added while a set plays is not said to be in its first section
// until that section is heard.
func TestSongStartsWhenHeard(t *testing.T) {
	s := New(engine.New(), testCache)
	defer s.Close()
	<-s.Ready()
	s.SetChangeOn(OnBar)
	s.Run("// bpm 120\no: sin 440 >> mul 0.1", 1)
	play(s, 1.0) // half a bar in
	s.Run("// bpm 120\n// section a 1 bar: o\no: sin 440 >> mul 0.1", 2)
	play(s, 0.6) // the song waits for the bar at 2 s
	if v := s.Song(); v.Current != "" {
		t.Errorf("before its bar: %+v", v)
	}
	play(s, 0.6)
	if v := s.Song(); v.Current != "a" {
		t.Errorf("after its bar: %+v", v)
	}
}
