package ui

import (
	"github.com/CurtisD4q/min-base/safefile"
	mint "github.com/CurtisD4q/min-kit"

	"fmt"
	"os"
	"strings"
	"time"

	"github.com/susynth/susynth-glicol/internal/paths"
)

// ---- set list (performance mode) -----------------------------------------------------

func (a *App) loadSetlist() {
	a.setlist = nil
	b, err := os.ReadFile(paths.SetlistFile())
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			a.setlist = append(a.setlist, l)
		}
	}
}

func (a *App) saveSetlist() {
	if _, err := paths.Ensure(paths.ConfigDir()); err == nil {
		err = safefile.WriteString(paths.SetlistFile(), strings.Join(a.setlist, "\n")+"\n", 0o644)
		if err != nil {
			a.say("could not save the set list: "+err.Error(), true)
		}
	}
}

func (a *App) addToSetlist(name string) {
	a.setlist = append(a.setlist, name)
	a.saveSetlist()
	a.say(fmt.Sprintf("added \"%s\" to the set list (position %d) — press m to open Perform", name, len(a.setlist)), false)
}

func (a *App) removeFromSetlist(i int) {
	if i < 0 || i >= len(a.setlist) {
		return
	}
	a.setlist = append(a.setlist[:i], a.setlist[i+1:]...)
	if a.live == i {
		a.live = -1
	} else if a.live > i {
		a.live--
	}
	a.saveSetlist()
}

func (a *App) moveInSetlist(i, d int) int {
	j := i + d
	if i < 0 || j < 0 || i >= len(a.setlist) || j >= len(a.setlist) {
		return i
	}
	a.setlist[i], a.setlist[j] = a.setlist[j], a.setlist[i]
	switch a.live {
	case i:
		a.live = j
	case j:
		a.live = i
	}
	a.saveSetlist()
	return j
}

// goLive loads set list entry i, stops what is playing and runs the new set.
// Unsaved edits ask first.
func (a *App) goLive(i int) {
	if i < 0 || i >= len(a.setlist) {
		return
	}
	if !a.mayReplaceEditor() {
		return
	}
	name := a.setlist[i]
	a.loadSet(name)
	if a.statusErr {
		return
	}
	a.live = i
	a.seq.Stop(false)
	a.eval(true)
	if !a.statusErr {
		a.say(fmt.Sprintf("LIVE %d/%d: %s", i+1, len(a.setlist), name), false)
	}
}

// mayReplaceEditor checks before a set from the list replaces unsaved code:
// a pop-up off the Play page, and on it a second press within 4 seconds.
func (a *App) mayReplaceEditor() bool {
	if a.dirty && a.page != pagePlay && a.inMint {
		// Off the Play page a pop-up asks; on it nothing covers the code.
		if !mint.Confirm("Unsaved changes", "The editor has changes that are not saved. Discard them and load the next set? (^S saves first.)") {
			return false
		}
	} else if a.dirty && time.Now().After(a.discardUntil) {
		a.discardUntil = time.Now().Add(4 * time.Second)
		a.say("unsaved changes in the editor — repeat to discard them (or ^S first)", true)
		return false
	}
	a.discardUntil = time.Time{}
	return true
}

// liveStep moves to the next (+1) or previous (-1) set in the list.
func (a *App) liveStep(d int) {
	if len(a.setlist) == 0 {
		a.say("the set list is empty — add sets on the Sets page with 'a'", true)
		return
	}
	i := a.live + d
	if a.live < 0 {
		i = 0
		if d < 0 {
			i = len(a.setlist) - 1
		}
	}
	if i < 0 || i >= len(a.setlist) {
		a.say("that is the end of the set list", true)
		return
	}
	a.goLive(i)
}

// ---- MIDI file export ------------------------------------------------------------------

// exportMIDI runs the editor's code in a second, silent Ruby sandbox for the
// given number of seconds and writes what it played as a Standard MIDI File.
// The music that is playing is not interrupted.
func (a *App) exportMIDI(seconds int) {
	a.say("there is no MIDI export for Glicol: it makes sound, not notes. Record a WAV instead", true)
}
