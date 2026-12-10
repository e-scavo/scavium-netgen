package faucet

import (
	"context"
	"errors"
	"math/big"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// PublicCampaignCompatibility6564 exposes claim-safe identity only. A positive
// preflight does not reserve quota, bypass CAPTCHA or override POST admission.
type PublicCampaignCompatibility6564 struct {
	ChainID                  string     `json:"chain_id"`
	TokenID                  string     `json:"token_id"`
	CampaignID               string     `json:"campaign_id"`
	TokenType                string     `json:"token_type"`
	AmountWei                string     `json:"amount_wei"`
	PublicEligibleNow        bool       `json:"public_eligible_now"`
	Reason                   string     `json:"reason"`
	ExplicitCampaignRequired bool       `json:"explicit_campaign_required"`
	StartsAt                 *time.Time `json:"starts_at,omitempty"`
	EndsAt                   *time.Time `json:"ends_at,omitempty"`
}

func (s *PersistentReadService) PublicCampaignCompatibility6564(ctx context.Context, tokenID, campaignID string) (PublicCampaignCompatibility6564, error) {
	var empty PublicCampaignCompatibility6564
	if s == nil || ctx == nil {
		return empty, errors.New("campaign compatibility unavailable")
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	if s.campaigns == nil {
		return empty, errors.New("campaign store unavailable")
	}
	c, err := s.campaigns.GetCampaign(ctx, campaignID)
	if err != nil {
		return empty, err
	}
	// Uniform 404 for private, nonexistent, and incompatible identities.
	if c.Scope != domain.CampaignScopePublic || c.TokenID == "" || c.TokenID != tokenID {
		return empty, domain.ErrNotFound
	}
	tokens, err := s.runtimeTokens(ctx)
	if err != nil {
		return empty, err // infrastructure failure: do not pretend the token is unknown
	}
	token, err := validateClaimTokenFromList(tokens, s.cfg.DefaultTokenID, tokenID)
	if err != nil {
		return empty, domain.ErrNotFound
	}
	if token.AmountWei == nil || token.AmountWei.Sign() <= 0 {
		return empty, domain.ErrNotFound
	}
	explicitRequired := false
	if token.Type == domain.TokenTypeERC20 {
		if catalog, ok := s.claims.(faucetTokenCatalogStore); ok {
			entry, lookupErr := catalog.GetFaucetToken(ctx, tokenID)
			if lookupErr == nil {
				if !entry.Enabled {
					return empty, domain.ErrNotFound
				}
				explicitRequired = entry.Source == "wallet_registration"
			} else if !errors.Is(lookupErr, domain.ErrNotFound) {
				return empty, lookupErr
			}
		}
	}
	now := s.now().UTC()
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	response := PublicCampaignCompatibility6564{
		ChainID:                  new(big.Int).SetInt64(s.cfg.ChainID).String(),
		CampaignID:               c.ID,
		TokenID:                  token.ID,
		TokenType:                string(token.Type),
		AmountWei:                token.AmountWei.String(),
		PublicEligibleNow:        true,
		Reason:                   "eligible",
		ExplicitCampaignRequired: explicitRequired,
		StartsAt:                 c.StartsAt,
		EndsAt:                   c.EndsAt,
	}
	switch {
	case !c.Enabled:
		response.PublicEligibleNow, response.Reason = false, "campaign_disabled"
	case c.StartsAt != nil && now.Before(c.StartsAt.UTC()):
		response.PublicEligibleNow, response.Reason = false, "campaign_not_started"
	case c.EndsAt != nil && !now.Before(c.EndsAt.UTC()):
		response.PublicEligibleNow, response.Reason = false, "campaign_ended"
	case configuredStatus(s.faucetMode()) != domain.FaucetStatusActive:
		response.PublicEligibleNow, response.Reason = false, "faucet_unavailable"
	}
	return response, nil
}
