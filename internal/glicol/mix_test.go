package glicol

import "testing"

func TestMixOut(t *testing.T) {
	code := "// bpm 100\n// lead plays Surge XT\nlead: seq 60 >> sawsynth 0.01 0.2 >> mul ~amp // ~amp is the level\n~amp: sig 0.3\nin: ~input >> mul ~amp\n// move 1 level lead 0.5\n  >> lpf 800.0 1.0"
	want := "// lead plays " + "Surge XT"
	got := MixOut(code)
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
