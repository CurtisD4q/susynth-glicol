package ui

import (
	"fmt"
	"strings"
)

// The pane beside the code on the Play page shows one tool at a time:
// Tracks, the piano roll, the Mixer, the log or Sounds. Alt+r
// then a number chooses one (the first four are numbered as Alt+v's
// windows), and Alt+r then + or - steps through them. Alt+c gives the
// pane the keys, for the tools that take them, and Esc gives them back.
//
// The Mixer, Sounds and Plug-ins keep their own place in the pane
// (sideps), apart from their pages: the pane is drawn and given keys with
// sideps swapped in as the page state, so the pages' own code serves both.

// sideTool is one tool the pane can show.
type sideTool struct {
	side  sidePane
	title string
	keys  bool // Alt+c gives it the keys
}

// sideTools are the tools in the order of Alt+r's numbers.
var sideTools = []sideTool{
	{sideTracks, "Tracks", true},
	{sideRoll, "Piano roll", false},
	{sideMixer, "Mixer", true},
	{sideLog, "Log", false},
	{sideSounds, "Sounds", true},
}

func toolOf(s sidePane) (int, sideTool) {
	for i, t := range sideTools {
		if t.side == s {
			return i, t
		}
	}
	return 0, sideTools[0]
}

// sideChoices is "0 code only · 1 Tracks · 2 Piano roll · …", what Alt+r
// takes.
func sideChoices() string {
	var b strings.Builder
	b.WriteString("0 code only · ")
	for i, t := range sideTools {
		if i > 0 {
			b.WriteString(" · ")
		}
		fmt.Fprintf(&b, "%d %s", i+1, t.title)
	}
	return b.String()
}

// chooseSide is Alt+r: the next key says what the pane shows.
func (a *App) chooseSide() {
	if a.page != pagePlay {
		a.gotoPage(pagePlay)
	}
	a.awaiting, a.awaitBuf = "side", ""
	a.say("right-hand pane: "+sideChoices()+" · + - next / previous · Esc cancels", false)
}

// sideKey is the key after Alt+r: a tool's number, or + or - to step.
func (a *App) sideKey(k key) {
	a.awaiting, a.awaitBuf = "", ""
	// + and - step through the tools and then the code alone
	i, _ := toolOf(a.side)
	n := len(sideTools)
	if a.cfg.CodeOnly {
		i = n
	}
	step := func(to int) {
		if to == n {
			a.setCodeOnly(true)
			return
		}
		a.showSide(sideTools[to].side)
	}
	switch {
	case k.kind == kRune && k.r == '0':
		a.setCodeOnly(true)
	case k.kind == kRune && k.r >= '1' && int(k.r-'1') < n:
		a.showSide(sideTools[k.r-'1'].side)
	case k.kind == kRune && (k.r == '+' || k.r == '='):
		step((i + 1) % (n + 1))
	case k.kind == kRune && (k.r == '-' || k.r == '_'):
		step((i + n) % (n + 1))
	case k.kind != kEsc:
		a.say("the pane is unchanged: Alt+r then "+sideChoices()+", or + -", false)
	}
}

// setCodeOnly leaves the pane off the Play page, so the code has the whole
// width, or brings it back. The choice is kept between runs.
func (a *App) setCodeOnly(on bool) {
	if a.cfg.CodeOnly == on {
		if on {
			a.say("code only · Alt+r 1-6 brings a tool back", false)
		}
		return
	}
	a.cfg.CodeOnly, a.tp.focus = on, false
	a.saveConfig()
	if on {
		a.say("code only · Alt+r 1-6 brings a tool back", false)
	}
}

// showSide puts tool s in the pane. The keys go back to the editor.
func (a *App) showSide(s sidePane) {
	a.setCodeOnly(false)
	a.side, a.tp.focus = s, false
	i, t := toolOf(s)
	if s == sideLog {
		a.logOff = 0
	}
	how := ""
	switch {
	case t.keys:
		how = " — Alt+c gives it the keys"
	case s == sideLog:
		how = " — Alt+↑↓ scrolls"
	}
	a.say(fmt.Sprintf("%d %s%s · Alt+r + - steps on", i+1, t.title, how), false)
}

