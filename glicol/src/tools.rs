//! Tools that run the shim natively, with no WebAssembly in between, for
//! the people working on it (`examples/bench.rs`, `examples/events.rs`).
//! They drive the shim through the same `gl_*` functions the host calls,
//! so what they see is what susynth-glicol sees.

use crate::*;
use std::fmt::Write;
use std::time::{Duration, Instant};

/// The sample rate the tools run at, as susynth-glicol's.
pub const RATE: u32 = 48000;

/// Glicol's refusal of some code, as the shim says it: line, column, words.
pub fn update(code: &str) -> Result<(), String> {
    let n = unsafe { gl_update(code.as_ptr(), code.len()) };
    if n == 0 {
        return Ok(());
    }
    let e = unsafe { std::slice::from_raw_parts(gl_error(), n as usize) };
    let mut parts = String::from_utf8_lossy(e).splitn(3, '\t').map(String::from).collect::<Vec<_>>();
    let words = parts.pop().unwrap_or_default();
    Err(match parts.as_slice() {
        [line, col] if line != "0" => format!("line {line}, column {col}: {words}"),
        _ => words,
    })
}

/// The tempo a set asks for in a `// bpm N` comment, or 120.
pub fn bpm(code: &str) -> f32 {
    for line in code.lines() {
        let l = line.trim();
        if let Some(rest) = l.strip_prefix("//") {
            let rest = rest.trim();
            if let Some(n) = rest.strip_prefix("bpm") {
                if let Ok(v) = n.trim_start_matches(':').trim().parse::<f32>() {
                    if (20.0..=999.0).contains(&v) {
                        return v;
                    }
                }
            }
        }
    }
    120.0
}

/// Gives the shim a stand-in for every sample the code names (`sp \name`):
/// a click and a second of silence, mono. The tools time and follow
/// Glicol, not the samples, which the host reads from its own files.
pub fn stand_in_samples(code: &str) {
    let mut sound = vec![0.0f32; RATE as usize];
    sound[0] = 1.0;
    let mut names: Vec<String> = Vec::new();
    for (i, _) in code.match_indices('\\') {
        let name: String = code[i + 1..].chars().take_while(|c| c.is_ascii_alphanumeric() || *c == '_' || *c == '-').collect();
        if !name.is_empty() && !names.contains(&name) {
            names.push(name);
        }
    }
    for name in names {
        unsafe { gl_add_sample(name.as_ptr(), name.len(), sound.as_ptr(), sound.len(), 1, RATE) };
    }
}

fn text(ptr: *const u8, len: u32) -> String {
    String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(ptr, len as usize) }).into_owned()
}

/// Everything the shim tells the host while code plays for `seconds`: the
/// heard chains whenever they change, and every note, each on a line with
/// the frame it happens on. With `then`, that code is given halfway (as ^E
/// does) and the line says whether Glicol took it. Notes and chains are
/// exact in any build, unlike the sound itself, so the lines can be kept and
/// compared.
pub fn events(code: &str, seconds: f32, then: Option<&str>) -> String {
    let mut out = String::new();
    let bpm = bpm(code);
    gl_init(RATE, bpm, 42);
    stand_in_samples(code);
    if let Err(e) = update(code) {
        writeln!(out, "0 refused {e}").unwrap();
        return out;
    }
    let blocks = (seconds * RATE as f32) as usize / BLOCK;
    let (mut gen, mut voices) = (u32::MAX, Vec::<String>::new());
    let mut names: Vec<String> = Vec::new();
    for b in 0..blocks {
        let at = b * BLOCK;
        if b == blocks / 2 {
            if let Some(then) = then {
                stand_in_samples(then);
                match update(then) {
                    Ok(()) => writeln!(out, "{at} change").unwrap(),
                    Err(e) => writeln!(out, "{at} refused {e}").unwrap(),
                }
            }
        }
        gl_process();
        if gl_generation() != gen {
            gen = gl_generation();
            names = text(gl_chain_names(), gl_chain_names_len()).split('\n').filter(|s| !s.is_empty()).map(String::from).collect();
            voices = text(gl_voices(), gl_voices_len()).split('\n').map(String::from).collect();
            writeln!(out, "{at} chains {}", names.join(" ")).unwrap();
        }
        let n = gl_note_count() as usize;
        let notes = unsafe { std::slice::from_raw_parts(gl_notes(), n * 4) };
        let mut lines: Vec<(usize, String)> = notes
            .chunks(4)
            .map(|q| {
                let chain = names.get(q[0] as usize).map(String::as_str).unwrap_or("?");
                let voice = voices.get(q[3] as usize).map(|v| v.replace('\t', " ")).unwrap_or_default();
                (at + q[1] as usize, format!("{} note {} {:.2} {}", at + q[1] as usize, chain, q[2], voice))
            })
            .collect();
        lines.sort();
        for (_, l) in lines {
            writeln!(out, "{l}").unwrap();
        }
    }
    out
}

/// What a bench found: how long each part of playing a set took.
#[derive(Debug)]
pub struct Bench {
    pub start: Duration,
    pub run: Duration,
    pub again: Duration,
    pub steps: Vec<Duration>,
    pub seconds: f32,
}

impl Bench {
    /// A step's time at a fraction of the way through them all, slowest last.
    pub fn percentile(&self, p: f64) -> Duration {
        let mut s = self.steps.clone();
        s.sort();
        s[((p * s.len() as f64) as usize).min(s.len() - 1)]
    }

    /// The share of real time the steps took.
    pub fn load(&self) -> f64 {
        self.steps.iter().sum::<Duration>().as_secs_f64() / self.seconds as f64
    }
}

/// Times Glicol, natively, playing code for `seconds` in steps of `step`
/// seconds of sound (whole blocks): starting, taking the code, taking it
/// again halfway (as ^E does), and each step. Beside susynth-glicol bench,
/// which times the same in WebAssembly, it says what the sandbox costs.
pub fn bench(code: &str, seconds: f32, step: f32) -> Result<Bench, String> {
    let t = Instant::now();
    gl_init(RATE, bpm(code), 42);
    let start = t.elapsed();
    stand_in_samples(code);
    let t = Instant::now();
    update(code)?;
    let run = t.elapsed();
    let per = ((step * RATE as f32) as usize / BLOCK).max(1);
    let steps_n = ((seconds * RATE as f32) as usize / (per * BLOCK)).max(1);
    let mut b = Bench { start, run, again: Duration::ZERO, steps: Vec::with_capacity(steps_n), seconds: (steps_n * per * BLOCK) as f32 / RATE as f32 };
    for i in 0..steps_n {
        if i == steps_n / 2 {
            let t = Instant::now();
            update(code)?;
            b.again = t.elapsed();
        }
        let t = Instant::now();
        for _ in 0..per {
            gl_process();
        }
        b.steps.push(t.elapsed());
    }
    Ok(b)
}
