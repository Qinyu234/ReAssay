import java.util.ArrayList;
import java.util.List;

public final class Tests {
    private static int checks = 0;
    private static final List<String> failures = new ArrayList<>();

    private static void check(String name, Object want, Object got) {
        checks++;
        if (!want.equals(got)) {
            failures.add(name + "：想要 " + want + "，实际 " + got);
        }
    }

    public static void main(String[] args) {
        check("prefix(\"h\", 1)", "h", Main.prefix("h", 1));
        check("prefix(\"hello\", 2)", "he", Main.prefix("hello", 2));
        check("prefix(\"hello\", 5)", "hello", Main.prefix("hello", 5));

        if (!failures.isEmpty()) {
            System.out.println("FAIL " + failures.size() + " / " + checks);
            for (String failure : failures) {
                System.out.println("  " + failure);
            }
            System.exit(1);
        }
        System.out.println("PASS " + checks + " checks");
    }
}
