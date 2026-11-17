# Implementación 26 — iteración 875 (acumulativo sobre 864)

Se rechazan identificadores de claim no canónicos en `PrepareSignedTransaction` y antecedentes históricos del journal con `claim_id` vacío o compuesto únicamente de espacios. La inspección ocurre en la transacción de preparación antes del INSERT. Tests: `TestPrepareSigned875RejectsNonCanonicalClaimID`, `TestPrepareSigned875RejectsMalformedHistoricalClaimID`.

Este parche es acumulativo con 865–874 y NO se recomienda aplicar aún en producción. Se conserva la base 864. Validación Go 1.24+ pendiente en entorno del usuario. E2E real diferida. P0 pendiente: auditoría integral de recuperación, nonce, fencing, reorg, RPC ambiguo y doble payout.
