package faucet

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/common"
)

var _ ReadService = (*PersistentReadService)(nil)

// Bound each on-chain registration check independently of the request deadline.
// A trusted but stalled RPC must not hold registration handlers indefinitely.
const tokenAuthorityRPCTimeout = 5 * time.Second

type idempotentClaimStore interface {
	CreateClaimWithIdempotency(ctx context.Context, claim domain.Claim, idempotencyKey string) (domain.Claim, error)
	GetClaimByIdempotencyKey(ctx context.Context, idempotencyKey string) (domain.Claim, error)
}

type dailyBudgetStore interface {
	DailyClaimAmountWei(ctx context.Context, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error)
}

type tokenDailyBudgetStore interface {
	DailyClaimAmountWeiForToken(ctx context.Context, tokenID string, dayStart, dayEnd time.Time, statuses []domain.ClaimStatus) (*big.Int, error)
}

type addressHistoryStore interface {
	ListClaimsByAddressPage(ctx context.Context, address common.Address, limit, offset int) ([]domain.Claim, error)
}

// A public-only history capability avoids changing internal worker/recovery
// reads, while exposing the same verified payout evidence as GET /claim/:id.
type publicPaymentAddressHistoryStore6488_27 interface {
	ListClaimsByAddressPageWithPublicPayments(context.Context, common.Address, int, int) ([]domain.Claim, error)
}

type budgetedClaimStore interface {
	CreateClaimWithIdempotencyAndDailyBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, bool, error)
}

type tokenBudgetedClaimStore interface {
	CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, bool, error)
}

type combinedBudgetedClaimStore interface {
	CreateClaimWithIdempotencyAndBudgets(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus) (domain.Claim, *big.Int, string, error)
}

// atomicWalletClaimStore combines the one-use wallet proof with all claim
// eligibility, invitation and budget checks in one durable write transaction.
type atomicWalletClaimStore interface {
	CreateClaimWithWalletChallenge(ctx context.Context, claim domain.Claim, idempotencyKey, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool, challengeID string, now time.Time) (domain.Claim, *big.Int, string, error)
}

// atomicCooldownCatalogStore rechecks cooldown under the same SQLite write
// lock as budgets, idempotency, campaign invitations, and Wallet challenges.
// Adapters without this capability retain their established API path.
type atomicCooldownCatalogStore interface {
	CreateClaimWithCatalogBudgetAndCooldown(ctx context.Context, claim domain.Claim, key, tokenID string, dayStart, dayEnd time.Time, budget *big.Int, campaignID string, campaignBudget *big.Int, statuses []domain.ClaimStatus, staticToken bool, baseCooldownSeconds int) (domain.Claim, *big.Int, string, error)
}

type atomicCooldownWalletStore interface {
	CreateClaimWithWalletChallengeAndCooldown(ctx context.Context, claim domain.Claim, key, tokenID string, dayStart, dayEnd time.Time, budget *big.Int, campaignID string, campaignBudget *big.Int, statuses []domain.ClaimStatus, staticToken bool, challengeID string, now time.Time, baseCooldownSeconds int) (domain.Claim, *big.Int, string, error)
}

type catalogBudgetedClaimStore interface {
	CreateClaimWithCatalogBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, dailyBudgetWei *big.Int, campaignID string, campaignBudgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool) (domain.Claim, *big.Int, string, error)
}

type dailyCatalogBudgetedClaimStore interface {
	CreateClaimWithDailyCatalogBudget(ctx context.Context, claim domain.Claim, idempotencyKey string, tokenID string, dayStart, dayEnd time.Time, budgetWei *big.Int, statuses []domain.ClaimStatus, staticToken bool) (domain.Claim, *big.Int, bool, error)
}

type tokenScopedClaimStore interface {
	LastClaimByAddressAndToken(ctx context.Context, address common.Address, tokenID string) (domain.Claim, error)
}

type blocklistChecker interface {
	IsBlocked(ctx context.Context, keyType abuse.KeyType, value string) (bool, string, error)
}

type runtimePolicyProvider interface {
	GetRuntimePolicy(ctx context.Context) (domain.RuntimePolicy, error)
}

// Optional read-only quota evidence: a public Wallet status must not consume
// a durable rate-limit attempt just to report whether the next one is allowed.
type addressRateLimitSnapshot5713 interface {
	RateLimitExceededAt(context.Context, string, int, time.Duration, time.Time) (bool, time.Time, error)
}

// fullEnabledTokenCatalogStore provides one consistent catalog read for stores
// that can return the enabled set without offset pagination.
type fullEnabledTokenCatalogStore interface {
	ListEnabledFaucetTokens(ctx context.Context) ([]domain.FaucetTokenCatalogEntry, error)
}

type faucetTokenCatalogStore interface {
	ListFaucetTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error)
	GetFaucetToken(ctx context.Context, id string) (domain.FaucetTokenCatalogEntry, error)
}

func dynamicTokenToConfig(token domain.FaucetTokenCatalogEntry) config.TokenConfig {
	return config.TokenConfig{ID: token.ID, Symbol: token.Symbol, Type: token.Type, Address: token.Address, Decimals: token.Decimals, AmountWei: copyBigInt(token.AmountWei), DailyBudgetWei: copyBigIntOrNil(token.DailyBudgetWei)}
}

// PersistentReadService implements ReadService using durable stores.
type PersistentReadService struct {
	modeMu                sync.RWMutex
	authorityReader       chain.AuthorityReader
	cfg                   config.Config
	claims                domain.ClaimStore
	queue                 domain.QueueStore
	rateLimiter           domain.RateLimiter
	captchaVerifier       domain.CaptchaVerifier
	riskEngine            domain.RiskEngine
	abuseSignals          domain.AbuseSignalRecorder
	campaigns             domain.CampaignStore
	now                   func() time.Time
	generateClaimID       func() (string, error)
	ownerFundingQuote6562 func(context.Context) (*big.Int, error)
}

// SetTokenAuthorityReader installs an operator-selected RPC reader. The registration
// flow never accepts an RPC endpoint supplied by the requester.
func (s *PersistentReadService) SetTokenAuthorityReader(reader chain.AuthorityReader) {
	s.modeMu.Lock()
	defer s.modeMu.Unlock()
	s.authorityReader = reader
}

// NewPersistentReadService creates a SQLite-ready faucet read service.
func NewPersistentReadService(cfg config.Config, claims domain.ClaimStore, queue domain.QueueStore, rateLimiter domain.RateLimiter) *PersistentReadService {
	return &PersistentReadService{
		cfg:         copyFaucetConfig5575(cfg),
		claims:      claims,
		queue:       queue,
		rateLimiter: rateLimiter,
		now: func() time.Time {
			return time.Now().UTC()
		},
		generateClaimID: func() (string, error) {
			return randomID("claim")
		},
	}
}

// NewPersistentReadServiceWithClock creates a persistent service with test hooks.
func NewPersistentReadServiceWithClock(cfg config.Config, claims domain.ClaimStore, queue domain.QueueStore, rateLimiter domain.RateLimiter, now func() time.Time) *PersistentReadService {
	service := NewPersistentReadService(cfg, claims, queue, rateLimiter)
	if now != nil {
		service.now = now
	}
	return service
}

// SetClaimIDGenerator overrides claim ID generation (primarily for tests).
func (s *PersistentReadService) SetClaimIDGenerator(generate func() (string, error)) {
	if generate != nil {
		s.generateClaimID = generate
	}
}

// SetCaptchaVerifier enables captcha verification for claim creation.
func (s *PersistentReadService) SetCaptchaVerifier(verifier domain.CaptchaVerifier) {
	s.captchaVerifier = verifier
}

// SetRiskEngine enables anti-abuse risk evaluation for claim creation.
func (s *PersistentReadService) SetRiskEngine(engine domain.RiskEngine) {
	s.riskEngine = engine
}

// SetAbuseSignalRecorder enables durable claim intake signal recording.
func (s *PersistentReadService) SetAbuseSignalRecorder(recorder domain.AbuseSignalRecorder) {
	s.abuseSignals = recorder
}

// SetOwnerFundingQuote6562 installs a server-selected chain gas estimator.
// A missing quote fails closed for wallet-registered ERC20 token claims.
func (s *PersistentReadService) SetOwnerFundingQuote6562(quote func(context.Context) (*big.Int, error)) {
	s.ownerFundingQuote6562 = quote
}

// SetCampaignStore enables durable campaign, allowlist, and invitation enforcement.
func (s *PersistentReadService) SetCampaignStore(store domain.CampaignStore) {
	s.campaigns = store
}

func (s *PersistentReadService) runtimeTokens(ctx context.Context) ([]config.TokenConfig, error) {
	// Even when no dynamic catalog is configured, a canceled request must
	// not be reported as a successful catalog read.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	base := s.cfg.NormalizedTokens()
	if guard, ok := s.claims.(interface {
		CheckOwnerLifecycleStaticToken6572(context.Context, string, common.Address) error
	}); ok {
		for _, t := range base {
			if err := guard.CheckOwnerLifecycleStaticToken6572(ctx, t.ID, t.Address); err != nil {
				return nil, err
			}
		}
	}
	store, ok := s.claims.(faucetTokenCatalogStore)
	if !ok {
		return base, nil
	}
	// The catalog store paginates at 500 entries. Read every page: the same
	// list drives both the public catalog and claim-token validation.
	const pageSize = 500
	seen := map[string]struct{}{}
	for _, token := range base {
		seen[token.ID] = struct{}{}
	}
	// Prefer a single database statement: offset pages can skip or duplicate
	// entries when administrators change the catalog between page reads.
	if snapshot, ok := s.claims.(fullEnabledTokenCatalogStore); ok {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dynamic, err := snapshot.ListEnabledFaucetTokens(ctx)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Iter5567: an adapter may return conflicting dynamic records for
		// the same token ID. Static-configured identities intentionally win,
		// but two dynamic rows must never select an asset by result ordering.
		seenDynamicIDs := make(map[string]struct{}, len(dynamic))
		for _, token := range dynamic {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if !token.Enabled {
				continue
			}
			if strings.TrimSpace(token.ID) == "" {
				return nil, fmt.Errorf("empty dynamic faucet token identity")
			}
			if _, duplicate := seenDynamicIDs[token.ID]; duplicate {
				return nil, fmt.Errorf("duplicate dynamic faucet token identity %q", token.ID)
			}
			seenDynamicIDs[token.ID] = struct{}{}
			if _, exists := seen[token.ID]; exists {
				continue
			}
			seen[token.ID] = struct{}{}
			base = append(base, dynamicTokenToConfig(token))
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return base, nil
	}
	// A broken catalog adapter can ignore offsets and return the same full
	// page forever. Detect a page with no new dynamic identity and fail closed
	// rather than hanging public catalog and claim-validation requests.
	seenDynamic := make(map[string]struct{})
	duplicateDynamicID := ""
	for offset := 0; ; offset += pageSize {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dynamic, err := store.ListFaucetTokens(ctx, false, pageSize, offset)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// A page larger than requested violates the offset contract. Continuing
		// would silently skip entries because offsets advance by pageSize.
		if len(dynamic) > pageSize {
			return nil, fmt.Errorf("faucet token catalog returned %d entries for page size %d at offset %d", len(dynamic), pageSize, offset)
		}
		newDynamic := 0
		for _, token := range dynamic {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if token.Enabled && strings.TrimSpace(token.ID) == "" {
				return nil, fmt.Errorf("empty dynamic faucet token identity")
			}
			if _, exists := seenDynamic[token.ID]; !exists {
				seenDynamic[token.ID] = struct{}{}
				newDynamic++
			} else if duplicateDynamicID == "" {
				// Keep the historical no-progress failure for repeated full
				// pages, but reject any duplicate before returning a catalog.
				duplicateDynamicID = token.ID
			}
			if !token.Enabled {
				continue
			}
			if _, exists := seen[token.ID]; exists {
				continue
			}
			seen[token.ID] = struct{}{}
			base = append(base, dynamicTokenToConfig(token))
		}
		if len(dynamic) == pageSize && newDynamic == 0 {
			return nil, fmt.Errorf("faucet token catalog pagination made no progress at offset %d", offset)
		}
		if len(dynamic) < pageSize {
			break
		}
	}
	// Iter1892: cancellation during dynamic catalog materialization must
	// never be reported as a successful policy snapshot.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if duplicateDynamicID != "" {
		return nil, fmt.Errorf("duplicate dynamic faucet token identity %q", duplicateDynamicID)
	}
	return base, nil
}

