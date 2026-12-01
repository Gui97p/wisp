const std = @import("std");

const ROUNDS: i64 = 40000000;

const Fault = error{ Odd, Big };

fn check(i: i64) Fault!i64 {
    if (@rem(i, 4) == 3) return error.Odd;
    if (@rem(i, 1000) == 0) return error.Big;
    return i * 2;
}

fn find(i: i64) ?i64 {
    if (@rem(i, 5) == 0) return null;
    return @divTrunc(i, 5);
}

fn pass(i: i64) Fault!i64 {
    const v = try check(i);
    return v + 1;
}

pub fn main() void {
    var ok: i64 = 0;
    var odd: i64 = 0;
    var big: i64 = 0;
    var total: i64 = 0;
    var missing: i64 = 0;
    var i: i64 = 1;
    while (i <= ROUNDS) : (i += 1) {
        if (pass(i)) |v| {
            ok += 1;
            total += v;
        } else |e| {
            if (e == error.Odd) {
                odd += 1;
            } else {
                big += 1;
            }
        }
        missing += find(i) orelse -1;
    }
    std.debug.print("{d} {d} {d} {d} {d}\n", .{ ok, odd, big, total, missing });
}
