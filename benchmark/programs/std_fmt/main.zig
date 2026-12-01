const std = @import("std");

const ROUNDS: i64 = 1000000;

pub fn main() !void {
    var buf: [64]u8 = undefined;
    var width: i64 = 0;
    var sum: i64 = 0;
    var written: i64 = 0;
    var i: i64 = 1;
    while (i <= ROUNDS) : (i += 1) {
        const text = try std.fmt.bufPrint(&buf, "{d}", .{i * 7919 - 1000000});
        width += @intCast(text.len);
        sum += try std.fmt.parseInt(i64, text, 10);
    }
    i = 1;
    while (i <= ROUNDS) : (i += 1) {
        const text = try std.fmt.bufPrint(&buf, "{d} {d}", .{ i, i * 3 });
        written += @intCast(text.len);
    }
    std.debug.print("{d} {d} {d}\n", .{ width, sum, written });
}
