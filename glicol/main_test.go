package glicol

import (
	"os"
	"testing"

	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// Glicol's reader tells an effect from a plug-in by its name, and learns
// the names from the program. These tests read sets as a susynth with the
// Sonic Pi module added reads them: its effects, and the program's own
// routing, as they were named when this source came here.
var effectNames = []string{
	"autotuner", "band_eq", "bitcrusher", "bpf", "compressor", "distortion",
	"echo", "eq", "filter", "flanger", "gverb", "hpf",
	"ixi_techno", "krush", "level", "lpf", "mono", "nbpf",
	"nhpf", "nlpf", "normaliser", "nrbpf", "nrhpf", "nrlpf",
	"octaver", "pan", "panslicer", "ping_pong", "pitch_shift", "rbpf",
	"record", "reverb", "rhpf", "ring_mod", "rlpf", "scope_out",
	"slicer", "sound_out", "sound_out_stereo", "tanh", "tremolo", "vowel",
	"whammy", "wobble",
}

func TestMain(m *testing.M) {
	songmodel.EffectNames = func() []string { return effectNames }
	os.Exit(m.Run())
}
