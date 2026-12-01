const std = @import("std");

const ROUNDS: i64 = 20000000;

pub fn main() void {
    var acc: i64 = 0;
    var big: i64 = 0;
    var i: i64 = 1;
    while (i <= ROUNDS) : (i += 1) {
        const v: i64 = @rem(i * 37, 2001) - 1000;
        acc += @as(i64, @intCast(@abs(v))) + std.math.clamp(v, -100, 100);
        const x: f64 = @as(f64, @floatFromInt(i)) * 0.5 - 1000.0;
        if (!std.math.isNan(x) and @abs(x) > 10.0) {
            big += 1;
        }
    }
    std.debug.print("{d} {d}\n", .{ acc, big });
}
