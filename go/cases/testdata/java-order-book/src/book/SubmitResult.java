package book;

import java.util.Collections;
import java.util.List;

public final class SubmitResult {
    public enum Status {
        ACCEPTED,
        REJECTED
    }

    private final Status status;
    private final String reason;
    private final List<Trade> trades;
    private final long remainingQuantity;

    private SubmitResult(Status status, String reason, List<Trade> trades, long remainingQuantity) {
        this.status = status;
        this.reason = reason;
        this.trades = Collections.unmodifiableList(trades);
        this.remainingQuantity = remainingQuantity;
    }

    public static SubmitResult accepted(List<Trade> trades, long remainingQuantity) {
        return new SubmitResult(Status.ACCEPTED, "", trades, remainingQuantity);
    }

    public static SubmitResult rejected(String reason) {
        return new SubmitResult(Status.REJECTED, reason, Collections.emptyList(), 0);
    }

    public Status status() {
        return status;
    }

    public String reason() {
        return reason;
    }

    public List<Trade> trades() {
        return trades;
    }

    public long remainingQuantity() {
        return remainingQuantity;
    }
}
