package admin

import (
	"context"
	"errors"
	"strings"
)

// DisableTokenKey opts into durable, atomic replay. No fallback is permitted:
// a successful response must mean that the request key was persisted.
func (s *SQLiteReadAdminService) DisableTokenKey(ctx context.Context, id, actor, requestKey string) error {
	if ctx == nil {
		return errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	id, actor, requestKey = strings.TrimSpace(id), strings.TrimSpace(actor), strings.TrimSpace(requestKey)
	if id == "" || actor == "" || requestKey == "" || len(requestKey) > 128 {
		return ErrInvalidCampaign
	}
	if s.isReservedTokenID(id) {
		return ErrInvalidCampaign
	}
	keyed, ok := s.reads.(interface {
		DisableTokenWithAuditKey(context.Context, string, string, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	err := keyed.DisableTokenWithAuditKey(ctx, id, actor, requestKey)
	return err
}
