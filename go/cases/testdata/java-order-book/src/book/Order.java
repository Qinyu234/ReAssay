package book;

public final class Order {
    private final String id;
    private final String owner;
    private final Side side;
    private final long price;
    private final long quantity;
    private final long sequence;

    public Order(String id, String owner, Side side, long price, long quantity, long sequence) {
        if (id == null || id.isEmpty() || owner == null || owner.isEmpty() || side == null) {
            throw new IllegalArgumentException("order identity and side are required");
        }
        if (price <= 0 || quantity <= 0 || sequence < 0) {
            throw new IllegalArgumentException("price, quantity, and sequence are invalid");
        }
        this.id = id;
        this.owner = owner;
        this.side = side;
        this.price = price;
        this.quantity = quantity;
        this.sequence = sequence;
    }

    public String id() {
        return id;
    }

    public String owner() {
        return owner;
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

    public long sequence() {
        return sequence;
    }

    public Order withQuantity(long nextQuantity) {
        return new Order(id, owner, side, price, nextQuantity, sequence);
    }
}
