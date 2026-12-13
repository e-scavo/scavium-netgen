"""Synthetic parser/source-integrity regressions; no analyzer is executed here.

Each case creates only two tiny Go fixture files and two JSON files. Synthetic
diagnostic strings test the verifier, not the cleanliness of the real project.
"""

from __future__ import annotations

from contextlib import redirect_stdout
import hashlib
import io
import json
from pathlib import Path
import tempfile
import unittest

try:
    from . import verify_warnings_6569_5 as verifier
except ImportError:
    import verify_warnings_6569_5 as verifier


class SyntheticWarnings65695(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory(prefix="scavium-synthetic-warnings-6569-5-")
        self.addCleanup(self.temp.cleanup)
        self.repo = Path(self.temp.name)
        self.test_path = "cmd/synthetic/nil_test.go"
        self.guard_path = "cmd/synthetic/guard.go"
        (self.repo / "cmd/synthetic").mkdir(parents=True)
        (self.repo / "scripts/impl26").mkdir(parents=True)
        lines = [
            "// SYNTHETIC verifier fixture; not a project test or analyzer result.",
            "package synthetic", "", 'import "testing"', "",
            "func TestSyntheticNil(t *testing.T) {",
        ]
        entries = []
        evidence = '\tif ctx == nil {\n\t\treturn errors.New("synthetic missing context")\n\t}'
        for number in range(1, verifier.EXPECTED_COUNT + 1):
            source = f'\tif err := rejectSynthetic(nil); err == nil {{ t.Fatal("synthetic invalid context {number}") }}'
            lines.append(source)
            line, column = len(lines), source.encode().index(b"nil") + 1
            entries.append({
                "id": f"SA1012-{number:03d}", "path": self.test_path,
                "line": line, "column": column, "old_line": line, "old_column": column,
                "rule": "SA1012", "source_line": source, "package": "./cmd/synthetic",
                "test": "TestSyntheticNil", "classification": "intentional_negative_nil_context",
                "reason": "SYNTHETIC fixture retains an invalid context for a rejection assertion.",
                "assertion": "SYNTHETIC fixture requires rejectSynthetic(nil) to return a non-nil error.",
                "assertion_kind": "synthetic_rejection", "limitations": "Synthetic fixture only.",
                "production_guards": [{"path": self.guard_path, "function": "rejectSynthetic", "evidence": evidence}],
            })
        lines.append("}")
        (self.repo / self.test_path).write_text("\n".join(lines) + "\n", encoding="utf-8")
        production = (
            '// SYNTHETIC guard fixture.\npackage synthetic\n\nimport ("context"; "errors")\n\n'
            'func rejectSynthetic(ctx context.Context) error {\n' + evidence + '\n\treturn nil\n}\n'
        )
        (self.repo / self.guard_path).write_text(production, encoding="utf-8")
        self.inventory = {
            "schema": 1, "cut": "6569.5", "base": "6569.4", "reviewed_negative_count": 108,
            "policy": "SYNTHETIC test fixture; no analyzer suppression and no real analyzer execution.",
            "baseline_reports": {"synthetic-only.txt": "0" * 64},
            "source_hashes": {path: self.digest(path) for path in (self.test_path, self.guard_path)},
            "entries": entries, "corrections": [], "format_only_files": [],
            "expected_reports": {"staticcheck_unique": 108, "gopls_unique": 108, "gopls_raw_if_both_platforms": 216, "other_diagnostics": 0},
        }
        self.selection = {"cut": "6569.5", "base": "6569.4", "packages": [{"package": "./cmd/synthetic", "expected": ["TestSyntheticNil"]}]}
        self.save_metadata()

    def digest(self, path: str) -> str:
        return hashlib.sha256((self.repo / path).read_bytes()).hexdigest()

    def save_metadata(self) -> None:
        (self.repo / verifier.INVENTORY).write_text(json.dumps(self.inventory), encoding="utf-8")
        (self.repo / verifier.SELECTION).write_text(json.dumps(self.selection), encoding="utf-8")

    def expected(self) -> dict:
        return {(entry["path"], entry["line"], entry["column"]): entry for entry in self.inventory["entries"]}

    def synthetic_lines(self, kind: str = "staticcheck", absolute: bool = False, darwin: bool = False) -> list[str]:
        result = []
        for entry in self.inventory["entries"]:
            path = entry["path"]
            if absolute:
                path = "/home/example/scavium/scavium-netgen/" + path
            location = f'{path}:{entry["line"]}:{entry["column"]}'
            if kind == "staticcheck":
                result.append(f"{location}: {verifier.NIL_MESSAGE} (SA1012)")
            else:
                result.append(f'{location}-{entry["column"] + 3}: {verifier.NIL_MESSAGE}')
                if darwin:
                    result.append(result[-1] + " [darwin]")
        return result

    def report(self, lines: list[str], kind: str = "staticcheck") -> dict:
        return verifier.check_report("\n".join(lines) + "\n", kind, self.expected(), self.repo)

    def test_synthetic_source_only_never_claims_analyzer_execution(self) -> None:
        result = verifier.verify(self.repo)
        self.assertEqual("PASS", result["status"])
        self.assertEqual(108, result["source_check"]["reviewed_negative_diagnostics"])
        self.assertFalse(result["analyzer_reports_checked"])
        self.assertFalse(result["analyzers_executed"])
        self.assertEqual({}, result["reports"])

    def test_source_tamper_fails_hash_before_report_acceptance(self) -> None:
        path = self.repo / self.test_path
        path.write_text(path.read_text() + "// tampered\n")
        with self.assertRaisesRegex(verifier.VerificationError, "source hash mismatch"):
            verifier.validate_inventory(self.repo)

    def test_resealed_replacement_of_nil_with_live_context_still_fails(self) -> None:
        entry = self.inventory["entries"][0]
        lines = (self.repo / self.test_path).read_text().splitlines()
        lines[entry["line"] - 1] = lines[entry["line"] - 1].replace("rejectSynthetic(nil)", "rejectSynthetic(context.Background())")
        entry["source_line"] = lines[entry["line"] - 1]
        (self.repo / self.test_path).write_text("\n".join(lines) + "\n")
        self.inventory["source_hashes"][self.test_path] = self.digest(self.test_path)
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "literal nil changed"):
            verifier.validate_inventory(self.repo)

    def test_source_column_must_address_complete_nil_token(self) -> None:
        self.inventory["entries"][0]["column"] += 1
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "literal nil changed"):
            verifier.validate_inventory(self.repo)

    def test_source_location_must_belong_to_named_test(self) -> None:
        for entry in self.inventory["entries"]:
            entry["test"] = "TestSyntheticWrong"
        self.selection["packages"][0]["expected"] = ["TestSyntheticWrong"]
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "not in linked test"):
            verifier.validate_inventory(self.repo)

    def test_duplicate_reviewed_location_fails_even_with_unique_ids(self) -> None:
        first, second = self.inventory["entries"][:2]
        for key in ("line", "column", "source_line"):
            second[key] = first[key]
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "duplicate reviewed location"):
            verifier.validate_inventory(self.repo)

    def test_missing_inventory_entry_cannot_shrink_expected_scope(self) -> None:
        self.inventory["entries"].pop()
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "exactly 108"):
            verifier.validate_inventory(self.repo)

    def test_empty_reason_or_assertion_is_not_review_evidence(self) -> None:
        for field in ("reason", "assertion"):
            with self.subTest(field=field):
                entry = self.inventory["entries"][0]
                saved = entry[field]
                entry[field] = " "
                self.save_metadata()
                with self.assertRaisesRegex(verifier.VerificationError, f"incomplete .*{field}"):
                    verifier.validate_inventory(self.repo)
                entry[field] = saved

    def test_guard_evidence_must_match_pinned_production_bytes(self) -> None:
        self.inventory["entries"][0]["production_guards"][0]["evidence"] = "fabricated production guard evidence"
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "production guard evidence changed"):
            verifier.validate_inventory(self.repo)

    def test_missing_guard_evidence_fails(self) -> None:
        self.inventory["entries"][0]["production_guards"] = []
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "missing production guard"):
            verifier.validate_inventory(self.repo)

    def test_linked_test_must_be_in_focal_selection(self) -> None:
        self.selection["packages"][0]["expected"] = ["TestSyntheticDifferent"]
        self.save_metadata()
        with self.assertRaisesRegex(verifier.VerificationError, "absent from focal selection"):
            verifier.validate_inventory(self.repo)

    def test_duplicate_json_keys_are_rejected(self) -> None:
        path = self.repo / verifier.INVENTORY
        path.write_text('{"schema":1,' + path.read_text()[1:])
        with self.assertRaisesRegex(verifier.VerificationError, "duplicate JSON key"):
            verifier.validate_inventory(self.repo)

    def test_symlinked_source_is_not_accepted(self) -> None:
        original = self.repo / self.test_path
        moved = original.with_suffix(".fixture")
        original.rename(moved)
        try:
            original.symlink_to(moved.name)
        except (OSError, NotImplementedError) as exc:
            self.skipTest(f"symlinks unavailable on this test host: {exc}")
        with self.assertRaisesRegex(verifier.VerificationError, "symlinked source"):
            verifier.validate_inventory(self.repo)

    def test_inventory_and_selection_symlinks_outside_repo_are_rejected(self) -> None:
        for relative in (verifier.INVENTORY, verifier.SELECTION):
            with self.subTest(metadata=relative), tempfile.TemporaryDirectory(prefix="scavium-outside-metadata-") as outside:
                original = self.repo / relative
                moved = Path(outside) / original.name
                original.rename(moved)
                try:
                    try:
                        original.symlink_to(moved)
                    except (OSError, NotImplementedError) as exc:
                        self.skipTest(f"symlinks unavailable on this test host: {exc}")
                    with self.assertRaisesRegex(verifier.VerificationError, "symlinked source"):
                        verifier.validate_inventory(self.repo)
                finally:
                    if original.is_symlink():
                        original.unlink()
                    moved.rename(original)

    def test_symlinked_metadata_directory_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory(prefix="scavium-outside-metadata-dir-") as outside:
            original = self.repo / "scripts/impl26"
            moved = Path(outside) / "impl26"
            original.rename(moved)
            try:
                try:
                    original.symlink_to(moved, target_is_directory=True)
                except (OSError, NotImplementedError) as exc:
                    self.skipTest(f"symlinks unavailable on this test host: {exc}")
                with self.assertRaisesRegex(verifier.VerificationError, "symlinked source"):
                    verifier.validate_inventory(self.repo)
            finally:
                if original.is_symlink():
                    original.unlink()
                moved.rename(original)

    def test_synthetic_staticcheck_keeps_108_raw_warnings_and_unknown_exit(self) -> None:
        result = self.report(self.synthetic_lines())
        self.assertEqual("PASS", result["status"])
        self.assertEqual(108, result["raw_diagnostics"])
        self.assertEqual(108, result["unique_diagnostics"])
        self.assertEqual(108, result["reviewed_diagnostics"])
        self.assertEqual(0, result["other_diagnostics"])
        self.assertIsNone(result["raw_analyzer_exit_code"])

    def test_synthetic_gopls_darwin_pairs_normalize_without_hiding_raw_count(self) -> None:
        result = self.report(self.synthetic_lines("gopls", absolute=True, darwin=True), "gopls")
        self.assertEqual("PASS", result["status"])
        self.assertEqual(216, result["raw_diagnostics"])
        self.assertEqual(108, result["unique_diagnostics"])
        self.assertEqual(108, result["platform_duplicates_normalized"])
        self.assertEqual(216, result["reviewed_raw_diagnostics"])
        self.assertIsNone(result["raw_analyzer_exit_code"])

    def test_incomplete_gopls_platform_pair_is_a_failure(self) -> None:
        lines = self.synthetic_lines("gopls", absolute=True, darwin=True)
        result = self.report(lines[:-1], "gopls")
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(215, result["raw_diagnostics"])
        self.assertEqual(108, result["unique_diagnostics"])
        self.assertEqual(0, result["missing_reviewed_locations"])
        self.assertEqual({"plain": 108, "darwin": 107}, result["platform_reviewed_diagnostics"])
        self.assertEqual(1, len(result["platform_missing_locations"]["darwin"]))

    def test_single_complete_gopls_platform_remains_valid(self) -> None:
        for platform in ("plain", "darwin"):
            with self.subTest(platform=platform):
                lines = self.synthetic_lines("gopls", absolute=True)
                if platform == "darwin":
                    lines = [line + " [darwin]" for line in lines]
                result = self.report(lines, "gopls")
                self.assertEqual("PASS", result["status"])
                self.assertEqual(108, result["raw_diagnostics"])
                self.assertEqual({platform: 108}, result["platform_reviewed_diagnostics"])
                self.assertEqual({platform: []}, result["platform_missing_locations"])

    def test_staticcheck_absolute_operator_paths_normalize(self) -> None:
        self.assertEqual("PASS", self.report(self.synthetic_lines(absolute=True))["status"])

    def test_new_sa1012_location_is_a_failure(self) -> None:
        lines = self.synthetic_lines()
        lines.append(f"cmd/synthetic/new_test.go:9:4: {verifier.NIL_MESSAGE} (SA1012)")
        result = self.report(lines)
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(109, result["raw_diagnostics"])
        self.assertEqual(1, result["unreviewed_sa1012"])

    def test_new_other_rule_is_a_failure(self) -> None:
        result = self.report(self.synthetic_lines() + ["cmd/synthetic/new_test.go:9:4: unused helper (U1000)"])
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(1, result["other_diagnostics"])
        self.assertEqual(108, result["reviewed_diagnostics"])

    def test_gopls_other_diagnostic_fails_even_at_a_reviewed_location(self) -> None:
        lines = self.synthetic_lines("gopls")
        first = self.inventory["entries"][0]
        lines.append(f'{first["path"]}:{first["line"]}:{first["column"]}: impossible condition: nil != nil')
        result = self.report(lines, "gopls")
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(1, result["other_diagnostics"])

    def test_missing_report_location_fails(self) -> None:
        result = self.report(self.synthetic_lines()[1:])
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(1, result["missing_reviewed_locations"])

    def test_malformed_line_is_never_silently_discarded(self) -> None:
        result = self.report(self.synthetic_lines() + ["analyzer failed to load a package"])
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(109, result["raw_nonempty_lines"])
        self.assertEqual(108, result["raw_diagnostics"])
        self.assertEqual(1, len(result["malformed_lines"]))

    def test_empty_report_does_not_mean_clean(self) -> None:
        result = self.report([])
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(108, result["missing_reviewed_locations"])

    def test_duplicate_same_platform_is_not_an_allowed_darwin_pair(self) -> None:
        for kind in ("staticcheck", "gopls"):
            with self.subTest(kind=kind):
                lines = self.synthetic_lines(kind)
                result = self.report(lines + [lines[0]], kind)
                self.assertEqual("FAIL", result["status"])
                self.assertEqual(1, result["unexpected_repeated_diagnostics"])

    def test_wrong_message_cannot_be_authorized_by_sa1012_label(self) -> None:
        lines = self.synthetic_lines()
        lines[0] = lines[0].replace(verifier.NIL_MESSAGE, "a different diagnostic")
        result = self.report(lines)
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(1, result["other_diagnostics"])
        self.assertEqual(1, result["missing_reviewed_locations"])

    def test_traversal_or_unrelated_absolute_paths_fail(self) -> None:
        for prefix in ("../", "/tmp/unrelated-project/"):
            with self.subTest(prefix=prefix):
                lines = self.synthetic_lines()
                lines[0] = prefix + lines[0]
                result = self.report(lines)
                self.assertEqual("FAIL", result["status"])
                self.assertEqual(1, len(result["malformed_lines"]))

    def test_invalid_gopls_range_fails(self) -> None:
        lines = self.synthetic_lines("gopls")
        entry = self.inventory["entries"][0]
        lines[0] = lines[0].replace(f':{entry["column"]}-{entry["column"] + 3}:', f':{entry["column"]}-{entry["column"]}:')
        result = self.report(lines, "gopls")
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(1, len(result["malformed_lines"]))

    def test_gopls_nil_range_cannot_extend_past_literal_or_cross_lines(self) -> None:
        entry = self.inventory["entries"][0]
        for end in ("999999:999999", f'{entry["line"] + 1}:{entry["column"] + 3}', str(entry["column"] + 4)):
            with self.subTest(end=end):
                lines = self.synthetic_lines("gopls")
                old = f':{entry["column"]}-{entry["column"] + 3}:'
                lines[0] = lines[0].replace(old, f':{entry["column"]}-{end}:')
                result = self.report(lines, "gopls")
                self.assertEqual("FAIL", result["status"])
                self.assertEqual(1, len(result["malformed_lines"]))
                self.assertIn("exactly three bytes", result["malformed_lines"][0]["error"])

    def test_old_synthetic_positions_and_actionable_diagnostics_fail(self) -> None:
        lines = self.synthetic_lines()
        for index in range(6):
            entry = self.inventory["entries"][index]
            lines[index] = lines[index].replace(f':{entry["line"]}:', f':{entry["line"] + 1000}:', 1)
        lines.append("cmd/synthetic/old_test.go:9:4: redundant return (S1023)")
        result = self.report(lines)
        self.assertEqual("FAIL", result["status"])
        self.assertEqual(6, result["unreviewed_sa1012"])
        self.assertEqual(6, result["missing_reviewed_locations"])
        self.assertEqual(1, result["other_diagnostics"])

    def test_cli_optional_reports_are_read_only_and_keep_unknown_analyzer_exit(self) -> None:
        staticcheck = self.repo / "SYNTHETIC-staticcheck.txt"
        gopls = self.repo / "SYNTHETIC-gopls.txt"
        staticcheck.write_text("\n".join(self.synthetic_lines()) + "\n")
        gopls.write_text("\n".join(self.synthetic_lines("gopls", absolute=True, darwin=True)) + "\n")
        before = (staticcheck.read_bytes(), gopls.read_bytes())
        output = io.StringIO()
        with redirect_stdout(output):
            code = verifier.main(["--repo", str(self.repo), "--staticcheck-report", str(staticcheck), "--gopls-report", str(gopls)])
        result = json.loads(output.getvalue())
        self.assertEqual(0, code)
        self.assertTrue(result["analyzer_reports_checked"])
        self.assertFalse(result["analyzers_executed"])
        self.assertIsNone(result["reports"]["staticcheck"]["raw_analyzer_exit_code"])
        self.assertEqual(before, (staticcheck.read_bytes(), gopls.read_bytes()))

    def test_cli_failures_are_nonzero_json_not_a_success_summary(self) -> None:
        self.inventory["entries"][0]["reason"] = ""
        self.save_metadata()
        output = io.StringIO()
        with redirect_stdout(output):
            code = verifier.main(["--repo", str(self.repo)])
        result = json.loads(output.getvalue())
        self.assertEqual(1, code)
        self.assertEqual("FAIL", result["status"])
        self.assertFalse(result["analyzer_reports_checked"])


if __name__ == "__main__":
    unittest.main()
