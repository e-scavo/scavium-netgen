package admin

import (
	"context"
	"errors"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// UpdateTokenKey requires an atomic durable ledger, never an in-memory fallback.
func (s *SQLiteReadAdminService) UpdateTokenKey(ctx context.Context, id string, req TokenRequest, actor, key string) (domain.FaucetTokenCatalogEntry, error) {
	if s == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("nil service or context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	id, actor, key = strings.TrimSpace(id), strings.TrimSpace(actor), strings.TrimSpace(key)
	if id == "" || actor == "" || key == "" || len(key) > 128 || s.isReservedTokenID(id) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	store, ok := s.reads.(interface {
		GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error)
		UpdateFaucetTokenWithAuditKey(context.Context, domain.FaucetTokenCatalogEntry, string, string) (domain.FaucetTokenCatalogEntry, error)
	})
	if !ok {
		return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
	}
	prev, err := store.GetFaucetToken(ctx, id)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	req.ID = id
	token, err := tokenFromRequest(req, s.now().UTC(), prev.Source)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	token.CreatedAt = prev.CreatedAt
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return store.UpdateFaucetTokenWithAuditKey(ctx, token, actor, key)
}
