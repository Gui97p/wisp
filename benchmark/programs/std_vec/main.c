#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define COUNT 5000000
#define REPEAT 8

typedef struct {
	int64_t *items;
	int64_t len;
	int64_t cap;
} Vec;

static void append(Vec *v, int64_t x) {
	if (v->len == v->cap) {
		v->cap = v->cap ? v->cap * 2 : 8;
		v->items = realloc(v->items, (size_t)v->cap * sizeof(int64_t));
	}
	v->items[v->len++] = x;
}

int main(void) {
	Vec items = {0};
	for (int64_t i = 0; i < COUNT; i++) {
		append(&items, i * 3 % 1000);
	}

	int64_t sum = 0;
	for (int r = 0; r < REPEAT; r++) {
		for (int64_t i = 0; i < items.len; i++) {
			sum += items.items[i];
		}
	}

	int64_t popped = 0;
	for (int i = 0; i < 1000000; i++) {
		popped += items.len > 0 ? items.items[--items.len] : 0;
	}
	printf("%lld %lld %lld\n", (long long)sum, (long long)popped, (long long)items.len);
	free(items.items);
	return 0;
}
