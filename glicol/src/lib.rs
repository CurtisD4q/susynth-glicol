//! Glicol's engine behind a plain C interface.
//!
//! susynth-glicol compiles this crate to WebAssembly (wasm32-wasip1) and runs
//! it inside wazero. The host calls the `gl_*` functions below; nothing here
//! calls out, so the engine can make sound and nothing else.
//!
//! There are two engines. `main` is the one that is heard. `scratch` takes
//! each change first: code that does not parse, or names a sample or a
//! reference that is not there, is refused with its message and `main` goes
//! on playing what it had.
//!
//! All calls come from one thread.

use glicol::{Engine, EngineError};
use std::cell::RefCell;

/// Frames in one block. Glicol renders whole blocks only.
pub const BLOCK: usize = 128;

struct Host {
    main: Engine<BLOCK>,
    scratch: Engine<BLOCK>,
    out: [f32; BLOCK * 2],
    err: Vec<u8>,
    // The chains that are heard (those whose names do not start with ~), in
    // the order of their names, and each one's own sound for the last block.
    chains: Vec<String>,
    names: Vec<u8>,
    taps: Vec<f32>,
    changed: bool,
    generation: u32,
    sr: u32,
    bpm: f32,
    seed: u32,
    clock: usize,
}

impl Host {
    fn new() -> Self {
        let mut h = Host {
            main: Engine::new(),
            scratch: Engine::new(),
            out: [0.0; BLOCK * 2],
            err: Vec::new(),
            chains: Vec::new(),
            names: Vec::new(),
            taps: Vec::new(),
            changed: false,
            generation: 0,
            sr: 44100,
            bpm: 120.0,
            seed: 42,
            clock: 0,
        };
        // The host decides when a change lands; Glicol's own wait for the
        // next bar is turned off.
        h.main.livecoding = false;
        h.scratch.livecoding = false;
        h
    }
}

thread_local! {
    static HOST: RefCell<Host> = RefCell::new(Host::new());
}

fn with<R>(f: impl FnOnce(&mut Host) -> R) -> R {
    HOST.with(|h| f(&mut h.borrow_mut()))
}

/// The message for an error, as `line<TAB>column<TAB>words`. Line and column
/// count from 1; both are 0 when the error has no place in the code.
fn describe(e: EngineError) -> String {
    match e {
        EngineError::ParsingError(v) => {
            let (line, col) = match v.line_col {
                pest::error::LineColLocation::Pos(p) => p,
                pest::error::LineColLocation::Span(p, _) => p,
            };
            let words = match &v.variant {
                pest::error::ErrorVariant::ParsingError {
                    positives,
                    negatives,
                } => {
                    if positives.is_empty() && negatives.is_empty() {
                        "this is not Glicol".to_string()
                    } else if negatives.is_empty() {
                        format!("expected {positives:?}")
                    } else {
                        format!("expected {positives:?}, and not {negatives:?}")
                    }
                }
                pest::error::ErrorVariant::CustomError { message } => message.clone(),
            };
            format!("{line}\t{col}\t{words}")
        }
        EngineError::NonExistReference(name) => {
            format!("0\t0\tthere is no chain called {name}")
        }
        EngineError::NonExsitSample(name) => {
            format!("0\t0\tthere is no sample called {name}")
        }
    }
}

/// Room for `len` bytes inside the engine's memory, for the host to write
/// code, names and samples into. Give it back with `gl_free`.
#[no_mangle]
pub extern "C" fn gl_alloc(len: usize) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(len.max(1));
    let p = v.as_mut_ptr();
    std::mem::forget(v);
    p
}

/// Gives back what `gl_alloc` gave.
///
/// # Safety
/// `ptr` and `len` must be those of one `gl_alloc` call, not yet freed.
#[no_mangle]
pub unsafe extern "C" fn gl_free(ptr: *mut u8, len: usize) {
    drop(Vec::from_raw_parts(ptr, 0, len.max(1)));
}

/// Starts again from nothing: no code, no samples, the given sample rate,
/// tempo and random seed.
#[no_mangle]
pub extern "C" fn gl_init(sample_rate: u32, bpm: f32, seed: u32) {
    with(|h| {
        *h = Host::new();
        (h.sr, h.bpm, h.seed) = (sample_rate, bpm, seed);
        for e in [&mut h.main, &mut h.scratch] {
            e.set_sr(sample_rate as usize);
            e.set_bpm(bpm);
            e.set_seed(seed as usize);
        }
    })
}

