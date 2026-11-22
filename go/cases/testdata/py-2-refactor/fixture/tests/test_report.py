import unittest

from report import describe


class ReportTest(unittest.TestCase):
    def test_formats_centimetres(self):
        self.assertEqual(describe("desk", 1.2), "desk: 120 cm")

    def test_keeps_fraction(self):
        self.assertEqual(describe("pencil", 0.155), "pencil: 15.5 cm")


if __name__ == "__main__":
    unittest.main()
