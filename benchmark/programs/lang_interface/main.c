#include <stdint.h>
#include <stdio.h>

#define COUNT 1024
#define ROUNDS 40000

typedef struct {
	int64_t (*area)(void *self);
	void (*grow)(void *self, int64_t by);
} ShapeTable;

typedef struct {
	void *self;
	const ShapeTable *table;
} Shape;

typedef struct {
	int64_t side;
} Square;

typedef struct {
	int64_t w;
	int64_t h;
} Rect;

static int64_t square_area(void *self) {
	Square *s = self;
	return s->side * s->side;
}

static void square_grow(void *self, int64_t by) {
	Square *s = self;
	s->side = (s->side + by) % 97 + 1;
}

static int64_t rect_area(void *self) {
	Rect *r = self;
	return r->w * r->h;
}

static void rect_grow(void *self, int64_t by) {
	Rect *r = self;
	r->w = (r->w + by) % 89 + 1;
	r->h = (r->h + 2 * by) % 83 + 1;
}

static const ShapeTable square_table = {square_area, square_grow};
static const ShapeTable rect_table = {rect_area, rect_grow};

int main(void) {
	static Square squares[COUNT];
	static Rect rects[COUNT];
	static Shape shapes[COUNT];
	for (int i = 0; i < COUNT; i++) {
		squares[i].side = i % 50 + 1;
		rects[i].w = i % 40 + 1;
		rects[i].h = i % 30 + 1;
		if (i % 2 == 0) {
			shapes[i] = (Shape){&squares[i], &square_table};
		} else {
			shapes[i] = (Shape){&rects[i], &rect_table};
		}
	}

	int64_t total = 0;
	for (int round = 0; round < ROUNDS; round++) {
		for (int i = 0; i < COUNT; i++) {
			total += shapes[i].table->area(shapes[i].self);
			shapes[i].table->grow(shapes[i].self, round % 5 + 1);
		}
	}
	printf("%lld\n", (long long)total);
	return 0;
}
