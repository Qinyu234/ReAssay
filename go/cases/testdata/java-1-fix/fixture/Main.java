public final class Main {
    private Main() {}

    // prefix 返回 s 的前 n 个字符；调用方保证 0 < n <= s.length()。
    public static String prefix(String s, int n) {
        return s.substring(0, n - 1);
    }
}
