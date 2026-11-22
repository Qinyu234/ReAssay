/* sum_even 只把偶数加起来。 */
int sum_even(const int *xs, int n)
{
    int total = 0;
    for (int i = 0; i < n; i++) {
        if (xs[i] % 2 == 0) {
            total += xs[i];
        }
    }
    return total;
}
