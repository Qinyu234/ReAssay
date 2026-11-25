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

    Long bestPrice() {
        return levels.isEmpty() ? null : levels.firstKey();
    }

    Deque<Order> queue(long price) {
        return levels.get(price);
    }

    void removeIfEmpty(long price) {
        Deque<Order> queue = levels.get(price);
        if (queue != null && queue.isEmpty()) {
            levels.remove(price);
        }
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

    long quantityAt(long price) {
        Deque<Order> queue = levels.get(price);
        if (queue == null) {
            return 0;
        }
        long total = 0;
        for (Order order : queue) {
            total += order.quantity();
        }
        return total;
    }

    Map<Long, Deque<Order>> asMap() {
        return levels;
    }

    private void removeEmptyLevel(long price, Deque<Order> queue) {
        if (queue.isEmpty()) {
            levels.remove(price);
        }
    }
}