func (s *PersistentReadService) runtimeTokenByID(ctx context.Context, tokenID string) (config.TokenConfig, error) {
	tokens, err := s.runtimeTokens(ctx)
	if err != nil {
		return config.TokenConfig{}, err
	}
	return validateClaimTokenFromList(tokens, s.cfg.DefaultTokenID, tokenID)
}

// SetFaucetMode updates the live operational faucet mode. It is used by the
// admin control plane and intentionally only changes runtime behavior; it does
// not persist configuration or alter public API contracts.
func (s *PersistentReadService) SetFaucetMode(mode string) {
	s.modeMu.Lock()
	defer s.modeMu.Unlock()
	s.cfg.FaucetMode = strings.TrimSpace(mode)
}

func (s *PersistentReadService) faucetMode() string {
	s.modeMu.RLock()
	defer s.modeMu.RUnlock()
	return s.cfg.FaucetMode
}

func (s *PersistentReadService) Status(ctx context.Context) (StatusResponse, error) {
	// Iter1883: match the in-memory read contract; a canceled request
	// cannot return an apparently successful operational status.
	if err := ctx.Err(); err != nil {
		return StatusResponse{}, err
	}
	// Iter1912: preserve cancellation parity if the clock callback cancels.
	now := s.now()
	if err := ctx.Err(); err != nil {
		return StatusResponse{}, err
	}
	return StatusResponse{
		Status:      configuredStatus(s.faucetMode()),
		NetworkName: s.cfg.NetworkName,
		Symbol:      s.cfg.Symbol,
		DryRun:      s.cfg.DryRun,
		UpdatedAt:   now.Format(time.RFC3339),
	}, nil
}

func (s *PersistentReadService) Config(ctx context.Context) (ConfigResponse, error) {
	// A canceled request must not report a successful configuration snapshot.
	if err := ctx.Err(); err != nil {
		return ConfigResponse{}, err
	}
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return ConfigResponse{}, err
	}
	amountWei := ""
	if s.cfg.AmountWei != nil {
		amountWei = s.cfg.AmountWei.String()
	}

	runtimeTokens, err := s.runtimeTokens(ctx)
	if err != nil {
		return ConfigResponse{}, err
	}
	tokens := tokenResponsesWithRuntimePolicy(runtimeTokens, policy)
	// Policy/catalog adapters may finish while the caller cancels. Recheck
	// before publishing a success response, matching in-memory semantics.
	if err := ctx.Err(); err != nil {
		return ConfigResponse{}, err
	}
	return ConfigResponse{
		NetworkName:         s.cfg.NetworkName,
		ChainID:             s.cfg.ChainID,
		Symbol:              s.cfg.Symbol,
		AmountWei:           amountWei,
		Tokens:              tokens,
		CooldownSeconds:     s.runtimeCooldownSeconds(policy),
		ExplorerTxURL:       s.cfg.ExplorerTxURL,
		WalletPublicRPCURL:  s.cfg.WalletPublicRPCURL,
		DryRun:              s.cfg.DryRun,
		RateLimitIPPerHour:  s.runtimeRateLimitIPPerHour(policy),
		RateLimitAddrPerDay: s.runtimeRateLimitAddrPerDay(policy),
		CaptchaProvider:     s.cfg.CaptchaProvider,
		CaptchaSiteKey:      s.cfg.CaptchaSiteKey,
		ClaimAdmission:      claimAdmissionConfig6567(s.cfg, s.signedClaimCapability6567()),
	}, nil
}

func tokenResponsesWithRuntimePolicy(tokens []config.TokenConfig, policy domain.RuntimePolicy) []TokenResponse {
	out := tokenResponses(tokens)
	for i := range out {
		if budget, ok := policy.TokenDailyBudgetWei[out[i].ID]; ok && budget != nil {
			out[i].DailyBudgetWei = budget.String()
			continue
		}
		if policy.DailyBudgetWei != nil {
			out[i].DailyBudgetWei = policy.DailyBudgetWei.String()
		}
	}
	return out
}

// Tokens returns the public faucet token catalog. It intentionally exposes only
// claim-safe metadata and never includes private keys or operational secrets.
func (s *PersistentReadService) Tokens(ctx context.Context) ([]TokenResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return nil, err
	}
	tokens, err := s.runtimeTokens(ctx)
	if err != nil {
		return nil, err
	}
	// Runtime policy and catalog may be supplied by adapters that return after cancellation.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := tokenResponsesWithRuntimePolicy(tokens, policy)
	// Iter1915: policy materialization may finish after a cancellation.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PersistentReadService) AddressStatus(ctx context.Context, address common.Address) (AddressStatusResponse, error) {
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	// Iter5647: keep every per-token and aggregate accounting window
	// anchored to a single UTC snapshot, including cooldown deadlines.
	statusNow := s.now()
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	response := AddressStatusResponse{
		Address:                  address.Hex(),
		Eligible:                 false,
		Reason:                   "invalid_token",
		CooldownSeconds:          s.runtimeCooldownSecondsFromContext(ctx),
		CooldownRemainingSeconds: 0,
		RateLimitIPPerHour:       s.runtimeRateLimitIPPerHourFromContext(ctx),
		RateLimitAddrPerDay:      s.runtimeRateLimitAddrPerDayFromContext(ctx),
		DefaultTokenID:           s.cfg.DefaultTokenID,
	}
	blocked, err := s.addressBlocked(ctx, address)
	if err != nil {
		return AddressStatusResponse{}, err
	}
	budget, err := s.dailyBudgetStatusAt5647(ctx, "", statusNow)
	if err != nil {
		return AddressStatusResponse{}, err
	}
	response.DailyBudget = budget
	// The aggregate budget is a separate public metric, not a second
	// admission cap. The durable writer selects the requested token's budget.
	tokens, err := s.tokenStatusesAt5647(ctx, address, statusNow)
	if err != nil {
		return AddressStatusResponse{}, err
	}
	if blocked {
		for i := range tokens {
			tokens[i].Eligible = false
			tokens[i].Reason = "blocked"
			tokens[i].NextEligibleTime = ""
		}
	}
	response.Tokens = tokens
	// Iter5593-5594: default summary follows the same token-scoped cooldown
	// and budget as CreateClaim with an omitted token_id. Other assets remain
	// visible independently and cannot veto the default claim.
	applyDefaultTokenEligibility5592(&response)
	if blocked {
		response.Eligible = false
		response.Reason = "blocked"
		response.NextEligibleTime = ""
	}
	// Iter5585/PX5.2: an operator pause/maintenance mode rejects real claim
	// intake before proof and budget checks. Publish the same denial in Wallet
	// eligibility instead of suggesting that a blocked payout can be created.
	// The mode snapshot is read after the potentially slow catalog/budget reads
	// so a change during those reads is reflected in the returned response.
	if configuredStatus(s.faucetMode()) != domain.FaucetStatusActive {
		response.Eligible = false
		response.Reason = "faucet_unavailable"
		response.NextEligibleTime = ""
		for i := range response.Tokens {
			response.Tokens[i].Eligible = false
			response.Tokens[i].Reason = "faucet_unavailable"
			response.Tokens[i].NextEligibleTime = ""
		}
	}
	// Iter5608: never describe the zero EVM recipient as claimable.
	applyRecipientEligibilityGuard5608(&response, address)
	// A storage adapter may complete successfully after cancellation.
	if err := ctx.Err(); err != nil {
		return AddressStatusResponse{}, err
	}
	return response, nil
}

func (s *PersistentReadService) addressBlocked(ctx context.Context, address common.Address) (bool, error) {
	// Iter6488.16: avoid advertising a quarantined recipient as claimable.
	// The underlying SQL trigger is authoritative even if another intake
	// path skips this optional early eligibility check.
	if checker, ok := s.claims.(interface {
		RecipientQuarantined6488_16(context.Context, common.Address) (bool, error)
	}); ok {
		quarantined, err := checker.RecipientQuarantined6488_16(ctx, address)
		if err != nil || quarantined {
			return quarantined, err
		}
	}
	checker, ok := s.claims.(blocklistChecker)
	if !ok {
		return false, nil
	}
	blocked, _, err := checker.IsBlocked(ctx, abuse.KeyTypeAddress, address.Hex())
	return blocked, err
}

