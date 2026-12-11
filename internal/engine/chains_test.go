package engine

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/susynth/susynth-glicol/internal/plugin"
)

// toneFeed plays one chain: a steady value, so levels are easy to read.
type toneFeed struct {
	names []string
	level float32
	bufs  [][]float32
}

func (f *toneFeed) Chains(_ int64, n int) ([]string, [][]float32) {
	f.bufs = f.bufs[:0]
	for range f.names {
		b := make([]float32, 2*n)
		for i := range b {
			b[i] = f.level
		}
		f.bufs = append(f.bufs, b)
	}
	return f.names, f.bufs
}

func last(s []float32) float64 { return float64(s[len(s)-1]) }

func TestChainsReachTheMixAtGlicolsLevel(t *testing.T) {
	e := New()
	f := &toneFeed{names: []string{"lead"}, level: 0.25}
	e.SetChains(f)
	e.Play()
	var out []float32
	for i := 0; i < 20; i++ { // past the limiter's look-ahead
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.25) > 0.002 {
		t.Fatalf("a chain at 0.25 leaves the master at %v", got)
	}
	v := e.Snapshot()
	if len(v.Tracks) != 1 || v.Tracks[0].Name != "lead" {
		t.Fatalf("tracks: %+v", v.Tracks)
	}
	id := v.Tracks[0].ID

	// Muting the track silences the chain; the gain glides, so give it time.
	e.ToggleMute(id)
	for i := 0; i < 20; i++ {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got) > 1e-4 {
		t.Fatalf("a muted chain still sounds: %v", got)
	}
	e.ToggleMute(id)

	// A second chain is a second track, and the two add up.
	f.names = []string{"lead", "bass"}
	for i := 0; i < 20; i++ {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.5) > 0.004 {
		t.Fatalf("two chains at 0.25 leave the master at %v", got)
	}
	if v := e.Snapshot(); len(v.Tracks) != 2 {
		t.Fatalf("tracks: %+v", v.Tracks)
	}

	// A chain that is gone ends its track, once a bar has passed.
	f.names = []string{"bass"}
	for i := 0; i < 1000; i++ {
		e.Render(480)
	}
	if v := e.Snapshot(); len(v.Tracks) != 1 || v.Tracks[0].Name != "bass" {
		t.Fatalf("tracks after lead ended: %+v", v.Tracks)
	}
}

// noteFeed is a toneFeed that also plays notes, once each, on the frames
// asked for.
type noteFeed struct {
	toneFeed
	at    int64 // the sample of the last Chains call
	n     int
	plays []Played
	out   []ChainNote
}

func (f *noteFeed) Chains(at int64, n int) ([]string, [][]float32) {
	f.at, f.n = at, n
	return f.toneFeed.Chains(at, n)
}

func (f *noteFeed) Notes() []ChainNote {
	f.out = f.out[:0]
	for _, p := range f.plays {
		if p.At >= f.at && p.At < f.at+int64(f.n) {
			f.out = append(f.out, ChainNote{Chain: p.Chain, Frame: int(p.At - f.at), Note: p.Note, Voice: p.Voice, Length: p.Length})
		}
	}
	return f.out
}

func TestChainNotesReachTheRoll(t *testing.T) {
	e := New()
	e.SetBPM(120)
	beat := int64(SampleRate / 2)
	f := &noteFeed{toneFeed: toneFeed{names: []string{"lead", "drums"}, level: 0.1}, plays: []Played{
		{Chain: "lead", At: 1000, Note: 60, Voice: "sawsynth", Length: 5},
		{Chain: "lead", At: 1000 + beat, Note: 64, Voice: "sawsynth", Length: 5},
		{Chain: "lead", At: 1000 + 2*beat, Note: 67, Voice: "squsynth", Length: 0.1},
		{Chain: "drums", At: 2000, Voice: "bd"},
		{Chain: "drums", At: 3000, Voice: "sp:808cp"},
	}}
	e.SetChains(f)
	e.Play()
	for range 3*beat/480 + 1 {
		e.Render(480)
	}
	v := e.Roll(10, 1)
	type rn struct {
		at, end int64
		note    float64
		drum    string
		name    string
	}
	var got []rn
	for _, n := range v.Notes {
		got = append(got, rn{n.At, n.End, n.Note, n.Drum, n.Name})
	}
	want := []rn{
		{1000, 1000 + beat, 60, "", "lead"}, // ended by the next note
		{2000, 2000 + SampleRate/20, 0, "bd", "drums"},
		{3000, 3000 + SampleRate/20, 0, "808cp", "drums"},
		{1000 + beat, 1000 + 5*beat, 64, "", "lead"}, // a bar, its longest: the squsynth is another voice
		{1000 + 2*beat, 1000 + 2*beat + SampleRate/10, 67, "", "lead"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("note %d: got %v, want %v", i, got[i], want[i])
		}
	}
	if v.Span.Empty() || len(v.Span.Drums) != 2 {
		t.Errorf("the roll's span: %+v", v.Span)
	}
}

