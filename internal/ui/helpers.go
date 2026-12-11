package ui

import (
	"math"
	"strconv"
	"strings"
)

// The slider, as every page draws it: a line ━ up to the knob ●, then ·
// for the rest. Upright (the Mixer's faders on a wide screen) the line is
// ┃ below the knob and · above it.
const (
	sliderLine  = '━'
	sliderUp    = '┃'
	sliderKnob  = '●'
	sliderSpace = '·'
)

// slider is a value as a bar w cells wide: ━ up to the knob ●, then ·.
func slider(v, lo, hi float64, w int) string {
	if w < 2 {
		return ""
	}
	at := 0
	if hi > lo {
		at = int(math.Round((v - lo) / (hi - lo) * float64(w-1)))
	}
	return sliderAt(at, w)
}

// sliderAt is a slider w cells wide with its knob in cell at (0 is the
// left end), for scales that are not straight lines, such as the Mixer's
// decibels.
func sliderAt(at, w int) string {
	if w < 1 {
		return ""
	}
	at = max(0, min(w-1, at))
	return strings.Repeat(string(sliderLine), at) + string(sliderKnob) + strings.Repeat(string(sliderSpace), w-1-at)
}

// num is a number in as few characters as say it.
func num(v float64) string { return strconv.FormatFloat(v, 'g', 5, 64) }

// trackColours are eight colours for the tracks, in turn.
var trackColours = []int32{114, 110, 214, 176, 116, 222, 203, 147}

// trackColoursLight are the same eight, deep enough to read on a light page.
var trackColoursLight = []int32{
	rgb([3]int{20, 120, 50}), rgb([3]int{40, 90, 170}), rgb([3]int{170, 90, 0}), rgb([3]int{140, 50, 160}),
	rgb([3]int{0, 115, 125}), rgb([3]int{125, 95, 0}), rgb([3]int{185, 30, 40}), rgb([3]int{80, 70, 180}),
}

// loopColour is a track's own colour, in Tracks and on the Mixer.
func (t *Theme) loopColour(track int) int32 {
	if track <= 0 {
		return t.Muted.fg
	}
	list := trackColours
	if t.LightPage {
		list = trackColoursLight
	}
	return list[(track-1)%len(list)]
}
