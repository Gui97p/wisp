const ROUNDS: i64 = 20000000;

fn main() {
    let mut acc: i64 = 0;
    let mut big: i64 = 0;
    for i in 1..=ROUNDS {
        let v = i * 37 % 2001 - 1000;
        acc += v.abs() + v.clamp(-100, 100);
        let x = i as f64 * 0.5 - 1000.0;
        if !x.is_nan() && x.abs() > 10.0 {
            big += 1;
        }
    }
    println!("{} {}", acc, big);
}