// withSide runs fn with the pane's own page state in place of the page's.
func (a *App) withSide(fn func()) { a.withState(&a.sideps, fn) }

// focusSide is Alt+c on a tool other than Tracks: it takes the keys.
func (a *App) focusSide() {
	_, t := toolOf(a.side)
	a.tp.focus = true
	a.say(strings.ToLower(t.title)+" has the keys · Esc gives them back to the editor", false)
}

// sideToolKey is a key while the Mixer, Sounds or Plug-ins in the pane
// have the keys.
func (a *App) sideToolKey(k key) {
	switch {
	case k.kind == kEsc:
		a.tp.focus = false
		a.say("keys back to the editor", false)
		return
	case k.kind == kCtrl:
		a.ctrlKey(k.r) // run, stop, play, record, save, quit…
		return
	}
	a.withSide(func() {
		switch a.side {
		case sideMixer:
			a.mixerKey(k)
		case sideSounds:
			a.soundsKey(k)
		}
	})
}

// sideHints is the key line while the pane has the keys.
func (a *App) sideHints() string {
	switch a.side {
	case sideMixer:
		return "arrows move  u mute  s solo  , . filter  0 unity  Tab master  Esc back"
	case sideSounds:
		return "↑↓ select  ⏎ insert  ←→ fold  Esc back"
	}
	return tracksHints
}

// ---- Sounds in the pane ----------------------------------------------------

func (a *App) drawSideSounds(f *frame, w, h int) {
	th := a.th
	rows := a.soundRows()
	if len(rows) == 0 {
		return
	}
	a.ps.sel = max(0, min(a.ps.sel, len(rows)-1))
	vis := h - 1
	a.ps.top = trackWindow(a.ps.top, a.ps.sel, len(rows), vis)
	for r := 0; r < vis && a.ps.top+r < len(rows); r++ {
		i, y := a.ps.top+r, 1+r
		row := rows[i]
		sel := i == a.ps.sel && a.tp.focus
		bg := th.Base.bg
		if sel {
			bg = th.CursorRow.bg
			f.fill(0, y, w, 1, th.CursorRow)
		}
		if row.header {
			fold := "▾"
			if a.ps.closed[row.group] {
				fold = "▸"
			}
			x := f.text(0, y, fold+" "+row.group, style{fg: th.Pane.fg, bg: bg, bold: true}, w)
			if row.count > 0 {
				f.text(x+1, y, fmt.Sprint(row.count), style{fg: th.Muted.fg, bg: bg}, w-x-1)
			}
			continue
		}
		x := f.text(2, y, row.item.name, style{fg: th.Text.fg, bg: bg}, min(w-2, 18))
		f.text(max(x+1, 21), y, row.item.desc, style{fg: th.Muted.fg, bg: bg}, w-max(x+1, 21))
	}
}

// soundsKey is a key on the Sounds list: the page's, and the pane's.
func (a *App) soundsKey(k key) {
	isRune := func(r rune) bool { return k.kind == kRune && !k.alt && k.r == r }
	rows := a.soundRows()
	if len(rows) == 0 {
		return
	}
	a.ps.sel = moveSel(a.ps.sel, len(rows), k)
	row := rows[a.ps.sel]
	if row.header {
		open := !a.ps.closed[row.group]
		switch {
		case k.kind == kEnter || isRune(' '):
			a.toggleGroup(row.group, !open)
		case k.kind == kRight:
			a.toggleGroup(row.group, true)
		case k.kind == kLeft:
			a.toggleGroup(row.group, false)
		}
		return
	}
	switch {
	case k.kind == kLeft: // fold the group and land on its header
		a.toggleGroup(row.group, false)
		for i, r := range a.soundRows() {
			if r.header && r.group == row.group {
				a.ps.sel = i
			}
		}
	case k.kind == kEnter || isRune(' ') || isRune('i'):
		a.insertExample(row.item)
	}
}
