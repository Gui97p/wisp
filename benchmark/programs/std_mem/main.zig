const std = @import("std");

const ROUNDS: usize = 1000000;

pub fn main() !void {
    const allocator = std.heap.smp_allocator;
    var total: usize = 0;
    var i: usize = 1;
    while (i <= ROUNDS) : (i += 1) {
        const n = 16 + (i & 255);
        const a = try allocator.alloc(u8, n);
        @memset(a, 7);
        const b = try allocator.alloc(u8, n);
        @memcpy(b, a);
        total += @as(usize, b[n - 1]) + n;
        allocator.free(a);
        allocator.free(b);
    }
    std.debug.print("{d}\n", .{total});
}
