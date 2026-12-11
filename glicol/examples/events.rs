//! Prints what the shim tells susynth-glicol while a set plays: the heard
//! chains whenever they change, and every note.
//!
//!     cargo run --example events -- set.glicol [seconds] [then.glicol]
//!
//! With a second set, it is given halfway through, as ^E does. Glicol's
//! samples are stood in for (a click): what is followed is Glicol.

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let Some(path) = args.first() else {
        eprintln!("usage: events set.glicol [seconds] [then.glicol]");
        std::process::exit(2);
    };
    let read = |p: &str| {
        std::fs::read_to_string(p).unwrap_or_else(|e| {
            eprintln!("events: {p}: {e}");
            std::process::exit(1)
        })
    };
    let code = read(path);
    let seconds = args.get(1).and_then(|s| s.parse().ok()).unwrap_or(8.0);
    let then = args.get(2).map(|p| read(p));
    print!("{}", glicol_host::tools::events(&code, seconds, then.as_deref()));
}
