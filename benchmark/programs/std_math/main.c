#include <math.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define ROUNDS 20000000

static int64_t clamp(int64_t v, int64_t lo, int64_t hi) {
	return v < lo ? lo : v > hi ? hi : v;
}

int main(void) {
	int64_t acc = 0;
	int64_t big = 0;
	for (int64_t i = 1; i <= ROUNDS; i++) {
		int64_t v = i * 37 % 2001 - 1000;
		acc += llabs(v) + clamp(v, -100, 100);
		double x = (double)i * 0.5 - 1000.0;
		if (!isnan(x) && fabs(x) > 10.0) {
			big++;
		}
	}
	printf("%lld %lld\n", (long long)acc, (long long)big);
	return 0;
}
