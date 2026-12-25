package glicol

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestSeqSteps(t *testing.T) {
	code := "// bpm 120\n" +
		"hat: speed 2.0 >> seq 60 _60 ~h~h _ >> hh 0.02 // the hats\n" +
		"~h: choose 60\n" +
		"bass: seq 36 _ 60_62 _\n" +
		"  >> sawsynth 0.01 0.2\n" +
		"lead: ~notes >> squsynth 0.01 0.1\n" +
		"~notes: seq 72 74\n" +
		"two: mix ~a ~b\n" +
		"~a: seq 60\n" +
		"~b: seq 62\n" +
		"pad: saw 220 >> mul 0.1\n"
	s := SeqSteps(code)
	hat := s["hat"]
	if hat.Speed != 2 || hat.Name != (Span{Line: 2, From: 0, To: 3, Text: "hat"}) {
		t.Fatalf("hat: %+v", hat)
	}
	want := []Step{
		{At: 0, Note: 60, Span: Span{Line: 2, From: 22, To: 24, Text: "60"}},
		{At: 0.25 + 0.125, Note: 60, Span: Span{Line: 2, From: 26, To: 28, Text: "60"}},
		{At: 0.5, Note: 0, Span: Span{Line: 2, From: 29, To: 31, Text: "~h"}},
		{At: 0.625, Note: 0, Span: Span{Line: 2, From: 31, To: 33, Text: "~h"}},
	}
	if len(hat.Steps) != len(want) {
		t.Fatalf("hat steps %+v", hat.Steps)
	}
	for i := range want {
		if hat.Steps[i] != want[i] {
			t.Errorf("hat step %d: %+v, want %+v", i, hat.Steps[i], want[i])
		}
	}
	bass := s["bass"]
	if len(bass.Steps) != 3 || bass.Steps[1].At != 0.5 || math.Abs(bass.Steps[2].At-(0.5+0.25*2/3.0)) > 1e-9 || bass.Steps[2].Span.Text != "62" {
		t.Errorf("bass: %+v", bass.Steps)
	}
	lead := s["lead"]
	if len(lead.Steps) != 2 || lead.Steps[1].Span != (Span{Line: 7, From: 15, To: 17, Text: "74"}) {
		t.Errorf("lead follows ~notes: %+v", lead.Steps)
	}
	if s["two"].Steps != nil || s["pad"].Steps != nil {
		t.Errorf("two seqs, or none, give no steps: %+v %+v", s["two"], s["pad"])
	}
	if _, ok := s["~h"]; ok {
		t.Error("a ~chain is not heard")
	}
	if st, ok := hat.Find(0.5+1e-5, 60, 1e-3); !ok || st.Span.Text != "~h" {
		t.Errorf("found %+v %v", st, ok)
	}
	if _, ok := bass.Find(0.25, 36, 1e-3); ok {
		t.Error("a rest is no step")
	}
	if _, ok := bass.Find(0.999995, 36, 1e-3); !ok {
		t.Error("just before the bar comes round is the first step")
	}
	if _, ok := bass.Find(0.5, 40, 1e-3); ok {
		t.Error("a step that names another note is not it")
	}
}

// The seqs of a set are taken apart once and kept with it: what is asked
// at one tempo, or with a swing, leaves them as they are written, and a
// column is counted in characters after letters that are longer than one
// byte.
func TestTheStepsKeptAreNotChanged(t *testing.T) {
	const code = "// a swing 66\n// a humanise 20\n// a vel 100 50\na: seq 60 62 64 _65 >> sawsynth 0.01 0.1\nb: seq é 60 ~h_62 é61 >> bd 0.1\n~h: choose 60"
	s := read(code)
	first, kept := s.steps(0), fmt.Sprint(s.seqs())
	for _, bpm := range []float64{120, 90, 240} {
		if a := s.steps(bpm)["a"].Steps; len(a) != 4 || a[1].At == 0.25 {
			t.Errorf("at %v: not swung: %+v", bpm, a)
		}
	}
	if now := s.steps(0); !reflect.DeepEqual(first, now) || kept != fmt.Sprint(s.seqs()) {
		t.Errorf("the steps have changed:\n%+v\n%+v", first, now)
	}
	if fresh := read(code).steps(0); !reflect.DeepEqual(first, fresh) {
		t.Errorf("a set read anew has other steps:\n%+v\n%+v", first, fresh)
	}
	line := s.Lines[4]
	for _, st := range first["b"].Steps {
		if got := string([]rune(line)[st.Span.From:st.Span.To]); got != st.Span.Text {
			t.Errorf("a step written %q is said to be at %q", st.Span.Text, got)
		}
	}
	if len(first["b"].Steps) == 0 {
		t.Error("b has no steps: nothing was tried")
	}
}
