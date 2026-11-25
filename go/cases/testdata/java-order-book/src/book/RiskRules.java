package book;

import java.util.Map;

public final class RiskRules {
    private final long maxQuantity;
    private final long maxNotional;
    private final boolean allowSelfTrade;

    public RiskRules(long maxQuantity, long maxNotional, boolean allowSelfTrade) {
        if (maxQuantity <= 0 || maxNotional <= 0) {
            throw new IllegalArgumentException("risk limits must be positive");
        }
        this.maxQuantity = maxQuantity;
        this.maxNotional = maxNotional;
        this.allowSelfTrade = allowSelfTrade;
    }

    public String check(Order order, Map<Long, ? extends Iterable<Order>> oppositeSide) {
        if (order.quantity() > maxQuantity) {
            return "quantity exceeds risk limit";
        }
        if (order.price() > maxNotional / order.quantity()) {
            return "notional exceeds risk limit";
        }
        if (allowSelfTrade) {
            return null;
        }
        for (Iterable<Order> level : oppositeSide.values()) {
            for (Order resting : level) {
                if (!crosses(order, resting)) {
                    continue;
                }
                if (order.owner().equals(resting.owner())) {
                    return "self-trade is not allowed";
                }
            }
        }
        return null;
    }

    private boolean crosses(Order taker, Order maker) {
        return taker.side() == Side.BUY
                ? taker.price() >= maker.price()
                : taker.price() <= maker.price();
    }
}
