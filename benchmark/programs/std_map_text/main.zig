const std = @import("std");

const COUNT: usize = 500000;

pub fn main() !void {
    const allocator = std.heap.page_allocator;
    const text = try allocator.alloc(u8, COUNT * 16);
    defer allocator.free(text);

    var i: usize = 0;
    while (i < COUNT * 2) : (i += 1) {
        const at = i * 8;
        text[at] = 'k';
        var n = i;
        var d: usize = 0;
        while (d < 7) : (d += 1) {
            text[at + 7 - d] = '0' + @as(u8, @intCast(n % 10));
            n /= 10;
        }
    }

    var m: std.StringHashMapUnmanaged(i64) = .empty;
    defer m.deinit(allocator);

    i = 0;
    while (i < COUNT) : (i += 1) {
        try m.put(allocator, text[i * 8 .. i * 8 + 8], @intCast(i));
    }

    var hits: i64 = 0;
    i = 0;
    while (i < COUNT) : (i += 1) {
        hits += m.get(text[i * 8 .. i * 8 + 8]) orelse 0;
    }

    var misses: i64 = 0;
    i = COUNT;
    while (i < COUNT * 2) : (i += 1) {
        misses += m.get(text[i * 8 .. i * 8 + 8]) orelse 1;
    }

    i = 0;
    while (i < COUNT) : (i += 1) {
        if (i % 2 == 0) {
            _ = m.remove(text[i * 8 .. i * 8 + 8]);
        }
    }

    var present: i64 = 0;
    i = 0;
    while (i < COUNT) : (i += 1) {
        if (m.contains(text[i * 8 .. i * 8 + 8])) {
            present += 1;
        }
    }

    std.debug.print("{d} {d} {d} {d}\n", .{ hits, misses, present, m.count() });
}
