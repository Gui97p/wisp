#include <stddef.h>

double stats_mean(const double *values, size_t count) {
    double total = 0.0;
    for (size_t i = 0; i < count; i++) {
        total += values[i];
    }
    return count == 0 ? 0.0 : total / (double)count;
}

int stats_clamp(int value, int low, int high) {
    return value < low ? low : value > high ? high : value;
}

int stats_parse_digit(char c) {
    return c >= '0' && c <= '9' ? c - '0' : -1;
}

extern int wisp_score(int value);

int stats_total_score(const int *values, size_t count) {
    int total = 0;
    for (size_t i = 0; i < count; i++) {
        total += wisp_score(values[i]);
    }
    return total;
}

const char *stats_grade(int score) {
    if (score >= 90) return "A";
    if (score >= 70) return "B";
    if (score >= 0) return "C";
    return (const char *)0;
}
