const COUNT: usize = 1000000;

fn main() {
    let mut items: Vec<i64> = vec![0; COUNT];
    let mut x: u64 = 88172645463325252;
    for i in 0..COUNT {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        items[i] = (x >> 44) as i64;
    }

    items.sort_unstable();

    let mut ordered: i64 = 0;
    let mut checksum: i64 = 0;
    for i in 1..COUNT {
        if items[i - 1] <= items[i] {
            ordered += 1;
        }
        checksum += items[i] * (i as i64 % 7);
    }
    let mut found: i64 = 0;
    for i in 0..COUNT / 10 {
        if items.binary_search(&items[i * 10]).is_ok() {
            found += 1;
        }
    }
    println!("{} {} {}", ordered, checksum, found);
}
