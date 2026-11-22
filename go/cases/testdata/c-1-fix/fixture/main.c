#include <stdio.h>

int count_above(const int *xs, int n, int limit);
int run_tests(void);

int main(void)
{
    const int xs[] = {3, 8, 1, 9};
    printf("%d\n", count_above(xs, 4, 5));
    if (run_tests() != 0) {
        fprintf(stderr, "c-1-fix: 测试没通过\n");
        return 1;
    }
    printf("c-1-fix: 全部通过\n");
    return 0;
}
