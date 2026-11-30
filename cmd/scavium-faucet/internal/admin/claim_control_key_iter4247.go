package admin

import (
	"context"
	"strings"
)

// ClaimControlWithAuditKey bypasses the non-keyed preflight, allowing a
// committed request to be replayed safely after a client timeout or restart.
// A persistent transactional adapter is mandatory: never fall back to memory.
func (s *SQLiteReadAdminService) ClaimControlWithAuditKey(ctx context.Context, retry bool, id, actor, key string) error {
	if strings.TrimSpace(actor) == "" {
		return ErrInvalidCampaign
	}

	if s == nil || s.reads == nil {
		return ErrAtomicAuditRequired
	}
	adapter, ok := s.reads.(interface {
		AdminClaimControlWithAuditKey(context.Context, bool, string, string, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	return adapter.AdminClaimControlWithAuditKey(ctx, retry, id, actor, key)
}
