import math
from collections import deque


def stream_window_sum(rows, partition, value, width):
    for row in stream_window_stats(rows, partition, value, width):
        yield {
            **row,
            "window_sum": row["window_sum"],
            "window_count": row["window_count"],
        }


def stream_window_mean(rows, partition, value, width):
    for row in stream_window_stats(rows, partition, value, width):
        count = row["window_count"]
        yield {
            **row,
            "window_mean": row["window_sum"] / count if count else None,
            "window_count": count,
        }


def stream_window_stats(rows, partition, value, width):
    if not isinstance(width, int) or isinstance(width, bool) or width < 1:
        raise ValueError("window width must be a positive integer")
    windows = {}
    for position, row in enumerate(rows):
        key = row[partition]
        try:
            hash(key)
        except TypeError as error:
            raise ValueError("partition values must be hashable") from error
        state = windows.setdefault(key, {"queue": deque(), "sum": 0, "count": 0})
        item = row[value]
        if item is not None:
            if isinstance(item, bool) or not isinstance(item, (int, float)):
                raise ValueError("window values must be numeric or null")
            if not math.isfinite(item):
                raise ValueError("window values must be finite")
            state["queue"].append((position, item))
            state["sum"] += item
            state["count"] += 1
        cutoff = position - width + 1
        while state["queue"] and state["queue"][0][0] < cutoff:
            _, expired = state["queue"].popleft()
            state["sum"] -= expired
            state["count"] -= 1
        yield {
            **row,
            "window_end": position,
            "window_sum": state["sum"],
            "window_count": state["count"],
        }
