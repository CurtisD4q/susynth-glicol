package engine

import "slices"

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
	return names, bufs
}
