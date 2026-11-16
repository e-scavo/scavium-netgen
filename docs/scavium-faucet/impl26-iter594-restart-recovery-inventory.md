# Implementation 26 — iterations 592–594: restart recovery inventory

## 592 — Post-reconciliation inventory gate

The live startup recovery path now re-inspects the SQLite sending reservations after the fenced canonical preflight succeeds. Any remaining sending reservation blocks worker startup; no automatic replay or nonce reuse is introduced. Inspection errors and cancelled contexts fail closed.

## 593 — Gate regression

Added tests for empty persisted inventory, nil context, cancelled context and nil store.

## 594 — Actual SQLite restart regression

Added tests that close and reopen the database three times for canonical confirmed receipts and ambiguous missing receipts. Assertions cover persistent request status, unresolved signed attempt count and zero broadcasts. These tests require Go >= 1.24 and have not been executed in the current Go 1.23.2 environment.

## Remaining risks

The gate is a read-only postcondition, not a distributed fencing protocol. Cross-host signer coordination, full process-crash acceptance, race tests and end-to-end EVM acceptance remain required. Do not deploy to production until Go tests and integration checks pass.