// A chain's notes go to the outputs too: pitched notes by number with
// their synth's length, drums by name. With the internal synth off the
// chains are not heard, and the notes still go out.
func TestChainNotesReachTheOutputs(t *testing.T) {
	e := New()
	e.SetBPM(120)
	rec := &recorder{}
	e.SetOutputs([]Output{rec})
	e.SetInternal(false)
	e.mu.Lock()
	e.wallBegin, e.samplesAtBegin = time.Now(), 0
	e.mu.Unlock()
	f := &noteFeed{toneFeed: toneFeed{names: []string{"lead", "drums"}, level: 0.5}, plays: []Played{
		{Chain: "lead", At: 1000, Note: 60.2, Voice: "sawsynth", Length: 0.25},
		{Chain: "drums", At: 2000, Voice: "sp:808cp"},
	}}
	e.SetChains(f)
	e.Play()
	var out []float32
	for range 20 {
		out = e.Render(480)
	}
	var notes []Event
	for _, ev := range rec.evs {
		if ev.Kind == KindNote {
			notes = append(notes, ev)
		}
	}
	if len(notes) != 2 {
		t.Fatalf("notes out: %+v", notes)
	}
	if n := notes[0]; n.Word != "60" || n.Params.Wave != "saw" || n.Dur != 250*time.Millisecond || n.Track == 0 {
		t.Errorf("the lead's note: %+v", n)
	}
	if n := notes[1]; n.Word != "808cp" || n.Track == notes[0].Track {
		t.Errorf("the clap: %+v", n)
	}
	if gap := notes[1].At.Sub(notes[0].At); gap != time.Duration(1000)*time.Second/SampleRate {
		t.Errorf("the notes are %v apart, want 1000 samples", gap)
	}
	if p := peakOf(out); p > 1e-6 {
		t.Errorf("internal synth off, but the chains are heard: %v", p)
	}
}

func peakOf(s []float32) (p float32) {
	for _, x := range s {
		p = max(p, x, -x)
	}
	return p
}

// A feed that takes live input gets each block's, before its chains.
type inputFeed struct {
	toneFeed
	got []float32
}

func (f *inputFeed) TakeInput(in []float32) { f.got = append(f.got, in...) }

type steadyInput float32

func (s steadyInput) Take(dst []float32) {
	for i := range dst {
		dst[i] = float32(s)
	}
}

func TestChainsTakeTheInput(t *testing.T) {
	e := New()
	f := &inputFeed{toneFeed: toneFeed{names: []string{"o"}}}
	e.SetChains(f)
	e.SetInput(steadyInput(0.25))
	e.Play()
	e.Render(480)
	if len(f.got) != 960 || f.got[0] != 0.25 || f.got[959] != 0.25 {
		t.Fatalf("the feed got %d samples of input", len(f.got))
	}
}

// halveFX is a fakeHost that also runs effects: each halves the sound.
type halveFX struct{ *fakeHost }

func (h halveFX) WantFX(string) {}
func (h halveFX) Process(name string, buf, _ []float32) bool {
	if h.status[name] != plugin.Ready {
		return false
	}
	for i := range buf {
		buf[i] *= 0.5
	}
	return true
}
func (h halveFX) Latency(string) int { return 0 }

// A chain that plays a plug-in gives it its notes, and is heard through
// it in place of Glicol's sound once it is ready; until then Glicol's
// plays. A chain through an effect is heard through it.
func TestChainsPlayPlugins(t *testing.T) {
	host := halveFX{newFakeHost()}
	host.status["Synth"] = plugin.Pending
	host.status["Halve"] = plugin.Ready
	e := New()
	e.SetBPM(120)
	e.SetPlugins(host)
	f := &noteFeed{toneFeed: toneFeed{names: []string{"lead"}, level: 0.5}}
	e.SetChains(f)
	e.SetChainPlugs(map[string]ChainPlug{"lead": {Instrument: "Synth"}})
	e.Play()
	var out []float32
	for range 20 {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.5) > 0.002 {
		t.Fatalf("while the plug-in loads, Glicol's sound plays: %v", got)
	}
	host.status["Synth"] = plugin.Ready
	at := int64(20*480 + 100)
	f.plays = []Played{{Chain: "lead", At: at, Note: 64, Voice: "sawsynth", Length: 0.1}}
	for range 40 {
		out = e.Render(480)
	}
	want := []string{fmt.Sprintf("Synth on 64 @%d", at), fmt.Sprintf("Synth off 64 @%d", at+4800)}
	if fmt.Sprint(host.log) != fmt.Sprint(want) {
		t.Errorf("the plug-in was told %v, want %v", host.log, want)
	}
	if got := last(out); math.Abs(got) > 1e-4 {
		t.Errorf("the note is over and Glicol's sound is not heard: %v", got)
	}
	if v := e.Snapshot(); len(v.Tracks) != 1 || v.Tracks[0].Plugin != "Synth" {
		t.Errorf("the track says what it plays: %+v", v.Tracks)
	}

	// an effect on the chain: Glicol's sound, halved
	e.SetChainPlugs(map[string]ChainPlug{"lead": {Effects: []string{"Halve", "Halve"}}})
	for range 20 {
		out = e.Render(480)
	}
	if got := last(out); math.Abs(got-0.125) > 0.002 {
		t.Errorf("through two halvings: %v, want 0.125", got)
	}
	if v := e.Snapshot(); len(v.Tracks[0].FX) != 1 || v.Tracks[0].FX[0] != "Halve" {
		t.Errorf("the track lists its effect: %+v", v.Tracks[0].FX)
	}
}
