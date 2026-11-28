package faucet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// StatusResponse is returned by public faucet status endpoints.
type StatusResponse struct {
	Status      domain.FaucetStatus `json:"status"`
	NetworkName string              `json:"network_name"`
	Symbol      string              `json:"symbol"`
	DryRun      bool                `json:"dry_run"`
	UpdatedAt   string              `json:"updated_at"`
}

// ConfigResponse is returned by public faucet config endpoints.
type ConfigResponse struct {
	NetworkName         string          `json:"network_name"`
	ChainID             int64           `json:"chain_id"`
	Symbol              string          `json:"symbol"`
	AmountWei           string          `json:"amount_wei"`
	Tokens              []TokenResponse `json:"tokens,omitempty"`
	CooldownSeconds     int             `json:"cooldown_seconds"`
	ExplorerTxURL       string          `json:"explorer_tx_url"`
	DryRun              bool            `json:"dry_run"`
	RateLimitIPPerHour  int             `json:"rate_limit_ip_per_hour"`
	RateLimitAddrPerDay int             `json:"rate_limit_addr_per_day"`
	CaptchaProvider     string          `json:"captcha_provider"`
	CaptchaSiteKey      string          `json:"captcha_site_key,omitempty"`
}

// AddressStatusResponse describes whether an address can request funds now.
type AddressStatusResponse struct {
	Address                  string        `json:"address"`
	Eligible                 bool          `json:"eligible"`
	Reason                   string        `json:"reason"`
	CooldownSeconds          int           `json:"cooldown_seconds"`
	CooldownRemainingSeconds int           `json:"cooldown_remaining_seconds"`
	NextEligibleTime         string        `json:"next_eligible_time,omitempty"`
	RateLimitIPPerHour       int           `json:"rate_limit_ip_per_hour"`
	RateLimitAddrPerDay      int           `json:"rate_limit_addr_per_day"`
	DefaultTokenID           string        `json:"default_token_id,omitempty"`
	Tokens                   []TokenStatus `json:"tokens,omitempty"`
	DailyBudget              *BudgetStatus `json:"daily_budget,omitempty"`
}

// TokenStatus is a public-safe per-token eligibility view for an address.
type TokenStatus struct {
	TokenID                  string        `json:"token_id"`
	Symbol                   string        `json:"symbol"`
	Type                     string        `json:"type"`
	Eligible                 bool          `json:"eligible"`
	Reason                   string        `json:"reason"`
	AmountWei                string        `json:"amount_wei"`
	DailyBudget              *BudgetStatus `json:"daily_budget,omitempty"`
	CooldownRemainingSeconds int           `json:"cooldown_remaining_seconds"`
	NextEligibleTime         string        `json:"next_eligible_time,omitempty"`
}

// BudgetStatus is a bounded public view of configured daily faucet capacity.
type BudgetStatus struct {
	BudgetWei    string `json:"budget_wei"`
	UsedWei      string `json:"used_wei"`
	RemainingWei string `json:"remaining_wei"`
}

// AddressHistoryResponse returns deterministic, paginated public claim history.
type AddressHistoryResponse struct {
	Address    string          `json:"address"`
	Claims     []ClaimResponse `json:"claims"`
	Pagination Pagination      `json:"pagination"`
}

// Pagination describes offset pagination used by bounded public list endpoints.
type Pagination struct {
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	Count   int  `json:"count"`
	HasMore bool `json:"has_more"`
}

// ClaimRequest is the internal read-side input for claim creation.
type ClaimRequest struct {
	Address           common.Address
	TokenID           string
	IdempotencyKey    string
	RemoteIP          string
	UserAgent         string
	CaptchaToken      string
	Fingerprint       string
	Honeypot          string
	CampaignID        string
	InvitationCode    string
	WalletChallengeID string
	WalletSignature   string
}

// TokenResponse is returned by public config and claim endpoints for token-aware clients.
type TokenResponse struct {
	ID             string `json:"id"`
	Symbol         string `json:"symbol"`
	Type           string `json:"type"`
	Address        string `json:"address,omitempty"`
	Decimals       int    `json:"decimals"`
	AmountWei      string `json:"amount_wei"`
	DailyBudgetWei string `json:"daily_budget_wei,omitempty"`
}

