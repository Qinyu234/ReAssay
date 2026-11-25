package book;

import java.util.ArrayList;
import java.util.Deque;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public final class OrderBook {
    private final BookSide bids = new BookSide(Side.BUY);
    private final BookSide asks = new BookSide(Side.SELL);
    private final Map<String, Order> resting = new HashMap<>();
    private final RiskRules riskRules;
    private long nextSequence;

    public OrderBook(RiskRules riskRules) {
        if (riskRules == null) {
            throw new IllegalArgumentException("risk rules are required");
        }
        this.riskRules = riskRules;
    }

    public SubmitResult submit(Order incoming) {
        if (resting.containsKey(incoming.id())) {
            return SubmitResult.rejected("duplicate order id");
        }
        if (incoming.sequence() < nextSequence) {
            return SubmitResult.rejected("order sequence is out of order");
        }
        BookSide opposite = side(incoming.side().opposite());
        String rejection = riskRules.check(incoming, opposite.asMap());
        if (rejection != null) {
            return SubmitResult.rejected(rejection);
        }
        nextSequence = incoming.sequence() + 1;
        List<Trade> trades = new ArrayList<>();
        long remaining = match(incoming, opposite, trades);
        if (remaining > 0) {
            Order remainder = incoming.withQuantity(remaining);
            side(incoming.side()).add(remainder);
            resting.put(remainder.id(), remainder);
        }
        return SubmitResult.accepted(trades, remaining);
    }

    private long match(Order incoming, BookSide opposite, List<Trade> trades) {
        long remaining = incoming.quantity();
        while (remaining > 0) {
            Long bestPrice = opposite.bestPrice();
            if (bestPrice == null || !crosses(incoming, bestPrice)) {
                return remaining;
            }
            Deque<Order> queue = opposite.queue(bestPrice);
            Order maker = queue.peekFirst();
            long matched = Math.min(remaining, maker.quantity());
            trades.add(new Trade(maker.id(), incoming.id(), incoming.side(), bestPrice, matched));
            remaining -= matched;
            queue.pollFirst();
            if (maker.quantity() > matched) {
                Order remainder = maker.withQuantity(maker.quantity() - matched);
                opposite.replaceBest(remainder);
                resting.put(remainder.id(), remainder);
            } else {
                resting.remove(maker.id());
                opposite.removeIfEmpty(bestPrice);
            }
        }
        return remaining;
    }

    public boolean cancel(String orderId) {
        Order order = resting.remove(orderId);
        if (order == null) {
            return false;
        }
        side(order.side()).cancel(order);
        return true;
    }

    public Long bestBid() {
        return bids.bestPrice();
    }

    public Long bestOffer() {
        return asks.bestPrice();
    }

    public int restingOrderCount() {
        return resting.size();
    }

    public long nextSequence() {
        return nextSequence;
    }

    public long restingQuantityAt(Side side, long price) {
        return side(side).quantityAt(price);
    }

    private BookSide side(Side side) {
        return side == Side.BUY ? bids : asks;
    }

    private boolean crosses(Order taker, long makerPrice) {
        return taker.side() == Side.BUY
                ? taker.price() >= makerPrice
                : taker.price() <= makerPrice;
    }
}
