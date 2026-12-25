package glicol

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const fourChains = "bass: seq 36 >> sawsynth 0.1 0.1\nkick: seq 60 >> bd 0.1\nsnare: seq 60 >> sn 0.1\nhat: seq 60 >> hh 0.1\n"

// Limits for sections.
func TestLimitsForSections(t *testing.T) {
	long := "// pattern long: " + strings.Repeat("60 ", 3000) + "\n"
	follows := "// chords C F\n// bass follows chords\n"
	for _, c := range []struct {
		head, line string
		held       bool // more than is worked out
	}{
		{fourChains, "// section s%d 1 bar: all\n// s%[1]d drummer rock\n", false},
		{fourChains, "// section s%d 1 bar: all\n// pattern p%[1]d: 60\n// bass in s%[1]d: p%[1]d\n", true},
		{fourChains + long, "// section s%d 1 bar: all\n// bass in s%[1]d: long\n", true},
		{fourChains + long, "// section s%d 64 bars: all\n// bass in s%[1]d: long, from bar 2\n", true},
		{fourChains + long + "// bass in all: long\n", "// pattern long vel 100\n// pattern long len %d\n", true},
		{fourChains + follows + "// section a 1 bar: all\n", "// pattern p: 60\n// pattern p vel 100\n// pattern p len 1\n// bass in a: p\n", false},
		{fourChains + follows, "// bass slide 0.1 bars 1 to 64\n", true},
		{fourChains, "kick_%d: seq 60 >> bd 0.1\n// section s%[1]d 1 bar: all\n// s%[1]d drummer rock\n", true},
	} {
		var b strings.Builder
		b.WriteString(c.head)
		for i := 0; b.Len() < 45<<10; i++ {
			if line := c.line; strings.Contains(line, "%") {
				fmt.Fprintf(&b, line, i+1)
			} else {
				b.WriteString(line)
			}
		}
		var was, now runtime.MemStats
		runtime.ReadMemStats(&was)
		s := read(b.String())
		runtime.ReadMemStats(&now)
		if mb := (now.TotalAlloc - was.TotalAlloc) >> 20; mb > 500 {
			t.Errorf("%q: reading it took %d MB", c.line, mb)
		}
		said := len(s.Mistakes) == 1 && s.Mistakes[0].Text == tooMuch
		if said != c.held || !said && len(s.Mistakes) > 0 {
			t.Errorf("%q: it says %.200v", c.line, s.Mistakes)
		}
		if got := ScoreFor(b.String(), s.sectionNames()[0], 120, 0, nil, 0).Code; (got == b.String()) != c.held {
			t.Errorf("%q: held %v, and its chains shaped: %v", c.line, c.held, got != b.String())
		}
	}
}

// A song longer than any there is is under them.
func TestALongSongIsUnderTheLimits(t *testing.T) {
	var b strings.Builder
	b.WriteString("// drummer rock, fill every 4\n")
	for i := range 32 {
		fmt.Fprintf(&b, "p%d: seq 60 _ 63 67 >> sawsynth 0.1 0.1\n// p%[1]d follows chords\n", i)
	}
	for i := range 128 {
		fmt.Fprintf(&b, "// section s%d 8 bars: all\n// s%[1]d chords Gm Eb Cm D\n// p%[2]d in s%[1]d: 60 63 67 _, up 12\n", i, i%32)
	}
	if s := read(b.String()); slicesHas(s.Mistakes, tooMuch) || len(s.ShapedChains()) != 32 {
		t.Errorf("%d chains shaped, and it says %.300v", len(s.ShapedChains()), s.Mistakes)
	}
}

func slicesHas(all []Mistake, text string) bool {
	for _, m := range all {
		if m.Text == text {
			return true
		}
	}
	return false
}

// The lines that hold in a section shape a chain as all the set's lines do.
func TestTheLinesOfASectionShapeAsAllDo(t *testing.T) {
	code := fourChains + `keys: seq 60 _ 64 67 >> sawsynth 0.1 0.1
// section a 2 bars: all
// section b 4 bars: all
// section a 1 bar: all
// section c 8 bars: all
// a key +2
// chords C F
// b chords Gm7 | Dm
// keys follows chords
// keys arp up 16ths
// bass follows roots
// pattern hook: 60 62 _ 65
// pattern hook vel 100 50
// pattern hook: 48 _ 50
// keys in b c: hook, up 12
// keys in all: 60 61
// keys in c: hook, double speed, from bar 3
// drummer rock, fill every 2
// b drummer techno
// bass slide 0.1
// bass slide 0.3 notes 1 in b
// keys strum 30ms down
// bass in zzz: hook
// keys chords [
`
	s := Parse(code)
	for _, sec := range append(s.sectionNames(), "", "zzz", "none") {
		for _, name := range []string{"bass", "kick", "snare", "hat", "keys"} {
			w, err := s.part(name)
			if err != nil {
				t.Fatal(err)
			}
			all, whyAll := s.Score.Play(name, w.part, sec, 120)
			few := s.Score
			few.Rules = s.holding(sec)
			got, why := few.Play(name, w.part, sec, 120)
			if !reflect.DeepEqual(got, all) || fmt.Sprint(why) != fmt.Sprint(whyAll) {
				t.Errorf("%s in %q: %v %v\nwant %v %v", name, sec, got, why, all, whyAll)
			}
		}
	}
	if n := len(s.holding("a")); n >= len(s.Score.Rules) {
		t.Errorf("%d lines hold in a, of %d: none is left out, and nothing is tried", n, len(s.Score.Rules))
	}
}