func (s *PersistentReadService) AddressHistory(ctx context.Context, address common.Address, limit, offset int) (AddressHistoryResponse, error) {
	limit = normalizeHistoryLimit(limit)
	offset = normalizeHistoryOffset(offset)
	fetchLimit := limit + 1
	// The legacy store takes an absolute fetch count (offset + fetchLimit).
	// Reject overflow instead of wrapping it into a negative or tiny limit.
	if offset > math.MaxInt-fetchLimit {
		return AddressHistoryResponse{}, fmt.Errorf("address history offset %d exceeds supported pagination range", offset)
	}
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}

	var claims []domain.Claim
	var err error
	if s.claims == nil {
		// Iter1900: even an empty store is a read operation; do not
		// acknowledge a request canceled during pagination normalization.
		if err := ctx.Err(); err != nil {
			return AddressHistoryResponse{}, err
		}
		return AddressHistoryResponse{
			Address:    address.Hex(),
			Claims:     []ClaimResponse{},
			Pagination: Pagination{Limit: limit, Offset: offset, Count: 0, HasMore: false},
		}, nil
	}
	if store, ok := s.claims.(publicPaymentAddressHistoryStore6488_27); ok {
		claims, err = store.ListClaimsByAddressPageWithPublicPayments(ctx, address, fetchLimit, offset)
	} else if store, ok := s.claims.(addressHistoryStore); ok {
		claims, err = store.ListClaimsByAddressPage(ctx, address, fetchLimit, offset)
	} else {
		claims, err = s.claims.ListClaimsByAddress(ctx, address, offset+fetchLimit)
		if err == nil {
			if offset > len(claims) {
				claims = nil
			} else {
				claims = claims[offset:]
			}
		}
	}
	if err != nil {
		return AddressHistoryResponse{}, err
	}
	// Some store adapters may return success after a cancellation. Never
	// expose a partial or stale history response for a canceled request.
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}

	hasMore := len(claims) > limit
	if hasMore {
		claims = claims[:limit]
	}
	out := make([]ClaimResponse, 0, len(claims))
	for _, claim := range claims {
		// Iter1901: large pages must not keep materializing responses after
		// cancellation; the final check below also covers the last row.
		if err := ctx.Err(); err != nil {
			return AddressHistoryResponse{}, err
		}
		out = append(out, claimResponse(claim, ""))
	}
	// Iter1882: cancellation may arrive while a large page is converted.
	// Match the in-memory adapter: never publish a successful snapshot then.
	if err := ctx.Err(); err != nil {
		return AddressHistoryResponse{}, err
	}
	return AddressHistoryResponse{
		Address: address.Hex(),
		Claims:  out,
		Pagination: Pagination{
			Limit: limit, Offset: offset, Count: len(out), HasMore: hasMore,
		},
	}, nil
}

func (s *PersistentReadService) tokenStatuses(ctx context.Context, address common.Address) ([]TokenStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.tokenStatusesAt5647(ctx, address, s.now())
}

func (s *PersistentReadService) tokenStatusesAt5647(ctx context.Context, address common.Address, statusNow time.Time) ([]TokenStatus, error) {
	tokens, err := s.runtimeTokens(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TokenStatus, 0, len(tokens))
	// This can only evaluate address quota. IP and fingerprint quotas require
	// request metadata which the address-only public API does not receive.
	addressLimit := s.runtimeRateLimitAddrPerDayFromContext(ctx)
	rateSnapshot, supportsSnapshot := s.rateLimiter.(addressRateLimitSnapshot5713)
	for _, token := range tokens {
		// Iter1909: large catalogs must stop status materialization promptly.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		remaining, nextEligible, err := s.cooldownAt5647(ctx, address, statusNow, token.ID)
		if err != nil {
			return nil, err
		}
		budget, err := s.dailyBudgetStatusAt5647(ctx, token.ID, statusNow)
		if err != nil {
			return nil, err
		}
		reason := "eligible"
		eligible := remaining == 0
		next := ""
		if remaining > 0 {
			reason = "cooldown_active"
			next = nextEligible.UTC().Format(time.RFC3339)
		}
		if budgetCannotCoverPayout5581(budget, token.AmountWei) {
			eligible = false
			reason = "daily_budget_exceeded"
			next = ""
		}
		// Iter5713: the durable limiter counts attempts, unlike the in-memory
		// limiter's accepted claims. Peek at the same token/address epoch bucket
		// without incrementing it. Preserve cooldown/budget precedence.
		if eligible && addressLimit > 0 && supportsSnapshot {
			key := rateLimitKey(s.tokenRateLimitScope(token.ID), "addr", address.Hex())
			limited, until, rateErr := rateSnapshot.RateLimitExceededAt(ctx, key, addressLimit, 24*time.Hour, statusNow)
			if rateErr != nil {
				return nil, rateErr
			}
			if limited {
				eligible = false
				reason = "rate_limited"
				next = until.UTC().Format(time.RFC3339)
			}
		}
		// Iter5699: the catalog view must not advertise unclaimable ERC20
		// metadata even when this service was constructed without Validate.
		if !validClaimTokenMetadata5699(token) {
			eligible = false
			reason = "invalid_token"
			next = ""
		}
		amountWei := ""
		if token.AmountWei != nil {
			amountWei = token.AmountWei.String()
		}
		out = append(out, TokenStatus{
			TokenID: token.ID, Symbol: token.Symbol, Type: string(token.Type),
			Eligible: eligible, Reason: reason, AmountWei: amountWei, DailyBudget: budget,
			CooldownRemainingSeconds: remaining, NextEligibleTime: next,
		})
	}
	// Iter1909: a cancellation during the final token conversion wins.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PersistentReadService) dailyBudgetStatus(ctx context.Context, tokenID string) (*BudgetStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.dailyBudgetStatusAt5647(ctx, tokenID, s.now())
}

func (s *PersistentReadService) dailyBudgetStatusAt5647(ctx context.Context, tokenID string, statusNow time.Time) (*BudgetStatus, error) {
	// Iter1910: absence of storage is not a reason to acknowledge a canceled read.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Validate the requested scope even when storage is absent. Otherwise a
	// malformed token request is indistinguishable from an unavailable budget.
	// Resolve the same normalized scope for budget policy and usage accounting.
	// Validate before early-returning for an unset budget: an invalid token scope
	// must not silently look like an unlimited token.
	normalizedTokenID := strings.TrimSpace(tokenID)
	if tokenID != "" && normalizedTokenID == "" {
		return nil, fmt.Errorf("token id required for token-scoped budget accounting")
	}
	tokenID = normalizedTokenID
	if s.claims == nil {
		return nil, nil
	}
	budget, err := s.dailyBudgetForTokenID(ctx, tokenID)
	if err != nil {
		return nil, err
	}
	if budget != nil && budget.Sign() < 0 {
		return nil, fmt.Errorf("daily budget cannot be negative")
	}
	if budget == nil || budget.Sign() == 0 {
		return nil, nil
	}
	dayStart, dayEnd := utcDayWindow(statusNow)
	var used *big.Int
	if tokenID != "" {
		if store, ok := s.claims.(tokenDailyBudgetStore); ok {
			used, err = store.DailyClaimAmountWeiForToken(ctx, tokenID, dayStart, dayEnd, dailyBudgetStatuses())
		} else {
			// Iter3618: a global total is not evidence of this token's
			// consumption. Never substitute unscoped accounting (or zero)
			// when a token budget is active and the adapter lacks this API.
			return nil, fmt.Errorf("token-scoped budget accounting unavailable for %q", tokenID)
		}
	} else if store, ok := s.claims.(dailyBudgetStore); ok {
		used, err = store.DailyClaimAmountWei(ctx, dayStart, dayEnd, dailyBudgetStatuses())
	} else {
		return nil, fmt.Errorf("global daily budget accounting unavailable")
	}
	if err != nil {
		return nil, err
	}
	// Iter1911: an adapter may report successful usage after cancellation.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Iter3619: nil is not a measured zero. A configured positive cap
	// requires an actual accounting result from the backing store.
	if used == nil {
		return nil, fmt.Errorf("daily budget accounting returned no usage")
	}
	if used.Sign() < 0 {
		return nil, fmt.Errorf("daily budget accounting returned negative usage")
	}
	remaining := new(big.Int).Sub(copyBigInt(budget), used)
	if remaining.Sign() < 0 {
		remaining = big.NewInt(0)
	}
	return &BudgetStatus{BudgetWei: budget.String(), UsedWei: used.String(), RemainingWei: remaining.String()}, nil
}

// walletStoreFailure6560 preserves the original error for errors.Is/As while
// exposing only a fixed operation name to the HTTP diagnostics. Never include
// challenge identifiers, wallet messages, signatures or SQL text in logs.
type walletStoreFailure6560 struct {
	stage string
	cause error
}

func (e *walletStoreFailure6560) Error() string                { return "wallet challenge storage unavailable" }
func (e *walletStoreFailure6560) Unwrap() error                { return e.cause }
func (e *walletStoreFailure6560) WalletStoreStage6560() string { return e.stage }

func (s *PersistentReadService) CreateWalletChallenge(ctx context.Context, request WalletChallengeRequest) (WalletChallengeResponse, error) {
	// Iter1524: do not generate a challenge for a request already canceled.
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	challenge, err := newWalletChallenge(request.Address, s.now())
	if err != nil {
		return WalletChallengeResponse{}, err
	}
	store, ok := s.claims.(walletChallengeStore)
	if !ok {
		return WalletChallengeResponse{}, errors.New("wallet challenge store unavailable")
	}
	// Iter1525: clock/generation can cancel the request; avoid a storage write.
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	created, err := store.CreateWalletChallenge(ctx, challenge)
	if err != nil {
		return WalletChallengeResponse{}, &walletStoreFailure6560{stage: "challenge.create", cause: err}
	}
	// Iter1906: a store may commit a challenge and cancel the context before
	// returning. Preserve the durable write, but never acknowledge a canceled
	// request as successful. The client may request another challenge.
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	response := walletChallengeResponse(created)
	if err := ctx.Err(); err != nil {
		return WalletChallengeResponse{}, err
	}
	return response, nil
}