// ClaimResponse is returned by claim creation and lookup endpoints.
type ClaimResponse struct {
	ID             string             `json:"id"`
	Address        string             `json:"address"`
	TxHash         string             `json:"tx_hash,omitempty"`
	TokenID        string             `json:"token_id,omitempty"`
	TokenSymbol    string             `json:"token_symbol,omitempty"`
	TokenType      string             `json:"token_type,omitempty"`
	TokenAddress   string             `json:"token_address,omitempty"`
	TokenDecimals  int                `json:"token_decimals,omitempty"`
	AmountWei      string             `json:"amount_wei"`
	Status         domain.ClaimStatus `json:"status"`
	Reason         string             `json:"reason,omitempty"`
	IdempotencyKey string             `json:"idempotency_key,omitempty"`
	CampaignID     string             `json:"campaign_id,omitempty"`
	CreatedAt      string             `json:"created_at"`
	UpdatedAt      string             `json:"updated_at"`
}

// ReadService defines the public read/claim contract consumed by HTTP handlers.
type ReadService interface {
	Status(context.Context) (StatusResponse, error)
	Config(context.Context) (ConfigResponse, error)
	Tokens(context.Context) ([]TokenResponse, error)
	AddressStatus(context.Context, common.Address) (AddressStatusResponse, error)
	AddressHistory(context.Context, common.Address, int, int) (AddressHistoryResponse, error)
	CreateClaim(context.Context, ClaimRequest) (ClaimResponse, error)
	GetClaim(context.Context, string) (ClaimResponse, bool, error)
	CreateWalletChallenge(context.Context, WalletChallengeRequest) (WalletChallengeResponse, error)
}

// InMemoryReadService is a concurrency-safe in-memory implementation of ReadService.
type InMemoryReadService struct {
	mu               sync.RWMutex
	cfg              config.Config
	now              func() time.Time
	claimsByID       map[string]domain.Claim
	claimIDsByIdem   map[string]string
	generateClaimID  func() (string, error)
	walletChallenges map[string]WalletChallenge
	registrationSink TokenRegistrationSink
}

// NewInMemoryReadService creates a default in-memory read service.
func NewInMemoryReadService(cfg config.Config) *InMemoryReadService {
	return &InMemoryReadService{
		cfg: cfg,
		now: func() time.Time {
			return time.Now().UTC()
		},
		claimsByID:       map[string]domain.Claim{},
		claimIDsByIdem:   map[string]string{},
		walletChallenges: map[string]WalletChallenge{},
		generateClaimID: func() (string, error) {
			return randomID("claim")
		},
	}
}

// NewInMemoryReadServiceWithClock is a test helper that injects the time source.
func NewInMemoryReadServiceWithClock(cfg config.Config, now func() time.Time) *InMemoryReadService {
	service := NewInMemoryReadService(cfg)
	if now != nil {
		service.now = now
	}
	return service
}

// SetClaimIDGenerator overrides claim ID generation (primarily for tests).
func (s *InMemoryReadService) SetClaimIDGenerator(generate func() (string, error)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if generate != nil {
		s.generateClaimID = generate
	}
}

func (s *InMemoryReadService) Status(ctx context.Context) (StatusResponse, error) {
	if err := ctx.Err(); err != nil {
		return StatusResponse{}, err
	}
	// Iter1912: an injected clock can cancel a request during status assembly.
	now := s.now()
	if err := ctx.Err(); err != nil {
		return StatusResponse{}, err
	}
	return StatusResponse{
		Status:      domain.FaucetStatusActive,
		NetworkName: s.cfg.NetworkName,
		Symbol:      s.cfg.Symbol,
		DryRun:      s.cfg.DryRun,
		UpdatedAt:   now.Format(time.RFC3339),
	}, nil
}

func (s *InMemoryReadService) Config(ctx context.Context) (ConfigResponse, error) {
	if err := ctx.Err(); err != nil {
		return ConfigResponse{}, err
	}
	amountWei := ""
	if s.cfg.AmountWei != nil {
		amountWei = s.cfg.AmountWei.String()
	}

	tokens := tokenResponses(s.cfg.NormalizedTokens())
	if err := ctx.Err(); err != nil {
		return ConfigResponse{}, err
	}
	return ConfigResponse{
		NetworkName:         s.cfg.NetworkName,
		ChainID:             s.cfg.ChainID,
		Symbol:              s.cfg.Symbol,
		AmountWei:           amountWei,
		Tokens:              tokens,
		CooldownSeconds:     s.cfg.CooldownSeconds,
		ExplorerTxURL:       s.cfg.ExplorerTxURL,
		DryRun:              s.cfg.DryRun,
		RateLimitIPPerHour:  s.cfg.RateLimitIPPerHour,
		RateLimitAddrPerDay: s.cfg.RateLimitAddrPerDay,
		CaptchaProvider:     s.cfg.CaptchaProvider,
		CaptchaSiteKey:      s.cfg.CaptchaSiteKey,
	}, nil
}

