# Iter2000–2003: signed journal acknowledgement chronology

`Ack` must not accept signed payout evidence whose `prepared_at` or `resolved_at` storage class or UTC representation is corrupt. A matching hash alone is insufficient. Iter2000–2001 add transactional storage-class and canonical time validation; Iter2002–2003 supply seven adversarial scenarios with rollback and repair checks.

## Verified

- Go 1.23.2, offline modules: focused `TestAck2002|TestAck1998|TestAck1999` PASS.
- Focused `go test -race` covering `TestAck200[23]|TestAck199[89]` PASS.
- General suite attempted, but timed out while SQLite remained unfinished. This is not a general PASS.

## Remaining

Signed journal recovery and multiprocess fencing, finality/reorg, X.7 authority, store parity, general Go/race, and real E2E certification are not closed by this change. No blockchain RPC or Wallet funds used.
