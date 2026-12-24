//! Times Glicol natively playing a set: beside `susynth-glicol bench`,
//! which times the same in WebAssembly, it says what the sandbox costs.
//!
//!     cargo run --release --example bench -- set.glicol [seconds]
//!
//! Glicol's samples are stood in for (a click): what is timed is Glicol.

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let Some(path) = args.first() else {
        eprintln!("usage: bench set.glicol [seconds]");
        std::process::exit(2);
    };
    let code = std::fs::read_to_string(path).unwrap_or_else(|e| {
        eprintln!("bench: {path}: {e}");
        std::process::exit(1)
    });
    let seconds: f32 = args.get(1).and_then(|s| s.parse().ok()).unwrap_or(16.0);
    let b = glicol_host::tools::bench(&code, seconds, 0.01).unwrap_or_else(|e| {
        eprintln!("{path}: {e}");
        std::process::exit(1)
    });
    let ms = |d: std::time::Duration| format!("{:.2} ms", d.as_secs_f64() * 1000.0);
    println!("set           {path} ({:.0}s, steps of 10 ms, native)", b.seconds);
    println!("start         {}", ms(b.start));
    println!("run           {}", ms(b.run));
    println!("run again     {} (while playing, as ^E)", ms(b.again));
    println!(
        "step          median {}, 99% {}, worst {} ({} steps)",
        ms(b.percentile(0.5)),
        ms(b.percentile(0.99)),
        ms(b.percentile(1.0)),
        b.steps.len()
    );
    println!("load          {:.1}% of real time", 100.0 * b.load());
}
