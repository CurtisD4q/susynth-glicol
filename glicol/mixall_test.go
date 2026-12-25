package glicol

import (
	"strings"
	"testing"
)

// ~t.. is every chain whose name begins ~t (mix ~t..): as a set goes out
// it is those of that set under their new names, and none of the new set's.
func TestMixOutKeepsEveryChainNamedAlike(t *testing.T) {
	const o = OldPrefix
	for _, c := range []struct{ name, old, beside, want string }{
		{"several", "~t1: sin 440\n~t2: sin 330\n~d1: sin 550\nout: mix ~t.. ~d.. >> mul 0.3", "",
			"~" + o + "t1: sin 440\n~" + o + "t2: sin 330\n~" + o + "d1: sin 550\n" + o + "out: mix ~" + o + "t.. ~" + o + "d.. >> mul 0.3"},
		{"one of a letter among them", "~t: sin 440\n~t2: sin 330\nout: mix ~t..", "~a: sin 1",
			"~b: sin 440\n~" + o + "t2: sin 330\n" + o + "out: mix ~" + o + "t.. ~b"},
		{"only one of a letter", "~t: sin 440\nout: mix ~t.. >> mul 0.1", "",
			"~a: sin 440\n" + o + "out: mix ~a >> mul 0.1"},
		{"one that names none", "~t1: sin 440\nout: mix ~x..", "",
			"~" + o + "t1: sin 440\n" + o + "out: mix ~x.."},
	} {
		if got := MixOut(c.old, c.beside); got != c.want {
			t.Errorf("%s:\n%s\nwant:\n%s", c.name, got, c.want)
		}
	}
	// the new set's own ~a.. and ~m.. take none of the old set's
	old := "~t: sin 440\n~lead: sin 330\nout: mix ~t ~lead"
	for _, beside := range []string{"~a1: sin 1\nnew: mix ~a..", "~m1: sin 1\nnew: mix ~m..", "~mix1: sin 1\nnew: mix ~mix..", "~a1: sin 1\n~m1: sin 1\nnew: mix ~a.. ~m.."} {
		s := Parse(beside + "\n\n" + MixOut(old, beside))
		for _, use := range s.Uses("new") {
			if !strings.Contains(beside, use+":") {
				t.Errorf("beside %q, the new set's chain takes %s of the old one's:\n%s", beside, use, s.Code)
			}
		}
		if n := len(s.Uses(OldPrefix + "out")); n != 2 {
			t.Errorf("the old set's own chain takes %d chains, not 2:\n%s", n, s.Code)
		}
		for _, c := range s.Chains[len(Parse(beside).Chains):] {
			if len(strings.TrimPrefix(c.Name, "~")) > 1 && !isOld(c.Name) {
				t.Errorf("%s is not known to be of a set going out", c.Name)
			}
		}
	}
}

// The key of the new set's section moves none of the old set's notes, those
// its seqs pick from a ~letter among them.
func TestTheNewSetsKeyLeavesTheOldSetsLetters(t *testing.T) {
	joined := WithOld("new: seq 60 ~a >> sawsynth 0.1 0.1\n~a: choose 62", "lead: seq ~a 64 >> sawsynth 0.1 0.1\n~a: choose 50 52", 120)
	got, why := Keyed(joined, 3)
	want := "new: seq 63 ~a >> sawsynth 0.1 0.1\n~a: choose 65\n\nmixedout_lead: seq ~b 64 >> sawsynth 0.1 0.1\n~b: choose 50 52"
	if got != want || why != "" {
		t.Errorf("got:\n%s\nwant:\n%s\n%s", got, want, why)
	}
}
