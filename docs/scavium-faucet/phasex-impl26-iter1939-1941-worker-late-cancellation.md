# Iter1939–1941 — Worker late cancellation and cleanup


## Iter1939–1941 — Worker malformed recovery/reservation cancellation preservation

- 1939: invalid recovered claim count with simultaneous cancellation preserves contract violation and shutdown; no payout reserved or sent.
- 1940: partial reservation adapter error with cancellation during lease release preserves original adapter error and shutdown; unsent claim release attempted.
- 1941: malformed multiple-claim reservation with cancellation and cleanup failure preserves contract violation, cancellation and cleanup error; all unique unsent reservations receive release attempts.
- Production: joinWorkerCancellation1934 now wraps invalid recovery count and malformed reservation cleanup paths; releaseCanceledReservation also preserves cancellation that occurs during cleanup, including when the original cause was an independent adapter error.
- Verification: complete internal/worker PASS and complete internal/worker -race PASS. No certification of real multi-process SIGKILL/fencing, full repository suite, or contractual X.1–X.7.
- Historical estimate remains 82% / 18% pending. NO APLICAR.