/// Forgets the code and starts the clock again from nothing, keeping the
/// sample rate, the tempo, the seed and every sample added.
#[no_mangle]
pub extern "C" fn gl_clear() {
    with(|h| {
        let samples = h.main.samples_dict.clone();
        let (sr, bpm, seed, wait) = (h.sr, h.bpm, h.seed, h.main.livecoding);
        *h = Host::new();
        (h.sr, h.bpm, h.seed) = (sr, bpm, seed);
        for e in [&mut h.main, &mut h.scratch] {
            e.set_sr(sr as usize);
            e.set_bpm(bpm);
            e.set_seed(seed as usize);
            e.samples_dict.clone_from(&samples);
        }
        h.main.livecoding = wait;
        // The chains are gone: the host must read their names again.
        h.generation = h.generation.wrapping_add(0x10000);
    })
}

/// Says when new code is taken in while other code plays: at the next bar
/// line of Glicol's own clock (1, Glicol's way: a new `seq` then starts in
/// step with those already playing), or with the next block (0).
#[no_mangle]
pub extern "C" fn gl_wait_for_bar(wait: u32) {
    with(|h| h.main.livecoding = wait != 0)
}

/// Frames in one block from `gl_process`.
#[no_mangle]
pub extern "C" fn gl_block() -> u32 {
    BLOCK as u32
}

/// Changes the tempo, from the next block on.
#[no_mangle]
pub extern "C" fn gl_set_bpm(bpm: f32) {
    with(|h| {
        h.bpm = bpm;
        h.main.set_bpm(bpm);
        h.scratch.set_bpm(bpm);
    })
}

/// Takes new code. Returns 0 when it is good, and the next `gl_process`
/// plays it. Otherwise returns the length of the message at `gl_error`, and
/// what was playing carries on unchanged.
///
/// # Safety
/// `ptr` must point to `len` bytes of UTF-8.
#[no_mangle]
pub unsafe extern "C" fn gl_update(ptr: *const u8, len: usize) -> u32 {
    let bytes = std::slice::from_raw_parts(ptr, len);
    with(|h| {
        h.err.clear();
        let code = match std::str::from_utf8(bytes) {
            Ok(c) => c,
            Err(_) => {
                h.err.extend_from_slice(b"0\t0\tthe code is not UTF-8 text");
                return h.err.len() as u32;
            }
        };
        h.scratch.update_with_code(code);
        if let Err(e) = h.scratch.update() {
            h.err.extend_from_slice(describe(e).as_bytes());
            return h.err.len() as u32;
        }
        h.main.update_with_code(code);
        h.changed = true;
        0
    })
}

/// Where the last refused change's message is. Its length is what
/// `gl_update` returned.
#[no_mangle]
pub extern "C" fn gl_error() -> *const u8 {
    with(|h| h.err.as_ptr())
}

/// Renders one block and returns where it is: `gl_block()` frames of
/// interleaved stereo, 32-bit floats. The memory is the engine's and is
/// written again by the next call.
///
/// Each heard chain's own sound for the same block is at `gl_taps`; the
/// chains add up to this block.
#[no_mangle]
pub extern "C" fn gl_process() -> *const f32 {
    with(|h| {
        // Glicol takes new code in with this block, or, when it waits for
        // the bar, with the block that reaches the next bar line of its
        // clock. This is its own test, kept in step here because Glicol does
        // not say when it has taken a change.
        let bar = ((240.0 / h.bpm * h.sr as f32) as usize).max(1);
        let takes = h.changed && (!h.main.livecoding || (h.clock + BLOCK) % bar <= BLOCK);
        h.clock += BLOCK;
        let (bufs, _) = h.main.next_block(vec![]);
        let (l, r) = (&bufs[0], &bufs[1]);
        for i in 0..BLOCK {
            h.out[2 * i] = l[i];
            h.out[2 * i + 1] = r[i];
        }
        if takes {
            // The chains may differ.
            h.changed = false;
            h.chains = h
                .main
                .index_info
                .keys()
                .filter(|k| !k.contains('~'))
                .cloned()
                .collect();
            h.chains.sort();
            h.names = h.chains.join("\n").into_bytes();
            h.taps.resize(h.chains.len() * BLOCK * 2, 0.0);
            h.generation = h.generation.wrapping_add(1);
        }
        for (c, name) in h.chains.iter().enumerate() {
            let tap = &mut h.taps[c * BLOCK * 2..(c + 1) * BLOCK * 2];
            let Some(end) = h.main.index_info.get(name).and_then(|chain| chain.last()) else {
                tap.fill(0.0);
                continue;
            };
            // A chain that ends in one channel is heard on both, as Glicol's
            // own output has it.
            let bufs = &h.main.context.graph[*end].buffers;
            let (l, r) = (&bufs[0], bufs.get(1).unwrap_or(&bufs[0]));
            for i in 0..BLOCK {
                tap[2 * i] = l[i];
                tap[2 * i + 1] = r[i];
            }
        }
        h.out.as_ptr()
    })
}

/// A number that changes each time a block takes in new code: the host
/// reads the chains' names again when it does.
#[no_mangle]
pub extern "C" fn gl_generation() -> u32 {
    with(|h| h.generation)
}

