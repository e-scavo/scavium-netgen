#!/usr/bin/env python3
"""Verify the 6569.6 reviewed-warning inventory without hiding raw diagnostics.

With no reports, PASS verifies source evidence only. Optional text reports must
contain exactly the 108 reviewed SA1012 locations, with no other diagnostics.
This program does not run an analyzer and cannot recover its process exit code
from diagnostic text. Gopls may emit one plain and one [darwin] copy per location.
"""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import sys


CUT = "6569.6"
EXPECTED_COUNT = 108
INVENTORY = "scripts/impl26/warnings_inventory_6569_6.json"
SELECTION = "scripts/impl26/focused_go_selection_6569_6.json"
NIL_MESSAGE = (
    "do not pass a nil Context, even if a function permits it; pass context.TODO "
    "if you are unsure about which Context to use"
)
HASH_RE = re.compile(r"[0-9a-f]{64}\Z")
TEST_RE = re.compile(r"Test[A-Za-z0-9_]+\Z")
FUNCTION_RE = re.compile(r"^func\s+(?:\([^\n]*?\)\s+)?([A-Za-z_]\w*)\s*\(", re.M)
LOCATION_RE = re.compile(
    r"(?P<path>.+\.go):(?P<line>[1-9]\d*):(?P<column>[1-9]\d*)"
    r"(?:-(?:(?P<end_line>[1-9]\d*):)?(?P<end_column>[1-9]\d*))?: (?P<message>.+)\Z"
)
RULE_RE = re.compile(r"(?P<message>.+) \((?P<rule>[A-Z]+[0-9]+)\)\Z")


class VerificationError(ValueError):
    """An inventory or source precondition was not established."""


def require(condition: bool, message: str) -> None:
    if not condition:
        raise VerificationError(message)


def unique_object(pairs: list[tuple[str, object]]) -> dict:
    result = {}
    for key, value in pairs:
        require(key not in result, f"duplicate JSON key: {key}")
        result[key] = value
    return result


def load_json(repo: Path, relative: str) -> dict:
    path = repo / relative
    try:
        value = json.loads(read_source(repo, relative).decode("utf-8"), object_pairs_hook=unique_object)
    except (OSError, UnicodeError, json.JSONDecodeError) as exc:
        raise VerificationError(f"cannot read JSON {path}: {exc}") from exc
    require(isinstance(value, dict), f"JSON root must be an object: {path}")
    return value


def relative_path(value: object) -> str:
    require(isinstance(value, str) and bool(value), "source path must be a nonempty string")
    require("\\" not in value and "\x00" not in value, f"unsafe source path: {value!r}")
    path = PurePosixPath(value)
    require(not path.is_absolute(), f"source path must be relative: {value}")
    require(all(part not in ("", ".", "..") for part in value.split("/")), f"unsafe source path: {value}")
    require(path.as_posix() == value, f"noncanonical source path: {value}")
    return value


def read_source(repo: Path, relative: str) -> bytes:
    relative = relative_path(relative)
    current = repo
    for part in PurePosixPath(relative).parts:
        current = current / part
        require(not current.is_symlink(), f"symlinked source is not accepted: {relative}")
    require(current.is_file(), f"missing source file: {relative}")
    try:
        return current.read_bytes()
    except OSError as exc:
        raise VerificationError(f"cannot read source {relative}: {exc}") from exc


def positive_int(value: object, label: str) -> int:
    require(type(value) is int and value > 0, f"{label} must be a positive integer")
    return value


def substantive_text(value: object, label: str) -> str:
    require(isinstance(value, str) and len(value.strip()) >= 12, f"missing or incomplete {label}")
    require(value.strip().lower() not in {"todo", "not reviewed", "to be reviewed"}, f"incomplete {label}")
    return value


