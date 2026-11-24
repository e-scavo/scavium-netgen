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
	ID           string `json:"id"`
	Name         string `json:"name"`
	TokenID      string `json:"token_id"`
	Scope        string `json:"scope"`
	BudgetWei    string `json:"budget_wei"`
	Enabled      bool   `json:"enabled"`
	StartsAt     string `json:"starts_at"`
	EndsAt       string `json:"ends_at"`
	OwnerAddress string `json:"owner_address"`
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
	// Serialize policy replacement with the full verification and commit.
	s.authorityMu.RLock()
	defer s.authorityMu.RUnlock()
	reader, chainID, confirmations, role := s.authorityReader, s.authorityChainID, s.authorityConfirmations, s.authorityRole
	if reader == nil || chainID <= 0 || confirmations == 0 {
		return errors.New("verified campaign activation unavailable")
	}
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
	// Keep the reserved-ID policy stable through the campaign lookup, RPC
	// verification and commit; a concurrent config refresh must wait.
	s.reservedMu.RLock()
	defer s.reservedMu.RUnlock()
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

// AddClaim inserts a claim into the in-memory store.  Used in tests and
// to seed the service with existing claim data.
func (s *InMemoryAdminService) AddClaim(c domain.Claim) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claims[c.ID] = c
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
		all = append(all, c)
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
		return nil, nil
	}
	end := len(all)
	if limit < len(all)-offset {
		end = offset + limit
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
	return c, ok, nil
}

