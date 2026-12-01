package sqlite

import "scavium-netgen/cmd/scavium-faucet/internal/domain"

// validTokenDisableAuditActor5070 is retained for compatibility with existing package callers.
func validTokenDisableAuditActor5070(actor string) bool {
	return domain.ValidTokenDisableActor5082(actor)
}
