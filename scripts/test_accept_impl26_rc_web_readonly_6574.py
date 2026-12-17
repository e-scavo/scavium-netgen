import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("edge", Path(__file__).with_name("accept-impl26-rc-web-readonly-6574.py"))
edge = importlib.util.module_from_spec(spec)
spec.loader.exec_module(edge)
ORIGIN = "https://wallet.example"


class Edge(unittest.TestCase):
    def fixture(self, defect=None):
        def send(method, path, origin=None):
            self.assertIn(method, ("GET", "OPTIONS"))
            if method == "GET":
                return 200, {}, b"{}"
            if "/admin/" in path:
                return 401, ({"access-control-allow-origin": [ORIGIN]} if defect == "admin" else {}), b""
            if origin == edge.DENIED and defect != "wildcard":
                return 204, {}, b""
            put = ("rc-browser-check-6574" in path and defect != "missing-put") or defect == "broad-put"
            return 204, {"access-control-allow-origin": [ORIGIN],
                         "access-control-allow-methods": ["GET, POST, OPTIONS" + (", PUT" if put else "")],
                         "access-control-allow-headers": ["Content-Type"],
                         "vary": ["Origin"]}, b""
        return send

    def test_exact_inventory(self):
        rows = edge.checks(ORIGIN, self.fixture())
        self.assertEqual(len(rows), 22)
        self.assertTrue(all(r["status"] == "PASS" for r in rows))

    def test_negative_defects(self):
        for defect in ("admin", "wildcard", "missing-put", "broad-put"):
            with self.subTest(defect=defect):
                self.assertIn("FAIL", {r["status"] for r in edge.checks(ORIGIN, self.fixture(defect))})

    def test_origin(self):
        self.assertEqual(edge.exact_origin(ORIGIN), ORIGIN)
        for o in ("http://wallet.example", ORIGIN + "/", ORIGIN + "?x=1", "https://u@wallet.example", "*", edge.DENIED):
            with self.subTest(o=o), self.assertRaises(ValueError):
                edge.exact_origin(o)


if __name__ == "__main__":
    unittest.main()
