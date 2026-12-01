package admin

import (
	"context"
	"errors"
	"fmt"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
)

// ErrInvalidTokenDisableInput distinguishes malformed client input from
// valid requests blocked by token/campaign authority. Preserve the legacy
// ErrInvalidCampaign identity for existing non-HTTP callers.
var ErrInvalidTokenDisableInput = fmt.Errorf("%w: invalid token disable input", ErrInvalidCampaign)

// DisableTokenKey opts into durable, atomic replay. No fallback is permitted:
// a successful response must mean that the request key was persisted.
func (s *SQLiteReadAdminService) DisableTokenKey(ctx context.Context, id, actor, requestKey string) error {
	if ctx == nil {
		return errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter5051: never normalize the token ID or durable replay key. The SQLite
	// writer rejects non-canonical IDs and control/whitespace keys; normalizing
	// here could alias distinct requests before they reach the durable ledger.
	actor = strings.TrimSpace(actor)
	if !domain.ValidTokenDisableID5082(id) || !validTokenDisableActor5070(actor) || !validDisableTokenReplayKey5051(requestKey) {
		return ErrInvalidTokenDisableInput
	}
	if s.isReservedTokenID(id) {
		return ErrInvalidTokenDisableInput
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

// Keep the admin boundary aligned with the persistent replay-key contract.
func validDisableTokenReplayKey5051(key string) bool {
	return domain.ValidTokenDisableReplayKey5086(key)
}
