package ui

import (
	"io"
	"testing"

	"github.com/susynth/susynth-glicol/internal/midi"
)

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

// MIDI learn: l, then a knob that moves, ties the knob to the thing under
// the cursor; after that the knob moves it; and what was learnt is kept.
func TestMidiLearn(t *testing.T) {
	a := layoutApp(t, "default", pageMixer)
	busyDesk(a)
	a.midiCC = make(chan midi.Message, 16)
	// with MIDI input off there is nothing to learn from
	a.learn("master")
	if a.learning != "" {
		t.Fatal("learning without MIDI input")
	}
	var in io.Closer = nopCloser{}
	a.midiIn = in

	// the master volume
	a.learn("master")
	a.midiGot("pad", midi.Message{Kind: "control_change", Channel: 1, Values: []int{7, 10}})
	a.midiGot("pad", midi.Message{Kind: "note_on", Channel: 1, Values: []int{60, 100}}) // not a knob
	a.pollMidi()
	if a.learning != "" || len(a.cfg.MidiMap) != 1 || a.cfg.MidiMap[0].Target != "master" || a.cfg.MidiMap[0].Control != 7 {
		t.Fatalf("learnt %+v", a.cfg.MidiMap)
	}
	a.midiGot("pad", midi.Message{Kind: "control_change", Channel: 1, Values: []int{7, 64}})
	a.pollMidi()
	if amp := a.eng.Mixer().Amp; amp != 0.5 {
		t.Errorf("the knob half way put the master at %v, want 0.5", amp)
	}
	a.midiGot("pad", midi.Message{Kind: "control_change", Channel: 1, Values: []int{7, 127}})
	a.pollMidi()
	if amp := a.eng.Mixer().Amp; amp != 1 {
		t.Errorf("the knob at the top put the master at %v, want 1", amp)
	}
	a.midiGot("pad", midi.Message{Kind: "control_change", Channel: 2, Values: []int{7, 0}}) // another channel: not it
	a.pollMidi()
	if amp := a.eng.Mixer().Amp; amp != 1 {
		t.Errorf("a knob on another channel moved the master to %v", amp)
	}
}
