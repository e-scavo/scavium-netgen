# Impl26 / 1571-1572: strict resumable acceptance

Base: cumulative 1570, from full repository 1471.

## 1571: test-free package shards

The resumable verifier previously rejected `cmd/faucet-send`, which has no test files, because the strict acceptance parser correctly requires at least one executed test for an entire suite. A new explicit `--allow-no-tests` option is used **only** when validating individual package shards. It accepts zero executed tests only if all package terminal events are verified `skip` with explicit `[no test files]` output. The final aggregate remains strict and requires tests executed.

Adversarial regressions confirm: single-package no-test evidence is accepted only with the option; without it the same evidence fails; an unmarked skip remains invalid. The existing 12 adversarial parser scenarios pass.

## 1572: cache invalidation

Source fingerprint now covers scripts/*.sh and scripts/*.py in addition to Go, SQL, go.mod and go.sum. This invalidates cached PASS shards when verification logic changes. Existing resume self-test passes for first run, cache reuse and corrupt cache rejection.

## Validation / remaining work

PASS: parser adversarial self-test, resume self-test, shell syntax, worker and faucet Go package tests (Go 1.23.2, offline dependencies).

A resumable normal run reached 15 individually verified package results, then entered the long SQLite suite before the observation window ended. No aggregate PASS, race aggregate PASS, or full 1396 acceptance PASS is claimed. Continue resumable normal/race and cross-process checks; retain complete evidence and investigate any timeout.

Do not apply this cumulative ZIP yet; continue accumulating milestones.
