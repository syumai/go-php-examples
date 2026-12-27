import unittest

from metrics import Summary, regressions


class MetricsTest(unittest.TestCase):
    def test_formats(self):
        self.assertEqual(Summary.parse("OK (1 test, 2 assertions)"), Summary(1, 2))
        self.assertEqual(
            Summary.parse("Tests: 3, Assertions: 4, PHPUnit Notices: 2, Skipped: 1, Risky: 1."),
            Summary(3, 4, 1, 1),
        )
        with self.assertRaises(ValueError):
            Summary.parse("Tests: 0")

    def test_coverage(self):
        native = Summary(10, 20)
        floor = dict(tests=10, assertions=18, skipped=1, risky=0, assertion_gap=2, skip_gap=1)
        self.assertFalse(list(regressions(native, Summary(10, 18, 1), floor)))
        self.assertFalse(list(regressions(native, native, floor)))
        for guest in [Summary(9, 20), Summary(10, 17), Summary(10, 18, 2), Summary(10, 20, 0, 1)]:
            with self.subTest(guest=guest):
                self.assertTrue(list(regressions(native, guest, floor)))
        self.assertTrue(list(regressions(Summary(10, 22), Summary(10, 19), floor)))
        self.assertTrue(list(regressions(Summary(9, 20), Summary(9, 20), floor)))
