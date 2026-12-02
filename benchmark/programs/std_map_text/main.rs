use std::collections::HashMap;

const COUNT: usize = 500000;

fn main() {
    let mut text = vec![0u8; COUNT * 16];
    for i in 0..COUNT * 2 {
        let at = i * 8;
        text[at] = b'k';
        let mut n = i;
        for d in 0..7 {
            text[at + 7 - d] = b'0' + (n % 10) as u8;
            n /= 10;
        }
    }
    let key = |i: usize| std::str::from_utf8(&text[i * 8..i * 8 + 8]).unwrap();

    let mut m: HashMap<&str, i64> = HashMap::new();
    for i in 0..COUNT {
        m.insert(key(i), i as i64);
    }

    let mut hits: i64 = 0;
    for i in 0..COUNT {
        hits += m.get(key(i)).copied().unwrap_or(0);
    }

    let mut misses: i64 = 0;
    for i in COUNT..COUNT * 2 {
        misses += m.get(key(i)).copied().unwrap_or(1);
    }

    for i in 0..COUNT {
        if i % 2 == 0 {
            m.remove(key(i));
        }
    }

    let mut present: i64 = 0;
    for i in 0..COUNT {
        if m.contains_key(key(i)) {
            present += 1;
        }
    }

    println!("{} {} {} {}", hits, misses, present, m.len());
}
