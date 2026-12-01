const std = @import("std");

const ROUNDS: i64 = 3000000;
const MOD: i64 = 1000003;

const Mat = struct {
    cell: [16]i64,
};

const DivMod = struct {
    q: i64,
    r: i64,
};

fn identity() Mat {
    var m = Mat{ .cell = [_]i64{0} ** 16 };
    var i: usize = 0;
    while (i < 4) : (i += 1) {
        m.cell[i * 5] = 1;
    }
    return m;
}

fn step(k: i64) Mat {
    var m: Mat = undefined;
    var i: usize = 0;
    while (i < 16) : (i += 1) {
        m.cell[i] = @rem(@as(i64, @intCast(i)) * k, 7);
    }
    m.cell[0] = @rem(k, 5) + 1;
    return m;
}

fn mul(a: Mat, b: Mat) Mat {
    var r: Mat = undefined;
    var i: usize = 0;
    while (i < 4) : (i += 1) {
        var j: usize = 0;
        while (j < 4) : (j += 1) {
            var s: i64 = 0;
            var k: usize = 0;
            while (k < 4) : (k += 1) {
                s += a.cell[i * 4 + k] * b.cell[k * 4 + j];
            }
            r.cell[i * 4 + j] = @rem(s, MOD);
        }
    }
    return r;
}

fn divmod(a: i64, b: i64) DivMod {
    return .{ .q = @divTrunc(a, b), .r = @rem(a, b) };
}

pub fn main() void {
    var acc = identity();
    var sum: i64 = 0;
    var i: i64 = 1;
    while (i <= ROUNDS) : (i += 1) {
        acc = mul(acc, step(i));
        const d = divmod(acc.cell[5] + i, 7);
        sum += d.q + d.r;
    }
    var trace: i64 = 0;
    var t: usize = 0;
    while (t < 4) : (t += 1) {
        trace += acc.cell[t * 5];
    }
    std.debug.print("{d} {d}\n", .{ trace, sum });
}
