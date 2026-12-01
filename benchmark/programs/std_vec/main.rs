const COUNT: i64 = 5000000;
const REPEAT: i32 = 8;

fn main() {
    let mut items: Vec<i64> = Vec::new();
    for i in 0..COUNT {
        items.push(i * 3 % 1000);
    }

    let mut sum: i64 = 0;
    for _ in 0..REPEAT {
        for x in &items {
            sum += *x;
        }
    }

    let mut popped: i64 = 0;
    for _ in 0..1000000 {
        popped += items.pop().unwrap_or(0);
    }
    println!("{} {} {}", sum, popped, items.len());
}