/// How many chains are heard.
#[no_mangle]
pub extern "C" fn gl_chain_count() -> u32 {
    with(|h| h.chains.len() as u32)
}

/// The heard chains' names, in order, with a newline between.
#[no_mangle]
pub extern "C" fn gl_chain_names() -> *const u8 {
    with(|h| h.names.as_ptr())
}

/// The length of `gl_chain_names` in bytes.
#[no_mangle]
pub extern "C" fn gl_chain_names_len() -> u32 {
    with(|h| h.names.len() as u32)
}

/// Each chain's own sound for the last block, one after another in the
/// order of `gl_chain_names`: `gl_block()` frames of interleaved stereo
/// each.
#[no_mangle]
pub extern "C" fn gl_taps() -> *const f32 {
    with(|h| h.taps.as_ptr())
}

/// Adds a sample that `sp` can play by name (`sp \name`). `data` holds
/// `floats` 32-bit floats: with two channels, the whole left channel and
/// then the whole right one, as Glicol's sampler reads them. The sample
/// stays for as long as the engine does.
///
/// # Safety
/// `name` must point to `name_len` bytes of UTF-8, and `data` to `floats`
/// floats.
#[no_mangle]
pub unsafe extern "C" fn gl_add_sample(
    name: *const u8,
    name_len: usize,
    data: *const f32,
    floats: usize,
    channels: u32,
    sample_rate: u32,
) -> u32 {
    let Ok(name) = std::str::from_utf8(std::slice::from_raw_parts(name, name_len)) else {
        return 1;
    };
    // Glicol keeps a 'static reference to a sample, so it is copied once
    // and never freed.
    let kept: &'static [f32] = Box::leak(
        std::slice::from_raw_parts(data, floats)
            .to_vec()
            .into_boxed_slice(),
    );
    let name = format!("\\{}", name.trim_start_matches('\\'));
    with(|h| {
        for e in [&mut h.main, &mut h.scratch] {
            e.add_sample(&name, kept, channels as usize, sample_rate as usize);
        }
    });
    0
}

#[cfg(test)]
mod tests {
    use super::*;

    fn update(code: &str) -> Result<(), String> {
        let n = unsafe { gl_update(code.as_ptr(), code.len()) } as usize;
        if n == 0 {
            return Ok(());
        }
        let msg = unsafe { std::slice::from_raw_parts(gl_error(), n) };
        Err(String::from_utf8(msg.to_vec()).unwrap())
    }

    fn render(blocks: usize) -> Vec<f32> {
        let mut out = Vec::new();
        for _ in 0..blocks {
            let p = gl_process();
            out.extend_from_slice(unsafe { std::slice::from_raw_parts(p, BLOCK * 2) });
        }
        out
    }

    fn peak(v: &[f32]) -> f32 {
        v.iter().fold(0.0, |m, x| m.max(x.abs()))
    }

    #[test]
    fn plays_a_sine() {
        gl_init(48000, 120.0, 42);
        update("o: sin 440 >> mul 0.5").unwrap();
        let v = render(40);
        assert!((peak(&v) - 0.5).abs() < 0.01, "peak {}", peak(&v));
        // 440 Hz at 48 kHz: the left channel crosses zero upward 440 times a
        // second.
        let left: Vec<f32> = v.iter().step_by(2).copied().collect();
        let ups = left
            .windows(2)
            .filter(|w| w[0] < 0.0 && w[1] >= 0.0)
            .count();
        let want = 440.0 * left.len() as f32 / 48000.0;
        assert!(
            (ups as f32 - want).abs() <= 1.0,
            "{ups} crossings, want {want}"
        );
    }

    #[test]
    fn a_seq_plays_every_step() {
        // One bar at 120 BPM is 2 s; four steps fall half a second apart.
        gl_init(48000, 120.0, 42);
        update("o: seq 60 72 60 67").unwrap();
        let v = render(48000 * 2 / BLOCK);
        let hits: Vec<usize> = v
            .iter()
            .step_by(2)
            .enumerate()
            .filter(|(_, x)| **x != 0.0)
            .map(|(i, _)| i)
            .collect();
        assert_eq!(hits.len(), 4, "triggers at {hits:?}");
        for (k, at) in hits.iter().enumerate() {
            let want = k * 24000;
            assert!(at.abs_diff(want) <= 1, "step {k} at {at}, want {want}");
        }
    }

    #[test]
    fn bad_code_is_refused_and_the_music_carries_on() {
        gl_init(48000, 120.0, 42);
        update("o: sin 220 >> mul 0.25").unwrap();
        render(4);
        let msg = update("o: sin 220 >> nosuchnode 3").unwrap_err();
        let mut parts = msg.splitn(3, '\t');
        assert_eq!(parts.next(), Some("1"), "{msg}");
        assert!(parts.next().unwrap().parse::<usize>().unwrap() > 1, "{msg}");
        assert!(!parts.next().unwrap().is_empty());
        let v = render(8);
        assert!((peak(&v) - 0.25).abs() < 0.01, "peak {}", peak(&v));
    }

