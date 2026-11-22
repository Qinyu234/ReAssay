public final class Money {
    private final long amount;
    private final String unit;

    public Money(long amount, String unit) {
        this.amount = amount;
        this.unit = unit;
    }

    public long amount() { return amount; }
    public String unit() { return unit; }

    public Money plus(Money other) {
        if (!unit.equals(other.unit)) {
            throw new IllegalArgumentException("币种不同：" + unit + " / " + other.unit);
        }
        return new Money(amount + other.amount, unit);
    }

    public String format() {
        return amount + " " + unit;
    }
}