func (s *PersistentReadService) verifyClaimWalletProof(ctx context.Context, request ClaimRequest) (string, error) {
	// Iter1542: never accept a proof on a canceled request, even when optional.
	if err := ctx.Err(); err != nil {
		return "", err
	}
	challengeID := strings.TrimSpace(request.WalletChallengeID)
	sig := strings.TrimSpace(request.WalletSignature)
	if challengeID == "" && sig == "" {
		return "", nil
	}
	if challengeID == "" || sig == "" {
		return "", claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	store, ok := s.claims.(walletChallengeStore)
	if !ok {
		return "", errors.New("wallet challenge store unavailable")
	}
	challenge, err := store.GetWalletChallenge(ctx, challengeID, request.Address, s.now())
	// Iter1543: a storage adapter may return a challenge after cancellation.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		if errors.Is(err, ErrWalletChallengeInvalid) || errors.Is(err, domain.ErrNotFound) {
			return "", claimError(ErrClaimRejected, "invalid_wallet_challenge")
		}
		return "", &walletStoreFailure6560{stage: "challenge.read", cause: err}
	}
	if err := verifyWalletSignature(request.Address, challenge.Message, sig); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return challengeID, nil
}
func (s *PersistentReadService) CreateClaim(ctx context.Context, request ClaimRequest) (ClaimResponse, error) {
	// Iter1520: cancellation takes precedence over any lookup or side effect.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	// Iter5536: a zero EVM recipient cannot sign for its payout. Reject
	// before idempotent lookup, wallet proof, accounting or a durable write.
	if request.Address == (common.Address{}) {
		return ClaimResponse{}, claimError(ErrClaimRejected, "invalid_address")
	}
	// Iter3702: enforce canonical accounting identities on new service calls too,
	// not only on idempotent replays. HTTP normalizes these fields, but direct
	// service consumers must not silently change the claim's accounting scope.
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
	// Reject unsupported idempotency before any one-use Wallet proof can be
	// consumed. The final writer still enforces this invariant at insertion.
	if idempotencyKey != "" {
		if _, ok := s.claims.(idempotentClaimStore); !ok {
			return ClaimResponse{}, fmt.Errorf("atomic claim idempotency unavailable")
		}
	}
	if idempotencyKey != "" {
		if store, ok := s.claims.(idempotentClaimStore); ok {
			stageStarted6488 := time.Now()
			existing, err := store.GetClaimByIdempotencyKey(ctx, idempotencyKey)
			observeClaimStage6488(ctx, "idempotency_lookup", stageStarted6488, err)
			if err == nil {
				// Iter1526: an adapter may return a cached row after cancellation.
				if ctxErr := ctx.Err(); ctxErr != nil {
					return ClaimResponse{}, ctxErr
				}
				if !idempotentClaimMatchesRequest(existing, request, effectiveDefaultClaimTokenID5607(s.cfg)) {
					return ClaimResponse{}, claimError(ErrClaimRejected, "idempotency_key_conflict")
				}
				response := claimResponse(existing, idempotencyKey)
				if err := ctx.Err(); err != nil {
					return ClaimResponse{}, err
				}
				return response, nil
			}
			if !errors.Is(err, domain.ErrNotFound) {
				return ClaimResponse{}, err
			}
			// Iter1531: a canceled missing-key lookup must not start a new claim.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ClaimResponse{}, ctxErr
			}
		}
	}
	if err := validateClaimAdmission6567(s.cfg, request, s.signedClaimCapability6567()); err != nil {
		return ClaimResponse{}, err
	}
	modeStatus := configuredStatus(s.faucetMode())
	if modeStatus != domain.FaucetStatusActive {
		return ClaimResponse{}, claimError(ErrFaucetUnavailable, fmt.Sprintf("faucet mode is %s", modeStatus))
	}

	stageStarted6488 := time.Now()
	token, err := s.runtimeTokenByID(ctx, request.TokenID)
	observeClaimStage6488(ctx, "token_catalog", stageStarted6488, err)
	if err != nil {
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalInvalidToken, "", "invalid_token", 0)
		return ClaimResponse{}, err
	}
	stageStarted6488 = time.Now()
	blockErr6488 := s.enforceBlocklist(ctx, request)
	observeClaimStage6488(ctx, "blocklist", stageStarted6488, blockErr6488)
	if err := blockErr6488; err != nil {
		return ClaimResponse{}, err
	}

	// Wallet-registered ERC20 assets require a funded campaign. This guard
	// precedes CAPTCHA, wallet-proof consumption and durable claim admission.
	if token.Type == domain.TokenTypeERC20 {
		if catalog, ok := s.claims.(faucetTokenCatalogStore); ok {
			entry, lookupErr := catalog.GetFaucetToken(ctx, token.ID)
			if lookupErr != nil && !errors.Is(lookupErr, domain.ErrNotFound) {
				return ClaimResponse{}, lookupErr
			}
			if lookupErr == nil && entry.Source == "wallet_registration" {
				if strings.TrimSpace(request.CampaignID) == "" && strings.TrimSpace(request.InvitationCode) == "" {
					return ClaimResponse{}, claimError(ErrClaimRejected, "campaign_required_for_owner_token")
				}
				if s.ownerFundingQuote6562 == nil {
					return ClaimResponse{}, claimError(ErrFaucetUnavailable, "campaign_funding_unavailable")
				}
				quote, quoteErr := s.ownerFundingQuote6562(ctx)
				if quoteErr != nil || quote == nil || quote.Sign() <= 0 {
					return ClaimResponse{}, claimError(ErrFaucetUnavailable, "campaign_funding_unavailable")
				}
				ctx = funding.WithGasQuote(ctx, quote)
			}
		}
	}
	stageStarted6488 = time.Now()
	campaign, inviteCode, err := s.enforceCampaign(ctx, request, token.ID, token.AmountWei)
	observeClaimStage6488(ctx, "campaign", stageStarted6488, err)
	if err != nil {
		return ClaimResponse{}, err
	}

	stageStarted6488 = time.Now()
	captchaErr6488 := s.verifyClaimAdmission6567(ctx, request)
	admissionStage6567 := "captcha_verify"
	if request.AdmissionMode == ClaimAdmissionWalletProof6567 {
		admissionStage6567 = "signed_admission"
	}
	observeClaimStage6488(ctx, admissionStage6567, stageStarted6488, captchaErr6488)
	if err := captchaErr6488; err != nil {
		return ClaimResponse{}, err
	}
	stageStarted6488 = time.Now()
	riskErr6488 := s.evaluateRisk(ctx, request)
	observeClaimStage6488(ctx, "risk", stageStarted6488, riskErr6488)
	if err := riskErr6488; err != nil {
		return ClaimResponse{}, err
	}

	stageStarted6488 = time.Now()
	remaining, _, err := s.cooldown(ctx, request.Address, token.ID)
	observeClaimStage6488(ctx, "cooldown", stageStarted6488, err)
	if err != nil {
		return ClaimResponse{}, err
	}
	if remaining > 0 {
		reason := fmt.Sprintf("retry after %d seconds", remaining)
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalCooldownActive, "", reason, 0)
		return ClaimResponse{}, claimRetryError(ErrCooldownActive, reason, remaining)
	}

	stageStarted6488 = time.Now()
	rateErr6488 := s.enforceRateLimits(ctx, request, token.ID)
	observeClaimStage6488(ctx, "rate_limits", stageStarted6488, rateErr6488)
	if err := rateErr6488; err != nil {
		reason := err.Error()
		var claimErr *ClaimError
		if errors.As(err, &claimErr) && claimErr.Reason != "" {
			reason = claimErr.Reason
		}
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalRateLimited, "", reason, 0)
		return ClaimResponse{}, err
	}

	// A one-use wallet proof must not be consumed by a request that fails
	// deterministic validation, abuse controls, cooldown, or rate limits.
	// The claim insertion itself can still fail; atomic proof+claim persistence
	// remains a separate transaction-level requirement.
	id, err := s.generateClaimID()
	if err != nil {
		return ClaimResponse{}, fmt.Errorf("generate claim id: %w", err)
	}
	// Iter1521: a generator can outlive cancellation; never continue to proof validation.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	stageStarted6488 = time.Now()
	challengeID, err := s.verifyClaimWalletProof(ctx, request)
	observeClaimStage6488(ctx, "wallet_proof", stageStarted6488, err)
	if err != nil {
		return ClaimResponse{}, err
	}
	// Do not consume a proof if the storage engine cannot commit it with the claim.
	if challengeID != "" {
		if _, ok := s.claims.(atomicWalletClaimStore); !ok {
			return ClaimResponse{}, fmt.Errorf("atomic wallet claim persistence unavailable")
		}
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
		AmountWei:      copyBigInt(token.AmountWei),
		Status:         domain.ClaimStatusReceived,
		CampaignID:     campaign.ID,
		InvitationCode: inviteCode,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Iter1522: prevent a canceled request from reaching the atomic writer.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, err
	}
	stageStarted6488 = time.Now()
	created, err := s.createClaim(ctx, claim, idempotencyKey, campaign.BudgetWei, challengeID)
	observeClaimStage6488(ctx, "persistence", stageStarted6488, err)
	if err != nil {
		if errors.Is(err, ErrDailyBudgetExceeded) {
			var claimErr *ClaimError
			reason := err.Error()
			if errors.As(err, &claimErr) && claimErr.Reason != "" {
				reason = claimErr.Reason
			}
			s.recordAbuseSignal(ctx, request, domain.AbuseSignalDailyBudgetExceeded, "", reason, 0)
		}
		return ClaimResponse{}, err
	}
	if created.ID != claim.ID {
		if !idempotentClaimMatchesClaim(created, claim) {
			return ClaimResponse{}, claimError(ErrClaimRejected, "idempotency_key_conflict")
		}
		if err := ctx.Err(); err != nil {
			return ClaimResponse{}, err
		}
		response := claimResponse(created, idempotencyKey)
		if err := ctx.Err(); err != nil {
			return ClaimResponse{}, err
		}
		return response, nil
	}

	s.recordAbuseSignal(ctx, request, domain.AbuseSignalClaimAccepted, created.ID, "", 0)

	stageStarted6488 = time.Now()
	enqueueErr6488 := s.queue.Enqueue(ctx, created.ID)
	observeClaimStage6488(ctx, "enqueue", stageStarted6488, enqueueErr6488)
	if err := enqueueErr6488; err != nil {
		// The claim has already committed (including budgets and Wallet proof).
		// Do not mark it rejected: the worker can recover a received claim
		// once the durable queue is available again.
		if response, recovered := s.recoveredEnqueueResult6568(ctx, created, idempotencyKey); recovered {
			return response, nil
		}
		return ClaimResponse{}, &ClaimCommittedError6568{ClaimID: created.ID, Stage: "enqueue", Cause: fmt.Errorf("enqueue committed claim %s (recoverable): %w", created.ID, err)}
	}

	stageStarted6488 = time.Now()
	queued, err := s.claims.GetClaim(ctx, created.ID)
	observeClaimStage6488(ctx, "readback", stageStarted6488, err)
	if err != nil {
		return ClaimResponse{}, &ClaimCommittedError6568{ClaimID: created.ID, Stage: "readback", Cause: err}
	}
	// Iter1899: an adapter can return a committed row after cancellation.
	// The durable claim remains recoverable; only the HTTP success is suppressed.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, &ClaimCommittedError6568{ClaimID: created.ID, Stage: "readback", Cause: err}
	}
	response := claimResponse(queued, idempotencyKey)
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, &ClaimCommittedError6568{ClaimID: created.ID, Stage: "readback", Cause: err}
	}
	return response, nil
}

