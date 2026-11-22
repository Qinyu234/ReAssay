#include <stdio.h>

int count_above(const int *xs, int n, int limit);

static int failures;

#define CHECK(cond)                                                          \
    do {                                                                     \
        if (!(cond)) {                                                       \
            fprintf(stderr, "%s:%d: CHECK 失败：%s\n", __FILE__, __LINE__,   \
                    #cond);                                                    \
            failures++;                                                      \
        }                                                                    \
    } while (0)

static void test_all_above(void)
{
    const int xs[] = {6, 7, 8};
    CHECK(count_above(xs, 3, 5) == 3);
}

static void test_last_element_counts(void)
{
    const int xs[] = {1, 2, 9};
    CHECK(count_above(xs, 3, 5) == 1);
}

static void test_none_above(void)
{
    const int xs[] = {1, 2, 3};
    CHECK(count_above(xs, 3, 5) == 0);
}

int run_tests(void)
{
    failures = 0;
    test_all_above();
    test_last_element_counts();
    test_none_above();
    if (failures != 0) {
        fprintf(stderr, "%d 个 CHECK 失败\n", failures);
    }
    return failures;
}
