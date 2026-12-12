package glicol

import (
	"reflect"
	"strings"
	"testing"
)

func TestMixingComments(t *testing.T) {
	code := "// bpm 120\n" +
		"// bus space reverb room 0.8 mix 1\n" +
		"// bus hall through Dragonfly Hall Reverb\n" +
		"// bus duckbus compressor sidechain kick threshold 0.05\n" +
		"// keys sends 0.3 to space\n" +
		"// keys sends .5 to hall\n" +
		"// keys through echo phase 0.25 mix 0.3\n" +
		"// pad ducks under kick 0.6\n" +
		"// pad ducks under kick release 0.5\n" +
		"// pad through compressor sidechain kick threshold 0.05\n" +
		"// pad through Sidechain Compressor Stereo sidechain kick\n" +
		"kick: seq 60 >> bd 0.1\nkeys: saw 220 >> mul 0.1\npad: saw 110 >> mul 0.1"
	if b := Buses(code); !reflect.DeepEqual(b, []Bus{
		{Name: "space", FX: "reverb", Opts: map[string]float64{"room": 0.8, "mix": 1}, Line: 2},
		{Name: "hall", Plugin: "Dragonfly Hall Reverb", Line: 3},
		{Name: "duckbus", FX: "compressor", Opts: map[string]float64{"threshold": 0.05}, Key: "kick", Line: 4},
	}) {
		t.Errorf("buses %+v", b)
	}
	if s := Sends(code); !reflect.DeepEqual(s, []Send{{"keys", "space", 0.3, 5}, {"keys", "hall", 0.5, 6}}) {
		t.Errorf("sends %+v", s)
	}
	if d := Ducks(code); !reflect.DeepEqual(d, []Duck{{"pad", "kick", 0.6, 0.25, 8}, {"pad", "kick", 0.7, 0.5, 9}}) {
		t.Errorf("ducks %+v", d)
	}
	p := Plugs(code)
	if len(p) != 3 {
		t.Fatalf("plugs %+v", p)
	}
	if !reflect.DeepEqual(p[0], PlugUse{Chain: "keys", Effect: true, Builtin: true, Name: "echo", Opts: map[string]float64{"phase": 0.25, "mix": 0.3}, Line: 7}) {
		t.Errorf("echo %+v", p[0])
	}
	if !reflect.DeepEqual(p[1], PlugUse{Chain: "pad", Effect: true, Builtin: true, Name: "compressor", Opts: map[string]float64{"threshold": 0.05}, Key: "kick", Line: 10}) {
		t.Errorf("compressor %+v", p[1])
	}
	if !reflect.DeepEqual(p[2], PlugUse{Chain: "pad", Effect: true, Name: "Sidechain Compressor Stereo", Key: "kick", Line: 11}) {
		t.Errorf("plug-in %+v", p[2])
	}
	if m := Mistakes(code); len(m) != 0 {
		t.Errorf("mistakes in good code: %+v", m)
	}
	bad := "// bus kick reverb\n// bus room revrb\n// bus wet reverb room\n// keys sends 0.3 to nowhere\n// ghost sends 0.3 to wet\n" +
		"// pad ducks under nobody\n// pad through echo phase\n// pad through compressor sidechain nobody\n" +
		"kick: seq 60 >> bd 0.1\nkeys: saw 220 >> mul 0.1\npad: saw 110 >> mul 0.1"
	var got []string
	for _, m := range Mistakes(bad) {
		got = append(got, m.Text)
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{"a chain has that name", "no effect called revrb (did you mean reverb?)", "room needs a number",
		"no bus is called that", "no chain called ghost", "no chain is called that", "phase needs a number", "no chain called nobody to listen to"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in\n%s", want, all)
		}
	}
}

func TestSong(t *testing.T) {
	code := "// section intro 4 bars: drums pad\n// section verse 1 bar: drums, bass\n// section chorus 8 bars: all\n// song repeat\n" +
		"drums: seq 60 >> bd 0.1\npad: saw 110\nbass: saw 55"
	s := SongOf(code)
	if !s.Repeat || len(s.Sections) != 3 || s.Sections[1].Bars != 1 || !s.Sections[2].All || s.Index("verse") != 1 {
		t.Fatalf("%+v", s)
	}
	if got := s.Silenced(0, code); !reflect.DeepEqual(got, map[string]bool{"bass": true}) {
		t.Errorf("intro leaves out %v", got)
	}
	if got := s.Silenced(2, code); len(got) != 0 {
		t.Errorf("chorus leaves out %v", got)
	}
	if m := Mistakes(code); len(m) != 0 {
		t.Errorf("%+v", m)
	}
	bad := "// section a 4 bars: drums ghost\n// section a 2 bars: drums\n// section b 0 bars: drums\n// section c 2 bars:\ndrums: seq 60 >> bd 0.1"
	var all []string
	for _, m := range Mistakes(bad) {
		all = append(all, m.Text)
	}
	got := strings.Join(all, "\n")
	for _, want := range []string{"no chain called ghost", "is there already", "at least 1 bar", "names no chains"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestTakesAndFits(t *testing.T) {
	code := "// record \\take 4 beats\n// fit \\loop_amen 2 beats\n// fit \\vox 8 beats tones\nb: seq 60 >> sp \\take // \\take here stays\nc: seq 60 >> sp \\loop_amen >> sp \\takeover"
	if got := Takes(code); !reflect.DeepEqual(got, []Take{{"take", 4, 1}}) {
		t.Errorf("%+v", got)
	}
	if got := Fits(code); !reflect.DeepEqual(got, []Fit{{"loop_amen", 2, false, 2}, {"vox", 8, true, 3}}) {
		t.Errorf("%+v", got)
	}
	got := RenameSamples(code, map[string]string{"take": "take__r1", "loop_amen": "loop_amen__f2"})
	want := "// record \\take 4 beats\n// fit \\loop_amen 2 beats\n// fit \\vox 8 beats tones\nb: seq 60 >> sp \\take__r1 // \\take here stays\nc: seq 60 >> sp \\loop_amen__f2 >> sp \\takeover"
	if got != want {
		t.Errorf("got\n%s", got)
	}
}
