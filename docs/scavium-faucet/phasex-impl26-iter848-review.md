# PhaseX / implementation 26 / cumulative iteration 848

Baseline: user-supplied full 827; cumulative patch 828-848, superseding 847. Do not apply until Go 1.24 tests pass.

## Productive fixes

- Reject empty/invalid canonical blocklist removal targets rather than returning success without an audit event.
- Reject empty/whitespace claim identifiers in administrative retry and cancellation before starting a SQL transaction; canonicalize valid identifiers.
- Reject nil runtime-policy audit formatters before opening the SQL transaction, preserving fail-closed behavior and avoiding unnecessary locks.

## New regression

`TestAuthorityAudit848RejectsInvalidTargetsAndFormatters` verifies invalid requests do not create audit or blocklist rows.

## Validation limitation

Only gofmt, shell syntax, archive integrity and static review can be completed in this environment (Go 1.23.2; module requires >=1.24). No Go test, race or vet PASS is claimed. Operational blockchain tests remain deferred by agreement.

## Remaining work

P0: compile and run accumulated 828-848 regression tests, go vet, full suite and race; repair any failures. Complete canonical evidence/SQLite fencing/no-double-payout audit. P1: remaining X.2/X.3/X.4/X.6/X.7 feature gaps. Historical planning estimates: PhaseX 82%, X.5 97%; no new certified percentages.
