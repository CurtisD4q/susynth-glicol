package engine

import (
	"slices"
	"strings"
)

// Glicol makes its sound itself, a block at a time, and does not send
// notes. So its chains reach the mixer as sound: each heard chain is a
// track, and its sound joins that track every block. It obeys the track's
// level, filter, mute and solo, is measured by its meter, and is in its
// stem.

// ChainFeed gives the engine each chain's sound for the n frames from
// sample at: a name and 2n interleaved stereo samples each, at SampleRate.
// The engine calls it once a block from the thread that renders, with the
// engine locked: it must not call the engine back. The slices are the
// feed's and are read before the next call.
type ChainFeed interface {
	Chains(at int64, n int) (names []string, bufs [][]float32)
}

// ChainNote is a note a chain played, as Glicol's seq gave it: the frame of
// the block it starts on, the MIDI note, what plays it (the node after the
// seq: sawsynth, bd, sp:NAME…) and how long it sounds in seconds (0: not
// known).
type ChainNote struct {
	Chain  string
	Frame  int
	Note   float64
	Voice  string
	Length float64
}

// Played is a note a chain played: the chain, the sample it starts on (on
// the engine's clock), the MIDI note, what plays it (the node after its
// seq, or sp:NAME) and how long its synth sounds in seconds (0: not
// known).
type Played struct {
	Chain  string
	At     int64
	Note   float64
	Voice  string
	Length float64
}

// NoteFeed is a ChainFeed that also says which notes start in the frames
// its last Chains call gave. The engine asks straight after Chains, on the
// same thread, with the engine locked.
type NoteFeed interface {
	ChainFeed
	Notes() []ChainNote
}

// DrumOf is the drum a voice plays, as the roll and MIDI files name it, or
// "" for a voice that plays pitches.
func DrumOf(voice string) string {
	switch voice {
	case "bd", "sn", "hh":
		return voice
	}
	if s, ok := strings.CutPrefix(voice, "sp:"); ok {
		return s
	}
	return ""
}

// chainScale brings a chain to the level it has in Glicol: a chain that
// peaks at 1 leaves the master at full scale (the master brings the mix
// down by outScale).
const chainScale = 1 / outScale

// SetChains connects the chains' sound (nil: none).
func (e *Engine) SetChains(f ChainFeed) {
	e.mu.Lock()
	e.chains = f
	e.mu.Unlock()
}

// takeChains is this block's chains. A chain heard for the first time
// starts a track, as a live_loop did, and a chain that is gone ends its
// track. e.mu is held.
func (e *Engine) takeChains(n int) (names []string, bufs [][]float32) {
	if e.chains != nil {
		names, bufs = e.chains.Chains(e.samples, n)
	}
	for _, name := range names {
		if !slices.Contains(e.chainNames, name) {
			e.threadStarted(name, true)
		}
	}
	for _, name := range e.chainNames {
		if !slices.Contains(names, name) {
			e.threadEnded(name)
		}
	}
	e.chainNames = append(e.chainNames[:0], names...)
	for _, name := range names {
		t := e.track(name)
		e.notePlayed(name)
		t.lastHit = e.samples
		t.src = "glicol"
	}
	if nf, ok := e.chains.(NoteFeed); ok && len(names) > 0 {
		e.rollChainNotes(nf.Notes())
	}
	return names, bufs
}

// rollChainNotes puts the chains' notes on the piano roll. A note lasts as
// long as its synth sounds, up to a bar, and ends where the next note
// from the same chain and voice starts. e.mu is held.
func (e *Engine) rollChainNotes(notes []ChainNote) {
	spb := 60 / e.bpm * SampleRate
	for _, cn := range notes {
		t := e.track(cn.Chain)
		e.number(t)
		rn := RollNote{At: e.samples + int64(cn.Frame), Track: t.id, Name: t.name, Muted: t.mute, voice: cn.Voice}
		if d := DrumOf(cn.Voice); d != "" {
			rn.Drum, rn.End = d, rn.At+SampleRate/20
		} else {
			rn.Note = cn.Note
			length := 4 * spb
			if cn.Length > 0 {
				length = min(length, cn.Length*SampleRate)
			}
			rn.End = rn.At + max(int64(length), SampleRate/50)
			for i := len(e.roll) - 1; i >= 0; i-- {
				p := &e.roll[i]
				if p.At < rn.At-int64(4*spb) {
					break
				}
				if p.Name == rn.Name && p.voice == rn.voice && p.At < rn.At && p.End > rn.At {
					p.End = rn.At
				}
			}
		}
		if rn.rest() {
			continue
		}
		if t.touch == nil {
			t.touch = map[string]rollTouch{}
		}
		rn.shade(t.touch, spb)
		e.roll = append(e.roll, rn)
		t.span.Add(rn)
	}
}
