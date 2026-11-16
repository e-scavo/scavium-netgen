# Implementation 26 / iterations 586-588: host-local signer identity fencing

- 586: acquire an additional non-expiring Linux `flock` keyed by EVM chain ID and signer address, **before opening SQLite**. This serializes distinct database paths sharing the same signing identity under the same OS user and home directory.
- 587: retain both database and identity locks until background workers have stopped; release the signer identity lock last. Startup failures release both locks. Non-Linux live mode fails closed.
- 588: regression tests cover same-process and child-process contention, chain separation, release, malformed key/chain, and unsafe lock directory.

## Limitations and safety

This is **host-local** fencing only. Different machines, OS users, HOME directories, containers with separate filesystems, or processes not participating in the protocol can still use the same private key. Deploy exactly one authorized live sender per EVM signing identity until a distributed coordinator with fencing tokens and durable nonce ownership is implemented and validated. The lock directory (`~/.scavium-faucet-sender-locks`, 0700) and files (0600) must not be unlinked or replaced while any process may be active. A Linux advisory lock is not a substitute for RPC ambiguity handling, restart recovery, or end-to-end EVM tests.

Go test/build/race acceptance is pending Go >=1.24 in the available environment. Do not deploy live yet.
