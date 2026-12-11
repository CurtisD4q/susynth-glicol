package ui

import (
	"fmt"
	"strings"

	"github.com/susynth/susynth-glicol/internal/glicol"
	"github.com/susynth/susynth-glicol/internal/plugin"
)

// Enter on an installed plug-in adds it to the music: it asks which chain
// should play it, and writes the comment that says so (glicol.Plugs) on the
// line above that chain. An instrument plays the chain's notes, in place of
// one it played before; an effect is one more the chain's sound goes
// through. Or it starts a chain of its own. The Play page then has the
// cursor on that chain, so ^E runs it.

const newLoopChoice = "a new chain of its own"

// loopNames is the heard chains in the code, in order.
func (a *App) loopNames() []string {
	var out []string
	for i := range a.ed.lines {
		if m := loopRe.FindStringSubmatch(a.ed.Line(i)); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// addToLoop asks which chain plays plug-in p, and writes it in.
func (a *App) addToLoop(p plugin.Info) {
	choices := a.loopNames()
	choices = append(choices, newLoopChoice)
	what := "plays it"
	if p.Kind == plugin.Effect {
		what = "goes through it"
	}
	got := newLoopChoice
	if a.ctx != nil && len(choices) > 1 {
		var ok bool
		got, ok = a.ctx.Choose("Which chain "+what+"?", choices, p.Name+": a comment above the chain says so, and ^E on Play runs it")
		if !ok {
			return
		}
	}
	a.ed.Checkpoint("plugin")
	var chain string
	if got == newLoopChoice {
		chain = a.newPlugLoop(p, "")
	} else {
		chain = got
		if !a.putInLoop(chain, p, "") {
			a.say("could not find the chain "+chain+" in the code", true)
			return
		}
	}
	a.edited()
	a.gotoLoop(chain)
	a.say(fmt.Sprintf("%s is on %s — ^E runs it", p.Name, chain), false)
	a.gotoPage(pagePlay)
}

// putInLoop writes the comment that has chain play plug-in p (with a
// preset, when given) above the chain's first line. An instrument's takes
// the place of the one the chain played before; an effect's is added
// after the chain's others, unless it is there already.
func (a *App) putInLoop(chain string, p plugin.Info, preset string) bool {
	lines := a.ed.Lines()
	head := -1
	for i, l := range lines {
		if m := loopRe.FindStringSubmatch(l); m != nil && m[1] == chain {
			head = i
			break
		}
	}
	if head < 0 {
		return false
	}
	effect := p.Kind == plugin.Effect
	line := glicol.PlugLine(chain, p.Name, effect, preset)
	// the comments already above the chain
	top := head
	for top > 0 && strings.HasPrefix(strings.TrimSpace(lines[top-1]), "//") {
		top--
	}
	at := head // where the new line goes
	for i := top; i < head; i++ {
		u := glicol.Plugs(lines[i])
		if len(u) == 0 || u[0].Chain != chain {
			continue
		}
		switch {
		case !effect && !u[0].Effect: // the instrument before
			lines[i] = line
			a.ed.SetText(strings.Join(lines, "\n"))
			return true
		case effect && u[0].Effect && strings.EqualFold(u[0].Name, p.Name):
			if preset != "" {
				lines[i] = line
				a.ed.SetText(strings.Join(lines, "\n"))
			}
			return true
		}
	}
	out := append([]string{}, lines[:at]...)
	out = append(out, line)
	out = append(out, lines[at:]...)
	a.ed.SetText(strings.Join(out, "\n"))
	return true
}

// newPlugLoop adds a chain of its own for plug-in p at the end of the set,
// and is its name: notes for an instrument, a drum for an effect to hear.
func (a *App) newPlugLoop(p plugin.Info, preset string) string {
	name := a.plugChainName(p.Name)
	text := strings.TrimRight(a.ed.Text(), "\n")
	if strings.TrimSpace(text) != "" {
		text += "\n\n"
	}
	a.ed.SetText(text + plugExample(name, p.Kind == plugin.Effect, p.Name, preset))
	return name
}

// plugExample is a chain called name that plays plug-in plug, or goes
// through it: what i and Enter write.
func plugExample(name string, effect bool, plug, preset string) string {
	line := glicol.PlugLine(name, plug, effect, preset)
	if effect {
		return line + "\n" + name + ": seq 60 _ _ 60 _ _ 60 _ >> sn 0.1 >> mul 0.5"
	}
	return line + "\n" + name + ": seq 52 _ 55 _ 59 _ 55 _ >> sawsynth 0.01 0.4 >> mul 0.2"
}