// Idempotency keys are only reusable for the original claim identity.
// Never disclose a claim belonging to a different address or campaign.
func idempotentClaimMatchesRequest(existing domain.Claim, request ClaimRequest, defaultTokenID string) bool {
	// Iter3700: service callers outside HTTP must not replay a claim using
	// padded token/campaign/invitation identities that HTTP would normalize.
	if request.TokenID != strings.TrimSpace(request.TokenID) ||
		request.CampaignID != strings.TrimSpace(request.CampaignID) ||
		request.InvitationCode != strings.TrimSpace(request.InvitationCode) {
		return false
	}
	tokenID := strings.TrimSpace(request.TokenID)
	if tokenID == "" {
		tokenID = strings.TrimSpace(defaultTokenID)
	}
	return existing.Address == request.Address &&
		existing.TokenID == tokenID &&
		strings.TrimSpace(existing.CampaignID) == strings.TrimSpace(request.CampaignID) &&
		strings.TrimSpace(existing.InvitationCode) == strings.TrimSpace(request.InvitationCode)
}

func idempotentClaimMatchesClaim(existing, requested domain.Claim) bool {
	if existing.Address != requested.Address || existing.TokenID != requested.TokenID ||
		strings.TrimSpace(existing.CampaignID) != strings.TrimSpace(requested.CampaignID) ||
		strings.TrimSpace(existing.InvitationCode) != strings.TrimSpace(requested.InvitationCode) ||
		existing.TokenType != requested.TokenType || existing.TokenAddress != requested.TokenAddress ||
		existing.TokenDecimals != requested.TokenDecimals {
		return false
	}
	// SQLite persists an omitted amount as zero. An idempotent replay must
	// compare the normalized payout identity, not the representation of zero.
	// A nonzero amount must never match nil or zero.
	if existing.AmountWei == nil {
		return requested.AmountWei == nil || requested.AmountWei.Sign() == 0
	}
	if requested.AmountWei == nil {
		return existing.AmountWei.Sign() == 0
	}
	return existing.AmountWei.Cmp(requested.AmountWei) == 0
}

// publicPaymentClaimReader6488_24 is an optional read-only capability. Do not
// change the internal claim lookup contract used by worker and recovery.
type publicPaymentClaimReader6488_24 interface {
	GetClaimWithPublicPayment(context.Context, string) (domain.Claim, error)
}

func (s *PersistentReadService) GetClaim(ctx context.Context, id string) (ClaimResponse, bool, error) {
	// Iter1527: avoid a canceled lookup and suppress stale success from adapters.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	// Iter1905: optional claim storage may be absent in a read-only setup.
	// An uncanceled lookup must return absence rather than dereference nil.
	if s.claims == nil {
		if err := ctx.Err(); err != nil {
			return ClaimResponse{}, false, err
		}
		return ClaimResponse{}, false, nil
	}
	lookup := s.claims.GetClaim
	if paymentReader, ok := s.claims.(publicPaymentClaimReader6488_24); ok {
		lookup = paymentReader.GetClaimWithPublicPayment
	}
	claim, err := lookup(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Iter1530: a canceled lookup is not a successful absence.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ClaimResponse{}, false, ctxErr
			}
			return ClaimResponse{}, false, nil
		}
		return ClaimResponse{}, false, err
	}
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	response := claimResponse(claim, "")
	// Iter1902: a context may be canceled while the claim is converted
	// (including large token metadata). Do not publish a stale success.
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	return response, true, nil
}

func (s *PersistentReadService) createClaim(ctx context.Context, claim domain.Claim, idempotencyKey string, campaignBudgetWei *big.Int, challengeID string) (domain.Claim, error) {
	transactionNow := s.now().UTC()
	// Iter1528: the clock may cancel a request; do not perform budget reads.
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	dailyBudget, err := s.dailyBudgetForClaim(ctx, claim)
	if err != nil {
		return domain.Claim{}, err
	}
	// Iter1529: storage adapters can return a budget after cancellation.
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, err
	}
	// Dynamic tokens must be checked under the claim write lock even when
	// their preflight budget is unset (it can change before insertion).
	_, staticToken := s.cfg.TokenByID(claim.TokenID)
	dynamicToken := strings.TrimSpace(claim.TokenID) != "" && !staticToken
	transactionDailyBudget := copyBigInt(dailyBudget)
	if dynamicToken {
		transactionDailyBudget = copyBigInt(s.cfg.DailyBudgetWei)
	}
	// All proof-bearing claims use the same budget/campaign-aware writer, even
	// when no budget is configured, so no legacy insertion can consume a proof.
	if challengeID != "" {
		writer := s.claims.(atomicWalletClaimStore)
		dayStart, dayEnd := utcDayWindow(transactionNow)
		var created domain.Claim
		var used *big.Int
		var reason string
		var err error
		if locked, ok := s.claims.(atomicCooldownWalletStore); ok {
			created, used, reason, err = locked.CreateClaimWithWalletChallengeAndCooldown(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(transactionDailyBudget), strings.TrimSpace(claim.CampaignID), copyBigInt(campaignBudgetWei), dailyBudgetStatuses(), staticToken, challengeID, transactionNow, s.cfg.CooldownSeconds)
		} else {
			created, used, reason, err = writer.CreateClaimWithWalletChallenge(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(transactionDailyBudget), strings.TrimSpace(claim.CampaignID), copyBigInt(campaignBudgetWei), dailyBudgetStatuses(), staticToken, challengeID, transactionNow)
		}
		if err != nil {
			var cooldown *domain.ClaimCooldownError
			if errors.As(err, &cooldown) {
				return domain.Claim{}, claimRetryError(ErrCooldownActive, err.Error(), cooldown.RetryAfterSeconds)
			}
			if errors.Is(err, domain.ErrWalletChallengeInvalid) {
				return domain.Claim{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
			}
			return domain.Claim{}, err
		}
		switch reason {
		case "":
			return created, nil
		case "campaign_budget_exceeded":
			return domain.Claim{}, claimError(ErrDailyBudgetExceeded, reason)
		case "idempotency_key_conflict":
			return domain.Claim{}, claimError(ErrClaimRejected, reason)
		case "invalid_token":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_token")
		case "invalid_amount":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_amount")
		case "invalid_invitation_code":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_invitation_code")
		case "invalid_campaign":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_campaign")
		default:
			return domain.Claim{}, budgetWriterRejection5599(reason, used, claim.AmountWei, dailyBudget)
		}
	}
	_, hasAtomicCooldown := s.claims.(atomicCooldownCatalogStore)
	// Iter5756: discovering a token in the public catalog does not prove that
	// a legacy combined-budget writer revalidates that catalog at commit time.
	// A dynamic token may be disabled or repriced after preflight. Require an
	// explicit atomic catalog-aware capability rather than falling back to an
	// unversioned generic writer that can authorize an obsolete payout.
	if dynamicToken {
		if _, ok := s.claims.(catalogBudgetedClaimStore); !ok && !hasAtomicCooldown {
			return domain.Claim{}, fmt.Errorf("atomic dynamic token validation unavailable")
		}
	}
	if store, ok := s.claims.(combinedBudgetedClaimStore); ok && (hasAtomicCooldown || dynamicToken || (dailyBudget != nil && dailyBudget.Sign() > 0) || (campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0) || strings.TrimSpace(claim.InvitationCode) != "" || strings.TrimSpace(claim.CampaignID) != "") {
		dayStart, dayEnd := utcDayWindow(transactionNow)
		var created domain.Claim
		var used *big.Int
		var exceededReason string
		var err error
		if locked, ok := s.claims.(atomicCooldownCatalogStore); ok {
			created, used, exceededReason, err = locked.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(transactionDailyBudget), strings.TrimSpace(claim.CampaignID), copyBigInt(campaignBudgetWei), dailyBudgetStatuses(), staticToken, s.cfg.CooldownSeconds)
		} else if catalogStore, ok := s.claims.(catalogBudgetedClaimStore); ok {
			created, used, exceededReason, err = catalogStore.CreateClaimWithCatalogBudget(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(transactionDailyBudget), strings.TrimSpace(claim.CampaignID), copyBigInt(campaignBudgetWei), dailyBudgetStatuses(), staticToken)
		} else {
			created, used, exceededReason, err = store.CreateClaimWithIdempotencyAndBudgets(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(transactionDailyBudget), strings.TrimSpace(claim.CampaignID), copyBigInt(campaignBudgetWei), dailyBudgetStatuses())
		}
		if err != nil {
			var cooldown *domain.ClaimCooldownError
			if errors.As(err, &cooldown) {
				return domain.Claim{}, claimRetryError(ErrCooldownActive, err.Error(), cooldown.RetryAfterSeconds)
			}
			return domain.Claim{}, err
		}
		switch exceededReason {
		case "":
			return created, nil
		case "campaign_budget_exceeded":
			return domain.Claim{}, claimError(ErrDailyBudgetExceeded, "campaign_budget_exceeded")
		case "idempotency_key_conflict":
			return domain.Claim{}, claimError(ErrClaimRejected, "idempotency_key_conflict")
		case "invalid_token":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_token")
		case "invalid_amount":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_amount")
		case "invalid_invitation_code":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_invitation_code")
		case "invalid_campaign":
			return domain.Claim{}, claimError(ErrClaimRejected, "invalid_campaign")
		default:
			return domain.Claim{}, budgetWriterRejection5599(exceededReason, used, claim.AmountWei, dailyBudget)
		}
	}

	if dynamicToken {
		return domain.Claim{}, fmt.Errorf("atomic dynamic token validation unavailable")
	}

	// Invitation use and claim insertion must be atomic, even with no budget.
	if strings.TrimSpace(claim.InvitationCode) != "" || strings.TrimSpace(claim.CampaignID) != "" {
		return domain.Claim{}, fmt.Errorf("atomic campaign eligibility unavailable")
	}

	// A campaign budget must never be bypassed by a store that only supports
	// daily-budget enforcement. Both limits must be checked with the insert
	// under the same storage transaction.
	if campaignBudgetWei != nil && campaignBudgetWei.Sign() > 0 {
		return domain.Claim{}, fmt.Errorf("atomic campaign budget enforcement unavailable")
	}

	if budget := dailyBudget; budget != nil && budget.Sign() > 0 {
		dayStart, dayEnd := utcDayWindow(transactionNow)
		if store, ok := s.claims.(tokenBudgetedClaimStore); ok {
			staticToken := false
			if _, ok := s.cfg.TokenByID(claim.TokenID); ok {
				staticToken = true
			}
			var created domain.Claim
			var used *big.Int
			var exceeded bool
			var err error
			if catalogStore, ok := s.claims.(dailyCatalogBudgetedClaimStore); ok {
				created, used, exceeded, err = catalogStore.CreateClaimWithDailyCatalogBudget(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(budget), dailyBudgetStatuses(), staticToken)
			} else {
				created, used, exceeded, err = store.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, idempotencyKey, claim.TokenID, dayStart, dayEnd, copyBigInt(budget), dailyBudgetStatuses())
			}
			if err != nil {
				return domain.Claim{}, err
			}
			if exceeded {
				return domain.Claim{}, dailyBudgetExceededError(used, copyBigInt(claim.AmountWei), copyBigInt(budget))
			}
			return created, nil
		}
		// The legacy global-budget writer is only safe for an unscoped claim.
		// Token-scoped claims cannot share its aggregate counter.
		if strings.TrimSpace(claim.TokenID) == "" {
			if store, ok := s.claims.(budgetedClaimStore); ok {
				created, used, exceeded, err := store.CreateClaimWithIdempotencyAndDailyBudget(ctx, claim, idempotencyKey, dayStart, dayEnd, copyBigInt(budget), dailyBudgetStatuses())
				if err != nil {
					return domain.Claim{}, err
				}
				if exceeded {
					return domain.Claim{}, dailyBudgetExceededError(used, copyBigInt(claim.AmountWei), copyBigInt(budget))
				}
				return created, nil
			}
		}
		return domain.Claim{}, fmt.Errorf("atomic token daily budget enforcement unavailable")
	}

	if idempotencyKey != "" {
		if store, ok := s.claims.(idempotentClaimStore); ok {
			return store.CreateClaimWithIdempotency(ctx, claim, idempotencyKey)
		}
		// Never silently discard an idempotency key: a retry could pay twice.
		return domain.Claim{}, fmt.Errorf("atomic claim idempotency unavailable")
	}
	return s.claims.CreateClaim(ctx, claim)
}

