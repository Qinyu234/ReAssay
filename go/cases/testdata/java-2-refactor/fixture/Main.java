public final class Main {
    private Main() {}

    // total 汇总一组金额；空组按 0 CNY 处理。
    public static Money total(Money... items) {
        String unit = items.length == 0 ? "CNY" : items[0].unit();
        Money sum = new Money(0, unit);
        for (Money item : items) {
            sum = sum.plus(item);
        }
        return sum;
    }

    public static String describe(Money money) {
        return money.format();
    }
}