// Tokens returns the public faucet token catalog. It intentionally exposes only
// claim-safe metadata and never includes private keys or operational secrets.
func (s *InMemoryReadService) Tokens(ctx context.Context) ([]TokenResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := tokenResponses(s.cfg.NormalizedTokens())
	// Iter1913: do not publish a canceled catalog snapshot after conversion.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *InMemoryReadService) AddressStatus(ctx context.Context, address common.Address) (AddressStatusResponse, error) {
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	tokens := s.cfg.NormalizedTokens()
	response := AddressStatusResponse{
		Address:                  address.Hex(),
		Eligible:                 true,
		Reason:                   "eligible",
		CooldownSeconds:          s.cfg.CooldownSeconds,
		CooldownRemainingSeconds: 0,
		RateLimitIPPerHour:       s.cfg.RateLimitIPPerHour,
		RateLimitAddrPerDay:      s.cfg.RateLimitAddrPerDay,
		DefaultTokenID:           s.cfg.DefaultTokenID,
		Tokens:                   make([]TokenStatus, 0, len(tokens)),
	}

	s.mu.RLock()
	claims := make([]domain.Claim, 0, len(s.claimsByID))
	for _, claim := range s.claimsByID {
		// Iter1914: a large claim index should stop scanning after cancellation.
		if err := ctx.Err(); err != nil {
			s.mu.RUnlock()
			return AddressStatusResponse{}, err
		}
		claims = append(claims, claim)
	}
	s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}

	remaining, nextEligible := inMemoryCooldown(s.cfg.CooldownSeconds, claims, address, "", s.now())
	if remaining > 0 {
		response.Eligible = false
		response.Reason = "cooldown_active"
		response.CooldownRemainingSeconds = remaining
		response.NextEligibleTime = nextEligible.UTC().Format(time.RFC3339)
	}

	response.DailyBudget = inMemoryBudgetStatus(s.cfg.DailyBudgetWei, claims, "", s.now())
	if budgetExhausted(response.DailyBudget) {
		response.Eligible = false
		response.Reason = "daily_budget_exceeded"
		response.NextEligibleTime = ""
	}
	for _, token := range tokens {
		amountWei := ""
		if token.AmountWei != nil {
			amountWei = token.AmountWei.String()
		}
		budget := inMemoryBudgetStatus(inMemoryDailyBudgetForTokenID(s.cfg, token.ID), claims, token.ID, s.now())
		tokenRemaining, tokenNextEligible := inMemoryCooldown(s.cfg.CooldownSeconds, claims, address, token.ID, s.now())
		eligible := tokenRemaining == 0
		reason := "eligible"
		next := ""
		if tokenRemaining > 0 {
			reason = "cooldown_active"
			next = tokenNextEligible.UTC().Format(time.RFC3339)
		}
		if budgetExhausted(budget) {
			eligible = false
			reason = "daily_budget_exceeded"
			next = ""
		}
		if !eligible && response.Reason == "eligible" {
			response.Eligible = false
			response.Reason = reason
		}
		response.Tokens = append(response.Tokens, TokenStatus{
			TokenID: token.ID, Symbol: token.Symbol, Type: string(token.Type), Eligible: eligible, Reason: reason,
			AmountWei: amountWei, DailyBudget: budget, CooldownRemainingSeconds: tokenRemaining, NextEligibleTime: next,
		})
	}
	// Match the persistent adapter if cancellation arrives during computation.
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	return response, nil
}

