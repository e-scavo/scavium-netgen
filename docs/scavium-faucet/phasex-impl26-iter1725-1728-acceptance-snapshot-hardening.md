# Impl26 iterations 1725-1728: package acceptance snapshot hardening

Base: installed 1619; cumulative differential 1620-1724 applied in isolated worktree.

## 1725: global normal test attempt

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=900s ./...` exceeded the execution budget without a global exit status. Individual package PASS lines do not constitute a global PASS. The long-running SQLite package is the main obstacle to a single-call acceptance in this environment.

## 1726-1727: resumable verifier safety

Updated `scripts/verify-impl26-iter1722-package-matrix.sh` to reject concurrent verifiers sharing a log directory; bind markers to the source tree, package inventory, execution mode and Go environment; recheck the snapshot before and after every package; and write a complete acceptance marker only after every package passed on the same snapshot. These changes prevent false acceptance on mixed revisions and concurrent log corruption.

Added `scripts/verify-impl26-iter1726-package-matrix-regression.sh`, an isolated fake-Go harness covering unchanged resume, mid-test mutation rejection and concurrent-run rejection. All three scenarios passed. The real config, chain and frontend package tests also passed.

## Scope and limitations

No payout production logic changed in these iterations. No full global normal/race PASS and no offline acceptance 1576 PASS were obtained. Previously reported SQLite complete PASS on 1620-1719 is historical and does not certify this cumulative revision.

Do not apply the incremental yet. Continue from 1729 with package-matrix normal/race completion, 1576 acceptance and substantive multiprocess/finality coverage.
