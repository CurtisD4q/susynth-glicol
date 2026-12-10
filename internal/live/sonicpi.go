package live

import (
	"errors"

	"github.com/susynth/susynth-glicol/internal/journal"
)

// What follows is what susynth's screens asked of Sonic Pi's language and
// Glicol has no word for. Each answers plainly that it is not there, so the
// screens that still offer it say so instead of failing.

// SongView is a song in sections. Glicol sets have none.
type SongView struct {
	Sections []string
	Current  string
	Next     string
	Bars     float64
	Hold     bool
}

// Song is always empty.
func (s *Seq) Song() SongView { return SongView{} }

var errNoSections = errors.New("Glicol sets have no sections")

// GotoSection always fails: there are no sections.
func (s *Seq) GotoSection(name string, atBar bool) error { return errNoSections }

// HoldSection always fails: there are no sections.
func (s *Seq) HoldSection() error { return errNoSections }

// ExternalCue does nothing: Glicol code cannot wait for a cue (an OSC or
// MIDI message from outside).
func (s *Seq) ExternalCue(path string, args []string) error { return nil }

// RefreshTables does nothing: Glicol is not told susynth's synth and
// sample names.
func (s *Seq) RefreshTables() {}

// MovesCode gave the live moves (a fader, a mute) as Sonic Pi code. There
// is no Glicol code for them, so it gives none.
func MovesCode(j *journal.Journal, after uint64, bpm float64) (string, uint64) { return "", after }
