package glicol

import "testing"

func TestExplain(t *testing.T) {
	for _, c := range []struct {
		msg, line string
		col       int
		want      string
	}{
		{"expected [EOI, reference]", "b: sin 220 >> wat 3", 15,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “wat”. There is no node called wat"},
		{"expected [node]", "o: sin 440 >> lfp 300.0 1.0", 15,
			"Glicol expected a node (such as sin, seq or mul), and found “lfp”. There is no node called lfp; did you mean lpf?"},
		{"expected [node]", "o: sin 440 >> plat 0.2", 15,
			"Glicol expected a node (such as sin, seq or mul), and found “plat”. There is no node called plat; did you mean plate?"},
		{"expected [line]", "# drums", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “#”. Comments in Glicol start with //"},
		{"expected [line]", "live_loop :drums do", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “live_loop”. That is Sonic Pi; a Glicol chain is a name, a colon and nodes joined by >>"},
		{"expected [EOI]", "o: sin 440 ", 12, "Glicol expected the end of the line"},
		{"expected [EOI, reference]", "o: sin 440 >> lfp 300.0 1.0", 19,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “300.0”. There is no node called lfp; did you mean lpf?"},
		{"expected [EOI, reference]", "o: sin 440 >> mul ~lfo 2", 24,
			"Glicol expected a chain's name (such as ~lfo) or the end of the line, and found “2”"},
		{"expected [block]", "# drums", 1,
			"Glicol expected a chain's name and a colon (such as o:), and found “#”. Comments in Glicol start with //"},
		{"there is no chain called ~lfo", "", 0, "there is no chain called ~lfo"},
	} {
		if got := Explain(c.msg, c.line, c.col); got != c.want {
			t.Errorf("Explain(%q, %q, %d)\n got %s\nwant %s", c.msg, c.line, c.col, got, c.want)
		}
	}
}