func (s *InMemoryReadService) AddressHistory(ctx context.Context, address common.Address, limit, offset int) (AddressHistoryResponse, error) {
	// Keep the in-memory implementation aligned with the persistent adapter:
	// a canceled history request must not return a successful snapshot.
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}
	limit = normalizeHistoryLimit(limit)
	offset = normalizeHistoryOffset(offset)

	s.mu.RLock()
	defer s.mu.RUnlock()

	all := make([]domain.Claim, 0)
	for _, claim := range s.claimsByID {
		// Iter1903: a large in-memory claim index may take time to scan.
		// Honor cancellation during the scan, not only after sorting.
		if err := ctx.Err(); err != nil {
			return AddressHistoryResponse{}, err
		}
		if claim.Address == address {
			all = append(all, claim)
		}
	}
	sortClaimsForHistory(all)
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}

	if offset >= len(all) {
		offset = len(all)
	}
	end := len(all)
	if limit < len(all)-offset {
		end = offset + limit
	}
	selected := all[offset:end]
	claims := make([]ClaimResponse, 0, len(selected))
	for _, claim := range selected {
		if err := ctx.Err(); err != nil {
			return AddressHistoryResponse{}, err
		}
		claims = append(claims, claimResponse(claim, ""))
	}
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}

	return AddressHistoryResponse{
		Address: address.Hex(),
		Claims:  claims,
		Pagination: Pagination{
			Limit: limit, Offset: offset, Count: len(claims), HasMore: end < len(all),
		},
	}, nil
}

