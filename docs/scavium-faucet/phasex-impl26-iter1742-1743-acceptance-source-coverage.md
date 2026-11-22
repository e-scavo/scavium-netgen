# Impl26 iterations 1742-1743 — Acceptance source coverage

The resumable package acceptance script previously fingerprinted Go, SQL, web and shell inputs, but omitted Python contract checks and YAML schemas. A source change in these files could incorrectly reuse a prior package PASS. Iter1742 extends the fingerprint to Python, YAML, Dart, SVG, TypeScript, JSX, Proto, TOML and template sources. Iter1743 adds isolated regression cases that create Python and YAML files between invocations and assert that a previous PASS is not reused.

Verification: `bash scripts/verify-impl26-iter1726-package-matrix-regression.sh` PASS; `bash -n` for both scripts PASS. A complete SQLite suite was attempted but exceeded the execution window; it is not certified on this cumulative version. No production Go logic changed in these iterations.
