package admin

import (
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Admin in-memory snapshots cross the administrative API boundary. big.Int
// values are mutable; copying a struct alone must not grant callers write
// access to stored amounts or budgets without authorization and audit.
func copyAdminBigInt5569(value *big.Int) *big.Int {
	if value == nil {
		return nil
	}
	return new(big.Int).Set(value)
}

func copyAdminCatalogToken5569(token domain.FaucetTokenCatalogEntry) domain.FaucetTokenCatalogEntry {
	token.AmountWei = copyAdminBigInt5569(token.AmountWei)
	token.DailyBudgetWei = copyAdminBigInt5569(token.DailyBudgetWei)
	return token
}

func copyAdminRegistration5569(reg domain.FaucetTokenRegistration) domain.FaucetTokenRegistration {
	reg.AmountWei = copyAdminBigInt5569(reg.AmountWei)
	reg.DailyBudgetWei = copyAdminBigInt5569(reg.DailyBudgetWei)
	return reg
}
