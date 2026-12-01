const ROUNDS: i64 = 3000000;
const MOD: i64 = 1000003;

#[derive(Clone, Copy)]
struct Mat {
    cell: [i64; 16],
}

fn identity() -> Mat {
    let mut m = Mat { cell: [0; 16] };
    for i in 0..4 {
        m.cell[i * 5] = 1;
    }
    m
}

fn step(k: i64) -> Mat {
    let mut m = Mat { cell: [0; 16] };
    for i in 0..16 {
        m.cell[i] = (i as i64 * k) % 7;
    }
    m.cell[0] = k % 5 + 1;
    m
}

fn mul(a: Mat, b: Mat) -> Mat {
    let mut r = Mat { cell: [0; 16] };
    for i in 0..4 {
        for j in 0..4 {
            let mut s = 0;
            for k in 0..4 {
                s += a.cell[i * 4 + k] * b.cell[k * 4 + j];
            }
            r.cell[i * 4 + j] = s % MOD;
        }
    }
    r
}

fn divmod(a: i64, b: i64) -> (i64, i64) {
    (a / b, a % b)
}

fn main() {
    let mut acc = identity();
    let mut sum: i64 = 0;
    for i in 1..=ROUNDS {
        acc = mul(acc, step(i));
        let (q, r) = divmod(acc.cell[5] + i, 7);
        sum += q + r;
    }
    let mut trace: i64 = 0;
    for i in 0..4 {
        trace += acc.cell[i * 5];
    }
    println!("{} {}", trace, sum);
}
