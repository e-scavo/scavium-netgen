package sqlite

import "scavium-netgen/cmd/scavium-faucet/internal/domain"

// The original SHA256 request hash authenticates the requested fields only
// while a receipt returned by replay still matches those same fields. Checking
// a forged JSON result against an equally forged SQLite row is insufficient.
// Time comparisons use instants to preserve accepted timezone-equivalent
// schedule representations, and the server-supplied creation/version fields
// are intentionally excluded (a CAS update preserves the creation time).
func ownerCampaignRequestedFieldsCurrent6027(result, requested domain.Campaign) bool {
	return result.ID == requested.ID &&
		result.Name == requested.Name &&
		result.TokenID == requested.TokenID &&
		result.Scope == requested.Scope &&
		result.Enabled == requested.Enabled &&
		ownerCampaignReceiptBudgetEqual5849(result.BudgetWei, requested.BudgetWei) &&
		ownerCampaignReceiptTimeEqual5849(result.StartsAt, requested.StartsAt) &&
		ownerCampaignReceiptTimeEqual5849(result.EndsAt, requested.EndsAt)
}
