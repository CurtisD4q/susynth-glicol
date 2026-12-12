package synth

// Sonic Pi names mapped onto susynth-glicol's own voices. Everything is still
// synthesised here, so a Sonic Pi synth plays the closest susynth-glicol voice: the
// names work, the timbre is susynth-glicol's.

// SonicSynth is one Sonic Pi synth name: the tone voice it plays, or a drum
// for the sc808 drum synths.
type SonicSynth struct {
	Name, Wave, Drum, Desc string
}

// SonicSynths lists the Sonic Pi synth names susynth-glicol accepts.
var SonicSynths = []SonicSynth{
	{"beep", "sine", "", "pure sine (Sonic Pi's default)"},
	{"sine", "sine", "", "pure sine"},
	{"mod_sine", "sine", "", "sine"},
	{"mod_beep", "sine", "", "sine"},
	{"saw", "saw", "", "saw, gently low-passed"},
	{"mod_saw", "saw", "", "saw"},
	{"tb303", "tb303", "", "Roland TB-303 style bass (Sonic Pi's design)"},
	{"zawa", "zawa", "", "sync saw wobble (Sonic Pi's design)"},
	{"growl", "growl", "", "growling saw and sine (Sonic Pi's design)"},
	{"winwood_lead", "winwood_lead", "", "Winwood lead (Sonic Pi's design)"},
	{"bass_foundation", "bass_foundation", "", "saw bass (Sonic Pi's design)"},
	{"bass_highend", "bass_highend", "", "driven saw bass (Sonic Pi's design)"},
	{"dsaw", "dsaw", "", "two saws a tenth of a semitone apart"},
	{"mod_dsaw", "dsaw", "", "two detuned saws"},
	{"supersaw", "supersaw", "", "supersaw (Sonic Pi's design)"},
	{"prophet", "prophet", "", "pulse-width-modulated pulses, Prophet-style"},
	{"blade", "blade", "", "saw with vibrato through violin formants"},
	{"hoover", "hoover", "", "the rave hoover (Sonic Pi's design)"},
	{"tech_saws", "tech_saws", "", "stereo detuned saws through a reverb (Sonic Pi's design)"},
	{"square", "square", "", "square, low-passed"},
	{"pulse", "square", "", "square"},
	{"subpulse", "subpulse", "", "pulse with a sub sine (Sonic Pi's design)"},
	{"dpulse", "dpulse", "", "two pulses a tenth of a semitone apart"},
	{"mod_pulse", "square", "", "square"},
	{"chipbass", "chipbass", "", "chiptune triangle bass (Sonic Pi's design)"},
	{"chiplead", "chiplead", "", "chiptune pulse lead (Sonic Pi's design)"},
	{"tri", "tri", "", "triangle"},
	{"dtri", "dtri", "", "two triangles a tenth of a semitone apart"},
	{"mod_tri", "tri", "", "triangle"},
	{"fm", "fm", "", "two-operator FM"},
	{"mod_fm", "fm", "", "FM"},
	{"pretty_bell", "bell", "", "sine-partial bell"},
	{"dull_bell", "dullbell", "", "dull sine-partial bell"},
	{"pluck", "pluck", "", "plucked string"},
	{"piano", "piano", "", "piano fitted to Sonic Pi's (MdaPiano) partials"},
	{"kalimba", "kalimba", "", "kalimba (Sonic Pi's design)"},
	{"hollow", "hollow", "", "breathy noise through narrow band-passes"},
	{"organ_tonewheel", "organ_tonewheel", "", "tonewheel organ with drawbars and rotary speaker (Sonic Pi's design)"},
	{"rodeo", "rodeo", "", "rodeo (Sonic Pi's design)"},
	{"dark_ambience", "ambience", "", "dark ringing noise pad"},
	{"noise", "sp_noise", "", "white noise (Sonic Pi's design)"},
	{"pnoise", "sp_pnoise", "", "pink noise (Sonic Pi's design)"},
	{"bnoise", "sp_bnoise", "", "brown noise (Sonic Pi's design)"},
	{"gnoise", "sp_gnoise", "", "gray noise (Sonic Pi's design)"},
	{"cnoise", "sp_cnoise", "", "clip noise (Sonic Pi's design)"},
	{"chipnoise", "chipnoise", "", "NES-style noise (Sonic Pi's design)"},
	{"sc808_bassdrum", "sc808_bassdrum", "", "808 kick (Sonic Pi's design)"},
	{"sc808_snare", "sc808_snare", "", "808 snare (Sonic Pi's design)"},
	{"sc808_clap", "sc808_clap", "", "808 clap (Sonic Pi's design)"},
	{"sc808_closed_hihat", "sc808_closed_hihat", "", "808 closed hat (Sonic Pi's design)"},
	{"sc808_open_hihat", "sc808_open_hihat", "", "808 open hat (Sonic Pi's design)"},
	{"sc808_rimshot", "sc808_rimshot", "", "808 rim (Sonic Pi's design)"},
	{"sc808_tomlo", "sc808_tomlo", "", "808 tom (Sonic Pi's design)"},
	{"sc808_tommid", "sc808_tommid", "", "808 tom (Sonic Pi's design)"},
	{"sc808_tomhi", "sc808_tomhi", "", "808 tom (Sonic Pi's design)"},
	{"sc808_cowbell", "sc808_cowbell", "", "808 cowbell (Sonic Pi's design)"},
	// Stand-ins for Sonic Pi synths susynth-glicol has no voice of its own for yet,
	// so code that uses them still plays.
	{"rhodey", "rhodey", "", "Rhodes electric piano (Sonic Pi's design)"},
	{"gabberkick", "gabberkick", "", "gabber kick (Sonic Pi's design)"},
	{"sc808_claves", "sc808_claves", "", "808 claves (Sonic Pi's design)"},
	{"sc808_congalo", "sc808_congalo", "", "808 low conga (Sonic Pi's design)"},
	{"sc808_congamid", "sc808_congamid", "", "808 mid conga (Sonic Pi's design)"},
	{"sc808_congahi", "sc808_congahi", "", "808 high conga (Sonic Pi's design)"},
	{"sc808_cymbal", "sc808_cymbal", "", "808 cymbal (Sonic Pi's design)"},
	{"sc808_maracas", "sc808_maracas", "", "808 maracas (Sonic Pi's design)"},
	{"sound_in", "sound_in", "", "live audio in, one channel (input: 1 or 2)"},
	{"sound_in_stereo", "sound_in_stereo", "", "live audio in, stereo"},
}

