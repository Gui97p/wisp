const ROUNDS: usize = 1000000;

fn main() {
    let mut total: usize = 0;
    for i in 1..=ROUNDS {
        let n = 16 + (i & 255);
        let a = vec![7u8; n];
        let mut b = vec![0u8; n];
        b.copy_from_slice(&a);
        total += b[n - 1] as usize + n;
    }
    println!("{}", total);
}
