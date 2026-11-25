package book;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Deque;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

public final class OrderBook {
    private final TreeMap<Long, Deque<Order>> bids =
            new TreeMap<>(Collections.reverseOrder());
    private final TreeMap<Long, Deque<Order>> asks = new TreeMap<>();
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
        TreeMap<Long, Deque<Order>> opposite = incoming.side() == Side.BUY ? asks : bids;
        String rejection = riskRules.check(incoming, opposite);
        if (rejection != null) {
            return SubmitResult.rejected(rejection);
        }
        nextSequence = incoming.sequence() + 1;
        List<Trade> trades = new ArrayList<>();
        Order taker = incoming;
        while (taker.quantity() > 0 && !opposite.isEmpty()) {
            long bestPrice = opposite.firstKey();
            if (!crosses(taker, bestPrice)) {
                break;
            }
            Deque<Order> queue = opposite.get(bestPrice);
            Order maker = queue.peekFirst();
            long matched = Math.min(taker.quantity(), maker.quantity());
            trades.add(new Trade(maker.id(), taker.id(), taker.side(), bestPrice, matched));
            taker = taker.withQuantity(taker.quantity() - matched);
            queue.pollFirst();
            if (maker.quantity() > matched) {
                Order remainder = maker.withQuantity(maker.quantity() - matched);
                queue.offerFirst(remainder);
                resting.put(remainder.id(), remainder);
            } else {
                resting.remove(maker.id());
            }
            if (queue.isEmpty()) {
                opposite.remove(bestPrice);
            }
        }
        if (taker.quantity() > 0) {
            TreeMap<Long, Deque<Order>> sameSide = incoming.side() == Side.BUY ? bids : asks;
            Deque<Order> queue = sameSide.computeIfAbsent(taker.price(), ignored -> new ArrayDeque<>());
            queue.offerLast(taker);
            resting.put(taker.id(), taker);
        }
        return SubmitResult.accepted(trades, taker.quantity());
    }

    public boolean cancel(String orderId) {
        Order order = resting.remove(orderId);
        if (order == null) {
            return false;
        }
        TreeMap<Long, Deque<Order>> sameSide = order.side() == Side.BUY ? bids : asks;
        Deque<Order> queue = sameSide.get(order.price());
        Iterator<Order> iterator = queue.iterator();
        while (iterator.hasNext()) {
            if (iterator.next().id().equals(orderId)) {
                iterator.remove();
                break;
            }
        }
        if (queue.isEmpty()) {
            sameSide.remove(order.price());
        }
        return true;
    }

    public Long bestBid() {
        return bids.isEmpty() ? null : bids.firstKey();
    }

    public Long bestOffer() {
        return asks.isEmpty() ? null : asks.firstKey();
    }

    public int restingOrderCount() {
        return resting.size();
    }

    public long nextSequence() {
        return nextSequence;
    }

    public long restingQuantityAt(Side side, long price) {
        TreeMap<Long, Deque<Order>> book = side == Side.BUY ? bids : asks;
        Deque<Order> queue = book.get(price);
        if (queue == null) {
            return 0;
        }
        long total = 0;
        for (Order order : queue) {
            total += order.quantity();
        }
        return total;
    }

    private boolean crosses(Order taker, long makerPrice) {
        return taker.side() == Side.BUY
                ? taker.price() >= makerPrice
                : taker.price() <= makerPrice;
    }
}
