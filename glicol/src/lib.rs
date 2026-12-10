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
}

impl Host {
    fn new() -> Self {
        let mut h = Host {
            main: Engine::new(),
            scratch: Engine::new(),
            out: [0.0; BLOCK * 2],
            err: Vec::new(),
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
        for e in [&mut h.main, &mut h.scratch] {
            e.set_sr(sample_rate as usize);
            e.set_bpm(bpm);
            e.set_seed(seed as usize);
        }
    })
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
#[no_mangle]
pub extern "C" fn gl_process() -> *const f32 {
    with(|h| {
        let (bufs, _) = h.main.next_block(vec![]);
        let (l, r) = (&bufs[0], &bufs[1]);
        for i in 0..BLOCK {
            h.out[2 * i] = l[i];
            h.out[2 * i + 1] = r[i];
        }
        h.out.as_ptr()
    })
}

/// Adds a sample that `sp` can play by name (`sp \name`). `data` holds
/// `floats` 32-bit floats, interleaved when there are two channels. The
/// sample stays for as long as the engine does.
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
    let kept: &'static [f32] =
        Box::leak(std::slice::from_raw_parts(data, floats).to_vec().into_boxed_slice());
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
        let ups = left.windows(2).filter(|w| w[0] < 0.0 && w[1] >= 0.0).count();
        let want = 440.0 * left.len() as f32 / 48000.0;
        assert!((ups as f32 - want).abs() <= 1.0, "{ups} crossings, want {want}");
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
            unsafe { gl_add_sample(name.as_ptr(), name.len(), click.as_ptr(), click.len(), 1, 48000) },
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
}
