package admin

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// adminContextPreflight4684 rejects nil and canceled requests consistently.
func adminContextPreflight4684(ctx context.Context) error {
	if ctx == nil {
		return errors.New("admin: nil context")
	}
	return ctx.Err()
}

// --- Role ---------------------------------------------------------------

// Role represents an admin permission level.
// For MVP a single bearer token grants the admin role.
// Multi-role enforcement is reserved for a later step.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
)

// --- AuditLog -----------------------------------------------------------

// AuditEntry records one admin action.
type AuditEntry struct {
	Action    string `json:"action"`
	Actor     string `json:"actor"`
	Target    string `json:"target"`
	Detail    string `json:"detail,omitempty"`
	CreatedAt string `json:"created_at"`
}

// AuditLog is a thread-safe in-memory ring buffer of AuditEntry values.
type AuditLog struct {
	mu      sync.Mutex
	entries []AuditEntry
	maxSize int
}

// NewAuditLog creates an AuditLog retaining up to maxSize entries.
// maxSize is clamped to 1 if non-positive.
func NewAuditLog(maxSize int) *AuditLog {
	if maxSize <= 0 {
		maxSize = 500
	}
	return &AuditLog{maxSize: maxSize}
}

// Append records a new entry, evicting the oldest when at capacity.
func (al *AuditLog) Append(e AuditEntry) {
	al.mu.Lock()
	defer al.mu.Unlock()
	al.entries = append(al.entries, e)
	if len(al.entries) > al.maxSize {
		al.entries = al.entries[len(al.entries)-al.maxSize:]
	}
}

// Recent returns up to n recent entries in chronological order.
func (al *AuditLog) Recent(n int) []AuditEntry {
	al.mu.Lock()
	defer al.mu.Unlock()
	if n <= 0 || len(al.entries) == 0 {
		return nil
	}
	start := len(al.entries) - n
	if start < 0 {
		start = 0
	}
	out := make([]AuditEntry, len(al.entries)-start)
	copy(out, al.entries[start:])
	return out
}

// --- Response types -----------------------------------------------------

// DashboardResponse summarises the faucet admin dashboard.
type DashboardResponse struct {
	Mode          string         `json:"mode"`
	ClaimCounts   map[string]int `json:"claim_counts"`
	BlocklistSize int            `json:"blocklist_size"`
	UpdatedAt     string         `json:"updated_at"`
}

