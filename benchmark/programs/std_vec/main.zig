const std = @import("std");

const COUNT: i64 = 5000000;
const REPEAT: i32 = 8;

pub fn main() !void {
    const allocator = std.heap.page_allocator;
    var items: std.ArrayList(i64) = .empty;
    defer items.deinit(allocator);

    var i: i64 = 0;
    while (i < COUNT) : (i += 1) {
        try items.append(allocator, @rem(i * 3, 1000));
    }

    var sum: i64 = 0;
    var r: i32 = 0;
    while (r < REPEAT) : (r += 1) {
        for (items.items) |x| {
            sum += x;
        }
    }

    var popped: i64 = 0;
    var k: i32 = 0;
    while (k < 1000000) : (k += 1) {
        popped += items.pop() orelse 0;
    }
    std.debug.print("{d} {d} {d}\n", .{ sum, popped, items.items.len });
}
