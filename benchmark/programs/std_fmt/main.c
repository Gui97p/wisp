#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define ROUNDS 1000000

int main(void) {
	char line[64];
	int64_t width = 0, sum = 0, written = 0;
	for (int64_t i = 1; i <= ROUNDS; i++) {
		int n = snprintf(line, sizeof line, "%lld", (long long)(i * 7919 - 1000000));
		width += n;
		sum += strtoll(line, NULL, 10);
	}
	for (int64_t i = 1; i <= ROUNDS; i++) {
		written += snprintf(line, sizeof line, "%lld %lld", (long long)i, (long long)(i * 3));
	}
	printf("%lld %lld %lld\n", (long long)width, (long long)sum, (long long)written);
	return 0;
}
