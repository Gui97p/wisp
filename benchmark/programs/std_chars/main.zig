const std = @import("std");

const SIZE: usize = 4194304;
const REPEAT: usize = 16;

pub fn main() !void {
    const allocator = std.heap.page_allocator;
    const buf = try allocator.alloc(u8, SIZE);
    defer allocator.free(buf);

    var x: u64 = 88172645463325252;
    for (buf) |*b| {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        b.* = @intCast(x & 255);
    }
    var digits: i64 = 0;
    var alpha: i64 = 0;
    var spaces: i64 = 0;
    var upper: i64 = 0;
    var hex: i64 = 0;
    var r: usize = 0;
    while (r < REPEAT) : (r += 1) {
        for (buf) |c| {
            if (std.ascii.isDigit(c)) digits += 1;
            if (std.ascii.isAlphabetic(c)) alpha += 1;
            if (std.ascii.isWhitespace(c)) spaces += 1;
            if (std.ascii.isUpper(c)) upper += 1;
            if (std.ascii.isHex(c)) hex += 1;
        }
    }
    std.debug.print("{d} {d} {d} {d} {d}\n", .{ digits, alpha, spaces, upper, hex });
}
