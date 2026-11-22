# PhaseX impl26 iteration 1813 — wallet challenge offset-safe expiry

The one-shot challenge consumption SQL previously included a lexicographic `expires_at > ?` comparison. A valid RFC3339 timestamp with an offset is not lexicographically ordered relative to the UTC representation of the same timeline. A challenge expiring in three minutes, serialized with a -05:00 offset, could be rejected.

The SQL update retains its atomic `consumed_at IS NULL` condition. The existing `walletChallengeValidAt1025` Go time checks before the update and commit-time Go check after the update continue to reject expired or future-created challenges. Any failure rolls back the transaction.

Offline witness: `TestWalletChallenge1813OffsetExpiryAtomicSingleUse`; selected existing regression 1021, 1025, 1026 PASS. No live wallet or blockchain testing was performed.
