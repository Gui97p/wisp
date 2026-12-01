use std::fmt::Write;

const ROUNDS: i64 = 300000;

fn main() {
    let mut line = String::new();
    let mut width: i64 = 0;
    let mut back: i64 = 0;
    let mut fixed: i64 = 0;
    for i in 1..=ROUNDS {
        let x = i as f64 * 0.37;
        line.clear();
        write!(line, "{}", x).unwrap();
        width += line.len() as i64;
        let y: f64 = line.parse().unwrap();
        back += (y * 100.0 + 0.5) as i64;
        line.clear();
        write!(line, "{:.3}", x).unwrap();
        fixed += line.len() as i64;
    }
    println!("{} {} {}", width, back, fixed);
}
