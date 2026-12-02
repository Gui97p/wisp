const std = @import("std");

const COUNT: i64 = 1000000;
const STEP: u64 = 0x9E3779B97F4A7C15;

pub fn main() !void {
    const allocator = std.heap.page_allocator;
    var m: std.AutoHashMapUnmanaged(u64, i64) = .empty;
    defer m.deinit(allocator);

    var i: i64 = 0;
    while (i < COUNT) : (i += 1) {
        try m.put(allocator, @as(u64, @intCast(i)) *% STEP, i);
    }

    var hits: i64 = 0;
    i = 0;
    while (i < COUNT) : (i += 1) {
        hits += m.get(@as(u64, @intCast(i)) *% STEP) orelse 0;
    }

    var misses: i64 = 0;
    i = COUNT;
    while (i < COUNT * 2) : (i += 1) {
        misses += m.get(@as(u64, @intCast(i)) *% STEP) orelse 1;
    }

    i = 0;
    while (i < COUNT) : (i += 1) {
        if (@rem(i, 2) == 0) {
            _ = m.remove(@as(u64, @intCast(i)) *% STEP);
        }
    }

    var present: i64 = 0;
    i = 0;
    while (i < COUNT) : (i += 1) {
        if (m.contains(@as(u64, @intCast(i)) *% STEP)) {
            present += 1;
        }
    }

    std.debug.print("{d} {d} {d} {d}\n", .{ hits, misses, present, m.count() });
}
