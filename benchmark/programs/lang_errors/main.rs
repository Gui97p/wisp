const ROUNDS: i64 = 40000000;

#[derive(PartialEq)]
enum Fault {
    Odd,
    Big,
}

fn check(i: i64) -> Result<i64, Fault> {
    if i % 4 == 3 {
        return Err(Fault::Odd);
    }
    if i % 1000 == 0 {
        return Err(Fault::Big);
    }
    Ok(i * 2)
}

fn find(i: i64) -> Option<i64> {
    if i % 5 == 0 {
        return None;
    }
    Some(i / 5)
}

fn pass(i: i64) -> Result<i64, Fault> {
    let v = check(i)?;
    Ok(v + 1)
}

fn main() {
    let (mut ok, mut odd, mut big, mut total, mut missing) = (0i64, 0i64, 0i64, 0i64, 0i64);
    for i in 1..=ROUNDS {
        match pass(i) {
            Ok(v) => {
                ok += 1;
                total += v;
            }
            Err(e) if e == Fault::Odd => odd += 1,
            Err(_) => big += 1,
        }
        missing += find(i).unwrap_or(-1);
    }
    println!("{} {} {} {} {}", ok, odd, big, total, missing);
}