// budgetWriterRejection5599 preserves the durable writer's reason instead of
// treating every non-success as a quota failure. Budget policy can change
// between preflight and the write lock; missing preflight totals are expected
// in that case and must not cause nil dereferences during error formatting.
func budgetWriterRejection5599(reason string, used, amount, budget *big.Int) error {
	switch reason {
	case "daily_budget_exceeded":
		if used == nil || amount == nil || budget == nil {
			return claimError(ErrDailyBudgetExceeded, "daily_budget_exceeded")
		}
		return dailyBudgetExceededError(used, amount, budget)
	case "invalid_claim_timestamp", "invalid_token", "invalid_amount", "invalid_invitation_code", "invalid_campaign", "invalid_idempotency_key", "idempotency_key_conflict", "invalid_wallet_challenge":
		return claimError(ErrClaimRejected, reason)
	default:
		// An unexpected or structurally invalid writer result is an internal
		// fault, never proof that a wallet exhausted its allocation.
		return fmt.Errorf("atomic claim writer rejected invalid state: %s", reason)
	}
}

func (s *PersistentReadService) dailyBudgetForClaim(ctx context.Context, claim domain.Claim) (*big.Int, error) {
	return s.dailyBudgetForTokenID(ctx, claim.TokenID)
}

// dailyBudgetForTokenID resolves the same effective token budget used by the
// public catalog. A dynamically registered token must not silently inherit the
// global budget merely because it is absent from the static configuration.
// Store failures are returned: proceeding without a token budget would permit
// an otherwise forbidden claim.
func (s *PersistentReadService) dailyBudgetForTokenID(ctx context.Context, tokenID string) (*big.Int, error) {
	// A whitespace-only token is not a request for the global budget.
	// Keep policy lookup and accounting on exactly the same token identifier.
	normalized := strings.TrimSpace(tokenID)
	if tokenID != "" && normalized == "" {
		return nil, fmt.Errorf("token id required for token-scoped budget accounting")
	}
	tokenID = normalized
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return nil, err
	}
	if tokenID != "" {
		if budget, ok := policy.TokenDailyBudgetWei[tokenID]; ok && budget != nil {
			return copyBigInt(budget), nil
		}
	}
	if policy.DailyBudgetWei != nil {
		return copyBigInt(policy.DailyBudgetWei), nil
	}
	if tokenID != "" {
		// Static tokens have precedence over catalog entries with the same ID.
		if token, ok := s.cfg.TokenByID(tokenID); ok {
			if token.DailyBudgetWei != nil {
				return copyBigInt(token.DailyBudgetWei), nil
			}
			return copyBigIntOrNil(s.cfg.DailyBudgetWei), nil
		}
		if store, ok := s.claims.(faucetTokenCatalogStore); ok {
			token, err := store.GetFaucetToken(ctx, tokenID)
			if err == nil {
				if token.Enabled && token.DailyBudgetWei != nil {
					return copyBigInt(token.DailyBudgetWei), nil
				}
			} else if !errors.Is(err, domain.ErrNotFound) {
				return nil, err
			}
		}
	}
	// Iter5595: TokenByID("") resolves the default token, which is not the
	// global accounting scope. Empty ID must use the configured global cap.
	if tokenID != "" {
		if token, ok := s.cfg.TokenByID(tokenID); ok && token.DailyBudgetWei != nil {
			return copyBigInt(token.DailyBudgetWei), nil
		}
	}
	return copyBigIntOrNil(s.cfg.DailyBudgetWei), nil
}

func dailyBudgetExceededError(used, claimAmount, budget *big.Int) error {
	reason := fmt.Sprintf("daily budget exceeded: used %s + claim %s > budget %s", used.String(), claimAmount.String(), budget.String())
	return claimError(ErrDailyBudgetExceeded, reason)
}

func utcDayWindow(t time.Time) (time.Time, time.Time) {
	now := t.UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return dayStart, dayStart.Add(24 * time.Hour)
}

func dailyBudgetStatuses() []domain.ClaimStatus {
	return []domain.ClaimStatus{
		domain.ClaimStatusReceived,
		domain.ClaimStatusValidated,
		domain.ClaimStatusQueued,
		domain.ClaimStatusSending,
		domain.ClaimStatusSent,
		domain.ClaimStatusConfirmed,
	}
}

func (s *PersistentReadService) cooldown(ctx context.Context, address common.Address, tokenID ...string) (int, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return 0, time.Time{}, err
	}
	return s.cooldownAt5647(ctx, address, time.Time{}, tokenID...)
}

func (s *PersistentReadService) cooldownAt5647(ctx context.Context, address common.Address, statusNow time.Time, tokenID ...string) (int, time.Time, error) {
	// Iter1534: cancellation must take precedence even when cooldown is disabled.
	if err := ctx.Err(); err != nil {
		return 0, time.Time{}, err
	}
	cooldownSeconds := s.runtimeCooldownSecondsFromContext(ctx)
	if cooldownSeconds > domain.MaxCooldownSeconds {
		return 0, time.Time{}, fmt.Errorf("invalid cooldown seconds: out of duration range")
	}
	if cooldownSeconds <= 0 {
		return 0, time.Time{}, nil
	}

	// Keep the existing preflight read first so wrappers implementing
	// token-scoped ClaimStore (including concurrency fences) keep their behavior.
	// The final SQLite transaction remains authoritative.
	last, err := s.lastClaimForCooldown(ctx, address, firstTokenID(tokenID...))
	// Iter1535: an adapter can report a cached claim (or not-found) after cancellation.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return 0, time.Time{}, ctxErr
	}
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return 0, time.Time{}, nil
		}
		return 0, time.Time{}, err
	}

	cooldownAnchor := last.CreatedAt
	// Iter5633: historical CreatedAt does not establish approval time.
	// SQLite exposes durable approval evidence independently; legacy adapters
	// without that contract retain their original chronology behavior.
	if evidence, ok := s.claims.(interface {
		LastCooldownApprovalAt(context.Context, common.Address, string) (time.Time, error)
	}); ok {
		approved, evidenceErr := evidence.LastCooldownApprovalAt(ctx, address, firstTokenID(tokenID...))
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, time.Time{}, ctxErr
		}
		if evidenceErr != nil {
			return 0, time.Time{}, evidenceErr
		}
		// A service-generated claim uses the same clock as its response.
		// Preserve its precise API NextEligibleTime when a transaction
		// completed within one second; the writer still checks approval time.
		if delta := approved.Sub(last.CreatedAt); delta < -time.Second || delta > time.Second {
			cooldownAnchor = approved
		}
	}
	// Iter5650: the standalone claim-preflight contract historically samples
	// its clock only after finding a prior claim. Avoid consuming another
	// clock tick when cooldown is disabled or no prior claim exists; the
	// Wallet status path supplies its already-captured snapshot instead.
	if statusNow.IsZero() {
		statusNow = s.now()
		if err := ctx.Err(); err != nil {
			return 0, time.Time{}, err
		}
	}
	nextEligible := cooldownAnchor.Add(time.Duration(cooldownSeconds) * time.Second)
	remaining := nextEligible.Sub(statusNow)
	if remaining <= 0 {
		return 0, nextEligible, nil
	}
	return int(math.Ceil(remaining.Seconds())), nextEligible, nil
}

func (s *PersistentReadService) lastClaimForCooldown(ctx context.Context, address common.Address, tokenID string) (domain.Claim, error) {
	if tokenID != "" {
		if store, ok := s.claims.(tokenScopedClaimStore); ok {
			return store.LastClaimByAddressAndToken(ctx, address, tokenID)
		}
	}
	return s.claims.LastClaimByAddress(ctx, address)
}

func (s *PersistentReadService) verifyCaptcha(ctx context.Context, request ClaimRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.captchaVerifier == nil {
		return nil
	}
	decision, err := s.captchaVerifier.Verify(ctx, strings.TrimSpace(request.CaptchaToken), strings.TrimSpace(request.RemoteIP))
	// Iter1536: do not accept a late successful captcha decision.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	if decision.Passed {
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalCaptchaPassed, "", decision.Reason, 0)
		return nil
	}
	reason := decision.Reason
	s.recordAbuseSignal(ctx, request, domain.AbuseSignalCaptchaFailed, "", reason, 0)
	if reason != "" {
		return claimError(ErrCaptchaFailed, reason)
	}
	return claimError(ErrCaptchaFailed, "")
}

