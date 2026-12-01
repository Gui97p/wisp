const ROUNDS: i64 = 30000000;

fn total(xs: &[i64]) -> i64 {
    let mut t = 0;
    for x in xs {
        t += *x;
    }
    t
}

fn biggest<T: PartialOrd + Copy>(xs: &[T]) -> T {
    let mut best = xs[0];
    for x in xs {
        if *x > best {
            best = *x;
        }
    }
    best
}

fn main() {
    let mut a: [i64; 6] = [3, 1, 4, 1, 5, 9];
    let mut sum: i64 = 0;
    for i in 0..ROUNDS {
        a[(i % 6) as usize] = i % 11;
        sum += total(&a) + biggest(&a) + total(&[i, 2, 3]);
    }
    println!("{}", sum);
}
