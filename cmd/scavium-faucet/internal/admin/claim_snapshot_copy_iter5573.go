package admin

import "scavium-netgen/cmd/scavium-faucet/internal/domain"

// copyAdminClaim5573 prevents callers of the fallback admin store from
// mutating payment amounts, transaction evidence or retry scheduling through
// a returned value. The in-memory store is not an implicit write capability.
func copyAdminClaim5573(c domain.Claim) domain.Claim {
	c.AmountWei = copyAdminBigInt5569(c.AmountWei)
	if c.NextAttemptAt != nil {
		next := *c.NextAttemptAt
		c.NextAttemptAt = &next
	}
	if c.Transaction != nil {
		tx := *c.Transaction
		tx.ValueWei = copyAdminBigInt5569(tx.ValueWei)
		c.Transaction = &tx
	}
	return c
}
