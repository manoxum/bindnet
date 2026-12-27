import unittest

from check import verdict


class VerdictTest(unittest.TestCase):
    def test_passes_inside_limits(self):
        self.assertEqual(verdict({"a": 20, "b": 30}, 5, 50, 5), [])

    def test_fails_over_memory_or_cpu(self):
        self.assertEqual(len(verdict({"a": 51}, 5.1, 50, 5)), 2)

    def test_nothing_measured_is_not_a_pass(self):
        self.assertTrue(verdict({}, 0, 50, 5))


if __name__ == "__main__":
    unittest.main()