    #[test]
    fn a_missing_sample_is_named() {
        gl_init(48000, 120.0, 42);
        let msg = update("o: seq 60 >> sp \\nothere").unwrap_err();
        assert!(msg.contains("nothere"), "{msg}");
    }

    #[test]
    fn an_added_sample_plays() {
        gl_init(48000, 120.0, 42);
        let click = [0.5f32; 64];
        let name = "click";
        assert_eq!(
            unsafe {
                gl_add_sample(
                    name.as_ptr(),
                    name.len(),
                    click.as_ptr(),
                    click.len(),
                    1,
                    48000,
                )
            },
            0
        );
        update("o: seq 60 >> sp \\click").unwrap();
        let v = render(4);
        assert!(peak(&v) > 0.1, "peak {}", peak(&v));
    }

    #[test]
    fn the_same_seed_gives_the_same_sound() {
        let code = "o: noiz 42 >> mul 0.1";
        gl_init(48000, 120.0, 7);
        update(code).unwrap();
        let a = render(8);
        gl_init(48000, 120.0, 7);
        update(code).unwrap();
        let b = render(8);
        assert_eq!(a, b);
    }

    #[test]
    fn the_chains_add_up_to_the_mix() {
        gl_init(48000, 120.0, 42);
        let code = "lead: sin 440 >> mul 0.2 >> pan ~lfo\n\
                    bass: saw 55 >> lpf 300.0 1.0 >> mul 0.3\n\
                    ~lfo: sin 2 >> mul 0.5 >> add 0.5\n\
                    drums: seq 60 60 >> bd 0.2 >> mul ~lfo";
        update(code).unwrap();
        for block in 0..20 {
            let mix = unsafe { std::slice::from_raw_parts(gl_process(), BLOCK * 2) }.to_vec();
            assert_eq!(gl_chain_count(), 3);
            let names = unsafe {
                std::slice::from_raw_parts(gl_chain_names(), gl_chain_names_len() as usize)
            };
            assert_eq!(names, b"bass\ndrums\nlead");
            let taps = unsafe { std::slice::from_raw_parts(gl_taps(), 3 * BLOCK * 2) };
            for i in 0..BLOCK * 2 {
                let sum: f32 = (0..3).map(|c| taps[c * BLOCK * 2 + i]).sum();
                assert!(
                    (sum - mix[i]).abs() < 1e-5,
                    "block {block} sample {i}: {sum} vs {}",
                    mix[i]
                );
            }
            assert!(peak(&taps[..BLOCK * 2]) > 0.0 && peak(&taps[2 * BLOCK * 2..]) > 0.0);
        }
        let before = gl_generation();
        update("only: sin 220 >> mul 0.1").unwrap();
        gl_process();
        assert_ne!(gl_generation(), before);
        assert_eq!(gl_chain_count(), 1);
    }

    #[test]
    fn a_change_can_wait_for_the_bar() {
        gl_init(48000, 120.0, 42);
        gl_wait_for_bar(1);
        update("a: sin 220 >> mul 0.1").unwrap();
        gl_process(); // the first code is taken at once
        assert_eq!(gl_chain_count(), 1);
        let first = gl_generation();
        update("a: sin 220 >> mul 0.1\nb: sin 330 >> mul 0.1").unwrap();
        // One bar is 96000 frames: 750 blocks. The second chain is heard
        // from the block that reaches the bar line, and not before.
        let mut landed = None;
        for block in 1..800 {
            gl_process();
            let two = gl_chain_count() == 2;
            if two && landed.is_none() {
                landed = Some(block);
                assert_ne!(gl_generation(), first);
                let taps = unsafe { std::slice::from_raw_parts(gl_taps(), 2 * BLOCK * 2) };
                assert!(peak(&taps[BLOCK * 2..]) > 0.0, "the new chain is silent");
            }
        }
        assert_eq!(landed, Some(749));
    }

    #[test]
    fn clearing_keeps_the_samples() {
        gl_init(48000, 120.0, 42);
        let click = [0.5f32; 64];
        let name = "click";
        unsafe { gl_add_sample(name.as_ptr(), name.len(), click.as_ptr(), 64, 1, 48000) };
        update("o: seq 60 >> sp \\click").unwrap();
        render(2);
        let before = gl_generation();
        gl_clear();
        assert_ne!(gl_generation(), before);
        assert_eq!(peak(&render(2)), 0.0);
        update("o: seq 60 >> sp \\click").unwrap();
        assert!(peak(&render(2)) > 0.1);
    }
}
