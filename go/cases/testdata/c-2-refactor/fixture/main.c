#include <stdio.h>

int sum_even(const int *xs, int n);
int run_tests(void);

int main(void)
{
    const int xs[] = {2, 3, 4, 5};
    printf("%d\n", sum_even(xs, 4));
    if (run_tests() != 0) {
        fprintf(stderr, "c-2-refactor: 测试没通过\n");
        return 1;
    }
    printf("c-2-refactor: 全部通过\n");
    return 0;
}
