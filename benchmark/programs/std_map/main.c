#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define COUNT 1000000
#define STEP 0x9E3779B97F4A7C15ULL
#define CAPACITY (1u << 22)

enum { EMPTY = 0, USED = 1, DELETED = 2 };

typedef struct {
	uint64_t *keys;
	int64_t *values;
	unsigned char *state;
	int64_t live;
} Map;

static uint64_t spread(uint64_t key) {
	return (key * 0x9E3779B97F4A7C15ULL) >> 40;
}

static void set(Map *m, uint64_t key, int64_t value) {
	uint64_t i = spread(key) & (CAPACITY - 1);
	long free_slot = -1;
	while (m->state[i] != EMPTY) {
		if (m->state[i] == USED && m->keys[i] == key) {
			m->values[i] = value;
			return;
		}
		if (m->state[i] == DELETED && free_slot < 0) {
			free_slot = (long)i;
		}
		i = (i + 1) & (CAPACITY - 1);
	}
	if (free_slot >= 0) {
		i = (uint64_t)free_slot;
	}
	m->keys[i] = key;
	m->values[i] = value;
	m->state[i] = USED;
	m->live++;
}

static long find(Map *m, uint64_t key) {
	uint64_t i = spread(key) & (CAPACITY - 1);
	while (m->state[i] != EMPTY) {
		if (m->state[i] == USED && m->keys[i] == key) {
			return (long)i;
		}
		i = (i + 1) & (CAPACITY - 1);
	}
	return -1;
}

int main(void) {
	Map m = {malloc(CAPACITY * sizeof(uint64_t)), malloc(CAPACITY * sizeof(int64_t)), calloc(CAPACITY, 1), 0};
	for (int64_t i = 0; i < COUNT; i++) {
		set(&m, (uint64_t)i * STEP, i);
	}

	int64_t hits = 0;
	for (int64_t i = 0; i < COUNT; i++) {
		long at = find(&m, (uint64_t)i * STEP);
		hits += at >= 0 ? m.values[at] : 0;
	}

	int64_t misses = 0;
	for (int64_t i = COUNT; i < COUNT * 2; i++) {
		long at = find(&m, (uint64_t)i * STEP);
		misses += at >= 0 ? m.values[at] : 1;
	}

	for (int64_t i = 0; i < COUNT; i++) {
		if (i % 2 == 0) {
			long at = find(&m, (uint64_t)i * STEP);
			if (at >= 0) {
				m.state[at] = DELETED;
				m.live--;
			}
		}
	}

	int64_t present = 0;
	for (int64_t i = 0; i < COUNT; i++) {
		if (find(&m, (uint64_t)i * STEP) >= 0) {
			present++;
		}
	}

	printf("%lld %lld %lld %lld\n", (long long)hits, (long long)misses, (long long)present, (long long)m.live);
	free(m.keys);
	free(m.values);
	free(m.state);
	return 0;
}
