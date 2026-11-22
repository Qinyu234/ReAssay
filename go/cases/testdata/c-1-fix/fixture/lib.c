/* count_above 数一数严格大于 limit 的元素个数。 */
int count_above(const int *xs, int n, int limit)
{
    int count = 0;
    for (int i = 0; i < n - 1; i++) {
        if (xs[i] > limit) {
            count++;
        }
    }
    return count;
}
