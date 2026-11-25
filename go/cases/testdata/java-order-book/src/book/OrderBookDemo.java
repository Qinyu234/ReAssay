package book;

public final class OrderBookDemo {
    public static void main(String[] args) {
        OrderBook book = new OrderBook(new RiskRules(1000, 1_000_000, false));
        book.submit(new Order("sell-1", "maker-a", Side.SELL, 100, 5, book.nextSequence()));
        book.submit(new Order("sell-2", "maker-b", Side.SELL, 99, 4, book.nextSequence()));
        SubmitResult result = book.submit(new Order("buy-1", "taker", Side.BUY, 101, 7, book.nextSequence()));
        for (Trade trade : result.trades()) {
            System.out.println(trade);
        }
        System.out.println("remaining=" + result.remainingQuantity());
        System.out.println("bestBid=" + book.bestBid());
        System.out.println("bestOffer=" + book.bestOffer());
    }
}
