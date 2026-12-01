#include <stdint.h>
#include <stdio.h>

#define ROUNDS 3000000
#define MOD 1000003

typedef struct {
	int64_t cell[16];
} Mat;

typedef struct {
	int64_t q;
	int64_t r;
} DivMod;

static Mat identity(void) {
	Mat m = {{0}};
	for (int i = 0; i < 4; i++) {
		m.cell[i * 5] = 1;
	}
	return m;
}

static Mat step(int64_t k) {
	Mat m;
	for (int i = 0; i < 16; i++) {
		m.cell[i] = (i * k) % 7;
	}
	m.cell[0] = k % 5 + 1;
	return m;
}

static Mat mul(Mat a, Mat b) {
	Mat r;
	for (int i = 0; i < 4; i++) {
		for (int j = 0; j < 4; j++) {
			int64_t s = 0;
			for (int k = 0; k < 4; k++) {
				s += a.cell[i * 4 + k] * b.cell[k * 4 + j];
			}
			r.cell[i * 4 + j] = s % MOD;
		}
	}
	return r;
}

static DivMod divmod(int64_t a, int64_t b) {
	DivMod d = {a / b, a % b};
	return d;
}

int main(void) {
	Mat acc = identity();
	int64_t sum = 0;
	for (int64_t i = 1; i <= ROUNDS; i++) {
		acc = mul(acc, step(i));
		DivMod d = divmod(acc.cell[5] + i, 7);
		sum += d.q + d.r;
	}
	int64_t trace = 0;
	for (int i = 0; i < 4; i++) {
		trace += acc.cell[i * 5];
	}
	printf("%lld %lld\n", (long long)trace, (long long)sum);
	return 0;
}
