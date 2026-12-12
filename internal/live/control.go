package live

import (
	"strconv"
	"strings"
	"time"

	"github.com/susynth/susynth-glicol/internal/glicol"
)

// useControl takes in what code says of Link (// bpm link, // link bpm)
// and of MIDI (// midi …) as it runs.
func (s *Seq) useControl(code string) {
	maps := glicol.MidiMaps(code)
	l, _ := s.session()
	s.mu.Lock()
	s.midiMaps = maps
	last := s.linkBPMSet
	s.mu.Unlock()
	if glicol.FollowsLink(code) && l == nil {
		s.note(Note{Kind: "log", Warn: true, Text: "bpm link: Link is off (Settings), so the tempo stays as it is"})
	}
	if v, ok := glicol.LinkBPM(code); ok && v != last {
		s.mu.Lock()
		s.linkBPMSet = v
		s.mu.Unlock()
		if l != nil {
			l.SetTempo(v, time.Now()) // for everyone; the engine follows the session
		} else {
			s.Eng.SetBPM(v)
			s.feed.setBPM(v)
			s.note(Note{Kind: "log", Text: "link bpm: Link is off (Settings), so the tempo is " + strconv.FormatFloat(v, 'g', -1, 64) + " here only"})
		}
	}
}

// midiCue does what the code has a MIDI message do (// midi …): path is
// as midi.Message.Cue makes it, "/midi:PORT:CHANNEL/KIND". ok is false for
// a path that is not MIDI.
func (s *Seq) midiCue(path string, args []string) bool {
	rest, ok := strings.CutPrefix(path, "/midi:")
	if !ok {
		return false
	}
	slash := strings.IndexByte(rest, '/')
	colon := strings.LastIndexByte(rest[:max(slash, 0)], ':')
	if slash < 0 || colon < 0 {
		return true
	}
	ch, _ := strconv.Atoi(rest[colon+1 : slash])
	kind := rest[slash+1:]
	var vals []int
	for _, a := range args {
		v, err := strconv.Atoi(strings.TrimPrefix(a, "i:"))
		if err != nil {
			return true
		}
		vals = append(vals, v)
	}
	if len(vals) != 2 {
		return true
	}
	cc := kind == "control_change"
	if !cc && (kind != "note_on" || vals[1] == 0) {
		return true // a note's end, and anything else, does nothing
	}
	s.mu.Lock()
	maps := s.midiMaps
	s.mu.Unlock()
	for _, m := range maps {
		if m.Bad != "" || m.CC != cc || m.Number != vals[0] || (m.Channel != 0 && m.Channel != ch) {
			continue
		}
		switch m.Do {
		case "sets":
			v := m.From + (m.To-m.From)*float64(vals[1])/127
			s.feed.send(send{chain: m.Chain, node: m.Node, param: m.Param, value: v})
		case "next", "previous":
			s.GotoSection(m.Do, false)
		case "section":
			s.GotoSection(m.Section, false)
		case "hold":
			s.HoldSection()
		case "toggles":
			for _, t := range s.Eng.Snapshot().Tracks {
				if t.Name == m.Chain {
					s.Eng.ToggleMute(t.ID)
				}
			}
		}
	}
	return true
}
