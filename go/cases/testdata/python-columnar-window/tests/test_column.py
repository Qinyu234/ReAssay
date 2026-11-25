import unittest

from columnar import Column


class ColumnTests(unittest.TestCase):
    def test_column_preserves_order_and_nulls(self):
        column = Column("int", [3, None, 1])
        self.assertEqual(len(column), 3)
        self.assertEqual(column.to_tuple(), (3, None, 1))
        self.assertEqual(column[-1], 1)

    def test_column_rejects_invalid_kinds_and_values(self):
        with self.assertRaises(ValueError):
            Column("date", [])
        with self.assertRaises(ValueError):
            Column("int", [True])
        with self.assertRaises(ValueError):
            Column("str", [1])
        with self.assertRaises(ValueError):
            Column("bool", [0])

    def test_float_column_normalizes_integers(self):
        column = Column("float", [1, 2.5])
        self.assertEqual(column.to_tuple(), (1.0, 2.5))
        self.assertIsInstance(column[0], float)


if __name__ == "__main__":
    unittest.main()
