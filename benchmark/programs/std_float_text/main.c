#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define ROUNDS 300000

static int shortest(char *buf, size_t size, double x) {
	int n = 0;
	for (int decimals = 0; decimals <= 17; decimals++) {
		n = snprintf(buf, size, "%.*f", decimals, x);
		if (strtod(buf, NULL) == x) {
			break;
		}
	}
	return n;
}

int main(void) {
	char line[400];
	int64_t width = 0;
	int64_t back = 0;
	int64_t fixed = 0;
	for (int i = 1; i <= ROUNDS; i++) {
		double x = (double)i * 0.37;
		width += shortest(line, sizeof line, x);
		double y = strtod(line, NULL);
		back += (int64_t)(y * 100.0 + 0.5);
		fixed += snprintf(line, sizeof line, "%.3f", x);
	}
	printf("%lld %lld %lld\n", (long long)width, (long long)back, (long long)fixed);
	return 0;
}
