#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define COUNT 500000
#define CAPACITY (1u << 21)

enum { EMPTY = 0, USED = 1, DELETED = 2 };

typedef struct {
	const char **keys;
	int64_t *values;
	unsigned char *state;
	int64_t live;
} Map;

static uint64_t hash(const char *key) {
	uint64_t h = 0xcbf29ce484222325ULL;
	for (int i = 0; i < 8; i++) {
		h ^= (unsigned char)key[i];
		h *= 0x100000001b3ULL;
	}
	h ^= h >> 33;
	h *= 0xff51afd7ed558ccdULL;
	h ^= h >> 33;
	return h;
}

static void set(Map *m, const char *key, int64_t value) {
	uint64_t i = hash(key) & (CAPACITY - 1);
	long free_slot = -1;
	while (m->state[i] != EMPTY) {
		if (m->state[i] == USED && memcmp(m->keys[i], key, 8) == 0) {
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

static long find(Map *m, const char *key) {
	uint64_t i = hash(key) & (CAPACITY - 1);
	while (m->state[i] != EMPTY) {
		if (m->state[i] == USED && memcmp(m->keys[i], key, 8) == 0) {
			return (long)i;
		}
		i = (i + 1) & (CAPACITY - 1);
	}
	return -1;
}

int main(void) {
	char *text = malloc((size_t)COUNT * 16);
	for (int64_t i = 0; i < COUNT * 2; i++) {
		char *at = text + i * 8;
		at[0] = 'k';
		int64_t n = i;
		for (int d = 0; d < 7; d++) {
			at[7 - d] = (char)('0' + n % 10);
			n /= 10;
		}
	}

	Map m = {malloc(CAPACITY * sizeof(char *)), malloc(CAPACITY * sizeof(int64_t)), calloc(CAPACITY, 1), 0};
	for (int64_t i = 0; i < COUNT; i++) {
		set(&m, text + i * 8, i);
	}

	int64_t hits = 0;
	for (int64_t i = 0; i < COUNT; i++) {
		long at = find(&m, text + i * 8);
		hits += at >= 0 ? m.values[at] : 0;
	}

	int64_t misses = 0;
	for (int64_t i = COUNT; i < COUNT * 2; i++) {
		long at = find(&m, text + i * 8);
		misses += at >= 0 ? m.values[at] : 1;
	}

	for (int64_t i = 0; i < COUNT; i++) {
		if (i % 2 == 0) {
			long at = find(&m, text + i * 8);
			if (at >= 0) {
				m.state[at] = DELETED;
				m.live--;
			}
		}
	}

	int64_t present = 0;
	for (int64_t i = 0; i < COUNT; i++) {
		if (find(&m, text + i * 8) >= 0) {
			present++;
		}
	}

	printf("%lld %lld %lld %lld\n", (long long)hits, (long long)misses, (long long)present, (long long)m.live);
	free(m.keys);
	free(m.values);
	free(m.state);
	free(text);
	return 0;
}
