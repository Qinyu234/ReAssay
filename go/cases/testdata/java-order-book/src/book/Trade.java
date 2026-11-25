package book;

public final class Trade {
    private final String makerOrderId;
    private final String takerOrderId;
    private final Side side;
    private final long price;
    private final long quantity;

    public Trade(String makerOrderId, String takerOrderId, Side side, long price, long quantity) {
        this.makerOrderId = makerOrderId;
        this.takerOrderId = takerOrderId;
        this.side = side;
        this.price = price;
        this.quantity = quantity;
    }

    public String makerOrderId() {
        return makerOrderId;
    }

    public String takerOrderId() {
        return takerOrderId;
    }

    public Side side() {
        return side;
    }

    public long price() {
        return price;
    }

    public long quantity() {
        return quantity;
    }

    @Override
    public String toString() {
        return makerOrderId + ":" + takerOrderId + ":" + side + ":" + price + ":" + quantity;
    }
}
