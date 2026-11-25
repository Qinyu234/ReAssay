package book;

import java.util.ArrayDeque;
import java.util.Collections;
import java.util.Deque;
import java.util.Iterator;
import java.util.Map;
import java.util.NavigableMap;
import java.util.TreeMap;

final class BookSide {
    final NavigableMap<Long, Deque<Order>> levels;

    BookSide(Side side) {
        levels = side == Side.BUY
                ? new TreeMap<>(Collections.reverseOrder())
                : new TreeMap<>();
    }

    void add(Order order) {
        levels.computeIfAbsent(order.price(), ignored -> new ArrayDeque<>()).offerLast(order);
    }

    Order bestOrder() {
        return levels.isEmpty() ? null : levels.firstEntry().getValue().peekFirst();
    }

    void removeBest() {
        long price = levels.firstKey();
        Deque<Order> queue = levels.get(price);
        queue.pollFirst();
        removeEmptyLevel(price, queue);
    }

    void replaceBest(Order order) {
        levels.firstEntry().getValue().offerFirst(order);
    }

    void cancel(Order order) {
        Deque<Order> queue = levels.get(order.price());
        Iterator<Order> iterator = queue.iterator();
        while (iterator.hasNext()) {
            if (iterator.next().id().equals(order.id())) {
                iterator.remove();
                break;
            }
        }
        removeEmptyLevel(order.price(), queue);
    }

    private void removeEmptyLevel(long price, Deque<Order> queue) {
        if (queue.isEmpty()) {
            levels.remove(price);
        }
    }

    Map<Long, Deque<Order>> asMap() {
        return levels;
    }
}