def selected_tests(selection: dict) -> set[tuple[str, str]]:
    require(selection.get("cut") == CUT and selection.get("base") == "6569.5", "wrong focused selection cut/base")
    packages = selection.get("packages")
    require(isinstance(packages, list) and packages, "missing focused selection packages")
    result = set()
    seen_packages = set()
    for item in packages:
        require(isinstance(item, dict), "malformed focused selection package")
        package = item.get("package")
        require(isinstance(package, str) and package.startswith("./"), "focused package must start with ./")
        relative_path(package[2:])
        require(package not in seen_packages, f"duplicate focused package: {package}")
        seen_packages.add(package)
        tests = item.get("expected")
        require(isinstance(tests, list) and tests, f"empty focused test list: {package}")
        for test in tests:
            require(isinstance(test, str) and TEST_RE.fullmatch(test), f"invalid focused test: {test!r}")
            require((package, test) not in result, f"duplicate focused test: {package}::{test}")
            result.add((package, test))
    return result


def validate_inventory(repo: Path) -> tuple[dict, dict]:
    """Validate actual source bytes and return exact reviewed locations."""
    inventory = load_json(repo, INVENTORY)
    required_keys = {
        "schema", "cut", "base", "reviewed_negative_count", "policy", "baseline_reports",
        "source_hashes", "entries", "corrections", "format_only_files", "expected_reports",
    }
    require(set(inventory) == required_keys, "inventory root keys do not match schema 1")
    require(type(inventory["schema"]) is int and inventory["schema"] == 1, "unsupported inventory schema")
    require(inventory["cut"] == CUT and inventory["base"] == "6569.5", "wrong inventory cut/base")
    require(type(inventory["reviewed_negative_count"]) is int and inventory["reviewed_negative_count"] == EXPECTED_COUNT, "inventory must retain 108 reviewed diagnostics")
    substantive_text(inventory["policy"], "inventory policy")
    baseline = inventory["baseline_reports"]
    require(isinstance(baseline, dict) and baseline, "missing baseline report hashes")
    for name, digest in baseline.items():
        require(isinstance(name, str) and name and isinstance(digest, str) and HASH_RE.fullmatch(digest), "invalid baseline report hash")
    expected_reports = {
        "staticcheck_unique": EXPECTED_COUNT, "gopls_unique": EXPECTED_COUNT,
        "gopls_raw_if_both_platforms": EXPECTED_COUNT * 2, "other_diagnostics": 0,
    }
    require(inventory["expected_reports"] == expected_reports, "unexpected raw report expectations")
    pins = inventory["source_hashes"]
    require(isinstance(pins, dict) and pins, "missing source hash pins")
    sources = {}
    for path, digest in pins.items():
        relative_path(path)
        require(path.endswith(".go"), f"source pin is not a Go file: {path}")
        require(isinstance(digest, str) and HASH_RE.fullmatch(digest), f"invalid source hash: {path}")
        raw = read_source(repo, path)
        actual = hashlib.sha256(raw).hexdigest()
        require(actual == digest, f"source hash mismatch: {path}; expected={digest}; actual={actual}")
        try:
            sources[path] = raw.decode("utf-8")
        except UnicodeError as exc:
            raise VerificationError(f"source is not UTF-8: {path}") from exc
    require(isinstance(inventory["corrections"], list), "corrections must be a list")
    for correction in inventory["corrections"]:
        require(isinstance(correction, dict) and isinstance(correction.get("path"), str) and correction["path"] in pins, "correction lacks a pinned source")
    require(isinstance(inventory["format_only_files"], list), "format_only_files must be a list")
    for path in inventory["format_only_files"]:
        require(isinstance(path, str) and path in pins, "format-only file lacks a source pin")
    linked_tests = selected_tests(load_json(repo, SELECTION))
    entries = inventory["entries"]
    require(isinstance(entries, list) and len(entries) == EXPECTED_COUNT, "inventory must contain exactly 108 entries")
    locations = {}
    ids = set()
    for entry in entries:
        require(isinstance(entry, dict), "inventory entry must be an object")
        entry_id = entry.get("id")
        require(isinstance(entry_id, str) and re.fullmatch(r"SA1012-\d{3}", entry_id), "invalid inventory entry id")
        require(entry_id not in ids, f"duplicate inventory id: {entry_id}")
        ids.add(entry_id)
        require(entry.get("rule") == "SA1012", f"unreviewed rule in inventory: {entry_id}")
        require(entry.get("classification") == "intentional_negative_nil_context", f"unreviewed classification: {entry_id}")
        path = relative_path(entry.get("path"))
        require(path.endswith("_test.go") and path in sources, f"reviewed site lacks a pinned test source: {path}")
        line = positive_int(entry.get("line"), f"{entry_id} line")
        column = positive_int(entry.get("column"), f"{entry_id} column")
        positive_int(entry.get("old_line"), f"{entry_id} old_line")
        positive_int(entry.get("old_column"), f"{entry_id} old_column")
        key = (path, line, column)
        require(key not in locations, f"duplicate reviewed location: {path}:{line}:{column}")
        substantive_text(entry.get("reason"), f"{entry_id} reason")
        substantive_text(entry.get("assertion"), f"{entry_id} assertion")
        require(isinstance(entry.get("assertion_kind"), str) and entry["assertion_kind"].strip(), f"missing assertion kind: {entry_id}")
        require(isinstance(entry.get("limitations"), str), f"missing limitations field: {entry_id}")
        source = sources[path]
        lines = source.splitlines()
        require(line <= len(lines), f"reviewed line outside source: {path}:{line}")
        require(entry.get("source_line") == lines[line - 1], f"reviewed source line changed: {path}:{line}")
        raw_line = lines[line - 1].encode("utf-8")
        start = column - 1
        require(raw_line[start:start + 3] == b"nil", f"reviewed literal nil changed: {path}:{line}:{column}")
        before = raw_line[start - 1:start] if start else b""
        after = raw_line[start + 3:start + 4]
        require(not (before and (before.isalnum() or before == b"_")) and not (after and (after.isalnum() or after == b"_")), f"reviewed column is not a literal nil token: {path}:{line}:{column}")
        package = "./" + str(PurePosixPath(path).parent)
        require(entry.get("package") == package, f"entry package does not match source: {entry_id}")
        test = entry.get("test")
        require(isinstance(test, str) and TEST_RE.fullmatch(test), f"invalid linked test: {entry_id}")
        require((package, test) in linked_tests, f"reviewed test absent from focal selection: {package}::{test}")
        declarations = [(source.count("\n", 0, match.start()) + 1, match.group(1)) for match in FUNCTION_RE.finditer(source)]
        before_site = [(number, name) for number, name in declarations if number <= line]
        require(before_site and before_site[-1][1] == test, f"reviewed location is not in linked test: {entry_id} {test}")
        guards = entry.get("production_guards")
        require(isinstance(guards, list) and guards, f"missing production guard evidence: {entry_id}")
        for guard in guards:
            require(isinstance(guard, dict), f"malformed production guard: {entry_id}")
            guard_path = relative_path(guard.get("path"))
            require(guard_path in sources and not guard_path.endswith("_test.go"), f"production guard lacks a pinned production source: {entry_id}")
            require(isinstance(guard.get("function"), str) and guard["function"].strip(), f"missing production guard function: {entry_id}")
            evidence = substantive_text(guard.get("evidence"), f"{entry_id} production guard evidence")
            require(evidence in sources[guard_path], f"production guard evidence changed: {entry_id} {guard_path}")
        locations[key] = entry
    require(ids == {f"SA1012-{number:03d}" for number in range(1, EXPECTED_COUNT + 1)}, "inventory id coverage is incomplete")
    summary = {
        "status": "PASS", "source_files_checked": len(pins),
        "reviewed_negative_diagnostics": len(locations),
        "reviewed_tests": len({(entry["package"], entry["test"]) for entry in entries}),
        "source_hashes_checked": True, "literal_nil_inputs_preserved": True,
        "production_guard_evidence_checked": True, "focal_test_links_checked": True,
    }
    return summary, locations