// QueueItemResponse is a compact, admin-safe queue row.
type QueueItemResponse struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	TokenID       string `json:"token_id,omitempty"`
	TokenSymbol   string `json:"token_symbol,omitempty"`
	RetryCount    int    `json:"retry_count"`
	NextAttemptAt string `json:"next_attempt_at,omitempty"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// QueueResponse summarises operational queue visibility for the admin plane.
type QueueResponse struct {
	Counts    map[string]int      `json:"counts"`
	Ready     int                 `json:"ready"`
	Delayed   int                 `json:"delayed"`
	InFlight  int                 `json:"in_flight"`
	PendingTx int                 `json:"pending_tx"`
	Terminal  int                 `json:"terminal"`
	Items     []QueueItemResponse `json:"items"`
	UpdatedAt string              `json:"updated_at"`
}

// RuntimePolicyResponse is the admin-safe view of mutable runtime policy.
type RuntimePolicyResponse struct {
	CooldownSeconds     int               `json:"cooldown_seconds"`
	RateLimitIPPerHour  int               `json:"rate_limit_ip_per_hour"`
	RateLimitAddrPerDay int               `json:"rate_limit_addr_per_day"`
	DailyBudgetWei      string            `json:"daily_budget_wei,omitempty"`
	TokenDailyBudgetWei map[string]string `json:"token_daily_budget_wei,omitempty"`
	Source              string            `json:"source"`
}

// SetRuntimePolicyRequest is the body for PUT /api/v1/admin/policy.
type SetRuntimePolicyRequest struct {
	CooldownSeconds     int               `json:"cooldown_seconds"`
	RateLimitIPPerHour  int               `json:"rate_limit_ip_per_hour"`
	RateLimitAddrPerDay int               `json:"rate_limit_addr_per_day"`
	DailyBudgetWei      string            `json:"daily_budget_wei"`
	TokenDailyBudgetWei map[string]string `json:"token_daily_budget_wei"`
}

// QueueControlRequest is the body for POST /api/v1/admin/queue/{retry,cancel}.
type QueueControlRequest struct {
	ID string `json:"id"`
}

// BlocklistAddRequest is the body for POST /api/v1/admin/blocklist.
type BlocklistAddRequest struct {
	KeyType string `json:"key_type"`
	Value   string `json:"value"`
	Reason  string `json:"reason"`
}

// SetModeRequest is the body for POST /api/v1/admin/faucet/mode.
type SetModeRequest struct {
	Mode string `json:"mode"`
}

// CampaignRequest is the admin body for creating campaigns.
type CampaignRequest struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	TokenID           string `json:"token_id"`
	Scope             string `json:"scope"`
	BudgetWei         string `json:"budget_wei"`
	Enabled           bool   `json:"enabled"`
	StartsAt          string `json:"starts_at"`
	EndsAt            string `json:"ends_at"`
	OwnerAddress      string `json:"owner_address"`
	ExpectedUpdatedAt string `json:"expected_updated_at,omitempty"`
	RequestKey        string `json:"request_key,omitempty"`
}

// InvitationCodeRequest is the admin body for creating invitation codes.
type InvitationCodeRequest struct {
	Code       string `json:"code"`
	CampaignID string `json:"campaign_id"`
	MaxUses    int    `json:"max_uses"`
	Enabled    bool   `json:"enabled"`
}

// AllowlistAddRequest is the admin body for adding one campaign allowlist address.
type AllowlistAddRequest struct {
	CampaignID string `json:"campaign_id"`
	Address    string `json:"address"`
	Note       string `json:"note"`
}

// --- Sentinel errors ----------------------------------------------------

var (
	ErrNotFound             = errors.New("admin: not found")
	ErrNotRetryable         = errors.New("admin: claim is not in a retryable state")
	ErrNotCancellable       = errors.New("admin: claim cannot be cancelled in its current state")
	ErrInvalidMode          = errors.New("admin: invalid faucet mode")
	ErrInvalidRuntimePolicy = errors.New("admin: invalid runtime policy")
	ErrInvalidCampaign      = errors.New("admin: invalid campaign")
	ErrAtomicAuditRequired  = errors.New("admin: persistent mutation requires atomic audit capability")
)

// --- AdminService interface ---------------------------------------------

// AdminService provides admin-plane operations on the faucet.
// InMemoryAdminService remains available for tests and standalone use.
// The production wiring uses SQLiteReadAdminService, which reads and mutates
// the Phase 20 durable admin surfaces through SQLite where the backing store
// implements the corresponding read/control/audit/blocklist interfaces.
type AdminService interface {
	Dashboard(ctx context.Context) (DashboardResponse, error)
	Queue(ctx context.Context, limit int) (QueueResponse, error)
	ListClaims(ctx context.Context, limit, offset int) ([]domain.Claim, error)
	GetClaim(ctx context.Context, id string) (domain.Claim, bool, error)
	// SetMode changes the operational mode ("active", "paused", "maintenance").
	SetMode(ctx context.Context, mode, actor string) error
	// RetryClaim moves a failed or rejected claim back to queued.
	RetryClaim(ctx context.Context, id, actor string) error
	// CancelClaim rejects a claim that has not yet been sent.
	CancelClaim(ctx context.Context, id, actor string) error
	BlocklistList(ctx context.Context) ([]abuse.BlocklistEntry, error)
	BlocklistAdd(ctx context.Context, kt abuse.KeyType, value, reason, actor string) error
	BlocklistRemove(ctx context.Context, kt abuse.KeyType, value, actor string) error
	RuntimePolicy(ctx context.Context) (RuntimePolicyResponse, error)
	SetRuntimePolicy(ctx context.Context, req SetRuntimePolicyRequest, actor string) (RuntimePolicyResponse, error)
	ClearRuntimePolicy(ctx context.Context, actor string) error
	CreateCampaign(ctx context.Context, req CampaignRequest, actor string) (domain.Campaign, error)
	UpdateCampaign(ctx context.Context, id string, req CampaignRequest, actor string) (domain.Campaign, error)
	ListCampaigns(ctx context.Context, limit, offset int) ([]domain.Campaign, error)
	DisableCampaign(ctx context.Context, id, actor string) error
	CreateInvitationCode(ctx context.Context, req InvitationCodeRequest, actor string) (domain.InvitationCode, error)
	AddAllowlistEntry(ctx context.Context, req AllowlistAddRequest, actor string) error
	RecentAuditLog(ctx context.Context, limit int) ([]AuditEntry, error)
}

// ReadStore provides persisted admin read-model access without requiring the
// broader durable admin control plane.
type ReadStore interface {
	GetClaim(ctx context.Context, id string) (domain.Claim, error)
	ListAdminClaims(ctx context.Context, limit, offset int) ([]domain.Claim, error)
	AdminClaimCounts(ctx context.Context) (map[string]int, error)
	AdminQueueCounts(ctx context.Context, now time.Time) (map[string]int, int, int, int, int, int, error)
	ListAdminQueueClaims(ctx context.Context, limit int) ([]domain.Claim, error)
}

// ControlStore provides persisted admin control transitions for claim retry
// and cancel operations.
type ControlStore interface {
	AdminRetryClaim(ctx context.Context, id string) (bool, error)
	AdminCancelClaim(ctx context.Context, id, reason string) (bool, error)
}

// AuditStore provides durable admin audit persistence for the admin plane.
type AuditStore interface {
	AppendAdminAudit(ctx context.Context, entry domain.AdminAuditEntry) error
	ListAdminAudit(ctx context.Context, limit int) ([]domain.AdminAuditEntry, error)
}

// RuntimePolicyStore provides durable runtime policy operations.
type CampaignStore interface {
	domain.CampaignStore
}

// campaignUpdateStore exposes durable campaign replacement for admin updates.
type campaignUpdateStore interface {
	UpdateCampaign(ctx context.Context, campaign domain.Campaign) (domain.Campaign, error)
}

// campaignRollbackStore exposes best-effort rollback primitives for campaign
// admin writes when durable audit persistence fails after a mutation.
type campaignRollbackStore interface {
	DeleteCampaign(ctx context.Context, id string) error
	SetCampaignEnabled(ctx context.Context, id string, enabled bool) error
	DeleteInvitationCode(ctx context.Context, code string) error
	RemoveCampaignAllowlistEntry(ctx context.Context, campaignID string, address common.Address) error
}

type RuntimePolicyStore interface {
	GetRuntimePolicy(ctx context.Context) (domain.RuntimePolicy, error)
	SetRuntimePolicy(ctx context.Context, policy domain.RuntimePolicy) error
	ClearRuntimePolicy(ctx context.Context) error
}

// BlocklistStore provides durable admin blocklist operations.
type BlocklistStore interface {
	ListAdminBlocklist(ctx context.Context) ([]abuse.BlocklistEntry, error)
	AdminBlocklistAdd(ctx context.Context, keyType abuse.KeyType, value, reason string) error
	AdminBlocklistRemove(ctx context.Context, keyType abuse.KeyType, value string) error
}

// ValidMode reports whether mode is a supported faucet operational mode.
func ValidMode(mode string) bool {
	switch mode {
	case "active", "paused", "maintenance":
		return true
	default:
		return false
	}
}

// --- InMemoryAdminService -----------------------------------------------

// ModeController applies operational faucet mode changes to the live runtime.
type ModeController interface {
	SetFaucetMode(mode string)
}

// InMemoryAdminService is a standalone in-memory implementation of AdminService.
type InMemoryAdminService struct {
	mu                 sync.RWMutex
	mode               string
	claims             map[string]domain.Claim
	blocklist          *abuse.Blocklist
	auditLog           *AuditLog
	modeCtl            ModeController
	runtimePolicy      domain.RuntimePolicy
	campaigns          map[string]domain.Campaign
	invitations        map[string]domain.InvitationCode
	allowlist          map[string]map[string]domain.CampaignAllowlistEntry
	dynamicTokens      map[string]domain.FaucetTokenCatalogEntry
	tokenRegistrations map[string]domain.FaucetTokenRegistration
	reservedTokenIDs   map[string]struct{}
	now                func() time.Time
}

// SQLiteReadAdminService uses SQLite-backed admin read/control/audit/blocklist
// interfaces when available, while retaining an in-memory fallback for tests
// and configurations that only provide a partial admin store.
type SQLiteReadAdminService struct {
	// Protect the operator policy as one coherent snapshot across concurrent requests.
	authorityMu            sync.RWMutex
	reservedMu             sync.RWMutex
	authorityReader        chain.AuthorityReader
	authorityChainID       int64
	authorityConfirmations uint64
	authorityRole          common.Hash
	reads                  ReadStore
	fallback               *InMemoryAdminService
	reservedTokenIDs       map[string]struct{}
	now                    func() time.Time
}

// NewInMemoryAdminService creates an in-memory admin service in "active" mode.
func NewInMemoryAdminService() *InMemoryAdminService {
	return &InMemoryAdminService{
		mode:               "active",
		claims:             make(map[string]domain.Claim),
		blocklist:          abuse.NewBlocklist(),
		auditLog:           NewAuditLog(500),
		campaigns:          make(map[string]domain.Campaign),
		invitations:        make(map[string]domain.InvitationCode),
		allowlist:          make(map[string]map[string]domain.CampaignAllowlistEntry),
		dynamicTokens:      make(map[string]domain.FaucetTokenCatalogEntry),
		tokenRegistrations: make(map[string]domain.FaucetTokenRegistration),
		reservedTokenIDs:   make(map[string]struct{}),
		now:                time.Now,
	}
}

// NewSQLiteReadAdminService creates a hybrid admin service whose Phase 20
// read/control/audit/blocklist surfaces reflect persisted SQLite state whenever
// the provided store implements those capabilities.
func NewSQLiteReadAdminService(reads ReadStore) *SQLiteReadAdminService {
	return &SQLiteReadAdminService{
		reads:            reads,
		fallback:         NewInMemoryAdminService(),
		reservedTokenIDs: make(map[string]struct{}),
		now:              time.Now,
	}
}

// AuthorityActivationService is intentionally separate from the legacy admin
// interface: only persisted stores with trusted RPC configuration can activate.
type AuthorityActivationService interface {
	EnableVerifiedToken(context.Context, string, string) error
	EnableVerifiedCampaign(context.Context, string, string) error
}

type authorityActivationStore interface {
	RevalidateAndEnableToken(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error
	RevalidateAndEnableCampaign(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error
}

// ConfigureAuthorityActivation installs operator-controlled authority policy.
// A nil RPC leaves activation disabled (fail closed). The exclusive lock also
// waits for in-flight verified activations to finish, so a policy revocation
// cannot overtake an activation that started under the previous policy.
func (s *SQLiteReadAdminService) ConfigureAuthorityActivation(reader chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash) {
	s.authorityMu.Lock()
	defer s.authorityMu.Unlock()
	s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole = reader, chainID, confirmations, role
}

func (s *SQLiteReadAdminService) authoritySnapshot() (chain.AuthorityReader, int64, uint64, common.Hash) {
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	return s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
}

func (s *SQLiteReadAdminService) EnableVerifiedToken(ctx context.Context, id, actor string) error {
	// Iter4783: token authority activation must carry an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4685: reject canceled authority requests before locking or RPC.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Hold the policy read lock through the durable commit. Merely copying a
	// snapshot permits a concurrent policy revocation before activation.
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	reader, chainID, confirmations, role := s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
	// Pin the reserved-ID policy until activation commits, just as the
	// authority policy is pinned. A runtime refresh cannot introduce a
	// collision after the initial check but before the durable grant.
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
	_, reserved := s.reservedTokenIDs[strings.TrimSpace(id)]
	if reader == nil || chainID <= 0 || confirmations == 0 || reserved {
		return errors.New("verified token activation unavailable")
	}
	store, ok := s.reads.(authorityActivationStore)
	if !ok {
		return errors.New("durable authority activation unavailable")
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return store.RevalidateAndEnableToken(verifyCtx, id, actor, reader, chainID, confirmations, role)
}

func (s *SQLiteReadAdminService) EnableVerifiedCampaign(ctx context.Context, id, actor string) error {
	// Iter4739: reject unattributable authority changes before state or RPC access.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4685: reject canceled authority requests before locking or RPC.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Serialize policy replacement with the full verification and commit.
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	reader, chainID, confirmations, role := s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
	if reader == nil || chainID <= 0 || confirmations == 0 {
		return errors.New("verified campaign activation unavailable")
	}
	// Pin the reserved-ID policy BEFORE reading the campaign. A concurrent
	// refresh must not interleave with lookup, verification or commit.
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
	// A campaign may refer to a dynamic catalog row whose ID collides with an
	// immutable, config-backed token. Reject that ambiguity before touching RPC
	// or persistent state, just as verified token activation already does.
	campaigns, ok := s.reads.(interface {
		GetCampaign(context.Context, string) (domain.Campaign, error)
	})
	if !ok {
		return errors.New("durable campaign lookup unavailable")
	}
	campaign, err := campaigns.GetCampaign(ctx, id)
	if err != nil {
		return err
	}
	if _, reserved := s.reservedTokenIDs[strings.TrimSpace(campaign.TokenID)]; reserved {
		return errors.New("verified campaign activation unavailable for reserved token")
	}
	store, ok := s.reads.(authorityActivationStore)
	if !ok {
		return errors.New("durable authority activation unavailable")
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return store.RevalidateAndEnableCampaign(verifyCtx, id, actor, reader, chainID, confirmations, role)
}

// EnableVerifiedTokenKey4363 pins both policies through the RPC check and
// durable receipt commit; it refuses adapters without persistent key support.
func (s *SQLiteReadAdminService) EnableVerifiedTokenKey4331(ctx context.Context, id, actor, key string) error {
	// Iter4783: token authority activation must carry an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4685: reject canceled authority requests before locking or RPC.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
	if _, reserved := s.reservedTokenIDs[strings.TrimSpace(id)]; reserved {
		return errors.New("reserved token")
	}
	reader, chainID, confirmations, role := s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
	if reader == nil || chainID <= 0 || confirmations == 0 {
		return errors.New("verified token activation unavailable")
	}
	store, ok := s.reads.(interface {
		RevalidateAndEnableTokenKey4330(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return store.RevalidateAndEnableTokenKey4330(verifyCtx, id, actor, reader, chainID, confirmations, role, key)
}

// EnableVerifiedCampaignKey4331 preserves campaign and reserved-token policy
// across the entire keyed activation transaction.
func (s *SQLiteReadAdminService) EnableVerifiedCampaignKey4331(ctx context.Context, id, actor, key string) error {
	// Iter4739: reject unattributable authority changes before state or RPC access.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4685: reject canceled authority requests before locking or RPC.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
	reader, chainID, confirmations, role := s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
	if reader == nil || chainID <= 0 || confirmations == 0 {
		return errors.New("verified campaign activation unavailable")
	}
	campaigns, ok := s.reads.(interface {
		GetCampaign(context.Context, string) (domain.Campaign, error)
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	campaign, err := campaigns.GetCampaign(ctx, id)
	if err != nil {
		return err
	}
	if _, reserved := s.reservedTokenIDs[strings.TrimSpace(campaign.TokenID)]; reserved {
		return errors.New("reserved token")
	}
	store, ok := s.reads.(interface {
		RevalidateAndEnableCampaignKey4330(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return store.RevalidateAndEnableCampaignKey4330(verifyCtx, id, actor, reader, chainID, confirmations, role, key)
}

// SetReservedTokenIDs prevents runtime-managed records from shadowing immutable
// config-backed tokens. Config tokens remain authoritative for claims and public
// discovery, so a dynamic row with the same id must not grant owner permissions
// or be created through admin/review paths.
func (s *InMemoryAdminService) SetReservedTokenIDs(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reservedTokenIDs = tokenIDSet(ids)
}

// SetReservedTokenIDs prevents SQLite-backed dynamic tokens from shadowing
// immutable config-backed tokens and keeps the in-memory fallback aligned.
func (s *SQLiteReadAdminService) SetReservedTokenIDs(ids []string) {
	idsCopy := append([]string(nil), ids...)
	s.reservedMu.Lock()
	s.reservedTokenIDs = tokenIDSet(idsCopy)
	// Publish the matching fallback policy before releasing the lock, so
	// activation cannot observe a partially applied configuration.
	s.fallback.SetReservedTokenIDs(idsCopy)
	s.reservedMu.Unlock()
}

func tokenIDSet(ids []string) map[string]struct{} {
	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			out[id] = struct{}{}
		}
	}
	return out
}

func (s *InMemoryAdminService) isReservedTokenIDLocked(id string) bool {
	_, ok := s.reservedTokenIDs[strings.TrimSpace(id)]
	return ok
}

func (s *SQLiteReadAdminService) isReservedTokenID(id string) bool {
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
	_, ok := s.reservedTokenIDs[strings.TrimSpace(id)]
	return ok
}

// withClock replaces the time source. Useful for testing.
func (s *InMemoryAdminService) withClock(now func() time.Time) *InMemoryAdminService {
	s.now = now
	return s
}

// withClock replaces the time source. Useful for testing.
func (s *SQLiteReadAdminService) withClock(now func() time.Time) *SQLiteReadAdminService {
	s.now = now
	s.fallback.withClock(now)
	return s
}

// SetModeController connects admin mode changes to the live faucet runtime.
func (s *InMemoryAdminService) SetModeController(controller ModeController) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.modeCtl = controller
}

// SetModeController connects admin mode changes to the live faucet runtime.
func (s *SQLiteReadAdminService) SetModeController(controller ModeController) {
	s.fallback.SetModeController(controller)
}

// RestoreAuditedMode reconciles the runtime with the latest durable mode
// transition after process restart. Invalid persisted values fail closed.
func (s *SQLiteReadAdminService) RestoreAuditedMode(ctx context.Context) error {
	if ctx == nil {
		return errors.New("restore audited mode: nil context")
	}
	s.fallback.mu.Lock()
	defer s.fallback.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	reader, ok := s.reads.(interface {
		LatestAuditedFaucetMode(context.Context) (string, bool, error)
	})
	if !ok {
		// A durable audit without a recovery reader cannot safely reconstruct
		// the runtime state after a crash. Refuse an unverifiable startup.
		if _, durable := s.reads.(AuditStore); durable {
			return ErrAtomicAuditRequired
		}
		return nil
	}
	mode, found, err := reader.LatestAuditedFaucetMode(ctx)
	if err != nil {
		return err
	}
	// Iter4038: a reader may cancel the request while returning no historical
	// mode. Never report a successful recovery from a cancelled snapshot.
	if err := ctx.Err(); err != nil {
		return err
	}
	if !found {
		return nil
	}
	if !ValidMode(mode) {
		return fmt.Errorf("restore audited mode: invalid persisted mode %q", mode)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.fallback.mode = mode
	if s.fallback.modeCtl != nil {
		s.fallback.modeCtl.SetFaucetMode(mode)
	}
	return nil
}

// SyncAuditedMode explicitly reconciles an already-running instance with the
// latest persisted mode. Callers must arrange periodic/event-driven invocation;
// this method alone does not provide automatic cross-process synchronization.
func (s *SQLiteReadAdminService) SyncAuditedMode(ctx context.Context) error {
	return s.RestoreAuditedMode(ctx)
}

// AddClaim inserts a claim into the in-memory store.  Used in tests and
// to seed the service with existing claim data.
func (s *InMemoryAdminService) AddClaim(c domain.Claim) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claims[c.ID] = copyAdminClaim5573(c)
}

func (s *InMemoryAdminService) Dashboard(ctx context.Context) (DashboardResponse, error) {
	// Iter2363: mirror the SQLite read boundary before returning a snapshot.
	if ctx == nil {
		return DashboardResponse{}, errors.New("dashboard: nil context")
	}
	if err := ctx.Err(); err != nil {
		return DashboardResponse{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := make(map[string]int)
	for _, c := range s.claims {
		counts[string(c.Status)]++
	}
	updatedAt := s.now().UTC().Format(time.RFC3339)
	if err := ctx.Err(); err != nil {
		return DashboardResponse{}, err
	}
	return DashboardResponse{
		Mode:          s.mode,
		ClaimCounts:   counts,
		BlocklistSize: len(s.blocklist.Entries()),
		UpdatedAt:     updatedAt,
	}, nil
}

func (s *InMemoryAdminService) Queue(ctx context.Context, limit int) (QueueResponse, error) {
	// Iter2364: never return a successful queue snapshot after cancellation.
	if ctx == nil {
		return QueueResponse{}, errors.New("queue: nil context")
	}
	if err := ctx.Err(); err != nil {
		return QueueResponse{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 {
		limit = 50
	}
	now := s.now().UTC()
	claims := make([]domain.Claim, 0, len(s.claims))
	for _, c := range s.claims {
		claims = append(claims, c)
	}
	sort.SliceStable(claims, func(i, j int) bool {
		if claims[i].UpdatedAt.Equal(claims[j].UpdatedAt) {
			return claims[i].ID < claims[j].ID
		}
		return claims[i].UpdatedAt.After(claims[j].UpdatedAt)
	})

	resp := QueueResponse{
		Counts:    make(map[string]int),
		UpdatedAt: now.Format(time.RFC3339),
	}
	for _, c := range claims {
		resp.Counts[string(c.Status)]++
		switch c.Status {
		case domain.ClaimStatusQueued:
			if c.NextAttemptAt != nil && c.NextAttemptAt.After(now) {
				resp.Delayed++
			} else {
				resp.Ready++
			}
		case domain.ClaimStatusSending:
			resp.InFlight++
		case domain.ClaimStatusSent:
			resp.PendingTx++
		case domain.ClaimStatusConfirmed, domain.ClaimStatusFailed, domain.ClaimStatusRejected:
			resp.Terminal++
		}
	}

	for _, c := range claims {
		if len(resp.Items) >= limit {
			break
		}
		if c.Status != domain.ClaimStatusQueued && c.Status != domain.ClaimStatusSending && c.Status != domain.ClaimStatusSent && c.Status != domain.ClaimStatusFailed {
			continue
		}
		resp.Items = append(resp.Items, queueItemResponse(c))
	}
	// Iter2369: a request canceled while building the in-memory snapshot
	// must not return a success that the persistent reader would reject.
	if err := ctx.Err(); err != nil {
		return QueueResponse{}, err
	}
	return resp, nil
}

func queueItemResponse(c domain.Claim) QueueItemResponse {
	item := QueueItemResponse{
		ID:          c.ID,
		Status:      string(c.Status),
		TokenID:     c.TokenID,
		TokenSymbol: c.TokenSymbol,
		RetryCount:  c.RetryCount,
		CreatedAt:   c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   c.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if c.NextAttemptAt != nil {
		item.NextAttemptAt = c.NextAttemptAt.UTC().Format(time.RFC3339)
	}
	return item
}

func (s *InMemoryAdminService) ListClaims(ctx context.Context, limit, offset int) ([]domain.Claim, error) {
	// Iter2356: mirror the SQLite reader's cancellation and deterministic
	// descending creation-time/ID order; map iteration is not a stable page.
	if ctx == nil {
		return nil, errors.New("claim listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]domain.Claim, 0, len(s.claims))
	for _, c := range s.claims {
		all = append(all, copyAdminClaim5573(c))
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].ID > all[j].ID
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	if offset < 0 {
		offset = 0
	}
	if offset >= len(all) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	end := len(all)
	if limit < len(all)-offset {
		end = offset + limit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return all[offset:end], nil
}

func (s *InMemoryAdminService) GetClaim(ctx context.Context, id string) (domain.Claim, bool, error) {
	// Iter2357: a canceled read must not report a successful lookup.
	if ctx == nil {
		return domain.Claim{}, false, errors.New("claim lookup requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.claims[id]
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, false, err
	}
	return copyAdminClaim5573(c), ok, nil
}

func (s *InMemoryAdminService) SetMode(ctx context.Context, mode, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	mode = strings.TrimSpace(mode)
	if !ValidMode(mode) {
		return ErrInvalidMode
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return errors.New("SetMode: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mode = mode
	if s.modeCtl != nil {
		s.modeCtl.SetFaucetMode(mode)
	}
	s.auditLog.Append(AuditEntry{
		Action:    "set_mode",
		Actor:     actor,
		Target:    "faucet",
		Detail:    mode,
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
	return nil
}

func (s *InMemoryAdminService) RetryClaim(ctx context.Context, id, actor string) error {
	// Iter4780: operator claim transitions must have an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter2379: rejected/cancelled administrative writes must never mutate state
	// or emit audit entries when their request context is invalid.
	if ctx == nil {
		return errors.New("retry claim: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.claims[id]
	if !ok {
		return ErrNotFound
	}
	if c.Status != domain.ClaimStatusFailed &&
		(c.Status != domain.ClaimStatusRejected || strings.TrimSpace(c.Reason) == "cancelled by admin") {
		// Iter2380: match SQLite's durable cancellation marker. A cancelled
		// claim cannot be resurrected by an administrative retry.
		return ErrNotRetryable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.Status = domain.ClaimStatusQueued
	c.Reason = ""
	// Iter2381: SQLite clears next_attempt_at on explicit administrative retry.
	c.NextAttemptAt = nil
	c.UpdatedAt = s.now().UTC()
	s.claims[id] = c
	s.auditLog.Append(AuditEntry{
		Action:    "retry_claim",
		Actor:     actor,
		Target:    id,
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
	return nil
}

func (s *InMemoryAdminService) CancelClaim(ctx context.Context, id, actor string) error {
	// Iter4780: operator claim transitions must have an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter2382: do not apply cancellation or audit when context has expired.
	if ctx == nil {
		return errors.New("cancel claim: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.claims[id]
	if !ok {
		return ErrNotFound
	}
	// Iter2383: mirror the SQLite UPDATE eligibility set, not just its
	// three in-flight/terminal exclusions. Rejected claims are not cancellable.
	if c.Status != domain.ClaimStatusReceived &&
		c.Status != domain.ClaimStatusValidated &&
		c.Status != domain.ClaimStatusQueued &&
		c.Status != domain.ClaimStatusFailed &&
		c.Status != domain.ClaimStatusPaused {
		return ErrNotCancellable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.Status = domain.ClaimStatusRejected
	c.Reason = "cancelled by admin"
	// Iter2384: the durable cancellation clears any deferred retry schedule.
	c.NextAttemptAt = nil
	c.UpdatedAt = s.now().UTC()
	s.claims[id] = c
	s.auditLog.Append(AuditEntry{
		Action:    "cancel_claim",
		Actor:     actor,
		Target:    id,
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
	return nil
}

func (s *InMemoryAdminService) BlocklistList(ctx context.Context) ([]abuse.BlocklistEntry, error) {
	if ctx == nil {
		return nil, errors.New("blocklist listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries := s.blocklist.Entries()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (s *InMemoryAdminService) BlocklistAdd(ctx context.Context, kt abuse.KeyType, value, reason, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	if ctx == nil {
		return errors.New("BlocklistAdd: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.blocklist.Block(kt, value, reason)
	s.auditLog.Append(AuditEntry{
		Action:    "blocklist_add",
		Actor:     actor,
		Target:    "blocklist",
		Detail:    string(kt),
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
	return nil
}

func (s *InMemoryAdminService) BlocklistRemove(ctx context.Context, kt abuse.KeyType, value, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	if ctx == nil {
		return errors.New("BlocklistRemove: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.blocklist.Unblock(kt, value)
	s.auditLog.Append(AuditEntry{
		Action:    "blocklist_remove",
		Actor:     actor,
		Target:    "blocklist",
		Detail:    string(kt),
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
	return nil
}

func (s *InMemoryAdminService) RecentAuditLog(ctx context.Context, limit int) ([]AuditEntry, error) {
	// Iter2375: service-level audit defaults match the persisted SQLite reader.
	// Keep AuditLog.Recent(<=0) unchanged for direct ring callers.
	if limit <= 0 {
		limit = 100
	}
	// Iter2365: audit reads share the SQLite cancellation contract.
	if ctx == nil {
		return nil, errors.New("recent audit: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entries := s.auditLog.Recent(limit)
	// Iter2371: cancellation may arrive after the initial check while
	// the audit ring snapshot is being copied. Never return partial evidence.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (s *SQLiteReadAdminService) Dashboard(ctx context.Context) (DashboardResponse, error) {
	base, err := s.fallback.Dashboard(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}
	if s.reads == nil {
		return base, nil
	}
	counts, err := s.reads.AdminClaimCounts(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}
	base.ClaimCounts = counts
	if blocklist, ok := s.reads.(BlocklistStore); ok {
		entries, err := blocklist.ListAdminBlocklist(ctx)
		if err != nil {
			return DashboardResponse{}, err
		}
		base.BlocklistSize = len(entries)
	}
	base.UpdatedAt = s.now().UTC().Format(time.RFC3339)
	// Iter2387: the clock and persisted reads may cancel the request after
	// fallback validation. Never expose a successful partial snapshot.
	if err := ctx.Err(); err != nil {
		return DashboardResponse{}, err
	}
	return base, nil
}

func (s *SQLiteReadAdminService) Queue(ctx context.Context, limit int) (QueueResponse, error) {
	if s.reads == nil {
		return s.fallback.Queue(ctx, limit)
	}
	now := s.now().UTC()
	counts, ready, delayed, inFlight, pendingTx, terminal, err := s.reads.AdminQueueCounts(ctx, now)
	if err != nil {
		return QueueResponse{}, err
	}
	items, err := s.reads.ListAdminQueueClaims(ctx, limit)
	if err != nil {
		return QueueResponse{}, err
	}
	resp := QueueResponse{
		Counts:    counts,
		Ready:     ready,
		Delayed:   delayed,
		InFlight:  inFlight,
		PendingTx: pendingTx,
		Terminal:  terminal,
		UpdatedAt: now.Format(time.RFC3339),
	}
	for _, claim := range items {
		resp.Items = append(resp.Items, queueItemResponse(claim))
	}
	// Iter2388: a cancellation between the count and item queries, or
	// during result assembly, must not return a successful snapshot.
	if err := ctx.Err(); err != nil {
		return QueueResponse{}, err
	}
	return resp, nil
}

func (s *SQLiteReadAdminService) ListClaims(ctx context.Context, limit, offset int) ([]domain.Claim, error) {
	// Iter4974: context preflight precedes capability/fallback selection.
	if err := adminContextPreflight4684(ctx); err != nil {
		return nil, err
	}

	if s.reads == nil {
		return s.fallback.ListClaims(ctx, limit, offset)
	}
	if ctx == nil {
		return nil, errors.New("list claims: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	claims, err := s.reads.ListAdminClaims(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}

func (s *SQLiteReadAdminService) GetClaim(ctx context.Context, id string) (domain.Claim, bool, error) {
	// Iter4974: context preflight precedes capability/fallback selection.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Claim{}, false, err
	}

	if s.reads == nil {
		return s.fallback.GetClaim(ctx, id)
	}
	if ctx == nil {
		return domain.Claim{}, false, errors.New("get claim: nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Claim{}, false, err
	}
	claim, err := s.reads.GetClaim(ctx, id)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.Claim{}, false, ctxErr
	}
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Claim{}, false, nil
		}
		return domain.Claim{}, false, err
	}
	return claim, true, nil
}

// ErrModeConflict indicates a concurrent persisted mode transition won the CAS.
var ErrModeConflict = errors.New("concurrent faucet mode transition")

func (s *SQLiteReadAdminService) SetMode(ctx context.Context, mode, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4685: canceled mode changes must not reach runtime or durable storage.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	mode = strings.TrimSpace(mode)
	if !ValidMode(mode) {
		return ErrInvalidMode
	}
	if ctx == nil {
		return errors.New("SetMode: nil context")
	}
	// Iter4029: serialize the durable audit with the in-process mode publication.
	// The runtime setter cannot fail; therefore audit-first is the only ordering
	// that prevents an unaudited runtime change on a durable audit failure.
	s.fallback.mu.Lock()
	defer s.fallback.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	createdAt := s.now().UTC().Format(time.RFC3339)
	requestedMode := mode
	if s.reads != nil {
		entry := domain.AdminAuditEntry{Action: "set_mode", Actor: actor, Target: "faucet", Detail: mode, CreatedAt: createdAt}
		if cas, ok := s.reads.(interface {
			LatestAuditedFaucetModeVersion(context.Context) (int64, error)
			AppendFaucetModeIfVersion(context.Context, int64, domain.AdminAuditEntry) (bool, error)
		}); ok {
			// Iter4068: mode recovery is mandatory after a committed CAS.
			// Validate this capability before the write, never after it.
			reader, ok := s.reads.(interface {
				LatestAuditedFaucetMode(context.Context) (string, bool, error)
			})
			if !ok {
				return ErrAtomicAuditRequired
			}
			version, err := cas.LatestAuditedFaucetModeVersion(ctx)
			if err != nil {
				return err
			}
			committed, err := cas.AppendFaucetModeIfVersion(ctx, version, entry)
			if err != nil {
				return err
			}
			if !committed {
				// Iter4057: another writer won. Refresh our runtime from
				// persistence before reporting the conflict, without writing
				// another audit or retrying the stale CAS.
				latest, found, readErr := reader.LatestAuditedFaucetMode(context.Background())
				if readErr != nil {
					return fmt.Errorf("%w: mode conflict; reconciliation required: %v", ErrModeReconciliationRequired, readErr)
				}
				if !found || !ValidMode(latest) {
					return fmt.Errorf("mode conflict; invalid latest durable mode %q", latest)
				}
				s.fallback.mode = latest
				if s.fallback.modeCtl != nil {
					s.fallback.modeCtl.SetFaucetMode(latest)
				}
				return ErrModeConflict
			}
			// Iter4052: another process may commit a newer mode between
			// our CAS and local publication. Publish the newest durable
			// snapshot, not an already superseded request.
			latest, found, readErr := reader.LatestAuditedFaucetMode(context.Background())
			if readErr != nil {
				// Iter4055: the CAS is already committed. A transient read
				// failure must not cause another write (and duplicate audit).
				// Retry only the read once; persistent failures remain explicit
				// and are reconciled by the supervised mode synchronizer.
				latest, found, readErr = reader.LatestAuditedFaucetMode(context.Background())
				if readErr != nil {
					return fmt.Errorf("%w: mode committed; reconciliation required: %v", ErrModeReconciliationRequired, readErr)
				}
			}
			if !found || !ValidMode(latest) {
				return fmt.Errorf("%w: invalid latest durable mode %q", ErrModeReconciliationRequired, latest)
			}
			mode = latest
		} else {
			// Iter4059: a legacy audit-only adapter cannot enforce a
			// cross-process version check. Fail closed rather than append a
			// non-CAS audit that may race with another active writer.
			return ErrAtomicAuditRequired
		}
	}
	// After the durable audit commits, finish publication even if cancellation
	// races with this point: otherwise the audit would describe a missing change.
	s.fallback.mode = mode
	if s.fallback.modeCtl != nil {
		s.fallback.modeCtl.SetFaucetMode(mode)
	}
	s.fallback.auditLog.Append(AuditEntry{
		Action: "set_mode", Actor: actor, Target: "faucet",
		Detail: requestedMode, CreatedAt: createdAt,
	})
	return nil
}

// ErrModeRequestConflict denotes a reused key, stale receipt or lost CAS.
var ErrModeRequestConflict = errors.New("mode request idempotency conflict")

// ErrModeReconciliationRequired means a durable mode may already be committed,
// but the local runtime could not be refreshed from the authoritative store.
// Callers must not treat this as a failed write or blindly change the key.
var ErrModeReconciliationRequired = errors.New("mode reconciliation required")

// SetModeWithAuditKey commits the mode transition and durable request receipt
// together. It deliberately refuses legacy adapters without this capability.
func (s *SQLiteReadAdminService) SetModeWithAuditKey(ctx context.Context, mode, actor, key string) error {
	// Iter4685: canceled mode changes must not reach runtime or durable storage.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	mode = strings.TrimSpace(mode)
	if !ValidMode(mode) {
		return ErrInvalidMode
	}
	if ctx == nil {
		return errors.New("SetModeWithAuditKey: nil context")
	}
	if key == "" {
		return ErrAtomicAuditRequired
	}
	s.fallback.mu.Lock()
	defer s.fallback.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	writer, ok := s.reads.(interface {
		LatestAuditedFaucetModeVersion(context.Context) (int64, error)
		AppendFaucetModeWithRequestKey(context.Context, int64, domain.AdminAuditEntry, string) (string, error)
		LatestAuditedFaucetMode(context.Context) (string, bool, error)
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	version, err := writer.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		return err
	}
	createdAt := s.now().UTC().Format(time.RFC3339)
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: actor, Target: "faucet", Detail: mode, CreatedAt: createdAt}
	status, err := writer.AppendFaucetModeWithRequestKey(ctx, version, entry, key)
	if err != nil {
		return err
	}
	if status == "conflict" || status == "stale" {
		// Iter4281: a different process may have committed the winning mode.
		// Refresh local runtime even when this request loses, so the caller
		// cannot observe an obsolete in-memory mode after a durable conflict.
		latest, found, readErr := writer.LatestAuditedFaucetMode(context.Background())
		if readErr != nil {
			latest, found, readErr = writer.LatestAuditedFaucetMode(context.Background())
		}
		if readErr != nil {
			return fmt.Errorf("%w: mode conflict; reconciliation required: %v", ErrModeReconciliationRequired, readErr)
		}
		if found && ValidMode(latest) {
			s.fallback.mode = latest
			if s.fallback.modeCtl != nil {
				s.fallback.modeCtl.SetFaucetMode(latest)
			}
		}
		return ErrModeRequestConflict
	}
	if status != "committed" && status != "replay" {
		return fmt.Errorf("unexpected mode receipt status %q", status)
	}
	// A committed write must be reconciled even if the request was cancelled.
	latest, found, readErr := writer.LatestAuditedFaucetMode(context.Background())
	if readErr != nil {
		latest, found, readErr = writer.LatestAuditedFaucetMode(context.Background())
	}
	if readErr != nil {
		return fmt.Errorf("%w: mode committed; reconciliation required: %v", ErrModeReconciliationRequired, readErr)
	}
	if !found || !ValidMode(latest) {
		return fmt.Errorf("%w: invalid latest durable mode %q", ErrModeReconciliationRequired, latest)
	}
	s.fallback.mode = latest
	if s.fallback.modeCtl != nil {
		s.fallback.modeCtl.SetFaucetMode(latest)
	}
	if status == "committed" {
		s.fallback.auditLog.Append(AuditEntry{Action: "set_mode", Actor: actor, Target: "faucet", Detail: mode, CreatedAt: createdAt})
	}
	return nil
}

func (s *SQLiteReadAdminService) RetryClaim(ctx context.Context, id, actor string) error {
	// Iter4780: operator claim transitions must have an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	if s.reads == nil {
		return s.fallback.RetryClaim(ctx, id, actor)
	}
	claim, err := s.reads.GetClaim(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Iter4079: do not mutate a claim after a cancelled preflight read.
	if err := ctx.Err(); err != nil {
		return err
	}
	if claim.Status != domain.ClaimStatusFailed && (claim.Status != domain.ClaimStatusRejected || strings.TrimSpace(claim.Reason) == "cancelled by admin") {
		return ErrNotRetryable
	}
	control, ok := s.reads.(ControlStore)
	if !ok {
		// Iter4024: never mutate fallback when the claim was read from persistence.
		return ErrAtomicAuditRequired
	}
	// Iter4023: never split a durable claim transition from its audit.
	if _, audited := s.reads.(AuditStore); audited {
		if _, atomic := s.reads.(interface {
			AdminRetryClaimWithAudit(context.Context, string, string) (bool, error)
		}); !atomic {
			return ErrAtomicAuditRequired
		}
	}
	var updated bool
	if atomic, ok := s.reads.(interface {
		AdminRetryClaimWithAudit(context.Context, string, string) (bool, error)
	}); ok {
		updated, err = atomic.AdminRetryClaimWithAudit(ctx, id, actor)
	} else {
		updated, err = control.AdminRetryClaim(ctx, id)
	}
	if err != nil {
		return err
	}
	if !updated {
		latest, readErr := s.reads.GetClaim(ctx, id)
		if readErr != nil {
			if errors.Is(readErr, domain.ErrNotFound) {
				return ErrNotFound
			}
			return readErr
		}
		if latest.Status != domain.ClaimStatusFailed && (latest.Status != domain.ClaimStatusRejected || strings.TrimSpace(latest.Reason) == "cancelled by admin") {
			return ErrNotRetryable
		}
		return ErrNotFound
	}
	if _, atomic := s.reads.(interface {
		AdminRetryClaimWithAudit(context.Context, string, string) (bool, error)
	}); !atomic {
		if err := s.appendAudit(ctx, AuditEntry{
			Action:    "retry_claim",
			Actor:     actor,
			Target:    id,
			CreatedAt: s.now().UTC().Format(time.RFC3339),
		}); err != nil {
			return err
		}
	}

	return nil
}

// Iter4010: one eligibility contract for persistent preflight and race fallback.
func adminClaimCancellable(status domain.ClaimStatus) bool {
	switch status {
	case domain.ClaimStatusReceived, domain.ClaimStatusValidated, domain.ClaimStatusQueued, domain.ClaimStatusFailed, domain.ClaimStatusPaused:
		return true
	default:
		return false
	}
}

func (s *SQLiteReadAdminService) CancelClaim(ctx context.Context, id, actor string) error {
	// Iter4780: operator claim transitions must have an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	if s.reads == nil {
		return s.fallback.CancelClaim(ctx, id, actor)
	}
	claim, err := s.reads.GetClaim(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Iter4079: do not mutate a claim after a cancelled preflight read.
	if err := ctx.Err(); err != nil {
		return err
	}
	if !adminClaimCancellable(claim.Status) {
		return ErrNotCancellable
	}
	control, ok := s.reads.(ControlStore)
	if !ok {
		// Iter4024: never mutate fallback when the claim was read from persistence.
		return ErrAtomicAuditRequired
	}
	// Iter4023: never split a durable claim transition from its audit.
	if _, audited := s.reads.(AuditStore); audited {
		if _, atomic := s.reads.(interface {
			AdminCancelClaimWithAudit(context.Context, string, string) (bool, error)
		}); !atomic {
			return ErrAtomicAuditRequired
		}
	}
	var updated bool
	if atomic, ok := s.reads.(interface {
		AdminCancelClaimWithAudit(context.Context, string, string) (bool, error)
	}); ok {
		updated, err = atomic.AdminCancelClaimWithAudit(ctx, id, actor)
	} else {
		updated, err = control.AdminCancelClaim(ctx, id, "cancelled by admin")
	}
	if err != nil {
		return err
	}
	if !updated {
		latest, readErr := s.reads.GetClaim(ctx, id)
		if readErr != nil {
			if errors.Is(readErr, domain.ErrNotFound) {
				return ErrNotFound
			}
			return readErr
		}
		if !adminClaimCancellable(latest.Status) {
			return ErrNotCancellable
		}
		return ErrNotFound
	}
	if _, atomic := s.reads.(interface {
		AdminCancelClaimWithAudit(context.Context, string, string) (bool, error)
	}); !atomic {
		if err := s.appendAudit(ctx, AuditEntry{
			Action:    "cancel_claim",
			Actor:     actor,
			Target:    id,
			CreatedAt: s.now().UTC().Format(time.RFC3339),
		}); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLiteReadAdminService) BlocklistList(ctx context.Context) ([]abuse.BlocklistEntry, error) {
	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return nil, err
	}
	if s.reads != nil {
		if blocklist, ok := s.reads.(BlocklistStore); ok {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			entries, err := blocklist.ListAdminBlocklist(ctx)
			if err != nil {
				return nil, err
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return entries, nil
		}
	}
	// Iter4672: a persisted blocklist cannot be represented by an empty fallback.
	if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
		return nil, ErrAtomicAuditRequired
	}
	return s.fallback.BlocklistList(ctx)
}

// BlocklistWithAuditKey requires a persistent atomic adapter; no fallback is permitted.
func (s *SQLiteReadAdminService) BlocklistWithAuditKey(ctx context.Context, add bool, kt abuse.KeyType, value, reason, actor, key string) error {
	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	if s.reads == nil {
		return ErrAtomicAuditRequired
	}
	adapter, ok := s.reads.(interface {
		AdminBlocklistWithAuditKey(context.Context, bool, abuse.KeyType, string, string, string, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	return adapter.AdminBlocklistWithAuditKey(ctx, add, kt, value, reason, actor, key)
}

func (s *SQLiteReadAdminService) BlocklistAdd(ctx context.Context, kt abuse.KeyType, value, reason, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	if s.reads != nil {
		if _, ok := s.reads.(BlocklistStore); ok {
			if atomicStore, ok := s.reads.(interface {
				AdminBlocklistAddWithAudit(context.Context, abuse.KeyType, string, string, string) error
			}); ok {
				return atomicStore.AdminBlocklistAddWithAudit(ctx, kt, value, reason, actor)
			}
			return ErrAtomicAuditRequired
		}
	}
	if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
		return ErrAtomicAuditRequired
	}
	return s.fallback.BlocklistAdd(ctx, kt, value, reason, actor)
}

func (s *SQLiteReadAdminService) BlocklistRemove(ctx context.Context, kt abuse.KeyType, value, actor string) error {
	// Iter4779: runtime and abuse-control mutations require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	if s.reads != nil {
		if _, ok := s.reads.(BlocklistStore); ok {
			if atomicStore, ok := s.reads.(interface {
				AdminBlocklistRemoveWithAudit(context.Context, abuse.KeyType, string, string) error
			}); ok {
				return atomicStore.AdminBlocklistRemoveWithAudit(ctx, kt, value, actor)
			}
			return ErrAtomicAuditRequired
		}
	}
	if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
		return ErrAtomicAuditRequired
	}
	return s.fallback.BlocklistRemove(ctx, kt, value, actor)
}

func (s *SQLiteReadAdminService) RecentAuditLog(ctx context.Context, limit int) ([]AuditEntry, error) {
	if ctx == nil {
		return nil, errors.New("recent audit log: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.reads != nil {
		if audits, ok := s.reads.(AuditStore); ok {
			entries, err := audits.ListAdminAudit(ctx, limit)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			if err != nil {
				return nil, err
			}
			out := make([]AuditEntry, 0, len(entries))
			for _, entry := range entries {
				out = append(out, AuditEntry(entry))
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return out, nil
		}
	}
	// Iter4674: never return transient audit entries for a persistent reader.
	if s.reads != nil {
		return nil, ErrAtomicAuditRequired
	}
	return s.fallback.RecentAuditLog(ctx, limit)
}

func (s *SQLiteReadAdminService) appendAudit(ctx context.Context, entry AuditEntry) error {
	if s.reads != nil {
		if audits, ok := s.reads.(AuditStore); ok {
			if err := audits.AppendAdminAudit(ctx, domain.AdminAuditEntry(entry)); err != nil {
				return err
			}
		} else {
			// Iter4675: do not report an audit write as durable when only memory was updated.
			return ErrAtomicAuditRequired
		}
	}
	s.fallback.auditLog.Append(entry)
	return nil
}

// --- TokenAuthMiddleware ------------------------------------------------

// TokenAuthMiddleware wraps next with Bearer-token authentication for the
// admin API.
//   - If token is empty, all requests respond 503 (admin API not configured).
//   - Comparison is constant-time to prevent timing side-channels.
//   - Never log the token value.
//
// RoleFromContext returns the authenticated role, if the request passed through
// a role-aware authentication middleware.
type authenticatedRoleKey4687 struct{}

func RoleFromContext(ctx context.Context) (Role, bool) {
	if ctx == nil {
		return "", false
	}
	role, ok := ctx.Value(authenticatedRoleKey4687{}).(Role)
	return role, ok
}

// RoleAuthMiddleware authenticates distinct bearer credentials and enforces a
// conservative permission model. Viewer may only read, operator may read and
// mutate operational resources, while security/catalog mutations require admin.
// A missing credential for a configured role never grants that role.
func RoleAuthMiddleware(tokens map[Role]string, next http.Handler) http.Handler {
	credentials := make(map[Role]string, len(tokens))
	for role, token := range tokens {
		if (role == RoleAdmin || role == RoleOperator || role == RoleViewer) && token != "" {
			credentials[role] = token
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(credentials) == 0 {
			http.Error(w, `{"code":"admin_disabled"}`, http.StatusServiceUnavailable)
			return
		}
		// Iter5115: HTTP permits repeated Authorization fields at the wire level,
		// but different proxies may select different values. Reject ambiguous
		// credentials instead of authenticating the first one while a downstream
		// intermediary authenticates another. Also reject comma-coalesced values.
		// Iter5431: inspect the raw Header map case-insensitively. Header.Values
		// misses differently cased map keys inserted by alternate adapters.
		// Treat those as duplicates rather than selecting one credential.
		var values []string
		for key, candidate := range r.Header {
			if strings.EqualFold(key, "Authorization") {
				values = append(values, candidate...)
			}
		}
		if len(values) != 1 || strings.Contains(values[0], ",") {
			http.Error(w, `{"code":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		authorization := values[0]
		if !strings.HasPrefix(authorization, "Bearer ") {
			http.Error(w, `{"code":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		bearer := strings.TrimPrefix(authorization, "Bearer ")
		var matched Role
		matches := 0
		for role, token := range credentials {
			if subtle.ConstantTimeCompare([]byte(bearer), []byte(token)) == 1 {
				matched = role
				matches++
			}
		}
		// Duplicate credentials across roles are ambiguous: fail closed.
		if matches != 1 {
			http.Error(w, `{"code":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		// Iter5132: every administrative authorization must use a single canonical
		// request-target, including the administrator role. Reverse proxies and ServeMux can interpret encoded
		// slashes/dot segments differently. Deny noncanonical raw targets before
		// checking the decoded path or dispatching a privileged handler.
		if !canonicalAdminRequestTarget5125(r) {
			http.Error(w, `{"code":"forbidden"}`, http.StatusForbidden)
			return
		}
		if !RoleAllowsRequest(matched, r.Method, r.URL.Path) {
			http.Error(w, `{"code":"forbidden"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authenticatedRoleKey4687{}, matched)))
	})
}

// canonicalAdminRequestTarget5125 rejects ambiguous URL encodings for
// all administrative roles. The decoded path and the raw request target must agree:
// an encoded slash, dot, percent or backslash cannot acquire permissions by
// being normalized differently at the proxy and application boundaries.
func canonicalAdminRequestTarget5125(r *http.Request) bool {
	if r == nil || r.URL == nil || r.URL.Opaque != "" {
		return false
	}
	// Iter5333: privileged routes must have a single origin-form request
	// target. An absolute-form target or fragment can be interpreted
	// differently by a reverse proxy, middleware, and ServeMux. Ordinary
	// Host headers remain valid: these fields belong to the URL itself.
	if r.URL.IsAbs() || r.URL.Host != "" || r.URL.User != nil ||
		r.URL.Fragment != "" || r.URL.RawFragment != "" {
		return false
	}
	path := r.URL.Path
	// Iter5306: control bytes and DEL have no canonical interpretation across
	// HTTP proxies and muxes. Never use such a target for authorization.
	if containsAdminControl5306(path) {
		return false
	}
	// Iter5133: reject decoded path normalization ambiguities for every role.
	// An admin bearer must not be interpreted differently by a proxy and mux.
	if strings.Contains(path, "//") ||
		strings.Contains(path, "/./") || strings.Contains(path, "/../") ||
		strings.HasSuffix(path, "/.") || strings.HasSuffix(path, "/..") ||
		strings.ContainsAny(path, "\\\x00#;") {
		return false
	}
	if r.URL.RawPath != "" && r.URL.RawPath != path {
		return false
	}
	if r.URL.EscapedPath() != path {
		return false
	}
	if r.RequestURI != "" {
		// The raw request URI may contain a query, which is not part of
		// authorization. Require its path to be identical to URL.Path.
		raw := strings.SplitN(r.RequestURI, "?", 2)[0]
		if raw != path {
			return false
		}
	}
	return true
}

// RoleAllowsRequest is deny-by-default for non-admin writes. Operational
// actions are deliberately enumerated rather than inferred from path prefixes.
func RoleAllowsRequest(role Role, method, path string) bool {
	// Iter5296: bind every role, including administrator, to the administrative
	// route. A reused middleware on a wider router must not transform an admin
	// bearer into a global authorization grant outside this API namespace.
	// Preserve the existing canonical-path constraints for every role.
	if containsAdminControl5306(path) || !strings.HasPrefix(path, "/api/v1/admin/") ||
		strings.Contains(path, "//") || strings.Contains(path, "/./") ||
		strings.Contains(path, "/../") || strings.HasSuffix(path, "/.") ||
		strings.HasSuffix(path, "/..") || strings.Contains(path, "%") ||
		strings.ContainsAny(path, "\\?#;") {
		return false
	}
	if role == RoleAdmin {
		// Iter5305: only routes explicitly registered by httpapi may receive
		// administrative authority. Unknown future endpoints fail closed.
		if !adminKnownResource5305(path) {
			return false
		}
		// Iter5300: an administrative credential must not authorize CONNECT,
		// TRACE, OPTIONS or an extension method when this reusable guard is
		// installed above a router that might add new handlers later.
		switch method {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			return true
		default:
			return false
		}
	}
	if method == http.MethodGet || method == http.MethodHead {
		// Iter5128: read grants are bound to registered resources, not every
		// arbitrary future handler under /api/v1/admin/. This prevents a new
		// security-sensitive GET endpoint from silently becoming visible to
		// operator/viewer credentials. Unknown resources fail closed.
		return (role == RoleOperator || role == RoleViewer) && adminReadResource5128(path)
	}
	if role != RoleOperator || method != http.MethodPost {
		return false
	}
	// An operator may retry/cancel queued claims, but cannot change catalog,
	// campaigns, permissions, policy, mode, or on-chain authority.
	if !strings.HasPrefix(path, "/api/v1/admin/claim/") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/admin/claim/"), "/")
	return len(parts) == 2 && validOperatorClaimID4698(parts[0]) && (parts[1] == "retry" || parts[1] == "cancel")
}

// validOperatorClaimID4698 rejects ambiguous path segments before they can
// reach the claim dispatcher. Operational credentials must not authorize
// encoded separators, control characters, or alternate path spellings.
func validOperatorClaimID4698(id string) bool {
	if id == "" || len(id) > 256 || id == "." || id == ".." {
		return false
	}
	for _, c := range id {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func TokenAuthMiddleware(token string, next http.Handler) http.Handler {
	return RoleAuthMiddleware(map[Role]string{RoleAdmin: token}, next)
}

func (s *InMemoryAdminService) RuntimePolicy(ctx context.Context) (RuntimePolicyResponse, error) {
	// Iter4005: policy reads must honor the same cancellation contract as
	// the persisted store, including cancellation during snapshot copying.
	if ctx == nil {
		return RuntimePolicyResponse{}, errors.New("RuntimePolicy: nil context")
	}
	if err := ctx.Err(); err != nil {
		return RuntimePolicyResponse{}, err
	}
	s.mu.RLock()
	policy := domain.CopyRuntimePolicy(s.runtimePolicy)
	s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return RuntimePolicyResponse{}, err
	}
	if err := ctx.Err(); err != nil {
		return RuntimePolicyResponse{}, err
	}
	return runtimePolicyResponse(policy, runtimePolicySource(policy)), nil
}

func (s *InMemoryAdminService) SetRuntimePolicy(ctx context.Context, req SetRuntimePolicyRequest, actor string) (RuntimePolicyResponse, error) {
	// Iter4983: reject cancellation before parsing policy input.
	if err := adminContextPreflight4684(ctx); err != nil {
		return RuntimePolicyResponse{}, err
	}
	// Iter4781: runtime policy changes require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return RuntimePolicyResponse{}, ErrInvalidCampaign
	}

	policy, err := runtimePolicyFromRequest(req)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return RuntimePolicyResponse{}, errors.New("SetRuntimePolicy: nil context")
	}
	if err := ctx.Err(); err != nil {
		return RuntimePolicyResponse{}, err
	}
	s.runtimePolicy = domain.CopyRuntimePolicy(policy)
	resp := runtimePolicyResponse(policy, runtimePolicySource(policy))
	s.auditLog.Append(AuditEntry{Action: "set_runtime_policy", Actor: actor, Target: "policy", Detail: runtimePolicySummary(resp), CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return resp, nil
}

func (s *InMemoryAdminService) ClearRuntimePolicy(ctx context.Context, actor string) error {
	// Iter4983: reject canceled or nil contexts before actor validation.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Iter4781: runtime policy changes require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return errors.New("ClearRuntimePolicy: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.runtimePolicy = domain.RuntimePolicy{}
	s.auditLog.Append(AuditEntry{Action: "clear_runtime_policy", Actor: actor, Target: "policy", CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return nil
}

func (s *SQLiteReadAdminService) RuntimePolicy(ctx context.Context) (RuntimePolicyResponse, error) {
	// Iter4982: preserve context cancellation before capability selection.
	if err := adminContextPreflight4684(ctx); err != nil {
		return RuntimePolicyResponse{}, err
	}
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
		// Iter4671: a persistent adapter must not report an in-memory policy.
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return RuntimePolicyResponse{}, ErrAtomicAuditRequired
		}
		return s.fallback.RuntimePolicy(ctx)
	}
	policy, err := store.GetRuntimePolicy(ctx)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	if err := ctx.Err(); err != nil {
		return RuntimePolicyResponse{}, err
	}
	return runtimePolicyResponse(policy, runtimePolicySource(policy)), nil
}

func (s *SQLiteReadAdminService) SetRuntimePolicy(ctx context.Context, req SetRuntimePolicyRequest, actor string) (RuntimePolicyResponse, error) {
	// Iter4781: runtime policy changes require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return RuntimePolicyResponse{}, ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return RuntimePolicyResponse{}, err
	}
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return RuntimePolicyResponse{}, ErrAtomicAuditRequired
		}
		return s.fallback.SetRuntimePolicy(ctx, req, actor)
	}
	policy, err := runtimePolicyFromRequest(req)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	if atomic, ok := s.reads.(interface {
		SetRuntimePolicyWithAudit(context.Context, domain.RuntimePolicy, string, func(domain.RuntimePolicy) string) error
	}); ok {
		after := runtimePolicyResponse(policy, runtimePolicySource(policy))
		summarize := func(before domain.RuntimePolicy) string {
			return runtimePolicyChangeSummary(runtimePolicyResponse(before, runtimePolicySource(before)), after)
		}
		if err := atomic.SetRuntimePolicyWithAudit(ctx, policy, actor, summarize); err != nil {
			return RuntimePolicyResponse{}, err
		}
		return after, nil
	}
	if _, audited := s.reads.(AuditStore); audited {
		return RuntimePolicyResponse{}, ErrAtomicAuditRequired
	}
	before, err := store.GetRuntimePolicy(ctx)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	if err := store.SetRuntimePolicy(ctx, policy); err != nil {
		return RuntimePolicyResponse{}, err
	}
	after := runtimePolicyResponse(policy, runtimePolicySource(policy))
	if err := s.appendAudit(ctx, AuditEntry{Action: "set_runtime_policy", Actor: actor, Target: "policy", Detail: runtimePolicyChangeSummary(runtimePolicyResponse(before, runtimePolicySource(before)), after), CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_ = store.SetRuntimePolicy(ctx, before)
		return RuntimePolicyResponse{}, err
	}
	return after, nil
}

func (s *SQLiteReadAdminService) ClearRuntimePolicy(ctx context.Context, actor string) error {
	// Iter4781: runtime policy changes require attributable audit actors.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return ErrAtomicAuditRequired
		}
		return s.fallback.ClearRuntimePolicy(ctx, actor)
	}
	if atomic, ok := s.reads.(interface {
		ClearRuntimePolicyWithAudit(context.Context, string, func(domain.RuntimePolicy) string) error
	}); ok {
		summarize := func(before domain.RuntimePolicy) string {
			return runtimePolicySummary(runtimePolicyResponse(before, runtimePolicySource(before)))
		}
		return atomic.ClearRuntimePolicyWithAudit(ctx, actor, summarize)
	}
	if _, audited := s.reads.(AuditStore); audited {
		return ErrAtomicAuditRequired
	}
	before, err := store.GetRuntimePolicy(ctx)
	if err != nil {
		return err
	}
	if err := store.ClearRuntimePolicy(ctx); err != nil {
		return err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "clear_runtime_policy", Actor: actor, Target: "policy", Detail: runtimePolicySummary(runtimePolicyResponse(before, runtimePolicySource(before))), CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_ = store.SetRuntimePolicy(ctx, before)
		return err
	}
	return nil
}

func runtimePolicyFromRequest(req SetRuntimePolicyRequest) (domain.RuntimePolicy, error) {
	if req.CooldownSeconds < 0 || req.CooldownSeconds > domain.MaxCooldownSeconds || req.RateLimitIPPerHour < 0 || req.RateLimitAddrPerDay < 0 {
		return domain.RuntimePolicy{}, ErrInvalidRuntimePolicy
	}
	policy := domain.RuntimePolicy{CooldownSeconds: req.CooldownSeconds, RateLimitIPPerHour: req.RateLimitIPPerHour, RateLimitAddrPerDay: req.RateLimitAddrPerDay}
	if strings.TrimSpace(req.DailyBudgetWei) != "" {
		v, ok := new(big.Int).SetString(strings.TrimSpace(req.DailyBudgetWei), 10)
		if !ok || v.Sign() < 0 {
			return domain.RuntimePolicy{}, ErrInvalidRuntimePolicy
		}
		policy.DailyBudgetWei = v
	}
	if len(req.TokenDailyBudgetWei) > 0 {
		policy.TokenDailyBudgetWei = make(map[string]*big.Int, len(req.TokenDailyBudgetWei))
		for tokenID, raw := range req.TokenDailyBudgetWei {
			tokenID = strings.TrimSpace(tokenID)
			if tokenID == "" {
				return domain.RuntimePolicy{}, ErrInvalidRuntimePolicy
			}
			v, ok := new(big.Int).SetString(strings.TrimSpace(raw), 10)
			if !ok || v.Sign() < 0 {
				return domain.RuntimePolicy{}, ErrInvalidRuntimePolicy
			}
			if _, duplicate := policy.TokenDailyBudgetWei[tokenID]; duplicate {
				return domain.RuntimePolicy{}, ErrInvalidRuntimePolicy
			}
			policy.TokenDailyBudgetWei[tokenID] = v
		}
	}
	return policy, nil
}

func runtimePolicySource(policy domain.RuntimePolicy) string {
	if policy.CooldownSeconds > 0 || policy.RateLimitIPPerHour > 0 || policy.RateLimitAddrPerDay > 0 || policy.DailyBudgetWei != nil || len(policy.TokenDailyBudgetWei) > 0 {
		return "runtime"
	}
	return "env"
}

func runtimePolicyResponse(policy domain.RuntimePolicy, source string) RuntimePolicyResponse {
	policy = domain.CopyRuntimePolicy(policy)
	resp := RuntimePolicyResponse{CooldownSeconds: policy.CooldownSeconds, RateLimitIPPerHour: policy.RateLimitIPPerHour, RateLimitAddrPerDay: policy.RateLimitAddrPerDay, Source: source}
	if policy.DailyBudgetWei != nil {
		resp.DailyBudgetWei = policy.DailyBudgetWei.String()
	}
	if len(policy.TokenDailyBudgetWei) > 0 {
		resp.TokenDailyBudgetWei = make(map[string]string, len(policy.TokenDailyBudgetWei))
		for tokenID, budget := range policy.TokenDailyBudgetWei {
			if budget != nil {
				resp.TokenDailyBudgetWei[tokenID] = budget.String()
			}
		}
	}
	return resp
}

func runtimePolicySummary(resp RuntimePolicyResponse) string {
	return fmt.Sprintf("cooldown=%d ip_per_hour=%d addr_per_day=%d daily_budget=%s token_budgets=%d", resp.CooldownSeconds, resp.RateLimitIPPerHour, resp.RateLimitAddrPerDay, resp.DailyBudgetWei, len(resp.TokenDailyBudgetWei))
}

func runtimePolicyChangeSummary(before, after RuntimePolicyResponse) string {
	return "before{" + runtimePolicySummary(before) + "} after{" + runtimePolicySummary(after) + "}"
}

func (s *InMemoryAdminService) CreateCampaign(ctx context.Context, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	// Iter4745: generic campaign APIs do not implement request-body replay or CAS.
	// Reject these preconditions rather than silently accepting an unprotected write.
	if req.RequestKey != "" || req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	// Iter4738: every administrative campaign mutation requires an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	// Iter4977: match the persistent adapter: cancellation takes precedence
	// over request parsing and clock access, with no transient side effects.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return domain.Campaign{}, errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if _, exists := s.campaigns[campaign.ID]; exists {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if campaign.Enabled && (s.verifiedTokenLocked(campaign.TokenID) || !s.campaignTokenAllowedLocked(campaign.TokenID)) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	s.campaigns[campaign.ID] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_create", Actor: actor, Target: campaign.ID, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}

func (s *InMemoryAdminService) UpdateCampaign(ctx context.Context, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	// Iter4745: generic campaign APIs do not implement request-body replay or CAS.
	// Reject these preconditions rather than silently accepting an unprotected write.
	if req.RequestKey != "" || req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	// Iter4738: every administrative campaign mutation requires an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	// Iter4977: match the persistent adapter: cancellation takes precedence
	// over request parsing and clock access, with no transient side effects.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if strings.TrimSpace(req.ID) == "" {
		req.ID = id
	}
	if strings.TrimSpace(req.ID) != id {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return domain.Campaign{}, errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	previous, exists := s.campaigns[id]
	if !exists {
		return domain.Campaign{}, ErrNotFound
	}
	if campaign.Enabled && (s.verifiedTokenLocked(campaign.TokenID) || s.verifiedTokenLocked(previous.TokenID) || !s.campaignTokenAllowedLocked(campaign.TokenID)) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	campaign.CreatedAt = previous.CreatedAt
	campaign.UpdatedAt = s.now().UTC()
	// Iter4871: generic fallback updates share the monotonic version contract.
	if !campaign.UpdatedAt.After(previous.UpdatedAt) {
		campaign.UpdatedAt = previous.UpdatedAt.Add(time.Nanosecond)
	}
	s.campaigns[id] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_update", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}

func (s *InMemoryAdminService) ListCampaigns(ctx context.Context, limit, offset int) ([]domain.Campaign, error) {
	// Iter2358: match SQLite's fail-closed cancellation contract.
	if ctx == nil {
		return nil, errors.New("campaign listing requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	campaigns := make([]domain.Campaign, 0, len(s.campaigns))
	for _, c := range s.campaigns {
		campaigns = append(campaigns, copyCampaign(c))
	}
	sort.SliceStable(campaigns, func(i, j int) bool {
		if campaigns[i].CreatedAt.Equal(campaigns[j].CreatedAt) {
			return campaigns[i].ID < campaigns[j].ID
		}
		return campaigns[i].CreatedAt.After(campaigns[j].CreatedAt)
	})
	if offset >= len(campaigns) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return []domain.Campaign{}, nil
	}
	end := len(campaigns)
	if limit < len(campaigns)-offset {
		end = offset + limit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return campaigns[offset:end], nil
}

func (s *InMemoryAdminService) DisableCampaign(ctx context.Context, id, actor string) error {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	// Iter4739: reject unattributable authority changes before state or RPC access.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	campaign, ok := s.campaigns[id]
	// Iter4999: persistent disable only succeeds for an enabled-to-disabled transition.
	// Replays must not advance the version or append a second audit entry.
	if !ok || !campaign.Enabled {
		return ErrNotFound
	}
	campaign.Enabled = false
	campaign.UpdatedAt = s.now().UTC()
	// Iter4872: disable and repeated disable cannot roll back a version.
	if !campaign.UpdatedAt.After(s.campaigns[id].UpdatedAt) {
		campaign.UpdatedAt = s.campaigns[id].UpdatedAt.Add(time.Nanosecond)
	}
	s.campaigns[id] = campaign
	// Iter4968: use the committed version timestamp for the audit, matching
	// owner campaigns and preventing clock drift between mutation and audit.
	s.auditLog.Append(AuditEntry{Action: "campaign_disable", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return nil
}

func (s *InMemoryAdminService) CreateInvitationCode(ctx context.Context, req InvitationCodeRequest, actor string) (domain.InvitationCode, error) {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.InvitationCode{}, err
	}

	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	// Iter4977: match the persistent adapter: cancellation takes precedence
	// over request parsing and clock access, with no transient side effects.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.InvitationCode{}, err
	}

	now := s.now().UTC()
	code := domain.InvitationCode{Code: strings.TrimSpace(req.Code), CampaignID: strings.TrimSpace(req.CampaignID), MaxUses: req.MaxUses, Enabled: req.Enabled, CreatedAt: now, UpdatedAt: now}
	if code.Code == "" || code.CampaignID == "" || code.MaxUses < 0 {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return domain.InvitationCode{}, errors.New("CreateInvitationCode: nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.InvitationCode{}, err
	}
	if _, ok := s.campaigns[code.CampaignID]; !ok {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	if _, exists := s.invitations[code.Code]; exists {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	s.invitations[code.Code] = code
	s.auditLog.Append(AuditEntry{Action: "invitation_create", Actor: actor, Target: code.Code, Detail: code.CampaignID, CreatedAt: now.Format(time.RFC3339)})
	return code, nil
}

func (s *InMemoryAdminService) AddAllowlistEntry(ctx context.Context, req AllowlistAddRequest, actor string) error {
	// Iter4984: do not parse addresses or consult the clock on canceled requests.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}
	addr, err := domain.ValidateAddress(req.Address)
	if err != nil {
		return ErrInvalidCampaign
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: strings.TrimSpace(req.CampaignID), Address: addr, Note: strings.TrimSpace(req.Note), CreatedAt: s.now().UTC()}
	if entry.CampaignID == "" {
		return ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return errors.New("AddAllowlistEntry: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, ok := s.campaigns[entry.CampaignID]; !ok {
		return ErrInvalidCampaign
	}
	if s.allowlist[entry.CampaignID] == nil {
		s.allowlist[entry.CampaignID] = make(map[string]domain.CampaignAllowlistEntry)
	}
	if _, exists := s.allowlist[entry.CampaignID][entry.Address.Hex()]; exists {
		// Iter4996: mirror SQLite INSERT OR IGNORE: an existing address is
		// an idempotent no-op, not a second auditable mutation. Preserve
		// the original note and creation time without publishing a new audit.
		return nil
	}
	s.allowlist[entry.CampaignID][entry.Address.Hex()] = entry
	s.auditLog.Append(AuditEntry{Action: "campaign_allowlist_add", Actor: actor, Target: entry.CampaignID, CreatedAt: entry.CreatedAt.Format(time.RFC3339)})
	return nil
}

func isDuplicateOrConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "constraint") || strings.Contains(msg, "unique") || strings.Contains(msg, "foreign key") || strings.Contains(msg, "duplicate")
}

func (s *SQLiteReadAdminService) CreateCampaign(ctx context.Context, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4745: generic campaign APIs do not implement request-body replay or CAS.
	// Reject these preconditions rather than silently accepting an unprotected write.
	if req.RequestKey != "" || req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	// Iter4738: every administrative campaign mutation requires an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	// Iter4723: reject nil/canceled contexts before touching persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}
	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.Campaign{}, ErrAtomicAuditRequired
		}
		return s.fallback.CreateCampaign(ctx, req, actor)
	}
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	if _, err := store.GetCampaign(ctx, campaign.ID); err == nil {
		return domain.Campaign{}, ErrInvalidCampaign
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.Campaign{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if atomicStore, ok := s.reads.(interface {
		CreateCampaignWithAudit(context.Context, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		created, err := atomicStore.CreateCampaignWithAudit(ctx, campaign, actor)
		if isDuplicateOrConstraintError(err) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		return created, err
	}
	// Iter4662: a persistent campaign mutation without a transactionally
	// committed audit must fail closed. Best-effort rollback cannot undo a
	// concurrently observed write or restore the original state reliably.
	return domain.Campaign{}, ErrAtomicAuditRequired
}

func (s *SQLiteReadAdminService) UpdateCampaign(ctx context.Context, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	return s.updateCampaignKey4402(ctx, id, req, actor, "")
}
func (s *SQLiteReadAdminService) UpdateCampaignKey4402(ctx context.Context, id string, req CampaignRequest, actor, key string) (domain.Campaign, error) {
	// Iter4701: a canceled or nil request must never reach a durable keyed adapter.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}
	// Iter4702: require a bounded nonempty idempotency key before touching storage.
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 128 {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	return s.updateCampaignKey4402(ctx, id, req, actor, key)
}
func (s *SQLiteReadAdminService) updateCampaignKey4402(ctx context.Context, id string, req CampaignRequest, actor, key string) (domain.Campaign, error) {
	// Iter4745: generic campaign APIs do not implement request-body replay or CAS.
	// Reject these preconditions rather than silently accepting an unprotected write.
	if req.RequestKey != "" || req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	// Iter4738: every administrative campaign mutation requires an attributable actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	// Iter4724: unkeyed campaign updates share the keyed preflight contract.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.Campaign{}, ErrAtomicAuditRequired
		}
		return s.fallback.UpdateCampaign(ctx, id, req, actor)
	}
	_, ok = store.(campaignUpdateStore)
	if !ok {
		// Iter4659: a persistent campaign reader without a matching writer
		// must not redirect an update to unrelated in-memory state, even
		// when the adapter does not expose a durable audit interface.
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if strings.TrimSpace(req.ID) == "" {
		req.ID = id
	}
	if strings.TrimSpace(req.ID) != id {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	previous, err := store.GetCampaign(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	campaign.CreatedAt = previous.CreatedAt
	campaign.UpdatedAt = s.now().UTC()
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	if key != "" {
		keyed, ok := s.reads.(interface {
			UpdateCampaignKey4402(context.Context, domain.Campaign, string, string) (domain.Campaign, error)
		})
		if !ok {
			return domain.Campaign{}, ErrAtomicAuditRequired
		}
		updated, err := keyed.UpdateCampaignKey4402(ctx, campaign, actor, key)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return updated, err
	}
	if atomicStore, ok := s.reads.(interface {
		UpdateCampaignWithAudit(context.Context, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		updated, err := atomicStore.UpdateCampaignWithAudit(ctx, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return updated, err
	}
	// Iter4662: do not mutate a persistent campaign and attempt to repair
	// it after a separate audit append fails.
	return domain.Campaign{}, ErrAtomicAuditRequired
}

func (s *SQLiteReadAdminService) ListCampaigns(ctx context.Context, limit, offset int) ([]domain.Campaign, error) {
	// Iter4973: reject nil/canceled contexts before capability checks or fallback.
	if err := adminContextPreflight4684(ctx); err != nil {
		return nil, err
	}

	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistent := s.reads.(AuditStore); persistent {
			return nil, ErrAtomicAuditRequired
		}
		return s.fallback.ListCampaigns(ctx, limit, offset)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	campaigns, err := store.ListCampaigns(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return campaigns, nil
}

// DisableCampaignKey4399 requires a durable SQLite receipt; never falls back
// to a non-idempotent administrative mutation.
func (s *SQLiteReadAdminService) DisableCampaignKey4399(ctx context.Context, id, actor, key string) error {
	// Iter5005: cancellation/nil context precedes actor validation in every
	// persistent and fallback disable path, including keyed requests.

	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	// Iter4739: reject unattributable authority changes before state or RPC access.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4701: a canceled or nil request must never reach a durable keyed adapter.
	// Iter4702: require a bounded nonempty idempotency key before touching storage.
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 128 {
		return ErrAtomicAuditRequired
	}

	if store, ok := s.reads.(interface {
		DisableCampaignKey4399(context.Context, string, string, string) error
	}); ok {
		return store.DisableCampaignKey4399(ctx, id, actor, key)
	}
	return ErrAtomicAuditRequired
}

func (s *SQLiteReadAdminService) DisableCampaign(ctx context.Context, id, actor string) error {
	// Iter5005: cancellation/nil context precedes actor validation in every
	// persistent and fallback disable path, including keyed requests.

	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	// Iter4739: reject unattributable authority changes before state or RPC access.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	// Iter4723: reject nil/canceled contexts before touching persistent or fallback state.
	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return ErrAtomicAuditRequired
		}
		return s.fallback.DisableCampaign(ctx, id, actor)
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidCampaign
	}
	_, getErr := store.GetCampaign(ctx, id)
	if getErr != nil {
		if errors.Is(getErr, domain.ErrNotFound) {
			return ErrNotFound
		}
		return getErr
	}
	// SQLite implements the disable and its audit in one transaction. A
	// best-effort compensating update is not sufficient when audit fails.
	if err := ctx.Err(); err != nil {
		return err
	}
	if atomicStore, ok := s.reads.(interface {
		DisableCampaignWithAudit(context.Context, string, string) error
	}); ok {
		err := atomicStore.DisableCampaignWithAudit(ctx, id, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Iter4662: disable and audit must be one durable transaction.
	// Compensating a failed audit with a second write is not atomic.
	return ErrAtomicAuditRequired
}

// CreateInvitationCodeWithKey requires a durable transaction-capable store.
func (s *SQLiteReadAdminService) CreateInvitationCodeWithKey(ctx context.Context, req InvitationCodeRequest, actor, key string) (domain.InvitationCode, error) {
	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	if ctx == nil {
		return domain.InvitationCode{}, errors.New("nil invitation context")
	}
	if err := ctx.Err(); err != nil {
		return domain.InvitationCode{}, err
	}
	// Iter4787: never forward an empty or oversized replay key to a durable adapter.
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 128 {
		return domain.InvitationCode{}, ErrAtomicAuditRequired
	}
	keyed, ok := s.reads.(interface {
		CreateInvitationCodeWithAuditKey(context.Context, domain.InvitationCode, string, string) (domain.InvitationCode, error)
	})
	if !ok {
		return domain.InvitationCode{}, ErrAtomicAuditRequired
	}
	code := domain.InvitationCode{Code: strings.TrimSpace(req.Code), CampaignID: strings.TrimSpace(req.CampaignID), MaxUses: req.MaxUses, Enabled: req.Enabled}
	if code.Code == "" || code.CampaignID == "" || code.MaxUses < 0 {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	return keyed.CreateInvitationCodeWithAuditKey(ctx, code, actor, key)
}

func (s *SQLiteReadAdminService) CreateInvitationCode(ctx context.Context, req InvitationCodeRequest, actor string) (domain.InvitationCode, error) {
	// Iter4788: fail before adapter access on nil/canceled contexts.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.InvitationCode{}, err
	}
	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.InvitationCode{}, ErrAtomicAuditRequired
		}
		return s.fallback.CreateInvitationCode(ctx, req, actor)
	}
	now := s.now().UTC()
	code := domain.InvitationCode{Code: strings.TrimSpace(req.Code), CampaignID: strings.TrimSpace(req.CampaignID), MaxUses: req.MaxUses, Enabled: req.Enabled, CreatedAt: now, UpdatedAt: now}
	if code.Code == "" || code.CampaignID == "" || code.MaxUses < 0 {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	if _, err := store.GetCampaign(ctx, code.CampaignID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.InvitationCode{}, ErrInvalidCampaign
		}
		return domain.InvitationCode{}, err
	}
	if _, err := store.GetInvitationCode(ctx, code.Code); err == nil {
		return domain.InvitationCode{}, ErrInvalidCampaign
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.InvitationCode{}, err
	}
	if atomicStore, ok := s.reads.(interface {
		CreateInvitationCodeWithAudit(context.Context, domain.InvitationCode, string) (domain.InvitationCode, error)
	}); ok {
		created, err := atomicStore.CreateInvitationCodeWithAudit(ctx, code, actor)
		if isDuplicateOrConstraintError(err) || errors.Is(err, domain.ErrNotFound) {
			return domain.InvitationCode{}, ErrInvalidCampaign
		}
		return created, err
	}
	// Iter4663: invitation creation and its audit must commit together.
	return domain.InvitationCode{}, ErrAtomicAuditRequired
}

func (s *SQLiteReadAdminService) AddAllowlistEntryWithKey(ctx context.Context, req AllowlistAddRequest, actor, key string) error {
	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}
	// Iter4701: a canceled or nil request must never reach a durable keyed adapter.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Iter4702: require a bounded nonempty idempotency key before touching storage.
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 128 {
		return ErrAtomicAuditRequired
	}

	keyed, ok := s.reads.(interface {
		AddCampaignAllowlistEntryWithAuditKey(context.Context, domain.CampaignAllowlistEntry, string, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	addr, err := domain.ValidateAddress(req.Address)
	if err != nil {
		return ErrInvalidCampaign
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: strings.TrimSpace(req.CampaignID), Address: addr, Note: strings.TrimSpace(req.Note)}
	if entry.CampaignID == "" {
		return ErrInvalidCampaign
	}
	campaignStore, ok := s.reads.(CampaignStore)
	if !ok {
		return ErrAtomicAuditRequired
	}
	if _, err := campaignStore.GetCampaign(ctx, entry.CampaignID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrInvalidCampaign
		}
		return err
	}
	return keyed.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, actor, key)
}

func (s *SQLiteReadAdminService) AddAllowlistEntry(ctx context.Context, req AllowlistAddRequest, actor string) error {
	// Iter4788: fail before adapter access on nil/canceled contexts.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}
	// Iter4786: reject unattributed invitation/allowlist writes before touching state or storage.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}
	store, ok := s.reads.(CampaignStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return ErrAtomicAuditRequired
		}
		return s.fallback.AddAllowlistEntry(ctx, req, actor)
	}
	addr, err := domain.ValidateAddress(req.Address)
	if err != nil {
		return ErrInvalidCampaign
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: strings.TrimSpace(req.CampaignID), Address: addr, Note: strings.TrimSpace(req.Note), CreatedAt: s.now().UTC()}
	if entry.CampaignID == "" {
		return ErrInvalidCampaign
	}
	if _, err := store.GetCampaign(ctx, entry.CampaignID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrInvalidCampaign
		}
		return err
	}
	if atomicStore, ok := s.reads.(interface {
		AddCampaignAllowlistEntryWithAudit(context.Context, domain.CampaignAllowlistEntry, string) error
	}); ok {
		return atomicStore.AddCampaignAllowlistEntryWithAudit(ctx, entry, actor)
	}
	// Iter4663: never insert allowlist state before an independently
	// failing audit append; rollback is not an atomic substitute.
	return ErrAtomicAuditRequired
}

func copyCampaign(c domain.Campaign) domain.Campaign {
	if c.BudgetWei != nil {
		c.BudgetWei = new(big.Int).Set(c.BudgetWei)
	}
	if c.StartsAt != nil {
		t := c.StartsAt.UTC()
		c.StartsAt = &t
	}
	if c.EndsAt != nil {
		t := c.EndsAt.UTC()
		c.EndsAt = &t
	}
	return c
}

func campaignFromRequest(req CampaignRequest, now time.Time) (domain.Campaign, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	campaign := domain.Campaign{ID: strings.TrimSpace(req.ID), Name: strings.TrimSpace(req.Name), TokenID: strings.TrimSpace(req.TokenID), Scope: domain.CampaignScope(strings.TrimSpace(req.Scope)), Enabled: req.Enabled, CreatedAt: now, UpdatedAt: now}
	if strings.TrimSpace(req.OwnerAddress) != "" {
		if !common.IsHexAddress(req.OwnerAddress) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		campaign.OwnerAddress = common.HexToAddress(req.OwnerAddress)
	}
	if campaign.ID == "" || campaign.Name == "" || !domain.IsValidCampaignScope(campaign.Scope) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if strings.TrimSpace(req.BudgetWei) != "" {
		v, ok := new(big.Int).SetString(strings.TrimSpace(req.BudgetWei), 10)
		if !ok || v.Sign() < 0 {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		campaign.BudgetWei = v
	}
	if strings.TrimSpace(req.StartsAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.StartsAt))
		if err != nil {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		campaign.StartsAt = &t
	}
	if strings.TrimSpace(req.EndsAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EndsAt))
		if err != nil {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		campaign.EndsAt = &t
	}
	if campaign.StartsAt != nil && campaign.EndsAt != nil && !campaign.StartsAt.Before(*campaign.EndsAt) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	return campaign, nil
}

// TokenRequest is the admin body for runtime-managed faucet tokens.
type TokenRequest struct {
	ID             string `json:"id"`
	Symbol         string `json:"symbol"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Address        string `json:"address"`
	Decimals       int    `json:"decimals"`
	AmountWei      string `json:"amount_wei"`
	DailyBudgetWei string `json:"daily_budget_wei"`
	Enabled        bool   `json:"enabled"`
	OwnerAddress   string `json:"owner_address"`
	Metadata       string `json:"metadata"`
}

// RegistrationReviewRequest is the admin body for token registration review.
type RegistrationReviewRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// OwnerCampaignRequest is the wallet-owner body for owner-scoped campaigns.
type OwnerCampaignRequest struct {
	CampaignRequest
	OwnerAddress string `json:"owner_address"`
}

type TokenAdminService interface {
	ListTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error)
	CreateToken(ctx context.Context, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error)
	UpdateToken(ctx context.Context, id string, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error)
	DisableToken(ctx context.Context, id, actor string) error
	ListTokenRegistrations(ctx context.Context, status string, limit, offset int) ([]domain.FaucetTokenRegistration, error)
	ReviewTokenRegistration(ctx context.Context, id string, req RegistrationReviewRequest, actor string) (domain.FaucetTokenRegistration, error)
}

type OwnerCampaignService interface {
	ListOwnerCampaigns(ctx context.Context, owner common.Address, limit, offset int) ([]domain.Campaign, error)
	CreateOwnerCampaign(ctx context.Context, owner common.Address, req CampaignRequest, actor string) (domain.Campaign, error)
	UpdateOwnerCampaign(ctx context.Context, owner common.Address, id string, req CampaignRequest, actor string) (domain.Campaign, error)
	DisableOwnerCampaign(ctx context.Context, owner common.Address, id, actor string) error
}

func tokenFromRequest(req TokenRequest, now time.Time, source string) (domain.FaucetTokenCatalogEntry, error) {
	id := strings.TrimSpace(req.ID)
	symbol := strings.TrimSpace(req.Symbol)
	if id == "" || symbol == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	typ := domain.TokenType(strings.TrimSpace(req.Type))
	if typ == "" {
		typ = domain.TokenTypeERC20
	}
	if !domain.IsValidTokenType(typ) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	var addr common.Address
	if strings.TrimSpace(req.Address) != "" {
		if !common.IsHexAddress(req.Address) {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
		addr = common.HexToAddress(req.Address)
	}
	if typ == domain.TokenTypeERC20 && addr == (common.Address{}) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	amount, ok := new(big.Int).SetString(strings.TrimSpace(req.AmountWei), 10)
	if !ok || amount.Sign() <= 0 {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	var budget *big.Int
	if strings.TrimSpace(req.DailyBudgetWei) != "" {
		b, ok := new(big.Int).SetString(strings.TrimSpace(req.DailyBudgetWei), 10)
		if !ok || b.Sign() < 0 {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
		budget = b
	}
	var owner common.Address
	if strings.TrimSpace(req.OwnerAddress) != "" {
		if !common.IsHexAddress(req.OwnerAddress) {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
		owner = common.HexToAddress(req.OwnerAddress)
	}
	decimals := req.Decimals
	if decimals < 0 {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	if decimals == 0 && typ == domain.TokenTypeERC20 {
		decimals = 18
	}
	if source == "" {
		source = "admin"
	}
	return domain.FaucetTokenCatalogEntry{ID: id, Symbol: symbol, Name: strings.TrimSpace(req.Name), Type: typ, Address: addr, Decimals: decimals, AmountWei: amount, DailyBudgetWei: budget, Enabled: req.Enabled, OwnerAddress: owner, Source: source, Metadata: strings.TrimSpace(req.Metadata), CreatedAt: now, UpdatedAt: now}, nil
}

func tokenRequestFromRegistration(r domain.FaucetTokenRegistration) TokenRequest {
	budget := ""
	if r.DailyBudgetWei != nil {
		budget = r.DailyBudgetWei.String()
	}
	amount := ""
	if r.AmountWei != nil {
		amount = r.AmountWei.String()
	}
	return TokenRequest{ID: r.TokenID, Symbol: r.Symbol, Name: r.Name, Type: string(r.Type), Address: tokenAddressForAdmin(r.Address), Decimals: r.Decimals, AmountWei: amount, DailyBudgetWei: budget, Enabled: true, OwnerAddress: r.OwnerAddress.Hex()}
}

func tokenAddressForAdmin(addr common.Address) string {
	if addr == (common.Address{}) {
		return ""
	}
	return addr.Hex()
}

func (s *InMemoryAdminService) ListTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	// Iter2354: preserve SQLite parity: a canceled catalog read must not
	// return a successful snapshot merely because this backend is in memory.
	if ctx == nil {
		return nil, fmt.Errorf("list tokens requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	tokens := make([]domain.FaucetTokenCatalogEntry, 0, len(s.dynamicTokens))
	for _, token := range s.dynamicTokens {
		if includeDisabled || token.Enabled {
			tokens = append(tokens, copyAdminCatalogToken5569(token))
		}
	}
	sort.SliceStable(tokens, func(i, j int) bool { return tokens[i].ID < tokens[j].ID })
	if offset >= len(tokens) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return []domain.FaucetTokenCatalogEntry{}, nil
	}
	// Clamp before addition: an untrusted offset may approach MaxInt.
	end := len(tokens)
	if limit < len(tokens)-offset {
		end = offset + limit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]domain.FaucetTokenCatalogEntry(nil), tokens[offset:end]...), nil
}

func (s *InMemoryAdminService) CreateToken(ctx context.Context, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}

	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	// Iter4977: match the persistent adapter: cancellation takes precedence
	// over request parsing and clock access, with no transient side effects.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}

	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if s.isReservedTokenIDLocked(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	if _, exists := s.dynamicTokens[token.ID]; exists {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	s.dynamicTokens[token.ID] = token
	s.auditLog.Append(AuditEntry{Action: "token_create", Actor: actor, Target: token.ID, CreatedAt: token.UpdatedAt.Format(time.RFC3339)})
	return copyAdminCatalogToken5569(token), nil
}

// verifiedTokenLocked derives authority binding from the registration decision,
// not from mutable token metadata. Caller must hold s.mu.
func (s *InMemoryAdminService) verifiedTokenLocked(id string) bool {
	for _, reg := range s.tokenRegistrations {
		if reg.TokenID == id && domain.TokenDisableHasVerifiedAuthority(reg.Status, reg.Reason) {
			return true
		}
	}
	return false
}

// campaignTokenAllowedLocked mirrors SQLite campaign activation guards for
// dynamic catalog tokens. A missing catalog entry is allowed only for the
// built-in native token, which is not stored in faucet_tokens.
// Caller must hold s.mu.
func (s *InMemoryAdminService) campaignTokenAllowedLocked(id string) bool {
	if id == "" || id == "native" {
		return true
	}
	token, ok := s.dynamicTokens[id]
	return ok && token.Enabled && token.Type == domain.TokenTypeNative
}

// activeTokenCampaignLocked prevents disabling a token with live campaigns.
// Caller must hold s.mu.
func (s *InMemoryAdminService) activeTokenCampaignLocked(id string) bool {
	for _, campaign := range s.campaigns {
		if campaign.TokenID == id && campaign.Enabled {
			return true
		}
	}
	return false
}

func (s *InMemoryAdminService) UpdateToken(ctx context.Context, id string, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}

	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	// Iter4977: match the persistent adapter: cancellation takes precedence
	// over request parsing and clock access, with no transient side effects.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}

	req.ID = id
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if s.isReservedTokenIDLocked(id) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	previous, ok := s.dynamicTokens[id]
	if !ok {
		return domain.FaucetTokenCatalogEntry{}, ErrNotFound
	}
	// Iter4863: the fallback must not bypass durable revocation. A disabled
	// catalog entry can only be reactivated through the authority-verified
	// activation flow, never through an ordinary metadata update.
	if !previous.Enabled && token.Enabled {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	// Iter4758: catalog provenance is immutable across metadata updates.
	// The persistent adapter already carries forward prev.Source.
	token.Source = previous.Source
	if s.verifiedTokenLocked(id) {
		// Iter4790: verified identity is immutable, but an enabled token may
		// still update budgets and metadata, matching the SQLite guard.
		if !token.Enabled || token.Type != previous.Type || token.Address != previous.Address ||
			token.OwnerAddress != previous.OwnerAddress || token.Symbol != previous.Symbol ||
			token.Name != previous.Name || token.Decimals != previous.Decimals {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
	}
	// Iter4751: active owner campaigns also bind the token owner; prevent silent authority transfer.
	if s.activeTokenCampaignLocked(id) && (!token.Enabled || token.Type != previous.Type || token.Address != previous.Address || token.OwnerAddress != previous.OwnerAddress) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	token.CreatedAt = previous.CreatedAt
	// Iter4864: keep fallback versions monotonic even with an injected clock
	// that moves backwards; SQLite applies the same version invariant.
	token.UpdatedAt = s.now().UTC()
	if !token.UpdatedAt.After(previous.UpdatedAt) {
		token.UpdatedAt = previous.UpdatedAt.Add(time.Nanosecond)
	}
	s.dynamicTokens[id] = token
	s.auditLog.Append(AuditEntry{Action: "token_update", Actor: actor, Target: id, CreatedAt: token.UpdatedAt.Format(time.RFC3339)})
	return copyAdminCatalogToken5569(token), nil
}
func (s *InMemoryAdminService) DisableToken(ctx context.Context, id string, actor string) error {
	// Iter4995: cancellation/nil context precedes actor and request validation,
	// consistently with the SQLite adapter and registration review.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if !validTokenDisableActor5070(actor) || !domain.ValidTokenDisableID5082(id) {
		return ErrInvalidTokenDisableInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// Iter5078: a token that became config-reserved after its dynamic
	// creation must not be revoked through the fallback mutation path.
	if s.isReservedTokenIDLocked(id) {
		return ErrInvalidTokenDisableInput
	}
	// Iter3998: fail closed before any mutation or audit publication.
	if ctx == nil {
		return errors.New("admin mutation requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	token, ok := s.dynamicTokens[id]
	if !ok || !token.Enabled {
		// Iter5000: SQLite disables only enabled tokens, never auditing a replay.
		return ErrNotFound
	}
	// Iter4773: SQLite rejects disabling a token bound to an on-chain
	// verified registration, even when no campaign is active.
	if s.verifiedTokenLocked(id) {
		return ErrInvalidCampaign
	}
	// Owner-managed campaigns retain their explicit owner authority fence.
	// An ordinary admin disable must not silently revoke an owner's campaign.
	for _, campaign := range s.campaigns {
		if campaign.TokenID == id && campaign.Enabled && campaign.OwnerAddress != (common.Address{}) {
			return ErrInvalidCampaign
		}
	}
	// Iter5109: reject impossible imported chronology before publishing any
	// fallback mutation or audit. Legacy in-memory fixtures can omit CreatedAt,
	// but whenever both dates are supplied they must be ordered. SQLite applies
	// the stricter persisted-text canonicality check inside its transaction.
	if !token.CreatedAt.IsZero() && !token.UpdatedAt.IsZero() && token.CreatedAt.After(token.UpdatedAt) {
		return ErrInvalidCampaign
	}
	for _, campaign := range s.campaigns {
		if campaign.TokenID != id {
			continue
		}
		if !campaign.CreatedAt.IsZero() && !campaign.UpdatedAt.IsZero() && campaign.CreatedAt.After(campaign.UpdatedAt) {
			return ErrInvalidCampaign
		}
	}
	// Iter5012: mirror the persistent transaction's dependent-campaign cascade
	// for unverified tokens. The in-memory mutex makes the token, campaigns and
	// audit a single visible transition. Verified registrations remain protected
	// by the explicit fallback authority guard above.
	// Iter5013: a single monotonic version is shared by the token, dependent
	// campaigns and audit, matching SQLite's transactional cascade timestamp.
	disableAt := s.now().UTC()
	if !disableAt.After(token.UpdatedAt) {
		disableAt = token.UpdatedAt.Add(time.Nanosecond)
	}
	for _, campaign := range s.campaigns {
		if campaign.TokenID == id && !disableAt.After(campaign.UpdatedAt) {
			disableAt = campaign.UpdatedAt.Add(time.Nanosecond)
		}
	}
	disabledCampaigns := 0
	for campaignID, campaign := range s.campaigns {
		if campaign.TokenID != id || !campaign.Enabled {
			continue
		}
		campaign.Enabled = false
		campaign.UpdatedAt = disableAt
		s.campaigns[campaignID] = campaign
		disabledCampaigns++
	}
	token.Enabled = false
	// Iter5013: one timestamp for the entire cascade and its audit.
	token.UpdatedAt = disableAt
	s.dynamicTokens[id] = token
	s.auditLog.Append(AuditEntry{Action: "token_disable", Actor: actor, Target: id, Detail: fmt.Sprintf("dependent_campaigns_disabled=%d", disabledCampaigns), CreatedAt: token.UpdatedAt.Format(time.RFC3339Nano)})
	return nil
}

// CreatePendingTokenRegistration publishes a wallet-authenticated submission to
// the same registry consumed by admin review. The caller verifies wallet proof.
func (s *InMemoryAdminService) CreatePendingTokenRegistration(ctx context.Context, reg domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	return s.createPendingTokenRegistration(ctx, reg, nil)
}

// CreatePendingTokenRegistrationWithProof is the in-memory equivalent of the
// SQLite registration/challenge/audit transaction. The Wallet service holds
// its own lock while providing consumeProof; this method locks the admin
// registry, checks all conflicts, and calls consumeProof immediately before
// the infallible in-memory registration and audit mutations.
func (s *InMemoryAdminService) CreatePendingTokenRegistrationWithProof(ctx context.Context, reg domain.FaucetTokenRegistration, consumeProof func() error) (domain.FaucetTokenRegistration, error) {
	if consumeProof == nil {
		return domain.FaucetTokenRegistration{}, errors.New("wallet proof commit callback required")
	}
	return s.createPendingTokenRegistration(ctx, reg, consumeProof)
}

func (s *InMemoryAdminService) createPendingTokenRegistration(ctx context.Context, reg domain.FaucetTokenRegistration, consumeProof func() error) (domain.FaucetTokenRegistration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("CreatePendingTokenRegistration: nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if reg.ID == "" || reg.TokenID == "" || reg.Status != domain.TokenRegistrationPending ||
		s.isReservedTokenIDLocked(reg.TokenID) {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if _, exists := s.tokenRegistrations[reg.ID]; exists {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if _, exists := s.dynamicTokens[reg.TokenID]; exists {
		return domain.FaucetTokenRegistration{}, domain.ErrTokenRegistrationExists
	}
	for _, existing := range s.tokenRegistrations {
		if existing.TokenID == reg.TokenID && existing.Status == domain.TokenRegistrationPending {
			return domain.FaucetTokenRegistration{}, domain.ErrTokenRegistrationPending
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if consumeProof != nil {
		if err := consumeProof(); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		// No more cancellation/error checks before the durable in-memory
		// mutations: the proof is already consumed by the callback.
	}
	stored := copyAdminRegistration5569(reg)
	s.tokenRegistrations[reg.ID] = stored
	s.auditLog.Append(AuditEntry{Action: "token_registration_submit", Actor: reg.OwnerAddress.Hex(), Target: reg.ID, Detail: reg.TokenID, CreatedAt: reg.CreatedAt.Format(time.RFC3339)})
	return copyAdminRegistration5569(stored), nil
}

func (s *InMemoryAdminService) ListTokenRegistrations(ctx context.Context, status string, limit, offset int) ([]domain.FaucetTokenRegistration, error) {
	// Iter2359: match SQLite's fail-closed context contract before accessing the map.
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	out := []domain.FaucetTokenRegistration{}
	for _, reg := range s.tokenRegistrations {
		if status == "" || string(reg.Status) == status {
			out = append(out, copyAdminRegistration5569(reg))
		}
	}
	// Iter2360: SQLite orders registrations by created_at DESC, id ASC.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if offset >= len(out) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return []domain.FaucetTokenRegistration{}, nil
	}
	end := len(out)
	if limit < len(out)-offset {
		end = offset + limit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]domain.FaucetTokenRegistration(nil), out[offset:end]...), nil
}
func (s *InMemoryAdminService) ReviewTokenRegistration(ctx context.Context, id string, req RegistrationReviewRequest, actor string) (domain.FaucetTokenRegistration, error) {
	// Iter4987: reject canceled/nil contexts before actor or payload checks,
	// matching the persistent adapter's mutation preflight contract.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// Iter4778: review decisions must have an attributable actor in every adapter.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("ReviewTokenRegistration: nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	reg, ok := s.tokenRegistrations[id]
	if !ok {
		return domain.FaucetTokenRegistration{}, ErrNotFound
	}
	previous := reg
	if reg.Status != domain.TokenRegistrationPending {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	status := domain.TokenRegistrationStatus(strings.TrimSpace(req.Status))
	if status != domain.TokenRegistrationApproved && status != domain.TokenRegistrationRejected {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if status == domain.TokenRegistrationApproved && s.isReservedTokenIDLocked(reg.TokenID) {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	// Iter4008: a cancellation after validation must not publish the registration,
	// token, or audit. Keep this check inside the mutation lock.
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	reg.Status = status
	reg.Reason = strings.TrimSpace(req.Reason)
	// Iter4988: use one monotonic decision timestamp for registration,
	// derived catalog token and audit, even when the injected clock regresses.
	decisionAt := s.now().UTC()
	if !decisionAt.After(previous.UpdatedAt) {
		decisionAt = previous.UpdatedAt.Add(time.Nanosecond)
	}
	reg.UpdatedAt = decisionAt
	s.tokenRegistrations[id] = reg
	if status == domain.TokenRegistrationApproved {
		token := mustTokenFromRegistration(reg, decisionAt)
		if _, exists := s.dynamicTokens[token.ID]; exists {
			s.tokenRegistrations[id] = previous
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
		}
		s.dynamicTokens[token.ID] = token
	}
	s.auditLog.Append(AuditEntry{Action: "token_registration_review", Actor: actor, Target: id, Detail: string(status), CreatedAt: reg.UpdatedAt.Format(time.RFC3339)})
	return copyAdminRegistration5569(reg), nil
}

func (s *SQLiteReadAdminService) ListTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	// Iter4974: context preflight precedes capability/fallback selection.
	if err := adminContextPreflight4684(ctx); err != nil {
		return nil, err
	}

	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		if _, persistent := s.reads.(AuditStore); persistent {
			return nil, ErrAtomicAuditRequired
		}
		return s.fallback.ListTokens(ctx, includeDisabled, limit, offset)
	}
	if ctx == nil {
		return nil, errors.New("list tokens: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tokens, err := store.ListFaucetTokens(ctx, includeDisabled, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return tokens, nil
}

// CreateTokenWithKey requires a durable SQLite-backed atomic creation adapter.
func (s *SQLiteReadAdminService) CreateTokenWithKey(ctx context.Context, req TokenRequest, actor, key string) (domain.FaucetTokenCatalogEntry, error) {
	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}

	// Iter4741: keyed creation must never forward an empty or unbounded replay key.
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 128 {
		return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
	}
	if s == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if s.isReservedTokenID(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	adapter, ok := s.reads.(interface {
		CreateFaucetTokenWithAuditKey(context.Context, domain.FaucetTokenCatalogEntry, string, string) (domain.FaucetTokenCatalogEntry, error)
	})
	if !ok {
		return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
	}
	return adapter.CreateFaucetTokenWithAuditKey(ctx, token, actor, key)
}

func (s *SQLiteReadAdminService) CreateToken(ctx context.Context, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}

	// Iter4723: reject nil/canceled contexts before touching persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	_, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
		}
		return s.fallback.CreateToken(ctx, req, actor)
	}
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if s.isReservedTokenID(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if atomicStore, ok := s.reads.(interface {
		CreateFaucetTokenWithAudit(context.Context, domain.FaucetTokenCatalogEntry, string) (domain.FaucetTokenCatalogEntry, error)
	}); ok {
		created, err := atomicStore.CreateFaucetTokenWithAudit(ctx, token, actor)
		if isDuplicateOrConstraintError(err) {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
		return created, err
	}
	// A persistent catalog must commit the token and its audit together.
	return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
}
func (s *SQLiteReadAdminService) UpdateToken(ctx context.Context, id string, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}

	// Iter4723: reject nil/canceled contexts before touching persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
		}
		return s.fallback.UpdateToken(ctx, id, req, actor)
	}
	if s.isReservedTokenID(id) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	prev, err := store.GetFaucetToken(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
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
	if atomicStore, ok := s.reads.(interface {
		UpdateFaucetTokenWithAudit(context.Context, domain.FaucetTokenCatalogEntry, string) (domain.FaucetTokenCatalogEntry, error)
	}); ok {
		updated, err := atomicStore.UpdateFaucetTokenWithAudit(ctx, token, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return updated, err
	}
	// Reject legacy persistent writers rather than mutate and compensate.
	return domain.FaucetTokenCatalogEntry{}, ErrAtomicAuditRequired
}
func (s *SQLiteReadAdminService) DisableToken(ctx context.Context, id, actor string) error {
	// Iter5005: cancellation/nil context precedes actor validation in every
	// persistent and fallback disable path, including keyed requests.

	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	// Iter4735: token mutations require an attributable audit actor.
	actor = strings.TrimSpace(actor)
	if !validTokenDisableActor5070(actor) || !domain.ValidTokenDisableID5082(id) {
		return ErrInvalidTokenDisableInput
	}

	// Iter5079: enforce immutable config token IDs before selecting a
	// persistent or fallback implementation. The fallback branch previously
	// bypassed this authority boundary entirely.
	if s.isReservedTokenID(id) {
		return ErrInvalidTokenDisableInput
	}
	// Iter4723: reject nil/canceled contexts before touching persistent or fallback state.
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return ErrAtomicAuditRequired
		}
		return s.fallback.DisableToken(ctx, id, actor)
	}
	if s.isReservedTokenID(id) {
		return ErrInvalidTokenDisableInput
	}
	_, err := store.GetFaucetToken(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Persistent stores can disable and audit atomically; do not attempt to
	// restore a verified token through the ordinary (revalidation-blocked)
	// update path if the audit write fails.
	if err := ctx.Err(); err != nil {
		return err
	}
	if atomicStore, ok := s.reads.(interface {
		DisableTokenWithAudit(context.Context, string, string) error
	}); ok {
		err := atomicStore.DisableTokenWithAudit(ctx, id, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Disabling and auditing must share one transaction.
	return ErrAtomicAuditRequired
}
func (s *SQLiteReadAdminService) ListTokenRegistrations(ctx context.Context, status string, limit, offset int) ([]domain.FaucetTokenRegistration, error) {
	// Iter4973: reject nil/canceled contexts before capability checks or fallback.
	if err := adminContextPreflight4684(ctx); err != nil {
		return nil, err
	}

	store, ok := s.reads.(domain.FaucetTokenRegistrationStore)
	if !ok {
		if _, persistent := s.reads.(AuditStore); persistent {
			return nil, ErrAtomicAuditRequired
		}
		return s.fallback.ListTokenRegistrations(ctx, status, limit, offset)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	registrations, err := store.ListTokenRegistrations(ctx, domain.TokenRegistrationStatus(strings.TrimSpace(status)), limit, offset)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return registrations, nil
}

// ReviewTokenRegistrationWithAuditKey4306 uses the durable SQLite decision ledger.
// A non-persistent adapter must not silently accept a keyed request.
func (s *SQLiteReadAdminService) ReviewTokenRegistrationWithAuditKey4306(ctx context.Context, id string, req RegistrationReviewRequest, actor, key string) (domain.FaucetTokenRegistration, error) {
	// Iter4742: a durable registration decision requires a bounded replay key
	// and an attributable actor before touching the adapter.
	actor = strings.TrimSpace(actor)
	key = strings.TrimSpace(key)
	if actor == "" {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if key == "" || len(key) > 128 {
		return domain.FaucetTokenRegistration{}, ErrAtomicAuditRequired
	}
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("nil review context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	status := domain.TokenRegistrationStatus(strings.TrimSpace(req.Status))
	if status != domain.TokenRegistrationApproved && status != domain.TokenRegistrationRejected {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	adapter, ok := s.reads.(interface {
		ReviewTokenRegistrationAtomicKey4305(context.Context, string, domain.TokenRegistrationStatus, string, string, time.Time, string) (domain.FaucetTokenRegistration, error)
	})
	if !ok {
		return domain.FaucetTokenRegistration{}, ErrAtomicAuditRequired
	}
	// Reserved IDs cannot be approved, even with a durable request key.
	if status == domain.TokenRegistrationApproved {
		store, ok := s.reads.(domain.FaucetTokenRegistrationStore)
		if !ok {
			return domain.FaucetTokenRegistration{}, ErrAtomicAuditRequired
		}
		previous, err := store.GetTokenRegistration(ctx, id)
		if err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		if s.isReservedTokenID(previous.TokenID) {
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
		}
	}
	updated, err := adapter.ReviewTokenRegistrationAtomicKey4305(ctx, id, status, req.Reason, actor, s.now().UTC(), key)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return updated, nil
}

func (s *SQLiteReadAdminService) ReviewTokenRegistration(ctx context.Context, id string, req RegistrationReviewRequest, actor string) (domain.FaucetTokenRegistration, error) {
	// Iter4778: review decisions must have an attributable actor in every adapter.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}

	// Iter4682: reject canceled and nil requests before selecting any adapter.
	if ctx == nil {
		return domain.FaucetTokenRegistration{}, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}

	store, ok := s.reads.(domain.FaucetTokenRegistrationStore)
	if !ok {
		if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
			return domain.FaucetTokenRegistration{}, ErrAtomicAuditRequired
		}
		return s.fallback.ReviewTokenRegistration(ctx, id, req, actor)
	}
	status := domain.TokenRegistrationStatus(strings.TrimSpace(req.Status))
	if status != domain.TokenRegistrationApproved && status != domain.TokenRegistrationRejected {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	// Prefer the transactional SQLite implementation: status, token and audit
	// must commit or roll back together under concurrent operator requests.
	if atomicStore, ok := s.reads.(interface {
		ReviewTokenRegistrationAtomic(context.Context, string, domain.TokenRegistrationStatus, string, string, time.Time) (domain.FaucetTokenRegistration, error)
	}); ok {
		previous, err := store.GetTokenRegistration(ctx, id)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.FaucetTokenRegistration{}, ErrNotFound
			}
			return domain.FaucetTokenRegistration{}, err
		}
		if err := ctx.Err(); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		if status == domain.TokenRegistrationApproved && s.isReservedTokenID(previous.TokenID) {
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
		}
		if err := ctx.Err(); err != nil {
			return domain.FaucetTokenRegistration{}, err
		}
		updated, err := atomicStore.ReviewTokenRegistrationAtomic(ctx, id, status, req.Reason, actor, s.now().UTC())
		if err != nil {
			if isDuplicateOrConstraintError(err) || strings.Contains(err.Error(), "already reviewed") {
				return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
			}
			return domain.FaucetTokenRegistration{}, err
		}
		s.fallback.auditLog.Append(AuditEntry{Action: "token_registration_review", Actor: actor, Target: id, Detail: string(status), CreatedAt: updated.UpdatedAt.Format(time.RFC3339)})
		return updated, nil
	}
	// Without the atomic capability, registration status, token creation and audit
	// cannot be committed together. Distinguish an incompatible persistent adapter
	// from an invalid review request so callers can repair the adapter.
	if _, persistentAudit := s.reads.(AuditStore); persistentAudit {
		return domain.FaucetTokenRegistration{}, ErrAtomicAuditRequired
	}
	return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
}

func mustTokenFromRegistration(r domain.FaucetTokenRegistration, now time.Time) domain.FaucetTokenCatalogEntry {
	return domain.FaucetTokenCatalogEntry{ID: r.TokenID, Symbol: r.Symbol, Name: r.Name, Type: r.Type, Address: r.Address, Decimals: r.Decimals, AmountWei: copyAdminBigInt5569(r.AmountWei), DailyBudgetWei: copyAdminBigInt5569(r.DailyBudgetWei), Enabled: true, OwnerAddress: r.OwnerAddress, Source: "wallet_registration", CreatedAt: now, UpdatedAt: now}
}

func (s *InMemoryAdminService) ownerCanManageTokenLocked(owner common.Address, tokenID string) bool {
	if s.isReservedTokenIDLocked(tokenID) {
		return false
	}
	token, ok := s.dynamicTokens[strings.TrimSpace(tokenID)]
	return ok && token.Enabled && token.OwnerAddress == owner
}

func requireOwnerCampaignToken(req CampaignRequest, owner common.Address, allowed func(common.Address, string) bool) error {
	if owner == (common.Address{}) || strings.TrimSpace(req.TokenID) == "" {
		return ErrInvalidCampaign
	}
	if !allowed(owner, strings.TrimSpace(req.TokenID)) {
		return ErrNotFound
	}
	return nil
}

func (s *InMemoryAdminService) ListOwnerCampaigns(ctx context.Context, owner common.Address, limit, offset int) ([]domain.Campaign, error) {
	// Iter2361: do not return a successful owner snapshot on cancellation.
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if owner == (common.Address{}) {
		return nil, ErrNotFound
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	s.mu.RLock()
	campaigns := make([]domain.Campaign, 0)
	for _, c := range s.campaigns {
		if token, ok := s.dynamicTokens[c.TokenID]; c.OwnerAddress == owner && ok && token.OwnerAddress == owner {
			campaigns = append(campaigns, copyCampaign(c))
		}
	}
	s.mu.RUnlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(campaigns, func(i, j int) bool {
		if campaigns[i].CreatedAt.Equal(campaigns[j].CreatedAt) {
			return campaigns[i].ID < campaigns[j].ID
		}
		return campaigns[i].CreatedAt.After(campaigns[j].CreatedAt)
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if offset >= len(campaigns) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return []domain.Campaign{}, nil
	}
	end := len(campaigns)
	if limit < len(campaigns)-offset {
		end = offset + limit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return campaigns[offset:end], nil
}
func (s *InMemoryAdminService) CreateOwnerCampaign(ctx context.Context, owner common.Address, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4978: owner fallback must not dereference a nil context or
	// expose validation/state results after cancellation.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	// Iter4168: the in-memory fallback has no durable replay ledger. Reject
	// keyed creation rather than silently dropping the idempotency contract.
	if req.RequestKey != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	// Iter4733: creation has no existing version to compare.
	if req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return domain.Campaign{}, ErrNotFound
	}
	req.OwnerAddress = owner.Hex()
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ownerCanManageTokenLocked(owner, req.TokenID) {
		return domain.Campaign{}, ErrNotFound
	}
	if _, exists := s.campaigns[campaign.ID]; exists {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	s.campaigns[campaign.ID] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_create", Actor: actor, Target: campaign.ID, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}
func (s *InMemoryAdminService) UpdateOwnerCampaign(ctx context.Context, owner common.Address, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4978: owner fallback must not dereference a nil context or
	// expose validation/state results after cancellation.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}

	// Iter4147: unsupported request keys must never be silently discarded.
	if req.RequestKey != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	// Iter4732: fallback cannot guarantee compare-and-swap semantics.
	// Reject an optimistic version rather than silently ignoring it.
	if req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}

	if ctx == nil {
		return domain.Campaign{}, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return domain.Campaign{}, ErrNotFound
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if strings.TrimSpace(req.ID) == "" {
		req.ID = id
	}
	if strings.TrimSpace(req.ID) != id {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	req.OwnerAddress = owner.Hex()
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, ok := s.campaigns[id]
	if !ok || previous.OwnerAddress != owner || !s.ownerCanManageTokenLocked(owner, previous.TokenID) || !s.ownerCanManageTokenLocked(owner, req.TokenID) {
		return domain.Campaign{}, ErrNotFound
	}
	campaign.CreatedAt = previous.CreatedAt
	campaign.UpdatedAt = s.now().UTC()
	// Iter4868: fallback owner updates must not regress persisted versions.
	if !campaign.UpdatedAt.After(previous.UpdatedAt) {
		campaign.UpdatedAt = previous.UpdatedAt.Add(time.Nanosecond)
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}
	s.campaigns[id] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_update", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}
func (s *InMemoryAdminService) DisableOwnerCampaign(ctx context.Context, owner common.Address, id, actor string) error {
	if ctx == nil {
		return errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return ErrNotFound
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	campaign, ok := s.campaigns[id]
	if !ok || campaign.OwnerAddress != owner || !campaign.Enabled || !s.ownerCanManageTokenLocked(owner, campaign.TokenID) {
		return ErrNotFound
	}
	campaign.Enabled = false
	campaign.UpdatedAt = s.now().UTC()
	// Iter4869: repeated disable also advances the owner campaign version.
	if !campaign.UpdatedAt.After(s.campaigns[id].UpdatedAt) {
		campaign.UpdatedAt = s.campaigns[id].UpdatedAt.Add(time.Nanosecond)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.campaigns[id] = campaign
	s.auditLog.Append(AuditEntry{Action: "campaign_disable", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return nil
}

func (s *SQLiteReadAdminService) ListOwnerCampaigns(ctx context.Context, owner common.Address, limit, offset int) ([]domain.Campaign, error) {
	// Iter4680: reject nil contexts before any read, mutation or fallback.
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if owner == (common.Address{}) {
		return nil, ErrNotFound
	}
	if ownerStore, ok := s.reads.(interface {
		ListCampaignsByOwner(context.Context, common.Address, int, int) ([]domain.Campaign, error)
	}); ok {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		campaigns, err := ownerStore.ListCampaignsByOwner(ctx, owner, limit, offset)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return campaigns, nil
	}
	if _, persistent := s.reads.(AuditStore); persistent {
		return nil, ErrAtomicAuditRequired
	}
	return s.fallback.ListOwnerCampaigns(ctx, owner, limit, offset)
}
func (s *SQLiteReadAdminService) ownerCanManageToken(ctx context.Context, owner common.Address, tokenID string) bool {
	if s.isReservedTokenID(tokenID) {
		return false
	}
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		// A persisted owner operation must not authorize against a transient
		// token when its adapter omits the durable catalog capability.
		if _, persistent := s.reads.(AuditStore); persistent {
			return false
		}
		s.fallback.mu.RLock()
		defer s.fallback.mu.RUnlock()
		return s.fallback.ownerCanManageTokenLocked(owner, tokenID)
	}
	token, err := store.GetFaucetToken(ctx, strings.TrimSpace(tokenID))
	return err == nil && token.Enabled && token.OwnerAddress == owner
}

func (s *SQLiteReadAdminService) CreateOwnerCampaign(ctx context.Context, owner common.Address, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4684: reject invalid requests before consulting persistent or fallback state.
	if err := adminContextPreflight4684(ctx); err != nil {
		return domain.Campaign{}, err
	}
	// Iter4733: creation has no existing version to compare.
	if req.ExpectedUpdatedAt != "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if ctx == nil {
		return domain.Campaign{}, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return domain.Campaign{}, ErrNotFound
	}
	if s.isReservedTokenID(req.TokenID) {
		return domain.Campaign{}, ErrNotFound
	}
	req.OwnerAddress = owner.Hex()
	if req.RequestKey != "" {
		if !domain.ValidTokenDisableReplayKey5086(req.RequestKey) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		keyed, ok := s.reads.(interface {
			CreateOwnerCampaignWithAuditKey(context.Context, common.Address, domain.Campaign, string, string) (domain.Campaign, error)
		})
		if !ok {
			return domain.Campaign{}, ErrAtomicAuditRequired
		}
		campaign, err := campaignFromRequest(req, s.now().UTC())
		if err != nil {
			return domain.Campaign{}, err
		}
		if err := ctx.Err(); err != nil {
			return domain.Campaign{}, err
		}
		created, err := keyed.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, actor, req.RequestKey)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		if isOwnerCampaignDuplicate5504(err) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		return created, err
	}
	if atomicStore, ok := s.reads.(interface {
		CreateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		campaign, err := campaignFromRequest(req, s.now().UTC())
		if err != nil {
			return domain.Campaign{}, err
		}
		// Iter4130: fail before calling an adapter that may ignore cancellation.
		if err := ctx.Err(); err != nil {
			return domain.Campaign{}, err
		}
		created, err := atomicStore.CreateOwnerCampaignWithAudit(ctx, owner, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		if isOwnerCampaignDuplicate5504(err) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		return created, err
	}
	// A read-then-create fallback cannot enforce ownership at the SQL write
	// boundary or commit its audit atomically. Fail closed for stores without
	// the owner-scoped transactional capability.
	return domain.Campaign{}, ErrInvalidCampaign
}
func (s *SQLiteReadAdminService) UpdateOwnerCampaign(ctx context.Context, owner common.Address, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	// Iter4680: reject nil contexts before any read, mutation or fallback.
	if ctx == nil {
		return domain.Campaign{}, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Campaign{}, err
	}

	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return domain.Campaign{}, ErrNotFound
	}
	{
		id = strings.TrimSpace(id)
		if strings.TrimSpace(req.ID) == "" {
			req.ID = id
		}
		if id == "" || req.ID != id {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		if s.isReservedTokenID(req.TokenID) {
			return domain.Campaign{}, ErrNotFound
		}
		campaign, err := campaignFromRequest(req, s.now().UTC())
		if err != nil {
			return domain.Campaign{}, err
		}
		campaign.OwnerAddress = owner
		if err := ctx.Err(); err != nil {
			return domain.Campaign{}, err
		}
		// Iter4137: never downgrade a supplied but blank CAS precondition
		// into an unversioned write, even for direct service callers.
		if req.ExpectedUpdatedAt != "" {
			version := strings.TrimSpace(req.ExpectedUpdatedAt)
			if _, err := time.Parse(time.RFC3339Nano, version); err != nil {
				return domain.Campaign{}, ErrInvalidCampaign
			}
		}
		// Iter4145: a request key is meaningful only with a CAS version and
		// a persistent atomic replay adapter. Never silently discard it.
		if req.RequestKey != "" {
			if !domain.ValidTokenDisableReplayKey5086(req.RequestKey) {
				return domain.Campaign{}, ErrInvalidCampaign
			}
			if strings.TrimSpace(req.ExpectedUpdatedAt) == "" {
				return domain.Campaign{}, ErrInvalidCampaign
			}
			keyed, ok := s.reads.(interface {
				UpdateOwnerCampaignWithAuditCASKey(context.Context, common.Address, domain.Campaign, string, string, string) (domain.Campaign, error)
			})
			if !ok {
				return domain.Campaign{}, ErrAtomicAuditRequired
			}
			updated, err := keyed.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, campaign, actor, strings.TrimSpace(req.ExpectedUpdatedAt), req.RequestKey)
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Campaign{}, ErrNotFound
			}
			return updated, err
		}
		if strings.TrimSpace(req.ExpectedUpdatedAt) != "" {
			cas, ok := s.reads.(interface {
				UpdateOwnerCampaignWithAuditCAS(context.Context, common.Address, domain.Campaign, string, string) (domain.Campaign, error)
			})
			if !ok {
				return domain.Campaign{}, ErrAtomicAuditRequired
			}
			updated, err := cas.UpdateOwnerCampaignWithAuditCAS(ctx, owner, campaign, actor, strings.TrimSpace(req.ExpectedUpdatedAt))
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Campaign{}, ErrNotFound
			}
			return updated, err
		}
		atomicStore, ok := s.reads.(interface {
			UpdateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
		})
		if !ok {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		updated, err := atomicStore.UpdateOwnerCampaignWithAudit(ctx, owner, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return updated, err
	}
}

// DisableOwnerCampaignKey provides durable replay when the SQLite adapter
// supports keyed transactions; unsupported adapters must fail closed.
func (s *SQLiteReadAdminService) DisableOwnerCampaignKey(ctx context.Context, owner common.Address, id, actor, requestKey string) error {
	// Iter4701: a canceled or nil request must never reach a durable keyed adapter.
	if err := adminContextPreflight4684(ctx); err != nil {
		return err
	}

	if ctx == nil {
		return errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter5513: canonicalize actor and campaign ID, never the replay key.
	actor = strings.TrimSpace(actor)
	id = strings.TrimSpace(id)
	// Never normalize an idempotency key: that would alias distinct requests.
	if actor == "" || id == "" {
		return ErrInvalidCampaign
	}
	if !domain.ValidTokenDisableReplayKey5086(requestKey) {
		return ErrAtomicAuditRequired
	}
	if owner == (common.Address{}) {
		return ErrNotFound
	}
	keyed, ok := s.reads.(interface {
		DisableOwnerCampaignWithAuditKey(context.Context, common.Address, string, string, string) error
	})
	if !ok {
		return ErrAtomicAuditRequired
	}
	err := keyed.DisableOwnerCampaignWithAuditKey(ctx, owner, id, actor, requestKey)
	if errors.Is(err, domain.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *SQLiteReadAdminService) DisableOwnerCampaign(ctx context.Context, owner common.Address, id, actor string) error {
	// Iter4680: reject nil contexts before any read, mutation or fallback.
	if ctx == nil {
		return errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return ErrNotFound
	}
	// Iter4129: a canceled HTTP request must not invoke an adapter that
	// may ignore cancellation and commit an owner mutation.
	if err := ctx.Err(); err != nil {
		return err
	}
	if atomicStore, ok := s.reads.(interface {
		DisableOwnerCampaignWithAudit(context.Context, common.Address, string, string) error
	}); ok {
		err := atomicStore.DisableOwnerCampaignWithAudit(ctx, owner, id, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// A non-atomic ownership check cannot authorize a subsequent disable.
	return ErrInvalidCampaign
}
