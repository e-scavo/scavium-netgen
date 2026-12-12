package faucet

import (
	"context"
	"errors"
	"math/big"
	"sort"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

type ownerCatalogStore6569 interface {
	ListDiscoveryTokens6569(context.Context) ([]domain.CatalogToken6569, error)
	ListOwnerTokens6569(context.Context, common.Address, int, int) ([]domain.CatalogToken6569, error)
	ListOwnerRegistrations6569(context.Context, common.Address, int, int) ([]domain.OwnerRegistration6569, error)
	ListDiscoveryCampaigns6569(context.Context, string, int, int) ([]domain.Campaign, error)
	OwnerCampaignResource6569(context.Context, common.Address, string, string, int, int) (any, error)
	MutateOwnerResource6569(context.Context, common.Address, string, string, domain.OwnerResourceRequest6569, *chain.AuthorityEvidence, chain.AuthorityReader, int64, uint64) (bool, error)
	ModeratePublication6569(context.Context, string, string, string, string) (domain.CatalogToken6569, error)
	PublicationByID6569(context.Context, string) (domain.CatalogToken6569, error)
}

func (s *PersistentReadService) ownerCatalog6569(ctx context.Context) (ownerCatalogStore6569, error) {
	if s == nil || ctx == nil {
		return nil, errors.New("owner catalog unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	repo, ok := s.claims.(ownerCatalogStore6569)
	if !ok {
		return nil, errors.New("owner catalog unavailable")
	}
	return repo, nil
}
func (s *PersistentReadService) discoveryCatalog6569(ctx context.Context) ([]domain.CatalogToken6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	dynamic, err := repo.ListDiscoveryTokens6569(ctx)
	if err != nil {
		return nil, err
	}
	out := []domain.CatalogToken6569{}
	seen := map[string]bool{}
	for _, t := range s.cfg.NormalizedTokens() {
		if !validClaimTokenMetadata5699(t) {
			return nil, errors.New("invalid configured token")
		}
		addr := ""
		if t.Type == domain.TokenTypeERC20 {
			addr = t.Address.Hex()
		}
		out = append(out, domain.CatalogToken6569{ID: t.ID, Symbol: t.Symbol, Name: t.Symbol, Type: string(t.Type), Address: addr, Decimals: t.Decimals, AmountWei: t.AmountWei.String(), Published: true, CurationStatus: "configured", DistributionEnabled: true})
		seen[t.ID] = true
	}
	for _, t := range dynamic {
		if !seen[t.ID] && t.Published {
			out = append(out, t)
			seen[t.ID] = true
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, ctx.Err()
}
func (s *PersistentReadService) DiscoveryTokens6569(ctx context.Context, limit, offset int) ([]domain.CatalogToken6569, error) {
	if limit < 1 || limit > 500 || offset < 0 || offset > 1000000 {
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	all, err := s.discoveryCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	if offset >= len(all) {
		return []domain.CatalogToken6569{}, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], nil
}
func (s *PersistentReadService) DiscoveryCampaigns6569(ctx context.Context, tokenID string, limit, offset int, address *common.Address) ([]domain.CatalogCampaign6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.discoveryCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	var token domain.CatalogToken6569
	for _, v := range all {
		if v.ID == tokenID {
			token = v
			break
		}
	}
	if token.ID == "" {
		return nil, domain.ErrNotFound
	}
	campaigns, err := repo.ListDiscoveryCampaigns6569(ctx, tokenID, limit, offset)
	if err != nil {
		return nil, err
	}
	var addrStatus *TokenStatus
	if address != nil && token.DistributionEnabled {
		result, e := s.AddressStatus(ctx, *address)
		if e != nil {
			return nil, e
		}
		for i := range result.Tokens {
			if result.Tokens[i].TokenID == tokenID {
				addrStatus = &result.Tokens[i]
				break
			}
		}
	}
	amount, ok := new(big.Int).SetString(token.AmountWei, 10)
	if !ok || amount.Sign() <= 0 {
		return nil, errors.New("invalid discovery amount")
	}
	now := s.now().UTC()
	tokenBudgetExhausted := false
	if token.DistributionEnabled {
		budget, e := s.dailyBudgetStatusAt5647(ctx, tokenID, now)
		if e != nil {
			return nil, e
		}
		if budget != nil {
			remaining, ok := new(big.Int).SetString(budget.RemainingWei, 10)
			if !ok {
				return nil, errors.New("invalid budget snapshot")
			}
			tokenBudgetExhausted = remaining.Cmp(amount) < 0
		}
	}
	out := []domain.CatalogCampaign6569{}
	for _, c := range campaigns {
		// Defense in depth: no private campaign can enter the public DTO.
		if c.Scope != domain.CampaignScopePublic || c.TokenID != tokenID {
			return nil, errors.New("invalid public campaign snapshot")
		}
		v := domain.CatalogCampaign6569{ID: c.ID, TokenID: tokenID, Name: c.Name, AmountWei: token.AmountWei, PublicEligibleNow: true, Reason: "eligible", LiveAdmissionRequired: true, StartsAt: c.StartsAt, EndsAt: c.EndsAt}
		switch {
		case !token.DistributionEnabled:
			v.Reason = "distribution_disabled"
		case !c.Enabled:
			v.Reason = "campaign_disabled"
		case c.StartsAt != nil && now.Before(c.StartsAt.UTC()):
			v.Reason = "campaign_not_started"
		case c.EndsAt != nil && !now.Before(c.EndsAt.UTC()):
			v.Reason = "campaign_ended"
		case configuredStatus(s.faucetMode()) != domain.FaucetStatusActive:
			v.Reason = "faucet_unavailable"
		case tokenBudgetExhausted:
			v.Reason = "token_budget_exhausted"
		case address != nil && (addrStatus == nil || !addrStatus.Eligible):
			v.Reason = "address_not_eligible"
			if addrStatus != nil {
				v.Reason = addrStatus.Reason
			}
		}
		if v.Reason == "eligible" && c.BudgetWei != nil && c.BudgetWei.Sign() > 0 {
			if s.campaigns == nil {
				return nil, errors.New("campaign budget unavailable")
			}
			usage, e := s.campaigns.CampaignUsage(ctx, c.ID, dailyBudgetStatuses())
			if e != nil {
				return nil, e
			}
			if usage.UsedWei == nil || usage.UsedWei.Sign() < 0 {
				return nil, errors.New("campaign budget unavailable")
			}
			if new(big.Int).Add(usage.UsedWei, amount).Cmp(c.BudgetWei) > 0 {
				v.Reason = "campaign_budget_exhausted"
			}
		}
		// Only a coarse denial is public: never publish the private ledger
		// or shared distributor balances. Actual gas price and solvency are
		// checked at claim admission, not promised by this discovery page.
		if v.Reason == "eligible" && token.Type == "erc20" && token.CurationStatus != "configured" {
			if ts, ok := s.claims.(faucetTokenCatalogStore); ok {
				entry, e := ts.GetFaucetToken(ctx, tokenID)
				if e != nil && !errors.Is(e, domain.ErrNotFound) {
					return nil, e
				}
				if e == nil && entry.Source == "wallet_registration" {
					fr, ok := s.claims.(interface {
						FundingSnapshot(context.Context, common.Address, string) (funding.Snapshot, error)
					})
					if !ok {
						return nil, errors.New("funding availability unavailable")
					}
					if c.OwnerAddress == (common.Address{}) || entry.OwnerAddress != c.OwnerAddress {
						return nil, errors.New("campaign owner mismatch")
					}
					snap, e := fr.FundingSnapshot(ctx, c.OwnerAddress, c.ID)
					if e != nil {
						return nil, e
					}
					ta, a := new(big.Int).SetString(snap.TokenAvailableWei, 10)
					ga, b := new(big.Int).SetString(snap.GasAvailableWei, 10)
					if !a || !b {
						return nil, errors.New("invalid funding snapshot")
					}
					if ta.Cmp(amount) < 0 || ga.Sign() <= 0 || snap.Status == "underfunded" {
						v.Reason = "campaign_funding_unavailable"
					}
				}
			}
		}
		v.PublicEligibleNow = v.Reason == "eligible"
		out = append(out, v)
	}
	return out, ctx.Err()
}
func (s *PersistentReadService) OwnerTokens6569(ctx context.Context, owner common.Address, limit, offset int) ([]domain.CatalogToken6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	return repo.ListOwnerTokens6569(ctx, owner, limit, offset)
}
func (s *PersistentReadService) OwnerRegistrations6569(ctx context.Context, owner common.Address, limit, offset int) ([]domain.OwnerRegistration6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	return repo.ListOwnerRegistrations6569(ctx, owner, limit, offset)
}
func (s *PersistentReadService) OwnerCampaignResource6569(ctx context.Context, owner common.Address, id, kind string, limit, offset int) (any, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return nil, err
	}
	return repo.OwnerCampaignResource6569(ctx, owner, id, kind, limit, offset)
}
func (s *PersistentReadService) OwnerMutate6569(ctx context.Context, owner common.Address, challenge, signature string, r domain.OwnerResourceRequest6569) (bool, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return false, err
	}
	var evidence *chain.AuthorityEvidence
	var reader chain.AuthorityReader
	if r.Kind == "token" {
		for _, t := range s.cfg.NormalizedTokens() {
			if t.ID == r.Target {
				return false, domain.ErrNotFound
			}
		}
		if r.Published != nil && *r.Published {
			if !s.cfg.TokenAutoApprove {
				return false, domain.ErrOwnerResourceConflict6569
			}
			// A valid proof is required before RPC work; its consumption
			// remains atomic with the subsequent mutation.
			if err = s.CheckWalletProof(ctx, owner, challenge, signature); err != nil {
				return false, err
			}
			cat, ok := s.claims.(faucetTokenCatalogStore)
			if !ok {
				return false, errors.New("catalog unavailable")
			}
			token, e := cat.GetFaucetToken(ctx, r.Target)
			if e != nil {
				return false, e
			}
			if token.OwnerAddress != owner || token.Type != domain.TokenTypeERC20 {
				return false, domain.ErrNotFound
			}
			s.modeMu.RLock()
			reader = s.authorityReader
			s.modeMu.RUnlock()
			if reader == nil {
				return false, errors.New("authority unavailable")
			}
			verifyCtx, cancel := context.WithTimeout(ctx, tokenAuthorityRPCTimeout)
			verified, e := chain.VerifyERC20Authority(verifyCtx, reader, s.cfg.ChainID, token.Address, owner, s.cfg.MinConfirmations, s.cfg.TokenAuthorityRole)
			cancel()
			if e != nil {
				return false, domain.ErrOwnerResourceConflict6569
			}
			evidence = &verified
		}
	}
	return repo.MutateOwnerResource6569(ctx, owner, challenge, signature, r, evidence, reader, s.cfg.ChainID, s.cfg.MinConfirmations)
}
func (s *PersistentReadService) ModeratePublication6569(ctx context.Context, id, action, actor, expected string) (domain.CatalogToken6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return domain.CatalogToken6569{}, err
	}
	for _, t := range s.cfg.NormalizedTokens() {
		if t.ID == id {
			return domain.CatalogToken6569{}, domain.ErrNotFound
		}
	}
	return repo.ModeratePublication6569(ctx, id, action, actor, expected)
}

func (s *PersistentReadService) PublicationByID6569(ctx context.Context, id string) (domain.CatalogToken6569, error) {
	repo, err := s.ownerCatalog6569(ctx)
	if err != nil {
		return domain.CatalogToken6569{}, err
	}
	for _, t := range s.cfg.NormalizedTokens() {
		if t.ID == id {
			return domain.CatalogToken6569{}, domain.ErrNotFound
		}
	}
	return repo.PublicationByID6569(ctx, id)
}
