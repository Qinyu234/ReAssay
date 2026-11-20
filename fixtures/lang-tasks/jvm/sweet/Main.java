// 纯业务云端：复式记账批量过账 + 试算平衡。
// 大批短命对象正是 JVM 的主场（GC 就是为这种形状调的）；这里同时跑两条过账路径：
// 数组式（零对象、零装箱）与对象式（BigDecimal + Map），结果必须一致。
import java.math.BigDecimal;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

final class Posting {
    final int debit;
    final int credit;
    final long amountCents;

    Posting(int debit, int credit, long amountCents) {
        this.debit = debit;
        this.credit = credit;
        this.amountCents = amountCents;
    }
}

public class Main {
    static final String[] CODES = {"1001", "2001", "3001"};
    static final String[] NAMES = {"CASH", "PAYABLE", "FEE"};

    public static void main(String[] args) {
        List<Posting> journal = List.of(
                new Posting(0, 1, 120_000),
                new Posting(0, 1, 35_000),
                new Posting(2, 0, 1_550),
                new Posting(1, 0, 154_000),
                new Posting(2, 0, 310),
                new Posting(0, 1, 25_000),
                new Posting(2, 0, 125),
                new Posting(1, 0, 24_875));

        // 数组式：一次分配，之后零对象。
        long[] balances = new long[CODES.length];
        for (Posting posting : journal) {
            balances[posting.debit] += posting.amountCents;
            balances[posting.credit] -= posting.amountCents;
        }

        // 对象式：BigDecimal + Map（业务侧最易读、最不容易算错分）。
        Map<String, BigDecimal> money = new TreeMap<>();
        for (String code : CODES) {
            money.put(code, BigDecimal.ZERO);
        }
        for (Posting posting : journal) {
            BigDecimal amount = BigDecimal.valueOf(posting.amountCents);
            money.merge(CODES[posting.debit], amount, BigDecimal::add);
            money.merge(CODES[posting.credit], amount.negate(), BigDecimal::add);
        }

        long total = 0;
        for (long balance : balances) {
            total += balance;
        }
        boolean same = true;
        for (int i = 0; i < CODES.length; i++) {
            same &= money.get(CODES[i]).longValueExact() == balances[i];
        }

        System.out.printf("entries=%d balanced=%b%n", journal.size(), total == 0);
        for (int i = 0; i < CODES.length; i++) {
            System.out.printf("%s %s %d%n", CODES[i], NAMES[i], balances[i]);
        }
        System.out.printf("total=%d%n", total);
        System.out.printf("paths_equal=%b%n", same);
    }
}
