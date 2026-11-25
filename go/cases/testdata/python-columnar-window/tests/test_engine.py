import unittest

from columnar import Column, Table


class TableTests(unittest.TestCase):
    def setUp(self):
        self.table = Table.from_columns({
            "id": Column("int", [1, 2, 3, 4]),
            "region": Column("str", ["east", "west", "east", "west"]),
            "amount": Column("float", [10, 20, 30, 40]),
        })

    def test_rows_and_batches_preserve_columns(self):
        self.assertEqual(self.table.names, ("id", "region", "amount"))
        self.assertEqual(self.table.row(-1), {"id": 4, "region": "west", "amount": 40.0})
        self.assertEqual(list(self.table.iter_rows())[1]["id"], 2)
        batches = list(self.table.iter_batches(3))
        self.assertEqual(batch_lengths(batches), [3, 1])
        self.assertEqual(batches[0]["id"], (1, 2, 3))
        self.assertEqual(batches[1]["amount"], (40.0,))

    def test_projection_filter_and_take(self):
        projected = self.table.select(["region", "id"])
        self.assertEqual(projected.names, ("region", "id"))
        filtered = self.table.where(lambda row: row["region"] == "east" and row["amount"] > 15)
        self.assertEqual(filtered.column("id").to_tuple(), (3,))
        taken = self.table.take([3, 1])
        self.assertEqual(taken.column("id").to_tuple(), (4, 2))
        self.assertEqual(len(self.table.take([])), 0)

    def test_table_rejects_invalid_shapes(self):
        with self.assertRaises(ValueError):
            Table({"a": Column("int", [1]), "b": Column("int", [1, 2])})
        with self.assertRaises(ValueError):
            Table({})
        with self.assertRaises(ValueError):
            Table({"a": [1]})
        with self.assertRaises(ValueError):
            self.table.select([])
        with self.assertRaises(ValueError):
            list(self.table.iter_batches(0))
        with self.assertRaises(IndexError):
            self.table.row(4)


def batch_lengths(batches):
    return [len(batch["id"]) for batch in batches]


if __name__ == "__main__":
    unittest.main()
