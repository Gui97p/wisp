use std::collections::HashMap;

const COUNT: i64 = 1000000;
const STEP: u64 = 0x9E3779B97F4A7C15;

fn main() {
    let mut m: HashMap<u64, i64> = HashMap::new();
    for i in 0..COUNT {
        m.insert((i as u64).wrapping_mul(STEP), i);
    }

    let mut hits: i64 = 0;
    for i in 0..COUNT {
        hits += m.get(&(i as u64).wrapping_mul(STEP)).copied().unwrap_or(0);
    }

    let mut misses: i64 = 0;
    for i in COUNT..COUNT * 2 {
        misses += m.get(&(i as u64).wrapping_mul(STEP)).copied().unwrap_or(1);
    }

    for i in 0..COUNT {
        if i % 2 == 0 {
            m.remove(&(i as u64).wrapping_mul(STEP));
        }
    }

    let mut present: i64 = 0;
    for i in 0..COUNT {
        if m.contains_key(&(i as u64).wrapping_mul(STEP)) {
            present += 1;
        }
    }

    println!("{} {} {} {}", hits, misses, present, m.len());
}
