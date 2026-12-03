package admin

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// ErrOwnerCampaignPreflightStale5794 is an advisory stale unkeyed CAS result.
// A keyed replay must always reach its durable idempotency ledger instead.
var ErrOwnerCampaignPreflightStale5794 = errors.New("stale owner campaign preflight")

// OwnerCampaignMutationPreflight is an optional read-only optimization used
// before consuming an owner Wallet proof. It can eliminate deterministic
// business rejections; it is NOT an authorization grant. In particular, owner,
// token, campaign version and uniqueness are rechecked at the final write.
// A custom adapter without reliable reads must not claim this capability.
func (s *InMemoryAdminService) OwnerCampaignMutationPreflight(ctx context.Context, owner common.Address, action, id string, req CampaignRequest) error {
	if s == nil || ctx == nil {
		return ErrInvalidCampaign
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if owner == (common.Address{}) {
		return ErrNotFound
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	switch action {
	case "create":
		if !s.ownerCanManageTokenLocked(owner, req.TokenID) {
			return ErrNotFound
		}
		if _, exists := s.campaigns[req.ID]; exists && req.RequestKey == "" {
			return ErrInvalidCampaign
		}
	case "update", "disable":
		previous, exists := s.campaigns[id]
		if !exists || previous.OwnerAddress != owner {
			return ErrNotFound
		}
		if action == "disable" {
			// Risk-reducing disable is allowed for the current owner even
			// when its source token has been deactivated.
			token, ok := s.dynamicTokens[previous.TokenID]
			if !ok || token.OwnerAddress != owner || s.isReservedTokenIDLocked(previous.TokenID) {
				return ErrNotFound
			}
		} else if !s.ownerCanManageTokenLocked(owner, previous.TokenID) {
			return ErrNotFound
		}
		if action == "update" && !s.ownerCanManageTokenLocked(owner, req.TokenID) {
			return ErrNotFound
		}
		if action == "disable" && !previous.Enabled && req.RequestKey == "" {
			return ErrNotFound
		}
	default:
		return ErrInvalidCampaign
	}
	return ctx.Err()
}

// The SQLite adapter checks only reliable, optional persistent reader
// capabilities. A missing reader is not evidence that the final writer cannot
// authorize a request; it is covered by OwnerCampaignMutationAvailable.
func (s *SQLiteReadAdminService) OwnerCampaignMutationPreflight(ctx context.Context, owner common.Address, action, id string, req CampaignRequest) error {
	if s == nil || ctx == nil {
		return ErrInvalidCampaign
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if owner == (common.Address{}) {
		return ErrNotFound
	}
	tokens, hasTokens := s.reads.(interface {
		GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error)
	})
	campaigns, hasCampaigns := s.reads.(interface {
		GetCampaign(context.Context, string) (domain.Campaign, error)
	})
	tokenOwned := func(tokenID string, allowDisabled bool) error {
		if s.isReservedTokenID(tokenID) {
			return ErrNotFound
		}
		if !hasTokens {
			return nil
		}
		token, err := tokens.GetFaucetToken(ctx, strings.TrimSpace(tokenID))
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if (!allowDisabled && !token.Enabled) || token.OwnerAddress != owner {
			return ErrNotFound
		}
		return nil
	}
	campaignOwned := func(campaignID string) (domain.Campaign, error) {
		if !hasCampaigns {
			return domain.Campaign{}, nil
		}
		campaign, err := campaigns.GetCampaign(ctx, campaignID)
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		if err != nil {
			return domain.Campaign{}, err
		}
		if campaign.OwnerAddress != owner {
			return domain.Campaign{}, ErrNotFound
		}
		// Iter5831: a keyed retry must reach the durable receipt even if the
		// backing token was disabled since its original commit. Ownership is
		// still verified here; the final transactional writer enforces whether
		// a replay is stale (409) or a new operation is forbidden.
		allowDisabled := action == "disable" || req.RequestKey != ""
		if err := tokenOwned(campaign.TokenID, allowDisabled); err != nil {
			return domain.Campaign{}, err
		}
		return campaign, nil
	}
	switch action {
	case "create":
		if err := tokenOwned(req.TokenID, req.RequestKey != ""); err != nil {
			return err
		}
		if hasCampaigns && req.RequestKey == "" {
			_, err := campaigns.GetCampaign(ctx, req.ID)
			if err == nil {
				return ErrInvalidCampaign
			}
			if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, domain.ErrNotFound) {
				return err
			}
		}
	case "update":
		previous, err := campaignOwned(id)
		if err != nil {
			return err
		}
		if err := tokenOwned(req.TokenID, req.RequestKey != ""); err != nil {
			return err
		}
		// Only unkeyed CAS can be preflighted: keyed retries must first
		// consult the durable receipt, even when the version changed.
		if hasCampaigns && req.RequestKey == "" && req.ExpectedUpdatedAt != "" {
			wanted, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(req.ExpectedUpdatedAt))
			if err != nil {
				return ErrInvalidCampaign
			}
			if !wanted.Equal(previous.UpdatedAt) {
				return ErrOwnerCampaignPreflightStale5794
			}
		}
	case "disable":
		previous, err := campaignOwned(id)
		if err != nil {
			return err
		}
		if hasCampaigns && !previous.Enabled && req.RequestKey == "" {
			return ErrNotFound
		}
	default:
		return ErrInvalidCampaign
	}
	return ctx.Err()
}
