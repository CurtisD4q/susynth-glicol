package ui

import (
	"strings"
	"testing"

	mint "github.com/CurtisD4q/min-kit"
)

// Sounds and Settings are screens with one pane. These draw them
// as Mint does and check that what susynth does follows the cursor.

// shownApp is page p drawn once, with the cursor down rows below the top.
func shownApp(t *testing.T, p page) (*App, func() string) {
	t.Helper()
	a := layoutApp(t, "default", pagePlay)
	a.gotoPage(p)
	s := a.screen(p)
	draw := func() string { return strings.Join(gridText(s.FrameText(32, 110), 32, 110), "\n") }
	draw()
	return a, draw
}

func down(a *App, draw func() string, n int) {
	a.scr.MoveCursor(n)
	draw()
}

func typed(a *App, draw func() string, r string) {
	a.grab(nil, &mint.Key{Name: r})
	draw()
}

func TestSoundsDescriptionFollowsTheCursor(t *testing.T) {
	a, draw := shownApp(t, pageSounds)
	down(a, draw, 2)
	it, ok := a.selectedSound(a.scr)
	if !ok || it.name != "saw" {
		t.Fatalf("selected %q, %v", it.name, ok)
	}
	if got := draw(); !strings.Contains(got, "buzz: saw 110") {
		t.Fatalf("the description is not about saw:\n%s", got)
	}
}

func TestSoundsGroupHeadingIsDescribed(t *testing.T) {
	a, draw := shownApp(t, pageSounds)
	synths := 0
	for _, it := range a.sounds() {
		if it.group == "Oscillators" {
			synths++
		}
	}
	down(a, draw, synths+1) // past its heading and its sounds
	if got := draw(); !strings.Contains(got, blurbOf("Sequences")) {
		t.Fatalf("the Sequences heading is not described:\n%s", got)
	}
}

func TestSoundsInsertUsesTheRowUnderTheCursor(t *testing.T) {
	a, draw := shownApp(t, pageSounds)
	down(a, draw, 2)
	a.grab(nil, &mint.Key{Name: "i"})
	if !strings.Contains(a.ed.Text(), "buzz: saw 110") {
		t.Fatalf("i did not insert the saw example:\n%s", a.ed.Text())
	}
}

func TestSettingsHintFollowsTheCursor(t *testing.T) {
	a, draw := shownApp(t, pageSettings)
	for _, i := range shownSettings() {
		got := draw()
		if want := strings.Fields(settingRows[i].hint)[0:3]; !strings.Contains(got, strings.Join(want, " ")) {
			t.Fatalf("row %d (%s) shows another hint:\n%s", i, settingRows[i].label, got)
		}
		down(a, draw, 1)
	}
}
