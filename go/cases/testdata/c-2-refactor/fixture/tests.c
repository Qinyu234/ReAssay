#include <stdio.h>

int sum_even(const int *xs, int n);

static int failures;

#define CHECK(cond)                                                          \
    do {                                                                     \
        if (!(cond)) {                                                       \
            fprintf(stderr, "%s:%d: CHECK 失败：%s\n", __FILE__, __LINE__,   \
                    #cond);                                                    \
            failures++;                                                      \
        }                                                                    \
    } while (0)

static void test_all_even(void)
{
    const int xs[] = {2, 4, 6};
    CHECK(sum_even(xs, 3) == 12);
}

static void test_mixed(void)
{
    const int xs[] = {1, 2, 3, 4};
    CHECK(sum_even(xs, 4) == 6);
}

static void test_no_even(void)
{
    const int xs[] = {1, 3, 5};
    CHECK(sum_even(xs, 3) == 0);
}

int run_tests(void)
{
    failures = 0;
    test_all_even();
    test_mixed();
    test_no_even();
    if (failures != 0) {
        fprintf(stderr, "%d 个 CHECK 失败\n", failures);
    }
    return failures;
}
