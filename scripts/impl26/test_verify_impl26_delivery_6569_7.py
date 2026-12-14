"""Focused integrity regressions: history, imports, exact delivered bytes."""
import unittest
from scripts.impl26 import verify_impl26_delivery_6569_7 as delivery


class HistoricalReformat65697(unittest.TestCase):
    def test_import_only_reformat_classified(self):
        before = b'package p\nimport (\n\t"fmt"\n\t"example.com/local"\n\t"modernc.org/sqlite"\n)\nfunc f() {}\n'
        after = b'package p\nimport (\n\t"fmt"\n\n\t"example.com/local"\n\n\t"modernc.org/sqlite"\n)\nfunc f() {}\n'
        delivery.check_import_only_normalization(after, before)

    def test_source_edit_is_not_import_reformat(self):
        before = b'package p\nimport (\n\t"fmt"\n)\nfunc f() {}\n'
        after = before.replace(b'func f() {}', b'func f() { panic("no") }')
        with self.assertRaises(delivery.IntegrityError):
            delivery.check_import_only_normalization(after, before)

    def test_import_addition_is_not_reformat(self):
        before = b'package p\nimport (\n\t"fmt"\n)\nfunc f() {}\n'
        after = before.replace(b'"fmt"', b'"fmt"\n\t"os"')
        with self.assertRaises(delivery.IntegrityError):
            delivery.check_import_only_normalization(after, before)


if __name__ == "__main__":
    unittest.main()
