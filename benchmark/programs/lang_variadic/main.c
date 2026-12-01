#include <stdint.h>
#include <stdio.h>

#define ROUNDS 30000000

static int64_t total(const int64_t *xs, int n) {
	int64_t t = 0;
	for (int i = 0; i < n; i++) {
		t += xs[i];
	}
	return t;
}

static int64_t biggest(const int64_t *xs, int n) {
	int64_t best = xs[0];
	for (int i = 0; i < n; i++) {
		if (xs[i] > best) {
			best = xs[i];
		}
	}
	return best;
}

int main(void) {
	int64_t a[6] = {3, 1, 4, 1, 5, 9};
	int64_t sum = 0;
	for (int64_t i = 0; i < ROUNDS; i++) {
		a[i % 6] = i % 11;
		int64_t rest[3] = {i, 2, 3};
		sum += total(a, 6) + biggest(a, 6) + total(rest, 3);
	}
	printf("%lld\n", (long long)sum);
	return 0;
}
