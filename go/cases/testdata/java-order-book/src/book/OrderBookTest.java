package book;

import java.util.ArrayList;
import java.util.List;
public final class OrderBookTest {
    private static int checks;

    public static void main(String[] args) {
        priceTimePriority();
        equalPriceTimePriority();
        partialFillAndRemainder();
        cancellation();
        riskRules();
        deterministicTrades();
        System.out.println("OrderBookTest: " + checks + " checks passed");
    }

    private static void priceTimePriority() {
        OrderBook book = new OrderBook(new RiskRules(1000, 1_000_000, false));
        Order first = order(book, "first", "maker-a", Side.SELL, 100, 2);
        book.submit(first);
        Order second = order(book, "second", "maker-b", Side.SELL, 100, 3);
        book.submit(second);
        Order better = order(book, "better", "maker-c", Side.SELL, 99, 4);
        book.submit(better);
        SubmitResult result = book.submit(order(book, "taker", "buyer", Side.BUY, 101, 6));
        equal(SubmitResult.Status.ACCEPTED, result.status(), "taker is accepted");
        equal(2, result.trades().size(), "two levels match");
        equal("better:taker:BUY:99:4", result.trades().get(0).toString(), "best price matches first");
        equal("first:taker:BUY:100:2", result.trades().get(1).toString(), "next price matches second");
        equal(0L, result.remainingQuantity(), "taker is filled");
        equal(3L, book.restingQuantityAt(Side.SELL, 100), "second order remains");
        equal(0L, book.restingQuantityAt(Side.SELL, 99), "best level is filled");
        equal(1, book.restingOrderCount(), "only the unfilled maker remains");
        check(first.sequence() < second.sequence(), "arrival sequence is preserved");
    }

    private static void equalPriceTimePriority() {
        OrderBook book = new OrderBook(new RiskRules(1000, 1_000_000, false));
        book.submit(order(book, "early", "seller-a", Side.SELL, 100, 2));
        book.submit(order(book, "late", "seller-b", Side.SELL, 100, 3));
        SubmitResult result = book.submit(order(book, "buyer", "buyer-a", Side.BUY, 100, 4));
        equal("early:buyer:BUY:100:2", result.trades().get(0).toString(), "earlier order matches first");
        equal("late:buyer:BUY:100:2", result.trades().get(1).toString(), "later order matches second");
        equal(1L, book.restingQuantityAt(Side.SELL, 100), "later order keeps its remainder");
    }

    private static void partialFillAndRemainder() {
        OrderBook book = new OrderBook(new RiskRules(1000, 1_000_000, false));
        book.submit(order(book, "ask", "seller", Side.SELL, 50, 2));
        SubmitResult result = book.submit(order(book, "bid", "buyer", Side.BUY, 50, 5));
        equal(1, result.trades().size(), "one maker matches");
        equal(3L, result.remainingQuantity(), "remainder rests");
        equal(Long.valueOf(50), book.bestBid(), "remainder becomes best bid");
        equal(3L, book.restingQuantityAt(Side.BUY, 50), "remainder quantity is correct");
    }

    private static void cancellation() {
        OrderBook book = new OrderBook(new RiskRules(1000, 1_000_000, false));
        book.submit(order(book, "a", "one", Side.BUY, 10, 1));
        book.submit(order(book, "b", "two", Side.BUY, 10, 2));
        check(book.cancel("a"), "first order cancels");
        check(!book.cancel("a"), "duplicate cancellation fails");
        check(!book.cancel("missing"), "unknown cancellation fails");
        equal(1, book.restingOrderCount(), "only one order remains");
        equal(2L, book.restingQuantityAt(Side.BUY, 10), "remaining order is unchanged");
        check(book.cancel("b"), "last order cancels");
        equal(null, book.bestBid(), "empty bid side has no best price");
    }

    private static void riskRules() {
        OrderBook book = new OrderBook(new RiskRules(5, 1000, false));
        SubmitResult large = book.submit(order(book, "large", "buyer", Side.BUY, 10, 6));
        equal(SubmitResult.Status.REJECTED, large.status(), "quantity risk rejects");
        equal("quantity exceeds risk limit", large.reason(), "quantity reason is stable");
        SubmitResult notional = book.submit(order(book, "notional", "buyer", Side.BUY, 200, 6));
        equal("quantity exceeds risk limit", notional.reason(), "quantity is checked first");
        SubmitResult expensive = book.submit(order(book, "expensive", "buyer", Side.BUY, 201, 5));
        equal("notional exceeds risk limit", expensive.reason(), "notional risk rejects");
        book.submit(order(book, "resting", "same-owner", Side.SELL, 100, 2));
        SubmitResult selfTrade = book.submit(order(book, "self", "same-owner", Side.BUY, 100, 1));
        equal("self-trade is not allowed", selfTrade.reason(), "self-trade risk rejects");
        equal(1, book.restingOrderCount(), "rejections do not change the book");
        OrderBook overflow = new OrderBook(new RiskRules(Long.MAX_VALUE, Long.MAX_VALUE, true));
        SubmitResult overflowResult = overflow.submit(
            order(overflow, "overflow", "buyer", Side.BUY, Long.MAX_VALUE, 2));
        equal("notional exceeds risk limit", overflowResult.reason(), "notional check avoids overflow");
    }

    private static void deterministicTrades() {
        OrderBook book = new OrderBook(new RiskRules(100, 10_000, true));
        book.submit(order(book, "s1", "seller", Side.SELL, 100, 5));
        book.submit(order(book, "s2", "seller", Side.SELL, 99, 4));
        SubmitResult result = book.submit(order(book, "b1", "buyer", Side.BUY, 101, 10));
        List<String> actual = new ArrayList<>();
        for (Trade trade : result.trades()) {
            actual.add(trade.toString());
        }
        equal("[s2:b1:BUY:99:4, s1:b1:BUY:100:5]", actual.toString(), "trade output is deterministic");
        equal(Long.valueOf(101), book.bestBid(), "unfilled bid rests at taker price");
        equal(1L, result.remainingQuantity(), "unfilled quantity is reported");
    }
    private static Order order(OrderBook book, String id, String owner, Side side, long price, long quantity) {
        return new Order(id, owner, side, price, quantity, book.nextSequence());
    }

    private static void check(boolean condition, String message) {
        checks++;
        if (!condition) {
            throw new AssertionError(message);
        }
    }

    private static void equal(Object expected, Object actual, String message) {
        checks++;
        if (!java.util.Objects.equals(expected, actual)) {
            throw new AssertionError(message + ": expected " + expected + ", got " + actual);
        }
    }
}
