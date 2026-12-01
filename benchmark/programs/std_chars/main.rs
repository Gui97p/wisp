const SIZE: usize = 4194304;
const REPEAT: usize = 16;

fn is_space(c: u8) -> bool {
    c == b' ' || (b'\t'..=b'\r').contains(&c)
}

fn main() {
    let mut buf = vec![0u8; SIZE];
    let mut x: u64 = 88172645463325252;
    for i in 0..SIZE {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        buf[i] = (x & 255) as u8;
    }
    let (mut digits, mut alpha, mut spaces, mut upper, mut hex) = (0i64, 0i64, 0i64, 0i64, 0i64);
    for _ in 0..REPEAT {
        for &c in &buf {
            if c.is_ascii_digit() {
                digits += 1;
            }
            if c.is_ascii_alphabetic() {
                alpha += 1;
            }
            if is_space(c) {
                spaces += 1;
            }
            if c.is_ascii_uppercase() {
                upper += 1;
            }
            if c.is_ascii_hexdigit() {
                hex += 1;
            }
        }
    }
    println!("{} {} {} {} {}", digits, alpha, spaces, upper, hex);
}
