package live

import (
	"math"
	"time"

	"github.com/susynth/susynth-glicol/internal/engine"
	"github.com/susynth/susynth-glicol/internal/link"
)

// Session is a Link session as the sequencer needs it (a *link.Link).
type Session interface {
	BeatAt(time.Time) float64
	TimeAt(beat float64) time.Time
	State() link.State
	SetTempo(bpm float64, at time.Time)
}

// linkTolerance is how far, in beats, the engine's grid may be from the
// session's before it is moved: about a third of a millisecond at 120 bpm.
// Smaller differences are the two clocks' rounding, not a change.
const linkTolerance = 0.0007

// SetLink has the sequencer follow a Link session (nil: stop following).
// quantum is a bar's length in beats: susynth's bar lines fall where the
// session's do, and the first run starts on one.
//
// Following means the engine's beat grid is the session's: its tempo, and
// its beats less a whole number of bars (so susynth still counts its own
// bars from 1). Code that keeps to the grid (use_bpm :link) is then in time
// with every peer; code with a tempo of its own (use_bpm 120) is not, as in
// Sonic Pi.
func (s *Seq) SetLink(l Session, quantum float64) {
	if quantum <= 0 {
		quantum = engine.BeatsPerCycle
	}
	s.mu.Lock()
	s.link, s.quantum, s.linkOff = l, quantum, 0
	s.mu.Unlock()
}

// SetLinkOffset moves susynth against the Link session by d: positive when
// susynth is heard late beside the other programs (its sound takes longer
// to reach the speakers than it knows), negative when it is early.
func (s *Seq) SetLinkOffset(d time.Duration) {
	s.mu.Lock()
	s.linkShift = d
	s.mu.Unlock()
}

// StartsIn is how long until the first run begins. Glicol starts at once,
// so it is always 0; starting on the Link session's bar line is still to
// come.
func (s *Seq) StartsIn() time.Duration { return 0 }

// Linked reports whether a Link session is being followed.
func (s *Seq) Linked() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.link != nil
}

func (s *Seq) session() (Session, float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.link, s.quantum
}

// follow keeps the engine's grid on the session's. It is called often; it
// only moves the grid when the session has moved: a tempo change, a jump to
// another session's beat, or the clocks drifting past the tolerance.
func (s *Seq) follow() {
	l, q := s.session()
	if l == nil {
		return
	}
	now := s.Eng.Now()
	wall, ok := s.Eng.WallAt(now)
	if !ok {
		return
	}
	bpm := l.State().Tempo
	g := s.Eng.Grid()
	s.mu.Lock()
	running, off := s.running, s.linkOff
	wall = wall.Add(s.linkShift)
	s.mu.Unlock()
	if !running { // nothing to keep in time yet: just show the session's tempo
		if math.Abs(g.BPM-bpm) > 1e-6 {
			s.Eng.SetBPM(bpm)
		}
		return
	}
	want := l.BeatAt(wall) - off
	d := want - g.BeatAt(now)
	if math.Abs(d) >= q/2 {
		// the session's beat jumped (another session was joined): keep
		// susynth's own bar count as near as it was, and the bar lines true
		off += math.Round(d/q) * q
		want = l.BeatAt(wall) - off
		d = want - g.BeatAt(now)
		s.mu.Lock()
		s.linkOff = off
		s.mu.Unlock()
	}
	if math.Abs(d) > linkTolerance || math.Abs(g.BPM-bpm) > 1e-6 {
		s.Eng.SetGrid(engine.Grid{At: now, Beat: want, BPM: bpm})
	}
}
