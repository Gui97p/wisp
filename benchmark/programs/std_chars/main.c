#include <ctype.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#define SIZE 4194304
#define REPEAT 16

int main(void) {
	unsigned char *buf = malloc(SIZE);
	uint64_t x = 88172645463325252ULL;
	for (int i = 0; i < SIZE; i++) {
		x ^= x << 13;
		x ^= x >> 7;
		x ^= x << 17;
		buf[i] = (unsigned char)(x & 255);
	}
	int64_t digits = 0, alpha = 0, spaces = 0, upper = 0, hex = 0;
	for (int r = 0; r < REPEAT; r++) {
		for (int i = 0; i < SIZE; i++) {
			int c = buf[i];
			if (isdigit(c)) digits++;
			if (isalpha(c)) alpha++;
			if (isspace(c)) spaces++;
			if (isupper(c)) upper++;
			if (isxdigit(c)) hex++;
		}
	}
	printf("%lld %lld %lld %lld %lld\n", (long long)digits, (long long)alpha, (long long)spaces, (long long)upper, (long long)hex);
	free(buf);
	return 0;
}
