const std = @import("std");

const COUNT: usize = 1000000;

pub fn main() !void {
    const allocator = std.heap.page_allocator;
    const items = try allocator.alloc(i64, COUNT);
    defer allocator.free(items);

    var x: u64 = 88172645463325252;
    for (items) |*item| {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        item.* = @intCast(x >> 44);
    }

    std.mem.sort(i64, items, {}, std.sort.asc(i64));

    var ordered: i64 = 0;
    var checksum: i64 = 0;
    var i: usize = 1;
    while (i < COUNT) : (i += 1) {
        if (items[i - 1] <= items[i]) {
            ordered += 1;
        }
        checksum += items[i] * @as(i64, @intCast(i % 7));
    }
    var found: i64 = 0;
    var k: usize = 0;
    while (k < COUNT / 10) : (k += 1) {
        if (std.sort.binarySearch(i64, items, items[k * 10], order) != null) {
            found += 1;
        }
    }
    std.debug.print("{d} {d} {d}\n", .{ ordered, checksum, found });
}

fn order(want: i64, item: i64) std.math.Order {
    return std.math.order(want, item);
}