def normalize_report_path(value: str, repo: Path) -> str:
    """Accept this checkout or the operator's Unix scavium-netgen checkout."""
    if value.startswith("/"):
        prefix = repo.as_posix().rstrip("/") + "/"
        if value.startswith(prefix):
            value = value[len(prefix):]
        else:
            marker = "/scavium-netgen/"
            require(marker in value, f"absolute diagnostic path is outside scavium-netgen: {value}")
            value = value.rsplit(marker, 1)[1]
    elif value.startswith("./"):
        value = value[2:]
    return relative_path(value)


def check_report(text: str, kind: str, expected: dict, repo: Path) -> dict:
    """Classify all raw lines; retain diagnostics and fail on any discrepancy."""
    require(kind in {"staticcheck", "gopls"}, f"unsupported report type: {kind}")
    raw_lines = [(number, line) for number, line in enumerate(text.splitlines(), 1) if line.strip()]
    malformed = []
    parsed = []
    duplicates = []
    seen_variants = set()
    for number, raw in raw_lines:
        try:
            match = LOCATION_RE.fullmatch(raw.rstrip())
            require(match is not None, "expected path.go:line:column: diagnostic")
            path = normalize_report_path(match["path"], repo)
            line, column = int(match["line"]), int(match["column"])
            if match["end_column"]:
                require(kind == "gopls", "unexpected range in Staticcheck text")
                end_line = int(match["end_line"] or line)
                require((end_line, int(match["end_column"])) > (line, column), "invalid diagnostic range")
            message = match["message"]
            platform = ""
            if kind == "gopls" and message.endswith(" [darwin]"):
                message = message[:-9]
                platform = "darwin"
            rule_match = RULE_RE.fullmatch(message)
            if kind == "staticcheck":
                require(rule_match is not None, "Staticcheck diagnostic lacks a rule code")
                rule, message = rule_match["rule"], rule_match["message"]
            elif rule_match is not None:
                rule, message = rule_match["rule"], rule_match["message"]
            else:
                rule = "SA1012" if message == NIL_MESSAGE else "gopls:other"
            is_reviewed_message = rule == "SA1012" and message == NIL_MESSAGE
            if is_reviewed_message and match["end_column"]:
                require(
                    int(match["end_line"] or line) == line and int(match["end_column"]) == column + 3,
                    "reviewed nil range must span exactly three bytes on the same line",
                )
            diagnostic = {
                "path": path, "line": line, "column": column, "rule": rule,
                "message": message, "platform": platform, "raw_line": number,
                "is_reviewed_message": is_reviewed_message,
            }
            variant = (path, line, column, rule, message, platform)
            if variant in seen_variants:
                duplicates.append(number)
            seen_variants.add(variant)
            parsed.append(diagnostic)
        except ValueError as exc:
            malformed.append({"raw_line": number, "error": str(exc), "text": raw[:300]})
    unique = {(d["path"], d["line"], d["column"], d["rule"], d["message"]) for d in parsed}
    reviewed = {(d["path"], d["line"], d["column"]) for d in parsed if d["is_reviewed_message"] and (d["path"], d["line"], d["column"]) in expected}
    other = {key for key in unique if key[3] != "SA1012" or key[4] != NIL_MESSAGE}
    unknown = {(d["path"], d["line"], d["column"]) for d in parsed if d["is_reviewed_message"] and (d["path"], d["line"], d["column"]) not in expected}
    missing = set(expected) - reviewed
    platform_reviewed = {}
    platform_missing = {}
    if kind == "gopls":
        for platform in sorted({d["platform"] for d in parsed}):
            covered = {
                (d["path"], d["line"], d["column"])
                for d in parsed
                if d["platform"] == platform and d["is_reviewed_message"]
                and (d["path"], d["line"], d["column"]) in expected
            }
            label = platform or "plain"
            platform_reviewed[label] = len(covered)
            platform_missing[label] = set(expected) - covered
    failures = []
    if malformed:
        failures.append(f"{len(malformed)} malformed or unrecognized raw report lines")
    if duplicates:
        failures.append(f"{len(duplicates)} repeated diagnostics with the same platform variant")
    if other:
        failures.append(f"{len(other)} non-reviewed diagnostics or messages")
    if unknown:
        failures.append(f"{len(unknown)} SA1012 locations are outside the reviewed inventory")
    if missing:
        failures.append(f"{len(missing)} reviewed SA1012 locations are missing")
    for platform, absent in platform_missing.items():
        if absent:
            failures.append(f"gopls platform {platform} is missing {len(absent)} reviewed SA1012 locations")
    def display_location(key: tuple) -> str:
        return f"{key[0]}:{key[1]}:{key[2]}"
    return {
        "status": "FAIL" if failures else "PASS", "analyzer": kind,
        "raw_nonempty_lines": len(raw_lines), "raw_diagnostics": len(parsed),
        "unique_diagnostics": len(unique), "reviewed_diagnostics": len(reviewed),
        "reviewed_raw_diagnostics": sum(d["is_reviewed_message"] and (d["path"], d["line"], d["column"]) in expected for d in parsed),
        "other_diagnostics": len(other), "unreviewed_sa1012": len(unknown),
        "platform_duplicates_normalized": len(parsed) - len(unique) - len(duplicates),
        "platform_reviewed_diagnostics": platform_reviewed,
        "platform_missing_locations": {platform: [display_location(key) for key in sorted(absent)] for platform, absent in platform_missing.items()},
        "unexpected_repeated_diagnostics": len(duplicates), "missing_reviewed_locations": len(missing),
        "raw_analyzer_exit_code": None,
        "raw_analyzer_exit_code_evidence": "not recorded by a plain diagnostic text report; analyzer was not run by this checker",
        "failures": failures, "malformed_lines": malformed,
        "unknown_locations": [display_location(key) for key in sorted(unknown)],
        "missing_locations": [display_location(key) for key in sorted(missing)],
        "other_locations": [{"location": display_location(key), "rule": key[3], "message": key[4]} for key in sorted(other)],
    }


