#include <stdio.h>
#include <stdint.h>

int main(void) {
    uint64_t x = 88172645463325252ULL, sum = 0;
    for (long i = 0; i < 300000000L; i++) {
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        sum += x;
    }
    printf("%llu\n", (unsigned long long)sum);
    return 0;
}
