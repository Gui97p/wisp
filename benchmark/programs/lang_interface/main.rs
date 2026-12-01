const COUNT: usize = 1024;
const ROUNDS: i64 = 40000;

trait Shape {
    fn area(&self) -> i64;
    fn grow(&mut self, by: i64);
}

struct Square {
    side: i64,
}

impl Shape for Square {
    fn area(&self) -> i64 {
        self.side * self.side
    }
    fn grow(&mut self, by: i64) {
        self.side = (self.side + by) % 97 + 1;
    }
}

struct Rect {
    w: i64,
    h: i64,
}

impl Shape for Rect {
    fn area(&self) -> i64 {
        self.w * self.h
    }
    fn grow(&mut self, by: i64) {
        self.w = (self.w + by) % 89 + 1;
        self.h = (self.h + 2 * by) % 83 + 1;
    }
}

fn main() {
    let mut shapes: Vec<Box<dyn Shape>> = Vec::with_capacity(COUNT);
    for i in 0..COUNT as i64 {
        if i % 2 == 0 {
            shapes.push(Box::new(Square { side: i % 50 + 1 }));
        } else {
            shapes.push(Box::new(Rect { w: i % 40 + 1, h: i % 30 + 1 }));
        }
    }

    let mut total: i64 = 0;
    for round in 0..ROUNDS {
        for shape in shapes.iter_mut() {
            total += shape.area();
            shape.grow(round % 5 + 1);
        }
    }
    println!("{}", total);
}
