const std = @import("std");

const ROUNDS: i64 = 300000;

pub fn main() !void {
    var buf: [400]u8 = undefined;
    var width: i64 = 0;
    var back: i64 = 0;
    var fixed: i64 = 0;
    var i: i64 = 1;
    while (i <= ROUNDS) : (i += 1) {
        const x: f64 = @as(f64, @floatFromInt(i)) * 0.37;
        const text = try std.fmt.bufPrint(&buf, "{d}", .{x});
        width += @intCast(text.len);
        const y = try std.fmt.parseFloat(f64, text);
        back += @intFromFloat(y * 100.0 + 0.5);
        const cut = try std.fmt.bufPrint(&buf, "{d:.3}", .{x});
        fixed += @intCast(cut.len);
    }
    std.debug.print("{d} {d} {d}\n", .{ width, back, fixed });
}