func (s *InMemoryAdminService) SetMode(_ context.Context, mode, actor string) error {
	mode = strings.TrimSpace(mode)
	if !ValidMode(mode) {
		return ErrInvalidMode
	}

	s.mu.Lock()
	defer s.mu.Unlock()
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

func (s *InMemoryAdminService) BlocklistList(_ context.Context) ([]abuse.BlocklistEntry, error) {
	return s.blocklist.Entries(), nil
}

func (s *InMemoryAdminService) BlocklistAdd(_ context.Context, kt abuse.KeyType, value, reason, actor string) error {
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

func (s *InMemoryAdminService) BlocklistRemove(_ context.Context, kt abuse.KeyType, value, actor string) error {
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
	if s.reads == nil {
		return s.fallback.ListClaims(ctx, limit, offset)
	}
	return s.reads.ListAdminClaims(ctx, limit, offset)
}

func (s *SQLiteReadAdminService) GetClaim(ctx context.Context, id string) (domain.Claim, bool, error) {
	if s.reads == nil {
		return s.fallback.GetClaim(ctx, id)
	}
	claim, err := s.reads.GetClaim(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Claim{}, false, nil
		}
		return domain.Claim{}, false, err
	}
	return claim, true, nil
}

func (s *SQLiteReadAdminService) SetMode(ctx context.Context, mode, actor string) error {
	if err := s.fallback.SetMode(ctx, mode, actor); err != nil {
		return err
	}
	if s.reads == nil {
		return nil
	}
	audits, ok := s.reads.(AuditStore)
	if !ok {
		return nil
	}
	return audits.AppendAdminAudit(ctx, domain.AdminAuditEntry{
		Action:    "set_mode",
		Actor:     actor,
		Target:    "faucet",
		Detail:    mode,
		CreatedAt: s.now().UTC().Format(time.RFC3339),
	})
}

func (s *SQLiteReadAdminService) RetryClaim(ctx context.Context, id, actor string) error {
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
	if claim.Status != domain.ClaimStatusFailed && claim.Status != domain.ClaimStatusRejected {
		return ErrNotRetryable
	}
	control, ok := s.reads.(ControlStore)
	if !ok {
		return s.fallback.RetryClaim(ctx, id, actor)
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
		if latest.Status != domain.ClaimStatusFailed && latest.Status != domain.ClaimStatusRejected {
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

func (s *SQLiteReadAdminService) CancelClaim(ctx context.Context, id, actor string) error {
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
	if claim.Status == domain.ClaimStatusSent || claim.Status == domain.ClaimStatusConfirmed || claim.Status == domain.ClaimStatusSending || claim.Status == domain.ClaimStatusRejected {
		return ErrNotCancellable
	}
	control, ok := s.reads.(ControlStore)
	if !ok {
		return s.fallback.CancelClaim(ctx, id, actor)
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
		if latest.Status == domain.ClaimStatusSent || latest.Status == domain.ClaimStatusConfirmed || latest.Status == domain.ClaimStatusSending || latest.Status == domain.ClaimStatusRejected {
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
	if s.reads != nil {
		if blocklist, ok := s.reads.(BlocklistStore); ok {
			return blocklist.ListAdminBlocklist(ctx)
		}
	}
	return s.fallback.BlocklistList(ctx)
}

func (s *SQLiteReadAdminService) BlocklistAdd(ctx context.Context, kt abuse.KeyType, value, reason, actor string) error {
	if s.reads != nil {
		if blocklist, ok := s.reads.(BlocklistStore); ok {
			if atomicStore, ok := s.reads.(interface {
				AdminBlocklistAddWithAudit(context.Context, abuse.KeyType, string, string, string) error
			}); ok {
				return atomicStore.AdminBlocklistAddWithAudit(ctx, kt, value, reason, actor)
			}
			if err := blocklist.AdminBlocklistAdd(ctx, kt, value, reason); err != nil {
				return err
			}
			return s.appendAudit(ctx, AuditEntry{
				Action:    "blocklist_add",
				Actor:     actor,
				Target:    "blocklist",
				Detail:    string(kt),
				CreatedAt: s.now().UTC().Format(time.RFC3339),
			})
		}
	}
	return s.fallback.BlocklistAdd(ctx, kt, value, reason, actor)
}

func (s *SQLiteReadAdminService) BlocklistRemove(ctx context.Context, kt abuse.KeyType, value, actor string) error {
	if s.reads != nil {
		if blocklist, ok := s.reads.(BlocklistStore); ok {
			if atomicStore, ok := s.reads.(interface {
				AdminBlocklistRemoveWithAudit(context.Context, abuse.KeyType, string, string) error
			}); ok {
				return atomicStore.AdminBlocklistRemoveWithAudit(ctx, kt, value, actor)
			}
			if err := blocklist.AdminBlocklistRemove(ctx, kt, value); err != nil {
				return err
			}
			return s.appendAudit(ctx, AuditEntry{
				Action:    "blocklist_remove",
				Actor:     actor,
				Target:    "blocklist",
				Detail:    string(kt),
				CreatedAt: s.now().UTC().Format(time.RFC3339),
			})
		}
	}
	return s.fallback.BlocklistRemove(ctx, kt, value, actor)
}

func (s *SQLiteReadAdminService) RecentAuditLog(ctx context.Context, limit int) ([]AuditEntry, error) {
	if s.reads != nil {
		if audits, ok := s.reads.(AuditStore); ok {
			entries, err := audits.ListAdminAudit(ctx, limit)
			if err != nil {
				return nil, err
			}
			out := make([]AuditEntry, 0, len(entries))
			for _, entry := range entries {
				out = append(out, AuditEntry(entry))
			}
			return out, nil
		}
	}
	return s.fallback.RecentAuditLog(ctx, limit)
}

func (s *SQLiteReadAdminService) appendAudit(ctx context.Context, entry AuditEntry) error {
	if s.reads != nil {
		if audits, ok := s.reads.(AuditStore); ok {
			if err := audits.AppendAdminAudit(ctx, domain.AdminAuditEntry(entry)); err != nil {
				return err
			}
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
func TokenAuthMiddleware(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"admin_disabled","message":"admin api is not configured"}`))
			return
		}
		bearer := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if subtle.ConstantTimeCompare([]byte(bearer), []byte(token)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthorized","message":"invalid or missing admin token"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *InMemoryAdminService) RuntimePolicy(context.Context) (RuntimePolicyResponse, error) {
	s.mu.RLock()
	policy := domain.CopyRuntimePolicy(s.runtimePolicy)
	s.mu.RUnlock()
	return runtimePolicyResponse(policy, runtimePolicySource(policy)), nil
}

func (s *InMemoryAdminService) SetRuntimePolicy(_ context.Context, req SetRuntimePolicyRequest, actor string) (RuntimePolicyResponse, error) {
	policy, err := runtimePolicyFromRequest(req)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	s.mu.Lock()
	s.runtimePolicy = domain.CopyRuntimePolicy(policy)
	s.mu.Unlock()
	resp := runtimePolicyResponse(policy, runtimePolicySource(policy))
	s.auditLog.Append(AuditEntry{Action: "set_runtime_policy", Actor: actor, Target: "policy", Detail: runtimePolicySummary(resp), CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return resp, nil
}

func (s *InMemoryAdminService) ClearRuntimePolicy(_ context.Context, actor string) error {
	s.mu.Lock()
	s.runtimePolicy = domain.RuntimePolicy{}
	s.mu.Unlock()
	s.auditLog.Append(AuditEntry{Action: "clear_runtime_policy", Actor: actor, Target: "policy", CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return nil
}

func (s *SQLiteReadAdminService) RuntimePolicy(ctx context.Context) (RuntimePolicyResponse, error) {
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
		return s.fallback.RuntimePolicy(ctx)
	}
	policy, err := store.GetRuntimePolicy(ctx)
	if err != nil {
		return RuntimePolicyResponse{}, err
	}
	return runtimePolicyResponse(policy, runtimePolicySource(policy)), nil
}

func (s *SQLiteReadAdminService) SetRuntimePolicy(ctx context.Context, req SetRuntimePolicyRequest, actor string) (RuntimePolicyResponse, error) {
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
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
	store, ok := s.reads.(RuntimePolicyStore)
	if !ok {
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
	if req.CooldownSeconds < 0 || req.RateLimitIPPerHour < 0 || req.RateLimitAddrPerDay < 0 {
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

func (s *InMemoryAdminService) CreateCampaign(_ context.Context, req CampaignRequest, actor string) (domain.Campaign, error) {
	campaign, err := campaignFromRequest(req, s.now().UTC())
	if err != nil {
		return domain.Campaign{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.campaigns[campaign.ID]; exists {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	if campaign.Enabled && s.verifiedTokenLocked(campaign.TokenID) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	s.campaigns[campaign.ID] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_create", Actor: actor, Target: campaign.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}

func (s *InMemoryAdminService) UpdateCampaign(_ context.Context, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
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
	previous, exists := s.campaigns[id]
	if !exists {
		return domain.Campaign{}, ErrNotFound
	}
	if campaign.Enabled && (s.verifiedTokenLocked(campaign.TokenID) || s.verifiedTokenLocked(previous.TokenID)) {
		return domain.Campaign{}, ErrInvalidCampaign
	}
	campaign.CreatedAt = previous.CreatedAt
	campaign.UpdatedAt = s.now().UTC()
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
		return []domain.Campaign{}, nil
	}
	end := len(campaigns)
	if limit < len(campaigns)-offset {
		end = offset + limit
	}
	return campaigns[offset:end], nil
}

func (s *InMemoryAdminService) DisableCampaign(_ context.Context, id, actor string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	campaign, ok := s.campaigns[id]
	if !ok {
		return ErrNotFound
	}
	campaign.Enabled = false
	campaign.UpdatedAt = s.now().UTC()
	s.campaigns[id] = campaign
	s.auditLog.Append(AuditEntry{Action: "campaign_disable", Actor: actor, Target: id, CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return nil
}

func (s *InMemoryAdminService) CreateInvitationCode(_ context.Context, req InvitationCodeRequest, actor string) (domain.InvitationCode, error) {
	now := s.now().UTC()
	code := domain.InvitationCode{Code: strings.TrimSpace(req.Code), CampaignID: strings.TrimSpace(req.CampaignID), MaxUses: req.MaxUses, Enabled: req.Enabled, CreatedAt: now, UpdatedAt: now}
	if code.Code == "" || code.CampaignID == "" || code.MaxUses < 0 {
		return domain.InvitationCode{}, ErrInvalidCampaign
	}
	s.mu.Lock()
	defer s.mu.Unlock()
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

func (s *InMemoryAdminService) AddAllowlistEntry(_ context.Context, req AllowlistAddRequest, actor string) error {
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
	if _, ok := s.campaigns[entry.CampaignID]; !ok {
		return ErrInvalidCampaign
	}
	if s.allowlist[entry.CampaignID] == nil {
		s.allowlist[entry.CampaignID] = make(map[string]domain.CampaignAllowlistEntry)
	}
	if _, exists := s.allowlist[entry.CampaignID][entry.Address.Hex()]; !exists {
		s.allowlist[entry.CampaignID][entry.Address.Hex()] = entry
	}
	s.auditLog.Append(AuditEntry{Action: "campaign_allowlist_add", Actor: actor, Target: entry.CampaignID, CreatedAt: s.now().UTC().Format(time.RFC3339)})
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
	store, ok := s.reads.(CampaignStore)
	if !ok {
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
	if atomicStore, ok := s.reads.(interface {
		CreateCampaignWithAudit(context.Context, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		created, err := atomicStore.CreateCampaignWithAudit(ctx, campaign, actor)
		if isDuplicateOrConstraintError(err) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		return created, err
	}
	created, err := store.CreateCampaign(ctx, campaign)
	if err != nil {
		if isDuplicateOrConstraintError(err) {
			return domain.Campaign{}, ErrInvalidCampaign
		}
		return domain.Campaign{}, err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "campaign_create", Actor: actor, Target: created.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		if rollback, ok := store.(campaignRollbackStore); ok {
			_ = rollback.DeleteCampaign(ctx, created.ID)
		}
		return domain.Campaign{}, err
	}
	return created, nil
}

func (s *SQLiteReadAdminService) UpdateCampaign(ctx context.Context, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	store, ok := s.reads.(CampaignStore)
	if !ok {
		return s.fallback.UpdateCampaign(ctx, id, req, actor)
	}
	updater, ok := store.(campaignUpdateStore)
	if !ok {
		return s.fallback.UpdateCampaign(ctx, id, req, actor)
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
	if atomicStore, ok := s.reads.(interface {
		UpdateCampaignWithAudit(context.Context, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		updated, err := atomicStore.UpdateCampaignWithAudit(ctx, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return updated, err
	}
	updated, err := updater.UpdateCampaign(ctx, campaign)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return domain.Campaign{}, err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "campaign_update", Actor: actor, Target: updated.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_, _ = updater.UpdateCampaign(ctx, previous)
		return domain.Campaign{}, err
	}
	return updated, nil
}

func (s *SQLiteReadAdminService) ListCampaigns(ctx context.Context, limit, offset int) ([]domain.Campaign, error) {
	store, ok := s.reads.(CampaignStore)
	if !ok {
		return s.fallback.ListCampaigns(ctx, limit, offset)
	}
	return store.ListCampaigns(ctx, limit, offset)
}

func (s *SQLiteReadAdminService) DisableCampaign(ctx context.Context, id, actor string) error {
	store, ok := s.reads.(CampaignStore)
	if !ok {
		return s.fallback.DisableCampaign(ctx, id, actor)
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ErrInvalidCampaign
	}
	previous, getErr := store.GetCampaign(ctx, id)
	if getErr != nil {
		if errors.Is(getErr, domain.ErrNotFound) {
			return ErrNotFound
		}
		return getErr
	}
	// SQLite implements the disable and its audit in one transaction. A
	// best-effort compensating update is not sufficient when audit fails.
	if atomicStore, ok := s.reads.(interface {
		DisableCampaignWithAudit(context.Context, string, string) error
	}); ok {
		err := atomicStore.DisableCampaignWithAudit(ctx, id, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	updater, hasUpdater := store.(campaignUpdateStore)
	if hasUpdater {
		disabled := copyCampaign(previous)
		disabled.Enabled = false
		disabled.UpdatedAt = s.now().UTC()
		if _, err := updater.UpdateCampaign(ctx, disabled); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}
	} else {
		if err := store.DisableCampaign(ctx, id); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "campaign_disable", Actor: actor, Target: id, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		if hasUpdater {
			_, _ = updater.UpdateCampaign(ctx, previous)
		} else if rollback, ok := store.(campaignRollbackStore); ok {
			_ = rollback.SetCampaignEnabled(ctx, id, previous.Enabled)
		}
		return err
	}
	return nil
}

func (s *SQLiteReadAdminService) CreateInvitationCode(ctx context.Context, req InvitationCodeRequest, actor string) (domain.InvitationCode, error) {
	store, ok := s.reads.(CampaignStore)
	if !ok {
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
	created, err := store.CreateInvitationCode(ctx, code)
	if err != nil {
		if isDuplicateOrConstraintError(err) {
			return domain.InvitationCode{}, ErrInvalidCampaign
		}
		return domain.InvitationCode{}, err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "invitation_create", Actor: actor, Target: created.Code, Detail: created.CampaignID, CreatedAt: now.Format(time.RFC3339)}); err != nil {
		if rollback, ok := store.(campaignRollbackStore); ok {
			_ = rollback.DeleteInvitationCode(ctx, created.Code)
		}
		return domain.InvitationCode{}, err
	}
	return created, nil
}

func (s *SQLiteReadAdminService) AddAllowlistEntry(ctx context.Context, req AllowlistAddRequest, actor string) error {
	store, ok := s.reads.(CampaignStore)
	if !ok {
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
	existed, err := store.IsAddressAllowlisted(ctx, entry.CampaignID, entry.Address)
	if err != nil {
		return err
	}
	if err := store.AddCampaignAllowlistEntry(ctx, entry); err != nil {
		return err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "campaign_allowlist_add", Actor: actor, Target: entry.CampaignID, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		if !existed {
			if rollback, ok := store.(campaignRollbackStore); ok {
				_ = rollback.RemoveCampaignAllowlistEntry(ctx, entry.CampaignID, entry.Address)
			}
		}
		return err
	}
	return nil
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
			tokens = append(tokens, token)
		}
	}
	sort.SliceStable(tokens, func(i, j int) bool { return tokens[i].ID < tokens[j].ID })
	if offset >= len(tokens) {
		return []domain.FaucetTokenCatalogEntry{}, nil
	}
	// Clamp before addition: an untrusted offset may approach MaxInt.
	end := len(tokens)
	if limit < len(tokens)-offset {
		end = offset + limit
	}
	return append([]domain.FaucetTokenCatalogEntry(nil), tokens[offset:end]...), nil
}

func (s *InMemoryAdminService) CreateToken(_ context.Context, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.isReservedTokenIDLocked(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	if _, exists := s.dynamicTokens[token.ID]; exists {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	s.dynamicTokens[token.ID] = token
	s.auditLog.Append(AuditEntry{Action: "token_create", Actor: actor, Target: token.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return token, nil
}

// verifiedTokenLocked derives authority binding from the registration decision,
// not from mutable token metadata. Caller must hold s.mu.
func (s *InMemoryAdminService) verifiedTokenLocked(id string) bool {
	for _, reg := range s.tokenRegistrations {
		if reg.TokenID == id && reg.Status == domain.TokenRegistrationApproved &&
			(reg.Reason == "verified_owner_onchain" || reg.Reason == "verified_role_onchain") {
			return true
		}
	}
	return false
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

func (s *InMemoryAdminService) UpdateToken(_ context.Context, id string, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	req.ID = id
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.isReservedTokenIDLocked(id) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	previous, ok := s.dynamicTokens[id]
	if !ok {
		return domain.FaucetTokenCatalogEntry{}, ErrNotFound
	}
	if s.verifiedTokenLocked(id) {
		if token.Enabled || token.Type != previous.Type || token.Address != previous.Address ||
			token.OwnerAddress != previous.OwnerAddress || token.Symbol != previous.Symbol ||
			token.Name != previous.Name || token.Decimals != previous.Decimals {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
	}
	if !token.Enabled && s.activeTokenCampaignLocked(id) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
	}
	token.CreatedAt = previous.CreatedAt
	token.UpdatedAt = s.now().UTC()
	s.dynamicTokens[id] = token
	s.auditLog.Append(AuditEntry{Action: "token_update", Actor: actor, Target: id, CreatedAt: token.UpdatedAt.Format(time.RFC3339)})
	return token, nil
}
func (s *InMemoryAdminService) DisableToken(_ context.Context, id string, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, ok := s.dynamicTokens[id]
	if !ok {
		return ErrNotFound
	}
	if s.activeTokenCampaignLocked(id) {
		return ErrInvalidCampaign
	}
	token.Enabled = false
	token.UpdatedAt = s.now().UTC()
	s.dynamicTokens[id] = token
	s.auditLog.Append(AuditEntry{Action: "token_disable", Actor: actor, Target: id, CreatedAt: token.UpdatedAt.Format(time.RFC3339)})
	return nil
}

// CreatePendingTokenRegistration publishes a wallet-authenticated submission to
// the same registry consumed by admin review. The caller verifies wallet proof.
func (s *InMemoryAdminService) CreatePendingTokenRegistration(_ context.Context, reg domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if reg.ID == "" || reg.TokenID == "" || reg.Status != domain.TokenRegistrationPending ||
		s.isReservedTokenIDLocked(reg.TokenID) {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if _, exists := s.tokenRegistrations[reg.ID]; exists {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	if _, exists := s.dynamicTokens[reg.TokenID]; exists {
		return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
	}
	for _, existing := range s.tokenRegistrations {
		if existing.TokenID == reg.TokenID && existing.Status == domain.TokenRegistrationPending {
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
		}
	}
	s.tokenRegistrations[reg.ID] = reg
	s.auditLog.Append(AuditEntry{Action: "token_registration_submit", Actor: reg.OwnerAddress.Hex(), Target: reg.ID, Detail: reg.TokenID, CreatedAt: reg.CreatedAt.Format(time.RFC3339)})
	return reg, nil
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
			out = append(out, reg)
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
		return []domain.FaucetTokenRegistration{}, nil
	}
	end := len(out)
	if limit < len(out)-offset {
		end = offset + limit
	}
	return append([]domain.FaucetTokenRegistration(nil), out[offset:end]...), nil
}
func (s *InMemoryAdminService) ReviewTokenRegistration(_ context.Context, id string, req RegistrationReviewRequest, actor string) (domain.FaucetTokenRegistration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	reg.Status = status
	reg.Reason = strings.TrimSpace(req.Reason)
	reg.UpdatedAt = s.now().UTC()
	s.tokenRegistrations[id] = reg
	if status == domain.TokenRegistrationApproved {
		token := mustTokenFromRegistration(reg, s.now().UTC())
		if _, exists := s.dynamicTokens[token.ID]; exists {
			s.tokenRegistrations[id] = previous
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
		}
		s.dynamicTokens[token.ID] = token
	}
	s.auditLog.Append(AuditEntry{Action: "token_registration_review", Actor: actor, Target: id, Detail: string(status), CreatedAt: reg.UpdatedAt.Format(time.RFC3339)})
	return reg, nil
}

func (s *SQLiteReadAdminService) ListTokens(ctx context.Context, includeDisabled bool, limit, offset int) ([]domain.FaucetTokenCatalogEntry, error) {
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		return s.fallback.ListTokens(ctx, includeDisabled, limit, offset)
	}
	return store.ListFaucetTokens(ctx, includeDisabled, limit, offset)
}
func (s *SQLiteReadAdminService) CreateToken(ctx context.Context, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		return s.fallback.CreateToken(ctx, req, actor)
	}
	token, err := tokenFromRequest(req, s.now().UTC(), "admin")
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if s.isReservedTokenID(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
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
	created, err := store.CreateFaucetToken(ctx, token)
	if err != nil {
		if isDuplicateOrConstraintError(err) {
			return domain.FaucetTokenCatalogEntry{}, ErrInvalidCampaign
		}
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "token_create", Actor: actor, Target: created.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_ = store.DeleteFaucetToken(ctx, created.ID)
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return created, nil
}
func (s *SQLiteReadAdminService) UpdateToken(ctx context.Context, id string, req TokenRequest, actor string) (domain.FaucetTokenCatalogEntry, error) {
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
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
	if atomicStore, ok := s.reads.(interface {
		UpdateFaucetTokenWithAudit(context.Context, domain.FaucetTokenCatalogEntry, string) (domain.FaucetTokenCatalogEntry, error)
	}); ok {
		updated, err := atomicStore.UpdateFaucetTokenWithAudit(ctx, token, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return updated, err
	}
	updated, err := store.UpdateFaucetToken(ctx, token)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.FaucetTokenCatalogEntry{}, ErrNotFound
		}
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "token_update", Actor: actor, Target: updated.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_, _ = store.UpdateFaucetToken(ctx, prev)
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return updated, nil
}
func (s *SQLiteReadAdminService) DisableToken(ctx context.Context, id, actor string) error {
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		return s.fallback.DisableToken(ctx, id, actor)
	}
	if s.isReservedTokenID(id) {
		return ErrInvalidCampaign
	}
	prev, err := store.GetFaucetToken(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	// Persistent stores can disable and audit atomically; do not attempt to
	// restore a verified token through the ordinary (revalidation-blocked)
	// update path if the audit write fails.
	if atomicStore, ok := s.reads.(interface {
		DisableTokenWithAudit(context.Context, string, string) error
	}); ok {
		err := atomicStore.DisableTokenWithAudit(ctx, id, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := store.SetFaucetTokenEnabled(ctx, id, false); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := s.appendAudit(ctx, AuditEntry{Action: "token_disable", Actor: actor, Target: id, CreatedAt: s.now().UTC().Format(time.RFC3339)}); err != nil {
		_, _ = store.UpdateFaucetToken(ctx, prev)
		return err
	}
	return nil
}
func (s *SQLiteReadAdminService) ListTokenRegistrations(ctx context.Context, status string, limit, offset int) ([]domain.FaucetTokenRegistration, error) {
	store, ok := s.reads.(domain.FaucetTokenRegistrationStore)
	if !ok {
		return s.fallback.ListTokenRegistrations(ctx, status, limit, offset)
	}
	return store.ListTokenRegistrations(ctx, domain.TokenRegistrationStatus(strings.TrimSpace(status)), limit, offset)
}
func (s *SQLiteReadAdminService) ReviewTokenRegistration(ctx context.Context, id string, req RegistrationReviewRequest, actor string) (domain.FaucetTokenRegistration, error) {
	store, ok := s.reads.(domain.FaucetTokenRegistrationStore)
	if !ok {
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
		if status == domain.TokenRegistrationApproved && s.isReservedTokenID(previous.TokenID) {
			return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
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
	// cannot be committed together. Reject rather than compensate partial writes.
	return domain.FaucetTokenRegistration{}, ErrInvalidCampaign
}

func mustTokenFromRegistration(r domain.FaucetTokenRegistration, now time.Time) domain.FaucetTokenCatalogEntry {
	return domain.FaucetTokenCatalogEntry{ID: r.TokenID, Symbol: r.Symbol, Name: r.Name, Type: r.Type, Address: r.Address, Decimals: r.Decimals, AmountWei: r.AmountWei, DailyBudgetWei: r.DailyBudgetWei, Enabled: true, OwnerAddress: r.OwnerAddress, Source: "wallet_registration", CreatedAt: now, UpdatedAt: now}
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
		if c.OwnerAddress == owner {
			campaigns = append(campaigns, copyCampaign(c))
		}
	}
	s.mu.RUnlock()
	sort.SliceStable(campaigns, func(i, j int) bool {
		if campaigns[i].CreatedAt.Equal(campaigns[j].CreatedAt) {
			return campaigns[i].ID < campaigns[j].ID
		}
		return campaigns[i].CreatedAt.After(campaigns[j].CreatedAt)
	})
	if offset >= len(campaigns) {
		return []domain.Campaign{}, nil
	}
	end := len(campaigns)
	if limit < len(campaigns)-offset {
		end = offset + limit
	}
	return campaigns[offset:end], nil
}
func (s *InMemoryAdminService) CreateOwnerCampaign(_ context.Context, owner common.Address, req CampaignRequest, actor string) (domain.Campaign, error) {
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
	s.campaigns[campaign.ID] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_create", Actor: actor, Target: campaign.ID, CreatedAt: s.now().UTC().Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}
func (s *InMemoryAdminService) UpdateOwnerCampaign(_ context.Context, owner common.Address, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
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
	if !ok || previous.OwnerAddress != owner || !s.ownerCanManageTokenLocked(owner, req.TokenID) {
		return domain.Campaign{}, ErrNotFound
	}
	campaign.CreatedAt = previous.CreatedAt
	campaign.UpdatedAt = s.now().UTC()
	s.campaigns[id] = copyCampaign(campaign)
	s.auditLog.Append(AuditEntry{Action: "campaign_update", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return copyCampaign(campaign), nil
}
func (s *InMemoryAdminService) DisableOwnerCampaign(_ context.Context, owner common.Address, id, actor string) error {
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
	if !ok || campaign.OwnerAddress != owner {
		return ErrNotFound
	}
	campaign.Enabled = false
	campaign.UpdatedAt = s.now().UTC()
	s.campaigns[id] = campaign
	s.auditLog.Append(AuditEntry{Action: "campaign_disable", Actor: actor, Target: id, CreatedAt: campaign.UpdatedAt.Format(time.RFC3339)})
	return nil
}

func (s *SQLiteReadAdminService) ListOwnerCampaigns(ctx context.Context, owner common.Address, limit, offset int) ([]domain.Campaign, error) {
	if owner == (common.Address{}) {
		return nil, ErrNotFound
	}
	if ownerStore, ok := s.reads.(interface {
		ListCampaignsByOwner(context.Context, common.Address, int, int) ([]domain.Campaign, error)
	}); ok {
		return ownerStore.ListCampaignsByOwner(ctx, owner, limit, offset)
	}
	return s.fallback.ListOwnerCampaigns(ctx, owner, limit, offset)
}
func (s *SQLiteReadAdminService) ownerCanManageToken(ctx context.Context, owner common.Address, tokenID string) bool {
	if s.isReservedTokenID(tokenID) {
		return false
	}
	store, ok := s.reads.(domain.FaucetTokenCatalogStore)
	if !ok {
		s.fallback.mu.RLock()
		defer s.fallback.mu.RUnlock()
		return s.fallback.ownerCanManageTokenLocked(owner, tokenID)
	}
	token, err := store.GetFaucetToken(ctx, strings.TrimSpace(tokenID))
	return err == nil && token.Enabled && token.OwnerAddress == owner
}

func (s *SQLiteReadAdminService) CreateOwnerCampaign(ctx context.Context, owner common.Address, req CampaignRequest, actor string) (domain.Campaign, error) {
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
	if atomicStore, ok := s.reads.(interface {
		CreateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
		campaign, err := campaignFromRequest(req, s.now().UTC())
		if err != nil {
			return domain.Campaign{}, err
		}
		created, err := atomicStore.CreateOwnerCampaignWithAudit(ctx, owner, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		if isDuplicateOrConstraintError(err) {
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
	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return domain.Campaign{}, ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return domain.Campaign{}, ErrNotFound
	}
	if atomicStore, ok := s.reads.(interface {
		UpdateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
	}); ok {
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
		updated, err := atomicStore.UpdateOwnerCampaignWithAudit(ctx, owner, campaign, actor)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Campaign{}, ErrNotFound
		}
		return updated, err
	}
	// Do not authorize via a separate SELECT followed by an unrestricted
	// UPDATE: a concurrent owner change could invalidate the authorization.
	return domain.Campaign{}, ErrInvalidCampaign
}
func (s *SQLiteReadAdminService) DisableOwnerCampaign(ctx context.Context, owner common.Address, id, actor string) error {
	// Owner mutations must never persist an audit entry without an actor.
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ErrInvalidCampaign
	}

	if owner == (common.Address{}) {
		return ErrNotFound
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
