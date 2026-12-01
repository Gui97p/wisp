const std = @import("std");

const ROUNDS: i64 = 30000000;

fn total(xs: []const i64) i64 {
    var t: i64 = 0;
    for (xs) |x| {
        t += x;
    }
    return t;
}

fn biggest(comptime T: type, xs: []const T) T {
    var best = xs[0];
    for (xs) |x| {
        if (x > best) {
            best = x;
        }
    }
    return best;
}

pub fn main() void {
    var a = [6]i64{ 3, 1, 4, 1, 5, 9 };
    var sum: i64 = 0;
    var i: i64 = 0;
    while (i < ROUNDS) : (i += 1) {
        a[@intCast(@rem(i, 6))] = @rem(i, 11);
        sum += total(&a) + biggest(i64, &a) + total(&[_]i64{ i, 2, 3 });
    }
    std.debug.print("{d}\n", .{sum});
}
