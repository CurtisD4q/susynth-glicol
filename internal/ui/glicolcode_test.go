package ui

import "testing"

// Each part of a Glicol line takes its own colour.
func TestGlicolColouring(t *testing.T) {
	a := testApp()
	th := a.th
	line := []rune(`bass: seq 36 _ ~a >> sp \kick >> mul 0.3 // low`)
	f := newFrame(len(line)+2, 1, th.Base)
	a.drawCode(f, 0, 0, line, 0, len(line), th.Base)
	at := func(word string) style {
		for i := range line {
			if string(line[i:min(i+len([]rune(word)), len(line))]) == word {
				return f.cells[i].s
			}
		}
		t.Fatalf("no %q", word)
		return style{}
	}
	for _, c := range []struct {
		word string
		want style
	}{
		{"bass", th.Label.over(th.Base)},
		{"seq", th.Call.over(th.Base)},
		{"36", th.Number.over(th.Base)},
		{"_ ", th.Comment.over(th.Base)},
		{"~a", th.Symbol.over(th.Base)},
		{">>", th.Keyword.over(th.Base)},
		{`\kick`, th.String.over(th.Base)},
		{"0.3", th.Number.over(th.Base)},
		{"// low", th.Comment.over(th.Base)},
	} {
		if got := at(c.word); got != c.want {
			t.Errorf("%q: %+v, want %+v", c.word, got, c.want)
		}
	}
}