func (s *PersistentReadService) evaluateRisk(ctx context.Context, request ClaimRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.riskEngine == nil {
		return nil
	}
	decision, err := s.riskEngine.Evaluate(ctx, domain.RiskInput{
		Address:     request.Address,
		RemoteIP:    strings.TrimSpace(request.RemoteIP),
		Fingerprint: strings.TrimSpace(request.Fingerprint),
		UserAgent:   strings.TrimSpace(request.UserAgent),
		Honeypot:    strings.TrimSpace(request.Honeypot),
		RequestedAt: s.now(),
	})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	if decision.Allowed {
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalRiskAllowed, "", decision.Reason, decision.Score)
		if decision.Review {
			reason := decision.Reason
			if reason == "" {
				reason = "manual review suggested by risk engine"
			}
			s.recordAbuseSignal(ctx, request, domain.AbuseSignalManualReview, "", reason, decision.Score)
		}
		return nil
	}
	reason := decision.Reason
	if reason == "" {
		reason = "claim rejected by risk engine"
	}
	if decision.Review {
		reviewReason := reason
		if reviewReason == "" {
			reviewReason = "manual review suggested by risk engine"
		}
		s.recordAbuseSignal(ctx, request, domain.AbuseSignalManualReview, "", reviewReason, decision.Score)
	}
	s.recordAbuseSignal(ctx, request, domain.AbuseSignalRiskRejected, "", reason, decision.Score)
	return claimError(ErrClaimRejected, reason)
}

func (s *PersistentReadService) enforceBlocklist(ctx context.Context, request ClaimRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	checker, ok := s.claims.(blocklistChecker)
	if !ok {
		return nil
	}

	checks := []struct {
		keyType abuse.KeyType
		value   string
	}{
		{keyType: abuse.KeyTypeIP, value: request.RemoteIP},
		{keyType: abuse.KeyTypeAddress, value: request.Address.Hex()},
		{keyType: abuse.KeyTypeFingerprint, value: request.Fingerprint},
	}

	for _, check := range checks {
		if err := ctx.Err(); err != nil {
			return err
		}
		blocked, _, err := checker.IsBlocked(ctx, check.keyType, check.value)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return err
		}
		if blocked {
			reason := "blocked by abuse policy"
			s.recordAbuseSignal(ctx, request, domain.AbuseSignalRiskRejected, "", reason, 1)
			return claimError(ErrClaimRejected, reason)
		}
	}

	return nil
}

func (s *PersistentReadService) enforceRateLimits(ctx context.Context, request ClaimRequest, tokenID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.rateLimiter == nil {
		return nil
	}

	scope := s.tokenRateLimitScope(tokenID)
	checks := []rateLimitCheck{
		{key: rateLimitKey(scope, "ip", request.RemoteIP), limit: s.runtimeRateLimitIPPerHourFromContext(ctx), window: time.Hour, reason: "IP rate limit exceeded"},
		{key: rateLimitKey(scope, "addr", request.Address.Hex()), limit: s.runtimeRateLimitAddrPerDayFromContext(ctx), window: 24 * time.Hour, reason: "address rate limit exceeded"},
		{key: rateLimitKey(scope, "fp", request.Fingerprint), limit: s.runtimeRateLimitIPPerHourFromContext(ctx), window: time.Hour, reason: "fingerprint rate limit exceeded"},
	}

	for _, check := range checks {
		if err := s.allowRateLimit(ctx, check.key, check.limit, check.window, check.reason); err != nil {
			return err
		}
	}
	return nil
}

type rateLimitCheck struct {
	key    string
	limit  int
	window time.Duration
	reason string
}

func rateLimitKey(scope, kind, value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return ""
	}
	// Iter5674: direct service callers can supply equivalent IPv6 spellings,
	// or IPv4-mapped IPv6. Keep IP quota identity canonical across adapters;
	// preserve the historical fallback for non-IP test/legacy values.
	if kind == "ip" {
		if ip := net.ParseIP(value); ip != nil {
			value = ip.String()
		}
	}
	return scope + kind + ":" + value
}

func (s *PersistentReadService) tokenRateLimitScope(tokenID string) string {
	tokenID = strings.TrimSpace(tokenID)
	if tokenID == "" {
		return ""
	}
	return "token:" + strings.ToLower(tokenID) + ":"
}

func (s *PersistentReadService) recordAbuseSignal(ctx context.Context, request ClaimRequest, kind domain.AbuseSignalKind, claimID, reason string, score int) {
	if s.abuseSignals == nil {
		return
	}
	stageStarted6488 := time.Now()
	err := s.abuseSignals.RecordAbuseSignal(ctx, domain.AbuseSignal{
		Kind:        kind,
		Address:     request.Address,
		RemoteIP:    strings.TrimSpace(request.RemoteIP),
		Fingerprint: strings.TrimSpace(request.Fingerprint),
		UserAgent:   strings.TrimSpace(request.UserAgent),
		ClaimID:     strings.TrimSpace(claimID),
		Reason:      strings.TrimSpace(reason),
		Score:       score,
		CreatedAt:   s.now(),
	})
	// Auxiliary audit writes must not change authorization or make a committed
	// claim fail. Report their failures separately, without raw DB errors.
	observeClaimStage6488(ctx, "abuse_signal", stageStarted6488, err)
}

func (s *PersistentReadService) allowRateLimit(ctx context.Context, key string, limit int, window time.Duration, fallbackReason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if limit <= 0 || key == "" {
		return nil
	}
	decision, err := s.rateLimiter.Allow(ctx, key, limit, window)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	if decision.Allowed {
		return nil
	}
	retryAfterSeconds := int(math.Ceil(decision.RetryAfter.Seconds()))
	if retryAfterSeconds < 1 {
		retryAfterSeconds = 1
	}
	return claimRetryError(ErrRateLimited, fallbackReason, retryAfterSeconds)
}

func firstTokenID(tokenIDs ...string) string {
	if len(tokenIDs) == 0 {
		return ""
	}
	return strings.TrimSpace(tokenIDs[0])
}

func configuredStatus(mode string) domain.FaucetStatus {
	switch domain.FaucetStatus(strings.TrimSpace(mode)) {
	case domain.FaucetStatusPaused:
		return domain.FaucetStatusPaused
	case domain.FaucetStatusMaintenance:
		return domain.FaucetStatusMaintenance
	default:
		return domain.FaucetStatusActive
	}
}

func copyBigInt(v *big.Int) *big.Int {
	if v == nil {
		return big.NewInt(0)
	}
	return new(big.Int).Set(v)
}

func copyBigIntOrNil(v *big.Int) *big.Int {
	if v == nil {
		return nil
	}
	return new(big.Int).Set(v)
}

func (s *PersistentReadService) runtimePolicy(ctx context.Context) (domain.RuntimePolicy, error) {
	// Iter1532: cancellation also applies when there is no policy provider.
	if err := ctx.Err(); err != nil {
		return domain.RuntimePolicy{}, err
	}
	provider, ok := s.claims.(runtimePolicyProvider)
	if !ok || provider == nil {
		return domain.RuntimePolicy{}, nil
	}
	policy, err := provider.GetRuntimePolicy(ctx)
	if err != nil {
		return domain.RuntimePolicy{}, err
	}
	// Iter1533: a provider can return success after cancellation. Do not
	// expose a stale policy to callers making budget or rate-limit decisions.
	if err := ctx.Err(); err != nil {
		return domain.RuntimePolicy{}, err
	}
	return domain.CopyRuntimePolicy(policy), nil
}

func (s *PersistentReadService) runtimeCooldownSeconds(policy domain.RuntimePolicy) int {
	if policy.CooldownSeconds > 0 {
		return policy.CooldownSeconds
	}
	return s.cfg.CooldownSeconds
}

func (s *PersistentReadService) runtimeRateLimitIPPerHour(policy domain.RuntimePolicy) int {
	if policy.RateLimitIPPerHour > 0 {
		return policy.RateLimitIPPerHour
	}
	return s.cfg.RateLimitIPPerHour
}

func (s *PersistentReadService) runtimeRateLimitAddrPerDay(policy domain.RuntimePolicy) int {
	if policy.RateLimitAddrPerDay > 0 {
		return policy.RateLimitAddrPerDay
	}
	return s.cfg.RateLimitAddrPerDay
}

func (s *PersistentReadService) runtimeCooldownSecondsFromContext(ctx context.Context) int {
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return s.cfg.CooldownSeconds
	}
	return s.runtimeCooldownSeconds(policy)
}

func (s *PersistentReadService) runtimeRateLimitIPPerHourFromContext(ctx context.Context) int {
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return s.cfg.RateLimitIPPerHour
	}
	return s.runtimeRateLimitIPPerHour(policy)
}

func (s *PersistentReadService) runtimeRateLimitAddrPerDayFromContext(ctx context.Context) int {
	policy, err := s.runtimePolicy(ctx)
	if err != nil {
		return s.cfg.RateLimitAddrPerDay
	}
	return s.runtimeRateLimitAddrPerDay(policy)
}

func (s *PersistentReadService) enforceCampaign(ctx context.Context, request ClaimRequest, tokenID string, amountWei *big.Int) (domain.Campaign, string, error) {
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, "", err
	}
	campaignID := strings.TrimSpace(request.CampaignID)
	inviteCode := strings.TrimSpace(request.InvitationCode)
	if campaignID == "" && inviteCode == "" {
		return domain.Campaign{}, "", nil
	}
	if s.campaigns == nil {
		return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
	}
	if campaignID == "" && inviteCode != "" {
		invite, err := s.campaigns.GetInvitationCode(ctx, inviteCode)
		if err != nil || !invite.Enabled || (invite.MaxUses > 0 && invite.Uses >= invite.MaxUses) {
			return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
		}
		campaignID = invite.CampaignID
	}
	campaign, err := s.campaigns.GetCampaign(ctx, campaignID)
	if err != nil {
		return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
	}
	now := s.now().UTC()
	if !campaign.Enabled || (campaign.StartsAt != nil && now.Before(campaign.StartsAt.UTC())) || (campaign.EndsAt != nil && !now.Before(campaign.EndsAt.UTC())) {
		return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
	}
	if campaign.TokenID != "" && campaign.TokenID != tokenID {
		return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
	}
	switch campaign.Scope {
	case domain.CampaignScopePublic:
		inviteCode = ""
	case domain.CampaignScopeInvite:
		if inviteCode == "" {
			return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
		}
		invite, err := s.campaigns.GetInvitationCode(ctx, inviteCode)
		if err != nil || !invite.Enabled || invite.CampaignID != campaign.ID || (invite.MaxUses > 0 && invite.Uses >= invite.MaxUses) {
			return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
		}
	case domain.CampaignScopeAllowlist:
		allowed, err := s.campaigns.IsAddressAllowlisted(ctx, campaign.ID, request.Address)
		if err != nil {
			return domain.Campaign{}, "", err
		}
		if !allowed {
			return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
		}
		inviteCode = ""
	default:
		return domain.Campaign{}, "", claimError(ErrClaimRejected, "invalid_campaign")
	}
	if campaign.BudgetWei != nil && campaign.BudgetWei.Sign() > 0 {
		usage, err := s.campaigns.CampaignUsage(ctx, campaign.ID, dailyBudgetStatuses())
		if err != nil {
			return domain.Campaign{}, "", err
		}
		used := big.NewInt(0)
		if usage.UsedWei != nil {
			used = usage.UsedWei
		}
		amount := big.NewInt(0)
		if amountWei != nil {
			amount = amountWei
		}
		if new(big.Int).Add(used, amount).Cmp(campaign.BudgetWei) > 0 {
			return domain.Campaign{}, "", claimError(ErrDailyBudgetExceeded, "campaign_budget_exceeded")
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, "", err
	}
	return campaign, inviteCode, nil
}