func (s *InMemoryReadService) CreateClaim(ctx context.Context, request ClaimRequest) (ClaimResponse, error) {
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	// Iter3711: keep the in-memory service aligned with the persistent
	// accounting identity contract, including idempotent replays.
	if request.TokenID != strings.TrimSpace(request.TokenID) ||
		request.CampaignID != strings.TrimSpace(request.CampaignID) ||
		request.InvitationCode != strings.TrimSpace(request.InvitationCode) {
		return ClaimResponse{}, claimError(ErrClaimRejected, "noncanonical_claim_identity")
	}
	idempotencyKey := strings.TrimSpace(request.IdempotencyKey)

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}

	if idempotencyKey != "" {
		if claimID, ok := s.claimIDsByIdem[idempotencyKey]; ok {
			existing, found := s.claimsByID[claimID]
			if !found || !idempotentClaimMatchesRequest(existing, request, s.cfg.DefaultTokenID) {
				return ClaimResponse{}, claimError(ErrClaimRejected, "idempotency_key_conflict")
			}
			// A replay is still a request: do not return a successful response
			// if its context was canceled while the identity was checked.
			if err := ctx.Err(); err != nil {
				return ClaimResponse{}, err
			}
			response := claimResponse(existing, idempotencyKey)
			if err := ctx.Err(); err != nil {
				return ClaimResponse{}, err
			}
			return response, nil
		}
	}
	// Validate all deterministic claim inputs before consuming a one-use wallet
	// challenge. An invalid token must not burn a valid proof.
	token, err := validateClaimToken(s.cfg, request.TokenID)
	if err != nil {
		return ClaimResponse{}, err
	}
	id, err := s.generateClaimID()
	if err != nil {
		return ClaimResponse{}, fmt.Errorf("generate claim id: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	if err := s.verifyOptionalWalletProofLocked(request); err != nil {
		return ClaimResponse{}, err
	}

	now := s.now()
	claim := domain.Claim{
		ID:             id,
		Address:        request.Address,
		TokenID:        token.ID,
		TokenSymbol:    token.Symbol,
		TokenType:      token.Type,
		TokenAddress:   token.Address,
		TokenDecimals:  token.Decimals,
		AmountWei:      token.AmountWei,
		Status:         domain.ClaimStatusQueued,
		CampaignID:     strings.TrimSpace(request.CampaignID),
		InvitationCode: strings.TrimSpace(request.InvitationCode),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	// Iter1523: clock hooks and proof validation may cancel the request.
	// Commit the claim and idempotency key only while the context is live.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}

	s.claimsByID[id] = claim
	if idempotencyKey != "" {
		s.claimIDsByIdem[idempotencyKey] = id
	}
	// Iter1908: once committed, the claim must remain discoverable via its
	// idempotency key, even if cancellation races with response creation.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	response := claimResponse(claim, idempotencyKey)
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	return response, nil
}

func (s *InMemoryReadService) CreateWalletChallenge(ctx context.Context, request WalletChallengeRequest) (WalletChallengeResponse, error) {
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	challenge, err := newWalletChallenge(request.Address, s.now())
	if err != nil {
		return WalletChallengeResponse{}, err
	}
	s.mu.Lock()
	if err := ctx.Err(); err != nil {
		s.mu.Unlock()
		return WalletChallengeResponse{}, err
	}
	s.walletChallenges[challenge.ID] = challenge
	s.mu.Unlock()
	// Iter1907: a canceled caller must not receive a success after insertion.
	// Keep the challenge stored; do not roll back a committed state transition.
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	response := walletChallengeResponse(challenge)
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	return response, nil
}

func (s *InMemoryReadService) getWalletChallenge(id string, address common.Address) (WalletChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.walletChallenges[strings.TrimSpace(id)]
	if !ok || c.Address != address || c.ConsumedAt != nil || !s.now().Before(c.ExpiresAt) {
		return WalletChallenge{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	return c, nil
}

func (s *InMemoryReadService) consumeWalletChallenge(id string, address common.Address) (WalletChallenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.walletChallenges[strings.TrimSpace(id)]
	if !ok || c.Address != address || c.ConsumedAt != nil || !s.now().Before(c.ExpiresAt) {
		return WalletChallenge{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	now := s.now()
	c.ConsumedAt = &now
	s.walletChallenges[c.ID] = c
	return c, nil
}

func (s *InMemoryReadService) GetClaim(ctx context.Context, id string) (ClaimResponse, bool, error) {
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	claim, ok := s.claimsByID[id]
	// Iter1898: a request may be canceled while waiting for the read lock.
	// Do not expose either a stale success or a successful absence.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	if !ok {
		return ClaimResponse{}, false, nil
	}

	response := claimResponse(claim, "")
	// Iter1904: response materialization can outlive a request cancellation.
	// Match the persistent GetClaim contract before publishing success.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	return response, true, nil
}

func claimResponse(claim domain.Claim, idempotencyKey string) ClaimResponse {
	amountWei := ""
	if claim.AmountWei != nil {
		amountWei = claim.AmountWei.String()
	}

	txHash := ""
	if claim.Transaction != nil && claim.Transaction.Hash != (common.Hash{}) {
		txHash = claim.Transaction.Hash.Hex()
	}

	return ClaimResponse{
		ID:             claim.ID,
		Address:        claim.Address.Hex(),
		TxHash:         txHash,
		TokenID:        claim.TokenID,
		TokenSymbol:    claim.TokenSymbol,
		TokenType:      string(claim.TokenType),
		TokenAddress:   tokenAddressHex(claim.TokenAddress),
		TokenDecimals:  claim.TokenDecimals,
		AmountWei:      amountWei,
		Status:         claim.Status,
		Reason:         claim.Reason,
		CampaignID:     claim.CampaignID,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      claim.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:      claim.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func inMemoryDailyBudgetForTokenID(cfg config.Config, tokenID string) *big.Int {
	if token, ok := cfg.TokenByID(tokenID); ok && token.DailyBudgetWei != nil {
		return copyBigInt(token.DailyBudgetWei)
	}
	return copyBigIntOrNil(cfg.DailyBudgetWei)
}

func inMemoryBudgetStatus(budget *big.Int, claims []domain.Claim, tokenID string, now time.Time) *BudgetStatus {
	if budget == nil || budget.Sign() <= 0 {
		return nil
	}
	dayStart, dayEnd := utcDayWindow(now)
	used := big.NewInt(0)
	for _, claim := range claims {
		if tokenID != "" && claim.TokenID != tokenID {
			continue
		}
		if claim.CreatedAt.Before(dayStart) || !claim.CreatedAt.Before(dayEnd) {
			continue
		}
		if !claimStatusCountsForDailyBudget(claim.Status) || claim.AmountWei == nil {
			continue
		}
		used.Add(used, claim.AmountWei)
	}
	remaining := new(big.Int).Sub(copyBigInt(budget), used)
	if remaining.Sign() < 0 {
		remaining = big.NewInt(0)
	}
	return &BudgetStatus{BudgetWei: budget.String(), UsedWei: used.String(), RemainingWei: remaining.String()}
}

func inMemoryCooldown(cooldownSeconds int, claims []domain.Claim, address common.Address, tokenID string, now time.Time) (int, time.Time) {
	if cooldownSeconds <= 0 {
		return 0, time.Time{}
	}
	var latest *domain.Claim
	for i := range claims {
		claim := claims[i]
		if claim.Address != address {
			continue
		}
		if tokenID != "" && claim.TokenID != tokenID {
			continue
		}
		if latest == nil || claim.CreatedAt.After(latest.CreatedAt) {
			latest = &claims[i]
		}
	}
	if latest == nil {
		return 0, time.Time{}
	}
	nextEligible := latest.CreatedAt.Add(time.Duration(cooldownSeconds) * time.Second)
	remaining := nextEligible.Sub(now)
	if remaining <= 0 {
		return 0, nextEligible
	}
	return int(math.Ceil(remaining.Seconds())), nextEligible
}

func budgetExhausted(budget *BudgetStatus) bool {
	return budget != nil && budget.RemainingWei == "0"
}

func claimStatusCountsForDailyBudget(status domain.ClaimStatus) bool {
	for _, counted := range dailyBudgetStatuses() {
		if status == counted {
			return true
		}
	}
	return false
}

func validateClaimToken(cfg config.Config, tokenID string) (config.TokenConfig, error) {
	return validateClaimTokenFromList(cfg.NormalizedTokens(), cfg.DefaultTokenID, tokenID)
}

func validateClaimTokenFromList(tokens []config.TokenConfig, defaultTokenID, tokenID string) (config.TokenConfig, error) {
	needle := strings.TrimSpace(tokenID)
	if needle == "" {
		needle = strings.TrimSpace(defaultTokenID)
		if needle == "" {
			needle = "native"
		}
	}
	var token config.TokenConfig
	found := false
	for _, candidate := range tokens {
		if candidate.ID == needle {
			token = candidate
			found = true
			break
		}
	}
	if !found && strings.TrimSpace(tokenID) == "" && len(tokens) > 0 {
		token = tokens[0]
		found = true
	}
	if !found {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	if token.ID == "" || token.Symbol == "" || !domain.IsValidTokenType(token.Type) {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	if token.Type == domain.TokenTypeERC20 && token.Address == (common.Address{}) {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	if token.Decimals < 0 || token.AmountWei == nil || token.AmountWei.Sign() <= 0 {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	return token, nil
}

func tokenResponses(tokens []config.TokenConfig) []TokenResponse {
	out := make([]TokenResponse, 0, len(tokens))
	for _, token := range tokens {
		amountWei := ""
		if token.AmountWei != nil {
			amountWei = token.AmountWei.String()
		}
		dailyBudgetWei := ""
		if token.DailyBudgetWei != nil {
			dailyBudgetWei = token.DailyBudgetWei.String()
		}
		out = append(out, TokenResponse{
			ID:             token.ID,
			Symbol:         token.Symbol,
			Type:           string(token.Type),
			Address:        tokenAddressHex(token.Address),
			Decimals:       token.Decimals,
			AmountWei:      amountWei,
			DailyBudgetWei: dailyBudgetWei,
		})
	}
	return out
}

func tokenAddressHex(address common.Address) string {
	if address == (common.Address{}) {
		return ""
	}
	return address.Hex()
}

func normalizeHistoryLimit(limit int) int {
	const defaultLimit = 25
	const maxLimit = 100
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

func normalizeHistoryOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

func sortClaimsForHistory(claims []domain.Claim) {
	sort.SliceStable(claims, func(i, j int) bool {
		if claims[i].CreatedAt.Equal(claims[j].CreatedAt) {
			return claims[i].ID > claims[j].ID
		}
		return claims[i].CreatedAt.After(claims[j].CreatedAt)
	})
}

func randomID(prefix string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b[:])), nil
}

func (s *InMemoryReadService) verifyOptionalWalletProof(request ClaimRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.verifyOptionalWalletProofLocked(request)
}

func (s *InMemoryReadService) verifyOptionalWalletProofLocked(request ClaimRequest) error {
	challengeID := strings.TrimSpace(request.WalletChallengeID)
	sig := strings.TrimSpace(request.WalletSignature)
	if challengeID == "" && sig == "" {
		return nil
	}
	if challengeID == "" || sig == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	c, ok := s.walletChallenges[challengeID]
	if !ok || c.Address != request.Address || c.ConsumedAt != nil || !s.now().Before(c.ExpiresAt) {
		return claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	if err := verifyWalletSignature(request.Address, c.Message, sig); err != nil {
		return err
	}
	now := s.now()
	c.ConsumedAt = &now
	s.walletChallenges[c.ID] = c
	return nil
}

// TokenRegistrationRequest is submitted by wallets to request admin review of a token.
type TokenRegistrationRequest struct {
	OwnerAddress      common.Address
	TokenID           string
	Symbol            string
	Name              string
	Type              domain.TokenType
	Address           common.Address
	Decimals          int
	AmountWei         *big.Int
	DailyBudgetWei    *big.Int
	WalletChallengeID string
	WalletSignature   string
	RemoteIP          string
	Fingerprint       string
}

// VerifyWalletProof verifies and consumes a wallet challenge for in-memory wallet APIs.
func (s *InMemoryReadService) VerifyWalletProof(ctx context.Context, address common.Address, challengeID, signature string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter1921: consumption can succeed before a cancellation is observed.
	// Preserve the consumed proof but do not report a stale success.
	err := s.verifyOptionalWalletProofLocked(ClaimRequest{Address: address, WalletChallengeID: challengeID, WalletSignature: signature})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return err
}

// TokenRegistrationSink shares pending registrations with the administrative review
// service when running without SQLite. It must reject duplicate IDs and token IDs.
type TokenRegistrationSink interface {
	CreatePendingTokenRegistration(context.Context, domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error)
}

// SetTokenRegistrationSink connects the in-memory wallet submission path to an
// in-memory admin registry. Without a sink, registration fails closed.
func (s *InMemoryReadService) SetTokenRegistrationSink(sink TokenRegistrationSink) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.registrationSink = sink
}

// SubmitTokenRegistration validates metadata and wallet proof before publishing a
// pending registration to the same registry used by admin review.
func (s *InMemoryReadService) SubmitTokenRegistration(ctx context.Context, req TokenRegistrationRequest) (domain.FaucetTokenRegistration, error) {
	// Iter1916: never allocate an ID or evaluate a clock for a canceled submission.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	id, err := randomID("tokreg")
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	now := s.now().UTC()
	// Iter1917: an injected clock may cancel the submission.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	reg := domain.FaucetTokenRegistration{
		ID: id, TokenID: strings.TrimSpace(req.TokenID), Symbol: strings.TrimSpace(req.Symbol),
		Name: strings.TrimSpace(req.Name), Type: req.Type, Address: req.Address,
		Decimals: req.Decimals, AmountWei: copyBigInt(req.AmountWei),
		DailyBudgetWei: copyBigIntOrNil(req.DailyBudgetWei), OwnerAddress: req.OwnerAddress,
		Status: domain.TokenRegistrationPending, WalletChallengeID: strings.TrimSpace(req.WalletChallengeID),
		RemoteIP: strings.TrimSpace(req.RemoteIP), Fingerprint: strings.TrimSpace(req.Fingerprint),
		CreatedAt: now, UpdatedAt: now,
	}
	if reg.TokenID == "" || reg.Symbol == "" || reg.Type != domain.TokenTypeERC20 ||
		reg.AmountWei == nil || reg.AmountWei.Sign() <= 0 || reg.OwnerAddress == (common.Address{}) ||
		(reg.Decimals < 0 || reg.Decimals > 36) || (reg.DailyBudgetWei != nil && reg.DailyBudgetWei.Sign() < 0) ||
		(reg.Type == domain.TokenTypeERC20 && reg.Address == (common.Address{})) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "invalid_token_registration")
	}
	// Registration requires wallet ownership proof; optional proof semantics
	// are reserved for claim requests, never token registrations.
	if strings.TrimSpace(req.WalletChallengeID) == "" || strings.TrimSpace(req.WalletSignature) == "" {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	for _, token := range s.cfg.NormalizedTokens() {
		if token.ID == reg.TokenID {
			return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "reserved_token_id")
		}
	}
	s.mu.RLock()
	sink := s.registrationSink
	s.mu.RUnlock()
	if sink == nil {
		return domain.FaucetTokenRegistration{}, errors.New("in-memory token registration registry unavailable")
	}
	if err := s.VerifyWalletProof(ctx, req.OwnerAddress, req.WalletChallengeID, req.WalletSignature); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Iter1918: a sink may commit and then the caller may cancel; retain
	// the committed registration but never return a stale success.
	created, err := sink.CreatePendingTokenRegistration(ctx, reg)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.FaucetTokenRegistration{}, ctxErr
	}
	return created, err
}