// SonicSample is a built-in Sonic Pi sample name and the drum that plays it.
type SonicSample struct{ Name, Drum string }

// SonicSamples lists the Sonic Pi sample names that have a built-in drum.
var SonicSamples = func() []SonicSample {
	var out []SonicSample
	add := func(drum string, names ...string) {
		for _, n := range names {
			out = append(out, SonicSample{n, drum})
		}
	}
	add("bd", "bd_haus", "bd_808", "bd_ada", "bd_pure", "bd_zum", "bd_gas", "bd_sone", "bd_zome", "bd_boom",
		"bd_klub", "bd_fat", "bd_tek", "bd_mehackit", "bd_chip", "bd_jazz", "bd_ada", "drum_heavy_kick",
		"drum_bass_hard", "drum_bass_soft")
	add("sn", "drum_snare_hard", "drum_snare_soft", "sn_dub", "sn_dolf", "sn_zome", "sn_generic",
		"elec_snare", "elec_hi_snare", "elec_mid_snare", "elec_lo_snare", "elec_filt_snare")
	add("cp", "perc_snap", "perc_snap2", "elec_hollow_kick")
	add("hh", "drum_cymbal_closed", "drum_cymbal_pedal", "hat_cab", "hat_raw", "hat_zap", "hat_snap",
		"hat_tap", "hat_bdu", "hat_gnu", "hat_zild", "hat_hier", "hat_yosh", "hat_psych", "hat_cats",
		"hat_star", "hat_gem", "hat_len", "hat_metal", "hat_sci", "hat_gump", "hat_mess", "hat_noiz")
	add("oh", "drum_cymbal_open", "drum_cymbal_hard", "drum_cymbal_soft", "drum_splash_hard", "drum_splash_soft")
	add("tom", "drum_tom_lo_hard", "drum_tom_lo_soft")
	add("tom:4", "drum_tom_mid_hard", "drum_tom_mid_soft")
	add("tom:8", "drum_tom_hi_hard", "drum_tom_hi_soft")
	add("cb", "drum_cowbell")
	add("rim", "elec_blip", "elec_blip2", "elec_tick", "elec_ping", "elec_pop", "elec_beep", "elec_plip",
		"elec_twip", "elec_triangle", "perc_bell")
	seen := map[string]bool{}
	uniq := out[:0]
	for _, s := range out {
		if !seen[s.Name] {
			seen[s.Name] = true
			uniq = append(uniq, s)
		}
	}
	return uniq
}()
