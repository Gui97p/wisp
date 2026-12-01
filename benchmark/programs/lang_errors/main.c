#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>

#define ROUNDS 40000000

enum { FAULT_NONE = 0, FAULT_ODD = 1, FAULT_BIG = 2 };

static int check(int64_t i, int64_t *out) {
	if (i % 4 == 3) {
		return FAULT_ODD;
	}
	if (i % 1000 == 0) {
		return FAULT_BIG;
	}
	*out = i * 2;
	return FAULT_NONE;
}

static bool find(int64_t i, int64_t *out) {
	if (i % 5 == 0) {
		return false;
	}
	*out = i / 5;
	return true;
}

static int pass(int64_t i, int64_t *out) {
	int64_t v;
	int fault = check(i, &v);
	if (fault != FAULT_NONE) {
		return fault;
	}
	*out = v + 1;
	return FAULT_NONE;
}

int main(void) {
	int64_t ok = 0, odd = 0, big = 0, total = 0, missing = 0;
	for (int64_t i = 1; i <= ROUNDS; i++) {
		int64_t v = 0;
		int fault = pass(i, &v);
		if (fault == FAULT_NONE) {
			ok++;
			total += v;
		} else if (fault == FAULT_ODD) {
			odd++;
		} else {
			big++;
		}
		int64_t found;
		missing += find(i, &found) ? found : -1;
	}
	printf("%lld %lld %lld %lld %lld\n", (long long)ok, (long long)odd, (long long)big, (long long)total, (long long)missing);
	return 0;
}
