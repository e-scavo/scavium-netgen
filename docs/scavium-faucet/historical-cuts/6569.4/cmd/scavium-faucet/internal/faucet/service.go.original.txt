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
	NetworkName         string                   `json:"network_name"`
	ChainID             int64                    `json:"chain_id"`
	Symbol              string                   `json:"symbol"`
	AmountWei           string                   `json:"amount_wei"`
	Tokens              []TokenResponse          `json:"tokens,omitempty"`
	CooldownSeconds     int                      `json:"cooldown_seconds"`
	ExplorerTxURL       string                   `json:"explorer_tx_url"`
	WalletPublicRPCURL  string                   `json:"wallet_public_rpc_url,omitempty"`
	DryRun              bool                     `json:"dry_run"`
	RateLimitIPPerHour  int                      `json:"rate_limit_ip_per_hour"`
	RateLimitAddrPerDay int                      `json:"rate_limit_addr_per_day"`
	CaptchaProvider     string                   `json:"captcha_provider"`
	CaptchaSiteKey      string                   `json:"captcha_site_key,omitempty"`
	ClaimAdmission      ClaimAdmissionConfig6567 `json:"claim_admission"`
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
	AdmissionMode     string
	// BrowserRequest is a transport veto, never an identity or grant.
	BrowserRequest bool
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
	mu                          sync.RWMutex
	cfg                         config.Config
	now                         func() time.Time
	claimsByID                  map[string]domain.Claim
	claimIDsByIdem              map[string]string
	generateClaimID             func() (string, error)
	walletChallenges            map[string]WalletChallenge
	walletChallengeCommits5687  uint64
	acceptedRateLimitEvents5661 map[string][]time.Time
	acceptedRateWindow5678      map[string]time.Duration
	rateLimitCommits5678        int
	registrationSink            TokenRegistrationSink
}

