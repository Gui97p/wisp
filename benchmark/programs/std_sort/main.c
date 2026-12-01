#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define COUNT 1000000

static int compare(const void *a, const void *b) {
	int64_t x = *(const int64_t *)a;
	int64_t y = *(const int64_t *)b;
	return (x > y) - (x < y);
}

int main(void) {
	int64_t *items = malloc(COUNT * sizeof(int64_t));
	uint64_t x = 88172645463325252ULL;
	for (int i = 0; i < COUNT; i++) {
		x ^= x << 13;
		x ^= x >> 7;
		x ^= x << 17;
		items[i] = (int64_t)(x >> 44);
	}

	qsort(items, COUNT, sizeof(int64_t), compare);

	int64_t ordered = 0;
	int64_t checksum = 0;
	for (int i = 1; i < COUNT; i++) {
		if (items[i - 1] <= items[i]) {
			ordered++;
		}
		checksum += items[i] * (i % 7);
	}
	int64_t found = 0;
	for (int i = 0; i < COUNT / 10; i++) {
		int64_t want = items[i * 10];
		if (bsearch(&want, items, COUNT, sizeof(int64_t), compare) != NULL) {
			found++;
		}
	}
	printf("%lld %lld %lld\n", (long long)ordered, (long long)checksum, (long long)found);
	free(items);
	return 0;
}
