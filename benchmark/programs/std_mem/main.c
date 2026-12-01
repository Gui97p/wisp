#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define ROUNDS 1000000

int main(void) {
	int64_t total = 0;
	for (int64_t i = 1; i <= ROUNDS; i++) {
		int64_t n = 16 + (i & 255);
		unsigned char *a = malloc((size_t)n);
		memset(a, 7, (size_t)n);
		unsigned char *b = malloc((size_t)n);
		memcpy(b, a, (size_t)n);
		total += (int64_t)b[n - 1] + n;
		free(a);
		free(b);
	}
	printf("%lld\n", (long long)total);
	return 0;
}