// NewInMemoryReadService creates a default in-memory read service.
func NewInMemoryReadService(cfg config.Config) *InMemoryReadService {
	return &InMemoryReadService{
		cfg: copyFaucetConfig5575(cfg),
		now: func() time.Time {
			return time.Now().UTC()
		},
		claimsByID:                  map[string]domain.Claim{},
		claimIDsByIdem:              map[string]string{},
		walletChallenges:            map[string]WalletChallenge{},
		acceptedRateLimitEvents5661: map[string][]time.Time{},
		acceptedRateWindow5678:      map[string]time.Duration{},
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
	// Iter5596: the in-memory adapter must expose the same configured mode
	// as the durable adapter, rather than always reporting active.
	s.mu.RLock()
	mode := configuredStatus(s.cfg.FaucetMode)
	s.mu.RUnlock()
	return StatusResponse{
		Status:      mode,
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
		WalletPublicRPCURL:  s.cfg.WalletPublicRPCURL,
		DryRun:              s.cfg.DryRun,
		RateLimitIPPerHour:  s.cfg.RateLimitIPPerHour,
		RateLimitAddrPerDay: s.cfg.RateLimitAddrPerDay,
		CaptchaProvider:     s.cfg.CaptchaProvider,
		CaptchaSiteKey:      s.cfg.CaptchaSiteKey,
		ClaimAdmission:      claimAdmissionConfig6567(s.cfg, false),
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
	// A caller can construct this adapter without running config.Validate.
	// Refuse to advertise eligibility when cooldown arithmetic would wrap.
	if s.cfg.CooldownSeconds < 0 || s.cfg.CooldownSeconds > domain.MaxCooldownSeconds {
		return AddressStatusResponse{}, fmt.Errorf("invalid cooldown seconds: out of duration range")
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

	// Iter5673: capture the accepted-address quota together with the claims
	// under one read lock. A Wallet status must not promise a new claim when
	// the in-memory writer would reject it for the same token/address.
	addressRateEvents5673 := make(map[string][]time.Time, len(tokens))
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
	if s.cfg.RateLimitAddrPerDay > 0 {
		for _, token := range tokens {
			key := rateLimitKey("token:"+strings.ToLower(strings.TrimSpace(token.ID))+":", "addr", address.Hex())
			addressRateEvents5673[token.ID] = append([]time.Time(nil), s.acceptedRateLimitEvents5661[key]...)
		}
	}
	s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}

	// This aggregate budget remains visible as informational accounting.
	// Claim admission is token-scoped; the default summary is populated from
	// the default token's own status after all tokens have been evaluated.
	// Iter5646: one UTC accounting instant for global and token-scoped views.
	// An eligibility response spanning midnight must not mix two quota days.
	statusNow := s.now()
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	response.DailyBudget = inMemoryBudgetStatus(s.cfg.DailyBudgetWei, claims, "", statusNow)
	for _, token := range tokens {
		amountWei := ""
		if token.AmountWei != nil {
			amountWei = token.AmountWei.String()
		}
		budget := inMemoryBudgetStatus(inMemoryDailyBudgetForTokenID(s.cfg, token.ID), claims, token.ID, statusNow)
		tokenRemaining, tokenNextEligible := inMemoryCooldown(s.cfg.CooldownSeconds, claims, address, token.ID, statusNow)
		eligible := tokenRemaining == 0
		reason := "eligible"
		next := ""
		if tokenRemaining > 0 {
			reason = "cooldown_active"
			next = tokenNextEligible.UTC().Format(time.RFC3339)
		}
		if budgetCannotCoverPayout5581(budget, token.AmountWei) {
			eligible = false
			reason = "daily_budget_exceeded"
			next = ""
		}
		// Match admission precedence: cooldown and budget are checked before
		// accepted-claim rate limits. IP/fingerprint quotas cannot be assessed
		// here because this address-only API intentionally receives no client IP.
		if eligible {
			if expiry, limited := addressRateLimitUntil5673(addressRateEvents5673[token.ID], statusNow, s.cfg.RateLimitAddrPerDay); limited {
				eligible = false
				reason = "rate_limited"
				next = expiry.UTC().Format(time.RFC3339)
			}
		}
		// Iter5699: constructors can bypass Config.Validate. Do not promise
		// a payout with token metadata that the actual writer rejects.
		if !validClaimTokenMetadata5699(token) {
			eligible = false
			reason = "invalid_token"
			next = ""
		}
		response.Tokens = append(response.Tokens, TokenStatus{
			TokenID: token.ID, Symbol: token.Symbol, Type: string(token.Type), Eligible: eligible, Reason: reason,
			AmountWei: amountWei, DailyBudget: budget, CooldownRemainingSeconds: tokenRemaining, NextEligibleTime: next,
		})
	}
	// Iter5592: omitted token_id selects the configured default. A different
	// token's cooldown or quota must not deny a fundable default claim.
	applyDefaultTokenEligibility5592(&response)
	// Iter5596: mirror the persistent read/claim pause gate. A paused Faucet
	// does not become eligible simply because budget and cooldown are free.
	s.mu.RLock()
	inactive := configuredStatus(s.cfg.FaucetMode) != domain.FaucetStatusActive
	s.mu.RUnlock()
	if inactive {
		response.Eligible = false
		response.Reason = "faucet_unavailable"
		response.NextEligibleTime = ""
		for i := range response.Tokens {
			response.Tokens[i].Eligible = false
			response.Tokens[i].Reason = "faucet_unavailable"
			response.Tokens[i].NextEligibleTime = ""
		}
	}
	// Iter5608: a zero EVM recipient can never receive a legitimate payout.
	// The claim writer rejects it before proof or idempotency lookup.
	applyRecipientEligibilityGuard5608(&response, address)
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

// validClaimIdempotencyKey5541 mirrors the SQLite claim recovery key format.
// This also protects in-memory deployments and service calls outside HTTP.
func validClaimIdempotencyKey5541(key string) bool {
	if len(key) > 128 {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e || key[i] == ',' {
			return false
		}
	}
	return true
}

func (s *InMemoryReadService) CreateClaim(ctx context.Context, request ClaimRequest) (ClaimResponse, error) {
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	// Iter5536: a zero EVM recipient cannot sign for its payout. Reject
	// before idempotent lookup, wallet proof, accounting or a durable write.
	if request.Address == (common.Address{}) {
		return ClaimResponse{}, claimError(ErrClaimRejected, "invalid_address")
	}
	// Iter3711: keep the in-memory service aligned with the persistent
	// accounting identity contract, including idempotent replays.
	if request.TokenID != strings.TrimSpace(request.TokenID) ||
		request.CampaignID != strings.TrimSpace(request.CampaignID) ||
		request.InvitationCode != strings.TrimSpace(request.InvitationCode) {
		return ClaimResponse{}, claimError(ErrClaimRejected, "noncanonical_claim_identity")
	}
	idempotencyKey := strings.TrimSpace(request.IdempotencyKey)
	// Iter5541: reject keys that cannot be represented in the durable ledger,
	// before consuming a Wallet proof, budget or reservation. Keep historical
	// trimming semantics for otherwise valid direct-service callers.
	if !validClaimIdempotencyKey5541(idempotencyKey) {
		return ClaimResponse{}, claimError(ErrClaimRejected, "invalid_idempotency_key")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}

	if idempotencyKey != "" {
		if claimID, ok := s.claimIDsByIdem[idempotencyKey]; ok {
			existing, found := s.claimsByID[claimID]
			if !found || !idempotentClaimMatchesRequest(existing, request, effectiveDefaultClaimTokenID5607(s.cfg)) {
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
	// The development memory adapter has no CAPTCHA/risk pipeline. It cannot
	// opt into the production signed admission capability.
	if err := validateClaimAdmission6567(s.cfg, request, false); err != nil {
		return ClaimResponse{}, err
	}
	// Constructors accepting Config directly may bypass config.Validate.
	// Keep idempotent recovery above, but never approve NEW claims with
	// arithmetic that could turn an oversized cooldown negative.
	if s.cfg.CooldownSeconds < 0 || s.cfg.CooldownSeconds > domain.MaxCooldownSeconds {
		return ClaimResponse{}, claimError(ErrClaimRejected, "invalid_cooldown_policy")
	}
	// Iter5597: existing idempotent claims remain retrievable when paused,
	// but new payouts must be stopped before proof validation or insertion.
	if status := configuredStatus(s.cfg.FaucetMode); status != domain.FaucetStatusActive {
		return ClaimResponse{}, claimError(ErrFaucetUnavailable, fmt.Sprintf("faucet mode is %s", status))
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
	// Iter5543: a repeated generated ID is not a valid new payout. Reject
	// before consuming a one-use proof or overwriting another wallet's claim.
	if _, exists := s.claimsByID[id]; exists {
		return ClaimResponse{}, fmt.Errorf("generate claim id: collision")
	}
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	// 5547: signature verification must be read-only until the claim is
	// ready to commit. A canceled or otherwise failed claim must not burn the
	// one-use proof in the in-memory service (SQLite already commits both in
	// one transaction).
	verifiedChallengeID, err := s.checkOptionalWalletProofLocked5547(request)
	if err != nil {
		return ClaimResponse{}, err
	}
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	// Iter5609-5611: AddressStatus must not advertise cooldown or quota
	// enforcement while the writer admits claims exceeding those constraints.
	// The admission check is protected by the same claim-map mutex as commit.
	// One-use proof verification above is read-only and cannot burn a proof.
	// Preserve invalid/consumed proof rejection precedence on this adapter.
	// Iter5612: quota accounting and the committed claim must use the same
	// UTC day, even when midnight passes while a request is being handled.
	now := s.now()
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	if err := s.enforceInMemoryClaimAdmission5610(request.Address, token, now); err != nil {
		return ClaimResponse{}, err
	}
	// Iter5661: enforce the advertised per-address/IP/fingerprint admission
	// limits under the same mutex as claim insertion. Only accepted claims
	// consume process-local quota; invalid proofs and denials do not.
	rateCharges, err := s.planInMemoryRateLimits5661(request, token.ID, now)
	if err != nil {
		return ClaimResponse{}, err
	}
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

	// No cancellation point between proof consumption and claim insertion:
	// both maps are protected by the same mutex. Recheck expiry at commit time
	// rather than authorizing a signature that expired during claim creation.
	if verifiedChallengeID != "" {
		challenge := s.walletChallenges[verifiedChallengeID]
		if !walletChallengeUsableAt5758(challenge, request.Address, now) {
			return ClaimResponse{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
		}
		challenge.ConsumedAt = &now
		s.walletChallenges[verifiedChallengeID] = challenge
	}
	s.claimsByID[id] = claim
	if idempotencyKey != "" {
		s.claimIDsByIdem[idempotencyKey] = id
	}
	s.commitInMemoryRateLimits5661(rateCharges, now)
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
	// Iter5687: public challenge issuance must not accumulate expired nonces
	// forever in process memory. Prune under the same mutex every 32
	// successful issuances; never discard an unexpired or future-dated proof,
	// including when the supplied clock moves backwards.
	s.walletChallengeCommits5687++
	if s.walletChallengeCommits5687%32 == 0 {
		for id, existing := range s.walletChallenges {
			if !challenge.CreatedAt.Before(existing.ExpiresAt) {
				delete(s.walletChallenges, id)
			}
		}
	}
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

// Iter5758: an in-memory challenge must not become usable before issuance
// after a clock rollback. Match SQLite's recorded creation/expiry evidence
// and keep this check shared by read, claim, standalone and registration paths.
func walletChallengeUsableAt5758(c WalletChallenge, address common.Address, now time.Time) bool {
	return c.Address == address && c.ConsumedAt == nil &&
		!c.CreatedAt.IsZero() && !c.ExpiresAt.IsZero() &&
		c.ExpiresAt.After(c.CreatedAt) &&
		!now.Before(c.CreatedAt) && now.Before(c.ExpiresAt)
}

func (s *InMemoryReadService) getWalletChallenge(id string, address common.Address) (WalletChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.walletChallenges[strings.TrimSpace(id)]
	if !ok || !walletChallengeUsableAt5758(c, address, s.now()) {
		return WalletChallenge{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	return c, nil
}

func (s *InMemoryReadService) consumeWalletChallenge(id string, address common.Address) (WalletChallenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.walletChallenges[strings.TrimSpace(id)]
	if !ok || !walletChallengeUsableAt5758(c, address, s.now()) {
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

// enforceInMemoryClaimAdmission5610 is called under the claim/map mutex.
// Tokens have independent cooldown and funding scopes (as in SQLite).
// Idempotent replays are resolved before this function and remain available
// during cooldown or after a budget is exhausted.
func (s *InMemoryReadService) enforceInMemoryClaimAdmission5610(address common.Address, token config.TokenConfig, now time.Time) error {
	claims := make([]domain.Claim, 0, len(s.claimsByID))
	for _, claim := range s.claimsByID {
		claims = append(claims, claim)
	}
	remaining, _ := inMemoryCooldown(s.cfg.CooldownSeconds, claims, address, token.ID, now)
	if remaining > 0 {
		return claimRetryError(ErrCooldownActive, fmt.Sprintf("retry after %d seconds", remaining), remaining)
	}
	budget := inMemoryBudgetStatus(inMemoryDailyBudgetForTokenID(s.cfg, token.ID), claims, token.ID, now)
	if budgetCannotCoverPayout5581(budget, token.AmountWei) {
		return claimError(ErrDailyBudgetExceeded, "daily_budget_exceeded")
	}
	return nil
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

// applyDefaultTokenEligibility5592 keeps legacy top-level status aligned with
// a claim omitting token_id, without discarding independent token statuses.
// A missing default token fails closed instead of advertising eligibility.
func applyDefaultTokenEligibility5592(response *AddressStatusResponse) {
	response.Eligible = false
	response.Reason = "invalid_token"
	response.CooldownRemainingSeconds = 0
	response.NextEligibleTime = ""
	defaultTokenID := strings.TrimSpace(response.DefaultTokenID)
	if defaultTokenID == "" {
		// Iter5607: mirror the writer's legacy selection: prefer native,
		// otherwise the first token of the catalog. An explicit but missing
		// configured default must never silently select that first token.
		defaultTokenID = "native"
		nativeFound := false
		for _, token := range response.Tokens {
			if token.TokenID == defaultTokenID {
				nativeFound = true
				break
			}
		}
		if !nativeFound && len(response.Tokens) > 0 {
			defaultTokenID = response.Tokens[0].TokenID
		}
	}
	for _, token := range response.Tokens {
		if token.TokenID != defaultTokenID {
			continue
		}
		response.Eligible = token.Eligible
		response.Reason = token.Reason
		response.CooldownRemainingSeconds = token.CooldownRemainingSeconds
		response.NextEligibleTime = token.NextEligibleTime
		return
	}
}

// effectiveDefaultClaimTokenID5607 resolves the same legacy first-token
// fallback that validation uses when the configured default is empty.
// Idempotent replays must compare against that concrete payout identity.
func effectiveDefaultClaimTokenID5607(cfg config.Config) string {
	if id := strings.TrimSpace(cfg.DefaultTokenID); id != "" {
		return id
	}
	return cfg.DefaultToken().ID
}

func applyRecipientEligibilityGuard5608(response *AddressStatusResponse, address common.Address) {
	if address != (common.Address{}) {
		return
	}
	response.Eligible = false
	response.Reason = "invalid_address"
	response.CooldownRemainingSeconds = 0
	response.NextEligibleTime = ""
	for i := range response.Tokens {
		response.Tokens[i].Eligible = false
		response.Tokens[i].Reason = "invalid_address"
		response.Tokens[i].NextEligibleTime = ""
	}
}

// budgetCannotCoverPayout5581 reports whether a public quota can actually
// fund the next payout. The public eligibility flag must match the budget
// writer's used + amount <= cap decision, not merely remaining != 0.
// A missing budget is unlimited; malformed quota evidence fails closed.
func budgetCannotCoverPayout5581(budget *BudgetStatus, amount *big.Int) bool {
	if budget == nil {
		return false
	}
	if amount == nil || amount.Sign() <= 0 {
		return true
	}
	remaining, ok := new(big.Int).SetString(budget.RemainingWei, 10)
	return !ok || remaining.Sign() < 0 || remaining.Cmp(amount) < 0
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
	// Iter5606: only an *unset* historical default may fall back to the
	// first listed token. A configured but missing ID is a configuration
	// error, not authorization to pay a different asset.
	if !found && strings.TrimSpace(tokenID) == "" && strings.TrimSpace(defaultTokenID) == "" && len(tokens) > 0 {
		token = tokens[0]
		found = true
	}
	if !found {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	if !validClaimTokenMetadata5699(token) {
		return config.TokenConfig{}, claimError(ErrClaimRejected, "invalid_token")
	}
	return token, nil
}

// validClaimTokenMetadata5699 is shared by admission and Wallet eligibility.
// Config.Validate already enforces these constraints, but in-memory and
// persistent services also accept direct Config constructors (and dynamic
// catalogs) that may not have passed that validation boundary.
func validClaimTokenMetadata5699(token config.TokenConfig) bool {
	return strings.TrimSpace(token.ID) != "" && token.ID == strings.TrimSpace(token.ID) &&
		strings.TrimSpace(token.Symbol) != "" && domain.IsValidTokenType(token.Type) &&
		(token.Type != domain.TokenTypeERC20 || (token.Address != (common.Address{}) && token.Decimals <= 255)) &&
		token.Decimals >= 0 && token.AmountWei != nil && token.AmountWei.Sign() > 0 &&
		(token.DailyBudgetWei == nil || token.DailyBudgetWei.Sign() >= 0)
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

// checkOptionalWalletProofLocked5547 validates a proof without mutating it.
// The caller must hold s.mu while checking and until it consumes the proof.
func (s *InMemoryReadService) checkOptionalWalletProofLocked5547(request ClaimRequest) (string, error) {
	challengeID := strings.TrimSpace(request.WalletChallengeID)
	sig := strings.TrimSpace(request.WalletSignature)
	if challengeID == "" && sig == "" {
		return "", nil
	}
	if challengeID == "" || sig == "" {
		return "", claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	c, ok := s.walletChallenges[challengeID]
	if !ok || !walletChallengeUsableAt5758(c, request.Address, s.now()) {
		return "", claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	if err := verifyWalletSignature(request.Address, c.Message, sig); err != nil {
		return "", err
	}
	return challengeID, nil
}

// Standalone proof verification is still intentionally consuming, for the
// non-claim Wallet APIs. Claims use the read-only verification above and
// consume under their final claim-insertion lock instead.
func (s *InMemoryReadService) verifyOptionalWalletProofLocked(request ClaimRequest) error {
	id, err := s.checkOptionalWalletProofLocked5547(request)
	if err != nil || id == "" {
		return err
	}
	now := s.now()
	c := s.walletChallenges[id]
	if !walletChallengeUsableAt5758(c, request.Address, now) {
		return claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	c.ConsumedAt = &now
	s.walletChallenges[id] = c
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

// CheckWalletProof checks signed owner authorization without consuming the
// challenge. A successful check alone never grants mutation authority.
func (s *InMemoryReadService) CheckWalletProof(ctx context.Context, address common.Address, challengeID, signature string) error {
	if ctx == nil {
		return claimError(ErrClaimRejected, "invalid_wallet_proof_context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.checkOptionalWalletProofLocked5547(ClaimRequest{Address: address, WalletChallengeID: challengeID, WalletSignature: signature})
	if err != nil {
		return err
	}
	if id == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	return ctx.Err()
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

// AtomicTokenRegistrationSink performs the final uniqueness check and the
// one-use Wallet-proof consumption at the same in-memory commit boundary.
// A sink must call consumeProof exactly once after all fallible preconditions
// and immediately before publishing registration/audit, without subsequently
// returning a recoverable error. Custom sinks without this contract fail closed.
type AtomicTokenRegistrationSink interface {
	CreatePendingTokenRegistrationWithProof(context.Context, domain.FaucetTokenRegistration, func() error) (domain.FaucetTokenRegistration, error)
}

// SetTokenRegistrationSink connects the in-memory wallet submission path to an
// in-memory admin registry. Without a sink, registration fails closed.
func (s *InMemoryReadService) SetTokenRegistrationSink(sink TokenRegistrationSink) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.registrationSink = sink
}

// BindTokenRegistrationSinkIfUnset lets the HTTP router supply a default
// registry without overwriting an explicitly configured sink. The caller
// may still replace the sink deliberately via SetTokenRegistrationSink.
func (s *InMemoryReadService) BindTokenRegistrationSinkIfUnset(sink TokenRegistrationSink) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.registrationSink == nil {
		s.registrationSink = sink
	}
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
	atomicSink, ok := sink.(AtomicTokenRegistrationSink)
	if !ok {
		// The legacy interface cannot roll back a one-use proof if the sink
		// rejects a duplicate or fails. Never burn a proof on that path.
		return domain.FaucetTokenRegistration{}, errors.New("atomic in-memory token registration sink unavailable")
	}
	// The wallet and the admin registry have distinct mutexes. Hold the
	// Wallet lock across the sink's final conflict check and commit; the
	// sink must never invoke this callback after leaving its own lock.
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	proof := ClaimRequest{Address: req.OwnerAddress, WalletChallengeID: req.WalletChallengeID, WalletSignature: req.WalletSignature}
	// Verify before checking duplicate registrations, but do not consume yet.
	// In particular, replay of an already-used challenge remains an invalid
	// wallet challenge rather than revealing the registry's token state.
	if _, err := s.checkOptionalWalletProofLocked5547(proof); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	created, err := atomicSink.CreatePendingTokenRegistrationWithProof(ctx, reg, func() error {
		id, proofErr := s.checkOptionalWalletProofLocked5547(proof)
		if proofErr != nil {
			return proofErr
		}
		if id == "" {
			return claimError(ErrClaimRejected, "wallet_proof_incomplete")
		}
		commitNow := s.now().UTC()
		if err := ctx.Err(); err != nil {
			return err
		}
		challenge := s.walletChallenges[id]
		if !walletChallengeUsableAt5758(challenge, req.OwnerAddress, commitNow) {
			return claimError(ErrClaimRejected, "invalid_wallet_challenge")
		}
		challenge.ConsumedAt = &commitNow
		s.walletChallenges[id] = challenge
		return nil
	})
	// A sink may commit before cancellation is observed. Never claim
	// success after cancellation or blindly undo a possibly committed write.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.FaucetTokenRegistration{}, ctxErr
	}
	if errors.Is(err, domain.ErrTokenRegistrationExists) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "token_already_exists")
	}
	return created, err
}
