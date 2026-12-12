package live

import (
	"errors"
	"math"

	"github.com/susynth/susynth-glicol/internal/engine"
	"github.com/susynth/susynth-glicol/internal/glicol"
)

// A song (glicol.SongOf): its sections play one after another, each
// silencing the chains it does not name, to the frame, from a bar line.
// Glicol plays every chain all along, so nothing restarts and the seqs
// stay in step. tick moves the song on, a beat before each section ends.

// songState is the song playing. s.mu guards it.
type songState struct {
	song  glicol.Song
	code  string  // the code the song is in, for its chains
	cur   int     // the section playing; -1: none yet
	start float64 // the beat it started on

	// the change planned at the end of the section playing (or at the
	// next bar), already given to the engine
	planned   bool
	planIdx   int // -2: the song ends there
	planBeat  float64
	ask       int // a section asked for (Alt+j, Alt+g); -1: none
	askAtBar  bool
	hold      bool
	startBeat float64 // a song not yet started starts on this beat
	started   bool    // its first section is playing (not only planned)
}

// SongView is the song that is playing: its sections in order, the one
// playing, the one that comes next if it is not the one after (or the
// same one, held), and whether it is held.
type SongView struct {
	Sections []string
	Current  string
	Next     string
	Bars     int
	Hold     bool
}

// Song is the song playing; Current is "" when there is none.
func (s *Seq) Song() SongView {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.song
	var v SongView
	if st == nil || len(st.song.Sections) == 0 {
		return v
	}
	for _, sec := range st.song.Sections {
		v.Sections = append(v.Sections, sec.Name)
	}
	if st.started && st.cur >= 0 && st.cur < len(st.song.Sections) {
		v.Current = st.song.Sections[st.cur].Name
		v.Bars = st.song.Sections[st.cur].Bars
	}
	v.Hold = st.hold
	next := -1
	switch {
	case st.ask >= 0:
		next = st.ask
	case st.planned && st.planIdx != st.cur+1:
		next = st.planIdx
	case st.hold:
		next = st.cur
	}
	if next >= 0 && next < len(st.song.Sections) {
		v.Next = st.song.Sections[next].Name
	} else if st.planned && st.planIdx == -2 {
		v.Next = "the end"
	}
	return v
}

// useSong takes in the song of code as it runs, from beat at: a song new
// to what plays starts there, on a bar line; one playing keeps its section
// (with that section's chains as the code now says, from there), or starts
// again from the top if its section is gone.
func (s *Seq) useSong(code string, at float64) {
	song := glicol.SongOf(code)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(song.Sections) == 0 {
		if s.song != nil {
			s.song = nil
			s.Eng.SilenceFrom(s.Eng.SampleAtBeat(at), nil)
		}
		return
	}
	st := s.song
	if st == nil {
		st = &songState{cur: -1, ask: -1}
		s.song = st
	}
	name := ""
	if st.cur >= 0 && st.cur < len(st.song.Sections) {
		name = st.song.Sections[st.cur].Name
	}
	st.song, st.code = song, code
	if i := song.Index(name); i >= 0 {
		st.cur = i
		s.Eng.SilenceFrom(s.Eng.SampleAtBeat(at), song.Silenced(i, code))
	} else {
		st.cur, st.planned, st.started = -1, false, false
		st.startBeat = math.Ceil(at/engine.BeatsPerCycle-0.05) * engine.BeatsPerCycle // a hair past a bar line is that bar
	}
	if st.planned { // what comes next follows the new code
		st.planned = false
	}
	if st.ask >= len(song.Sections) {
		st.ask = -1
	}
}

// songLook is how far ahead, in beats, a section's change is given to the
// engine: the engine makes the sound a little ahead of the clock.
const songLook = 1.0

// stepSong moves the song on: it starts it, plans the change at the end
// of the section playing, and makes it the one playing once it is there.
// The song ending stops the set.
func (s *Seq) stepSong() {
	s.mu.Lock()
	st := s.song
	running := s.running
	s.mu.Unlock()
	if st == nil || !running {
		return
	}
	now := s.Eng.BeatAt(s.Eng.Rendered())
	stop := false
	s.mu.Lock()
	switch {
	case st.cur < 0:
		if st.startBeat-now <= songLook {
			st.cur, st.start, st.planned, st.started = 0, st.startBeat, false, false
			s.Eng.SilenceFrom(s.Eng.SampleAtBeat(st.start), st.song.Silenced(0, st.code))
		}
	case !st.started && now >= st.start:
		st.started = true // the first section is heard from here
	case st.planned && now >= st.planBeat:
		if st.planIdx == -2 {
			stop = true
		} else {
			st.cur, st.start, st.planned = st.planIdx, st.planBeat, false
		}
	case !st.planned:
		end := st.start + float64(st.song.Sections[st.cur].Bars*engine.BeatsPerCycle)
		if st.ask >= 0 && st.askAtBar {
			end = math.Ceil((now+0.05)/engine.BeatsPerCycle) * engine.BeatsPerCycle
		}
		if end-now <= songLook {
			next := st.cur + 1
			switch {
			case st.ask >= 0:
				next = st.ask
			case st.hold:
				next = st.cur
			}
			st.ask = -1
			if next >= len(st.song.Sections) {
				next = -2
				if st.song.Repeat {
					next = 0
				}
			}
			st.planned, st.planIdx, st.planBeat = true, next, end
			silent := map[string]bool{}
			if next == -2 {
				for _, c := range glicol.Heard(st.code) {
					silent[c] = true
				}
			} else {
				silent = st.song.Silenced(next, st.code)
			}
			s.Eng.SilenceFrom(s.Eng.SampleAtBeat(end), silent)
		}
	}
	s.mu.Unlock()
	if stop {
		s.note(Note{Kind: "log", Text: "the song has ended"})
		s.Stop(false)
	}
}

// GotoSection has the song go to a section (by name, or next, previous)
// when the one playing ends, or at the next bar line with atBar.
func (s *Seq) GotoSection(name string, atBar bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.song
	if st == nil || st.cur < 0 {
		return errors.New("no song is playing")
	}
	i := st.song.Index(name)
	switch name {
	case "next":
		i = (st.cur + 1) % len(st.song.Sections)
	case "previous":
		i = (st.cur - 1 + len(st.song.Sections)) % len(st.song.Sections)
	}
	if i < 0 {
		return errors.New("the song has no section called " + name)
	}
	st.ask, st.askAtBar = i, atBar
	st.planned = false // planned again, to go there
	return nil
}

// HoldSection keeps the song in the section playing, or lets it go on.
func (s *Seq) HoldSection() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.song == nil || s.song.cur < 0 {
		return errors.New("no song is playing")
	}
	s.song.hold = !s.song.hold
	s.song.planned = false
	return nil
}
