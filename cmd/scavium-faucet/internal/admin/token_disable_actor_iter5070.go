package admin

import "scavium-netgen/cmd/scavium-faucet/internal/domain"

// validTokenDisableActor5070 is retained for compatibility with existing package callers.
func validTokenDisableActor5070(actor string) bool { return domain.ValidTokenDisableActor5082(actor) }
