//! susynth-glicol-module: the keys of every hash table, given to the build.
//!
//! aHash, built with `compile-time-rng` (as rhai asks), picks eight random
//! numbers while it is compiled and keys every hash table with them. So no
//! two builds of the engine were the same file, and since Glicol adds up
//! its nodes' sound in the order a hash table gives them, no two sounded
//! the same to the last bit.
//!
//! Here the keys are read, while this is compiled, from the environment
//! variable `SUSYNTH_GLICOL_HASH_KEYS`: eight numbers of sixteen hex
//! digits, with commas between them. build.sh gives each engine the keys
//! of the engine susynth carried before its source came here, so each
//! sounds as that one did. Without the variable (cargo test) the keys are
//! aHash's own fixed ones.

use crate::random_state::{PI2, PI_U64X4};

const fn parse(s: &str) -> [[u64; 4]; 2] {
    let b = s.as_bytes();
    assert!(b.len() == 8 * 16 + 7, "SUSYNTH_GLICOL_HASH_KEYS: eight numbers of sixteen hex digits, with commas between");
    let mut out = [[0u64; 4]; 2];
    let mut k = 0;
    while k < 8 {
        let mut v = 0u64;
        let mut i = 0;
        while i < 16 {
            let c = b[k * 17 + i];
            let d = match c {
                b'0'..=b'9' => c - b'0',
                b'a'..=b'f' => c - b'a' + 10,
                _ => panic!("SUSYNTH_GLICOL_HASH_KEYS: not a small hex digit"),
            };
            v = (v << 4) | d as u64;
            i += 1;
        }
        if k < 7 {
            assert!(b[k * 17 + 16] == b',', "SUSYNTH_GLICOL_HASH_KEYS: a comma between the numbers");
        }
        out[k / 4][k % 4] = v;
        k += 1;
    }
    out
}

pub(crate) const KEYS: [[u64; 4]; 2] = match option_env!("SUSYNTH_GLICOL_HASH_KEYS") {
    Some(s) => parse(s),
    None => [PI_U64X4, PI2],
};
