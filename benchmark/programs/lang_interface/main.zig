const std = @import("std");

const COUNT = 1024;
const ROUNDS: i64 = 40000;

const Shape = struct {
    ptr: *anyopaque,
    areaFn: *const fn (*anyopaque) i64,
    growFn: *const fn (*anyopaque, i64) void,

    fn area(self: Shape) i64 {
        return self.areaFn(self.ptr);
    }

    fn grow(self: Shape, by: i64) void {
        self.growFn(self.ptr, by);
    }
};

const Square = struct {
    side: i64,

    fn area(ptr: *anyopaque) i64 {
        const s: *Square = @ptrCast(@alignCast(ptr));
        return s.side * s.side;
    }

    fn grow(ptr: *anyopaque, by: i64) void {
        const s: *Square = @ptrCast(@alignCast(ptr));
        s.side = @rem(s.side + by, 97) + 1;
    }

    fn shape(self: *Square) Shape {
        return .{ .ptr = self, .areaFn = area, .growFn = grow };
    }
};

const Rect = struct {
    w: i64,
    h: i64,

    fn area(ptr: *anyopaque) i64 {
        const r: *Rect = @ptrCast(@alignCast(ptr));
        return r.w * r.h;
    }

    fn grow(ptr: *anyopaque, by: i64) void {
        const r: *Rect = @ptrCast(@alignCast(ptr));
        r.w = @rem(r.w + by, 89) + 1;
        r.h = @rem(r.h + 2 * by, 83) + 1;
    }

    fn shape(self: *Rect) Shape {
        return .{ .ptr = self, .areaFn = area, .growFn = grow };
    }
};

var squares: [COUNT]Square = undefined;
var rects: [COUNT]Rect = undefined;
var shapes: [COUNT]Shape = undefined;

pub fn main() void {
    var i: usize = 0;
    while (i < COUNT) : (i += 1) {
        const n: i64 = @intCast(i);
        squares[i] = .{ .side = @rem(n, 50) + 1 };
        rects[i] = .{ .w = @rem(n, 40) + 1, .h = @rem(n, 30) + 1 };
        shapes[i] = if (i % 2 == 0) squares[i].shape() else rects[i].shape();
    }

    var total: i64 = 0;
    var round: i64 = 0;
    while (round < ROUNDS) : (round += 1) {
        for (shapes) |shape| {
            total += shape.area();
            shape.grow(@rem(round, 5) + 1);
        }
    }
    std.debug.print("{d}\n", .{total});
}
