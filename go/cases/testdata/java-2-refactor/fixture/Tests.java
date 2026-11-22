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

    private static boolean rejects(Money... items) {
        try {
            Main.total(items);
            return false;
        } catch (IllegalArgumentException expected) {
            return true;
        }
    }

    public static void main(String[] args) {
        Money a = new Money(500, "CNY");
        Money b = new Money(750, "CNY");
        check("总金额（分）", 1250L, Main.total(a, b).amount());
        check("币种", "CNY", Main.total(a, b).unit());
        check("账单摘要", "1250 CNY", Main.describe(Main.total(a, b)));
        check("空账目是 0 CNY", "0 CNY", Main.describe(Main.total()));
        check("不同币种被拒绝", true, rejects(a, new Money(100, "USD")));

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
