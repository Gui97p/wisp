use std::fmt::Write;

const ROUNDS: i64 = 1000000;

fn main() {
    let mut line = String::new();
    let (mut width, mut sum, mut written) = (0i64, 0i64, 0i64);
    for i in 1..=ROUNDS {
        line.clear();
        write!(line, "{}", i * 7919 - 1000000).unwrap();
        width += line.len() as i64;
        sum += line.parse::<i64>().unwrap();
    }
    for i in 1..=ROUNDS {
        line.clear();
        write!(line, "{} {}", i, i * 3).unwrap();
        written += line.len() as i64;
    }
    println!("{} {} {}", width, sum, written);
}