def verify(repo: Path, staticcheck_report: Path | None = None, gopls_report: Path | None = None) -> dict:
    repo = repo.resolve()
    source_result, expected = validate_inventory(repo)
    reports = {}
    for kind, path in (("staticcheck", staticcheck_report), ("gopls", gopls_report)):
        if path is None:
            continue
        try:
            raw = path.read_bytes()
            text = raw.decode("utf-8")
        except (OSError, UnicodeError) as exc:
            raise VerificationError(f"cannot read {kind} report {path}: {exc}") from exc
        result = check_report(text, kind, expected, repo)
        result["report_sha256"] = hashlib.sha256(raw).hexdigest()
        result["report_path"] = str(path)
        reports[kind] = result
    return {
        "cut": CUT, "status": "FAIL" if any(r["status"] != "PASS" for r in reports.values()) else "PASS",
        "source_check": source_result, "analyzer_reports_checked": bool(reports),
        "reports": reports, "analyzers_executed": False,
        "meaning": "Source evidence and any supplied report match the reviewed inventory. The 108 intentional raw SA1012 diagnostics remain; PASS does not mean zero raw warnings or analyzer exit zero.",
    }


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=Path(__file__).resolve().parents[2])
    parser.add_argument("--staticcheck-report", type=Path)
    parser.add_argument("--gopls-report", type=Path)
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo, args.staticcheck_report, args.gopls_report)
    except (VerificationError, OSError, UnicodeError) as exc:
        result = {
            "cut": CUT, "status": "FAIL", "analyzer_reports_checked": False,
            "analyzers_executed": False, "failures": [str(exc)],
        }
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result["status"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
