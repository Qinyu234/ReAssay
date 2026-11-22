import unittest

from lib import chunk


class ChunkTest(unittest.TestCase):
    def test_exact_multiple_keeps_every_block(self):
        self.assertEqual(chunk([1, 2, 3, 4, 5, 6], 3), [[1, 2, 3], [4, 5, 6]])

    def test_trailing_partial_block_is_kept(self):
        self.assertEqual(chunk([1, 2, 3, 4], 3), [[1, 2, 3], [4]])

    def test_default_size_is_three(self):
        self.assertEqual(chunk([1, 2, 3, 4, 5]), [[1, 2, 3], [4, 5]])

    def test_rejects_non_positive_size(self):
        with self.assertRaises(ValueError):
            chunk([1], 0)


if __name__ == "__main__":
    unittest.main()
