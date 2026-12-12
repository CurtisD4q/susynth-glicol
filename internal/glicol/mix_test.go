package glicol

import "testing"

func TestMixOut(t *testing.T) {
	code := "// bpm 100\n// lead plays Surge XT\nlead: seq 60 >> sawsynth 0.01 0.2 >> mul ~amp // ~amp is the level\n~amp: sig 0.3\nin: ~input >> mul ~amp\n// move 1 level lead 0.5\n  >> lpf 800.0 1.0"
	want := "// lead plays " + "Surge XT"
	got := MixOut(code, "")
	exp := want[:3] + OldPrefix + "lead plays Surge XT\n" +
		OldPrefix + "lead: seq 60 >> sawsynth 0.01 0.2 >> mul ~" + OldPrefix + "amp // ~amp is the level\n" +
		"~" + OldPrefix + "amp: sig 0.3\n" +
		OldPrefix + "in: ~input >> mul ~" + OldPrefix + "amp\n" +
		"  >> lpf 800.0 1.0"
	if got != exp {
		t.Errorf("got:\n%s\nwant:\n%s", got, exp)
	}
	if h := Heard(got + "\n" + code); len(h) != 4 {
		t.Errorf("the old set's chains and the new one's are apart: %v", h)
	}
}

// A seq names a chain of one letter, so the old set's ~m becomes a letter
// that neither set uses, and the two sets still play together.
func TestMixOutKeepsSeqLetters(t *testing.T) {
	old := "melody: seq ~m _ ~m ~b >> squsynth 0.01 0.1\n~m: choose 76 79\n~b: choose 60\n~cut: sin 0.2\nbass: saw 40 >> lpf ~cut 1.0"
	beside := "hat: seq ~a ~h >> hh 0.02\n~a: choose 60\n~h: choose 60"
	got := MixOut(old, beside)
	want := OldPrefix + "melody: seq ~c _ ~c ~d >> squsynth 0.01 0.1\n~c: choose 76 79\n~d: choose 60\n~" + OldPrefix + "cut: sin 0.2\n" + OldPrefix + "bass: saw 40 >> lpf ~" + OldPrefix + "cut 1.0"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