// CheckWalletProof verifies a challenge and signature without consuming them.
// This is read-only preflight, never authorization: the consuming verifier
// still runs after all read-only campaign checks and before the final writer.
func (s *PersistentReadService) CheckWalletProof(ctx context.Context, address common.Address, challengeID, signature string) error {
	if ctx == nil {
		return claimError(ErrClaimRejected, "invalid_wallet_proof_context")
	}
	id, err := s.verifyClaimWalletProof(ctx, ClaimRequest{Address: address, WalletChallengeID: challengeID, WalletSignature: signature})
	if err != nil {
		return err
	}
	if id == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	return ctx.Err()
}

// VerifyWalletProof verifies and consumes a Phase 30 wallet challenge for non-claim wallet APIs.
func (s *PersistentReadService) VerifyWalletProof(ctx context.Context, address common.Address, challengeID, signature string) error {
	request := ClaimRequest{Address: address, WalletChallengeID: challengeID, WalletSignature: signature}
	verifiedID, err := s.verifyClaimWalletProof(ctx, request)
	if err != nil {
		return err
	}
	if verifiedID == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	store, ok := s.claims.(walletChallengeStore)
	if !ok {
		return errors.New("wallet challenge store unavailable")
	}
	// Iter1544: cancellation during clock evaluation must not consume proof.
	now := s.now()
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err = store.ConsumeWalletChallenge(ctx, verifiedID, address, now)
	// Iter1919: consumption may commit before the caller cancels.
	// Do not report success after cancellation or undo the consumed proof.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if errors.Is(err, ErrWalletChallengeInvalid) || errors.Is(err, domain.ErrNotFound) {
		return claimError(ErrClaimRejected, "invalid_wallet_challenge")
	}
	if err != nil {
		return &walletStoreFailure6560{stage: "challenge.consume", cause: err}
	}
	return nil
}

// SubmitTokenRegistration persists a pending wallet-authenticated token registration request.
func (s *PersistentReadService) SubmitTokenRegistration(ctx context.Context, req TokenRegistrationRequest) (_ domain.FaucetTokenRegistration, retErr error) {
	stage := "service.start"
	defer func() { retErr = domain.RegistrationStage6570(stage, retErr) }()
	trace := registrationTrace6570(ctx)
	// Iter1545: a canceled request must not start a wallet registration.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.id"
	id, err := randomID("tokreg")
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.validation"
	now := s.now().UTC()
	// Iter1546: the clock can be user-supplied in tests and cancel the request.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	reg := domain.FaucetTokenRegistration{ID: id, TokenID: strings.TrimSpace(req.TokenID), Symbol: strings.TrimSpace(req.Symbol), Name: strings.TrimSpace(req.Name), Type: req.Type, Address: req.Address, Decimals: req.Decimals, AmountWei: copyBigInt(req.AmountWei), DailyBudgetWei: copyBigIntOrNil(req.DailyBudgetWei), OwnerAddress: req.OwnerAddress, Status: domain.TokenRegistrationPending, WalletChallengeID: strings.TrimSpace(req.WalletChallengeID), RemoteIP: strings.TrimSpace(req.RemoteIP), Fingerprint: strings.TrimSpace(req.Fingerprint), CreatedAt: now, UpdatedAt: now}
	if reg.TokenID == "" || reg.Symbol == "" || reg.Type != domain.TokenTypeERC20 || reg.AmountWei == nil || reg.AmountWei.Sign() <= 0 || reg.OwnerAddress == (common.Address{}) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "invalid_token_registration")
	}
	if reg.Type == domain.TokenTypeERC20 && reg.Address == (common.Address{}) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "invalid_token_registration")
	}
	if reg.Decimals < 0 || reg.Decimals > 36 || (reg.DailyBudgetWei != nil && reg.DailyBudgetWei.Sign() < 0) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "invalid_token_registration")
	}
	// Registration requires wallet ownership proof; optional proof semantics
	// are reserved for claim requests, never token registrations.
	if strings.TrimSpace(req.WalletChallengeID) == "" || strings.TrimSpace(req.WalletSignature) == "" {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	for _, token := range s.cfg.NormalizedTokens() {
		if strings.EqualFold(token.ID, reg.TokenID) || token.Type == domain.TokenTypeERC20 && token.Address == reg.Address {
			return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "reserved_token_id")
		}
	}
	stage = "service.catalog.read"
	if tokenStore, ok := s.claims.(faucetTokenCatalogStore); ok {
		if existing, err := tokenStore.GetFaucetToken(ctx, reg.TokenID); err == nil && existing.ID != "" {
			return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "token_already_exists")
		} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenRegistration{}, err
		}
	}
	// Iter1547: a catalog adapter may return not-found after cancellation.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Reject unsupported stores before consuming a one-time wallet challenge.
	// A registration requires an atomic registration + audit writer; a standalone
	// registration writer is insufficient to guarantee durability.
	stage = "service.writer.binding"
	if _, ok := s.claims.(interface {
		CreateTokenRegistrationWithAudit(context.Context, domain.FaucetTokenRegistration, domain.AdminAuditEntry) (domain.FaucetTokenRegistration, error)
	}); !ok {
		return domain.FaucetTokenRegistration{}, errors.New("atomic token registration with audit unavailable")
	}
	// Validate ownership without consuming the challenge. Its consumption must
	// commit atomically with the registration and audit, including auto-approval.
	stage = "service.challenge.binding"
	challengeStore, ok := s.claims.(walletChallengeStore)
	if !ok {
		return domain.FaucetTokenRegistration{}, errors.New("wallet challenge store unavailable")
	}
	stage = "service.challenge.read"
	challenge, err := challengeStore.GetWalletChallenge(ctx, reg.WalletChallengeID, reg.OwnerAddress, now)
	// Iter1550: cancellation takes precedence over a late invalid-challenge result.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.FaucetTokenRegistration{}, ctxErr
	}
	if err != nil {
		if errors.Is(err, ErrWalletChallengeInvalid) || errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "invalid_wallet_challenge")
		}
		return domain.FaucetTokenRegistration{}, err
	}
	// Iter1548: never treat a late successful challenge read as authorization.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.signature"
	if err := verifyWalletSignature(reg.OwnerAddress, challenge.Message, req.WalletSignature); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Fail closed before invoking an RPC if the store cannot atomically commit
	// challenge consumption with either registration outcome.
	stage = "service.writer.binding"
	atomicRegistration, ok := s.claims.(interface {
		CreateTokenRegistrationWithChallenge(context.Context, domain.FaucetTokenRegistration, domain.AdminAuditEntry, time.Time) (domain.FaucetTokenRegistration, error)
		CreateVerifiedTokenRegistrationWithChallenge(context.Context, domain.FaucetTokenRegistration, chain.AuthorityEvidence, time.Time) (domain.FaucetTokenRegistration, error)
	})
	if !ok {
		return domain.FaucetTokenRegistration{}, errors.New("atomic wallet registration challenge writer unavailable")
	}
	stage = "service.authority.verify"
	trace.Authority = "disabled"
	var evidence *chain.AuthorityEvidence
	if s.cfg.TokenAutoApprove {
		trace.Authority = "reader_unavailable"
		reader := s.registrationAuthorityReader6571(trace)
		if reader != nil {
			// A failure is not an authorization: retain the manual review path.
			verifyCtx, cancel := context.WithTimeout(ctx, registrationAuthorityBudget6571)
			verified, verifyErr := chain.VerifyERC20Authority(verifyCtx, reader, s.cfg.ChainID, reg.Address, reg.OwnerAddress, s.cfg.MinConfirmations, s.cfg.TokenAuthorityRole)
			verifyDeadline := verifyCtx.Err()
			cancel()
			if verifyErr == nil && verifyDeadline != nil {
				verifyErr = verifyDeadline
			}
			trace.Authority = "verification_failed"
			if errors.Is(verifyErr, context.DeadlineExceeded) {
				trace.Authority = "verification_timeout"
			}
			if verifyErr == nil && ctx.Err() == nil {
				trace.Authority = "metadata_mismatch"
				if verified.Name == reg.Name && verified.Symbol == reg.Symbol && int(verified.Decimals) == reg.Decimals {
					trace.Authority = "verified"
					evidence = &verified
				}
			}
		}
	}
	// Iter1549: cancellation after RPC or during the final clock must not
	// dispatch an atomic registration writer. A writer still owns transaction
	// atomicity if cancellation races with the database COMMIT.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.writer.clock"
	writeNow := s.now()
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	var created domain.FaucetTokenRegistration
	if evidence != nil {
		stage = "service.writer.verified"
		created, err = atomicRegistration.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, *evidence, writeNow)
	} else {
		stage = "service.writer.manual"
		created, err = atomicRegistration.CreateTokenRegistrationWithChallenge(ctx, reg, domain.AdminAuditEntry{
			Action: "token_registration_submit", Actor: req.OwnerAddress.Hex(),
			Target: reg.ID, Detail: reg.TokenID, CreatedAt: now.Format(time.RFC3339),
		}, writeNow)
	}
	trace.Persisted = err == nil
	// Iter1920: transaction ownership belongs to the store; cancellation
	// after commit must not be misreported as successful registration.
	if ctxErr := ctx.Err(); ctxErr != nil {
		stage = "service.writer.canceled"
		if trace.Persisted {
			stage = "service.response.after_commit"
		}
		// Keep the original persistence stage if the adapter already failed.
		if err != nil {
			var failure *domain.RegistrationFailure6570
			if errors.As(err, &failure) {
				stage = failure.Stage
			}
		}
		return domain.FaucetTokenRegistration{}, ctxErr
	}
	if errors.Is(err, domain.ErrTokenRegistrationExists6570) {
		return domain.FaucetTokenRegistration{}, claimError(ErrClaimRejected, "token_already_exists")
	}
	return created, err
}

// WalletChallengeAtomicStore5801 exposes only the identity of the challenge
// persistence adapter for pairing it with a transactional campaign writer.
// This grants no permission to consume a challenge or mutate a campaign.
func (s *PersistentReadService) WalletChallengeAtomicStore5801() any {
	if s == nil {
		return nil
	}
	return s.claims
}
