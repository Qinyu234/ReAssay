import unittest

from columnar import stream_window_mean, stream_window_sum


class WindowTests(unittest.TestCase):
    def test_partitioned_sum_evicts_expired_rows(self):
        rows = [
            {"key": "a", "value": 1},
            {"key": "b", "value": 10},
            {"key": "a", "value": 2},
            {"key": "b", "value": None},
            {"key": "a", "value": 3},
        ]
        result = list(stream_window_sum(iter(rows), "key", "value", 2))
        self.assertEqual(
            [(row["key"], row["window_sum"], row["window_count"]) for row in result],
            [("a", 1, 1), ("b", 10, 1), ("a", 3, 2), ("b", 10, 1), ("a", 5, 2)],
        )
        self.assertEqual([row["window_end"] for row in result], list(range(5)))
        self.assertEqual(result[2]["value"], 2)

    def test_mean_handles_null_windows(self):
        rows = [{"key": 1, "value": None}, {"key": 1, "value": 4}, {"key": 1, "value": 8}]
        result = list(stream_window_mean(rows, "key", "value", 2))
        self.assertEqual([row["window_mean"] for row in result], [None, 4.0, 6.0])
        self.assertEqual([row["window_count"] for row in result], [0, 1, 2])

    def test_input_is_consumed_once_and_lazily(self):
        consumed = []

        def rows():
            for value in [2, 4, 6]:
                consumed.append(value)
                yield {"key": "x", "value": value}

        stream = stream_window_sum(rows(), "key", "value", 2)
        self.assertEqual(consumed, [])
        self.assertEqual(next(stream)["window_sum"], 2)
        self.assertEqual(consumed, [2])
        self.assertEqual([row["window_sum"] for row in stream], [6, 10])
        self.assertEqual(consumed, [2, 4, 6])

    def test_invalid_inputs_fail(self):
        with self.assertRaises(ValueError):
            list(stream_window_sum([], "key", "value", 0))
        with self.assertRaises(ValueError):
            list(stream_window_sum([], "key", "value", True))
        with self.assertRaises(ValueError):
            list(stream_window_sum([{"key": 1, "value": "x"}], "key", "value", 1))
        with self.assertRaises(ValueError):
            list(stream_window_sum([{"key": [], "value": 1}], "key", "value", 1))
        with self.assertRaises(ValueError):
            list(stream_window_sum([{"key": 1, "value": float("inf")}], "key", "value", 1))
        with self.assertRaises(KeyError):
            list(stream_window_sum([{"key": 1}], "key", "value", 1))


if __name__ == "__main__":
    unittest.main()
