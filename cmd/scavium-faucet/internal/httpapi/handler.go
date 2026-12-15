package httpapi

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/frontend"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/ready"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/version"

	"github.com/ethereum/go-ethereum/common"
)

const requestIDHeader = "X-Request-ID"
const correlationIDHeader = "X-Correlation-ID"
const idempotencyKeyHeader = "Idempotency-Key"
const maxAdminListLimit = 500

type requestIDContextKey struct{}
type correlationIDContextKey struct{}

type healthResponse struct {
	Status        string                            `json:"status"`
	Time          string                            `json:"time"`
	UptimeSeconds int64                             `json:"uptime_seconds"`
	Build         observability.RuntimeMetricsBuild `json:"build"`
}

type ErrorEnvelope struct {
	Code      string         `json:"code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details"`
	RequestID string         `json:"request_id"`
}

type claimRequest struct {
	Address           string `json:"address"`
	TokenID           string `json:"token_id"`
	CampaignID        string `json:"campaign_id,omitempty"`
	InvitationCode    string `json:"invitation_code,omitempty"`
	WalletChallengeID string `json:"wallet_challenge_id,omitempty"`
	WalletSignature   string `json:"wallet_signature,omitempty"`
	CaptchaToken      string `json:"captcha_token"`
	AdmissionMode     string `json:"admission_mode,omitempty"`
	Fingerprint       string `json:"fingerprint"`
	Honeypot          string `json:"website,omitempty"`
}

// adminRuntimeResponse aggregates admin-plane runtime visibility without
// changing existing public or admin endpoint contracts.
type walletChallengeRequest struct {
	Address string `json:"address"`
}

type adminRuntimeResponse struct {
	Time      string                               `json:"time"`
	Dashboard admin.DashboardResponse              `json:"dashboard"`
	Readiness ready.Result                         `json:"readiness"`
	Metrics   observability.RuntimeMetricsSnapshot `json:"metrics"`
	Wallet    AdminWalletRuntime                   `json:"wallet"`
}

// AdminWalletRuntime exposes operator-safe wallet state behind admin auth only.
type AdminWalletRuntime struct {
	Enabled          bool                      `json:"enabled"`
	Status           string                    `json:"status"`
	Address          string                    `json:"address,omitempty"`
	NativeBalanceWei string                    `json:"native_balance_wei,omitempty"`
	PendingNonce     uint64                    `json:"pending_nonce,omitempty"`
	Tokens           []AdminWalletTokenRuntime `json:"tokens,omitempty"`
	Error            string                    `json:"error,omitempty"`
}

// AdminWalletTokenRuntime exposes configured token balances without secrets.
type AdminWalletTokenRuntime struct {
	TokenID    string `json:"token_id"`
	Symbol     string `json:"symbol"`
	Type       string `json:"type"`
	Address    string `json:"address,omitempty"`
	BalanceWei string `json:"balance_wei,omitempty"`
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
}

// WalletRuntimeProvider returns admin-safe wallet visibility.
type WalletRuntimeProvider interface {
	WalletRuntime(context.Context) AdminWalletRuntime
}

// Dependencies groups the services and settings required to build the HTTP API.
type Dependencies struct {
	OwnerLifecycle6572 *sqlite.OwnerLifecycle6572
	ReadinessChecks    []ready.Check
	ReadService        faucet.ReadService
	VersionInfo        version.Info
	AdminService       admin.AdminService
	// Separate privileged SQLite-only mutation capability; nil means disabled.
	ExtraordinaryRevocationStore interface {
		RevokeVerifiedTokenWithApproval5343(context.Context, uint64, ed25519.PublicKey, revocationauthority.Authorization, []byte, time.Time) error
	}
	ExtraordinaryApproverKey ed25519.PublicKey
	// Optional, explicitly configured secondary approver during key rotation.
	ExtraordinaryApproverNextKey ed25519.PublicKey
	ExtraordinaryChainID         uint64
	CanonicalAlertReader         CanonicalAlertReader2952
	// AdminToken is the bearer token required for admin endpoints.
	// If empty, admin endpoints respond 503 (disabled).
	// Never log this value.
	AdminToken string
	// AdminRoleTokens optionally enables distinct admin/operator/viewer credentials.
	// When unset, the legacy AdminToken continues to grant admin-only access.
	AdminRoleTokens map[admin.Role]string
	// TrustedProxy enables X-Forwarded-For/X-Real-IP processing when RemoteAddr
	// matches this proxy address.
	TrustedProxy string
	// CORSOrigins lists exact origins allowed for public API CORS.
	// Empty means CORS is disabled and no CORS headers are emitted.
	CORSOrigins []string
	// WalletAllowedOrigins lists exact application origins allowed to use wallet proof endpoints. Empty disables this defense-in-depth check.
	WalletAllowedOrigins []string
	// Logger receives production-safe request logs when provided.
	Logger *observability.Logger
	// Metrics receives lightweight in-process runtime counters when provided.
	Metrics *observability.RuntimeMetrics
	// WalletRuntimeProvider exposes wallet balance/nonce state behind admin auth.
	WalletRuntimeProvider WalletRuntimeProvider
	// Owner-only read-only financing and confirmed-deposit registration.
	CampaignFunding6562 *funding.Processor
}

// NewHandler builds the public and admin HTTP routes for the faucet service.
func NewHandler(deps Dependencies) http.Handler {
	if deps.ReadinessChecks == nil {
		deps.ReadinessChecks = ready.DefaultChecks()
	}
	if deps.ReadService == nil {
		deps.ReadService = faucet.NewInMemoryReadService(configDefaults())
	}
	if deps.VersionInfo == (version.Info{}) {
		deps.VersionInfo = version.Current()
	}
	if deps.Metrics == nil {
		deps.Metrics = observability.NewRuntimeMetrics(deps.VersionInfo)
	}
	if deps.AdminService == nil {
		deps.AdminService = admin.NewInMemoryAdminService()
	}
	// Share the same pending registration registry with Wallet and Admin when
	// running without SQLite. Do not replace a custom sink with a store that
	// cannot accept registrations.
	if read, ok := deps.ReadService.(*faucet.InMemoryReadService); ok {
		if sink, ok := deps.AdminService.(faucet.TokenRegistrationSink); ok {
			read.BindTokenRegistrationSinkIfUnset(sink)
		}
	}

	// Both aliases share one bounded issuance budget.
	challengeHandler6567 := limitWalletChallenges6567(handleWalletChallenge(deps.ReadService, deps.WalletAllowedOrigins, deps.Logger), newWalletChallengeLimiter6567(), deps.TrustedProxy)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth(deps.Metrics))
	mux.HandleFunc("/ready", handleReady(deps.ReadinessChecks))
	mux.HandleFunc("/api/v1/status", handleFaucetStatus(deps.ReadService))
	mux.HandleFunc("/api/v1/config", handleFaucetConfig(deps.ReadService, deps.OwnerLifecycle6572))
	mux.HandleFunc("/api/v1/tokens", handleFaucetTokens(deps.ReadService))
	mux.HandleFunc("/api/v1/campaigns/compatibility", handlePublicCampaignCompatibility6564(deps.ReadService))
	mux.HandleFunc("/api/v1/catalog/tokens", handleDiscovery6569(deps.ReadService, "tokens"))
	mux.HandleFunc("/api/v1/catalog/campaigns", handleDiscovery6569(deps.ReadService, "campaigns"))
	mux.HandleFunc("/api/v1/wallet/tokens", ownerLifecycleWallet6572(deps, handleOwnerCatalog6569(deps.ReadService, deps.WalletAllowedOrigins, "tokens", "")))
	mux.HandleFunc("/api/v1/wallet/tokens/", ownerLifecycleWallet6572(deps, handleOwnerTokenPath6569(deps.ReadService, deps.WalletAllowedOrigins, "/api/v1/wallet/tokens/")))
	mux.HandleFunc("/api/v1/wallet/token-registrations", handleOwnerCatalog6569(deps.ReadService, deps.WalletAllowedOrigins, "registrations", ""))
	mux.HandleFunc("/api/v1/wallet/token-registrations/", handleRegistrationReverify6571(deps.ReadService, deps.WalletAllowedOrigins, "/api/v1/wallet/token-registrations/", deps.Logger))
	mux.HandleFunc("/api/v1/wallet/challenge", challengeHandler6567)
	mux.HandleFunc("/api/v1/wallet/tokens/register", handleWalletTokenRegistration(deps.ReadService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger))
	mux.HandleFunc("/api/v1/wallet/campaigns", ownerLifecycleWallet6572(deps, handleWalletOwnerCampaigns(deps.ReadService, deps.AdminService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger)))
	mux.HandleFunc("/api/v1/wallet/campaigns/", ownerLifecycleWallet6572(deps, routeWalletFunding6562(deps.ReadService, deps.AdminService, deps.TrustedProxy, deps.WalletAllowedOrigins, "/api/v1/wallet/campaigns/", deps.CampaignFunding6562, deps.Logger)))
	mux.HandleFunc("/api/v1/claim-result", handleClaimResult6568(deps.ReadService))
	mux.HandleFunc("/api/v1/claim", handleCreateClaim(deps.ReadService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger, deps.Metrics))
	mux.HandleFunc("/api/v1/claim/", handleGetClaim(deps.ReadService, "/api/v1/claim/"))
	mux.HandleFunc("/api/v1/address/", handleAddressDispatch(deps.ReadService, "/api/v1/address/", "/status"))
	mux.HandleFunc("/api/v1/faucet/status", handleFaucetStatus(deps.ReadService))
	mux.HandleFunc("/api/v1/faucet/config", handleFaucetConfig(deps.ReadService, deps.OwnerLifecycle6572))
	mux.HandleFunc("/api/v1/faucet/tokens", handleFaucetTokens(deps.ReadService))
	mux.HandleFunc("/api/v1/faucet/campaigns/compatibility", handlePublicCampaignCompatibility6564(deps.ReadService))
	mux.HandleFunc("/api/v1/faucet/catalog/tokens", handleDiscovery6569(deps.ReadService, "tokens"))
	mux.HandleFunc("/api/v1/faucet/catalog/campaigns", handleDiscovery6569(deps.ReadService, "campaigns"))
	mux.HandleFunc("/api/v1/faucet/wallet/tokens", ownerLifecycleWallet6572(deps, handleOwnerCatalog6569(deps.ReadService, deps.WalletAllowedOrigins, "tokens", "")))
	mux.HandleFunc("/api/v1/faucet/wallet/tokens/", ownerLifecycleWallet6572(deps, handleOwnerTokenPath6569(deps.ReadService, deps.WalletAllowedOrigins, "/api/v1/faucet/wallet/tokens/")))
	mux.HandleFunc("/api/v1/faucet/wallet/token-registrations", handleOwnerCatalog6569(deps.ReadService, deps.WalletAllowedOrigins, "registrations", ""))
	mux.HandleFunc("/api/v1/faucet/wallet/token-registrations/", handleRegistrationReverify6571(deps.ReadService, deps.WalletAllowedOrigins, "/api/v1/faucet/wallet/token-registrations/", deps.Logger))
	mux.HandleFunc("/api/v1/faucet/wallet/challenge", challengeHandler6567)
	mux.HandleFunc("/api/v1/faucet/wallet/tokens/register", handleWalletTokenRegistration(deps.ReadService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger))
	mux.HandleFunc("/api/v1/faucet/wallet/campaigns", ownerLifecycleWallet6572(deps, handleWalletOwnerCampaigns(deps.ReadService, deps.AdminService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger)))
	mux.HandleFunc("/api/v1/faucet/wallet/campaigns/", ownerLifecycleWallet6572(deps, routeWalletFunding6562(deps.ReadService, deps.AdminService, deps.TrustedProxy, deps.WalletAllowedOrigins, "/api/v1/faucet/wallet/campaigns/", deps.CampaignFunding6562, deps.Logger)))
	mux.HandleFunc("/api/v1/faucet/claim-result", handleClaimResult6568(deps.ReadService))
	mux.HandleFunc("/api/v1/faucet/claim", handleCreateClaim(deps.ReadService, deps.TrustedProxy, deps.WalletAllowedOrigins, deps.Logger, deps.Metrics))
	mux.HandleFunc("/api/v1/faucet/claim/", handleGetClaim(deps.ReadService, "/api/v1/faucet/claim/"))
	mux.HandleFunc("/api/v1/faucet/address/", handleAddressDispatch(deps.ReadService, "/api/v1/faucet/address/", "/eligibility"))
	for _, prefix := range []string{"/api/v1/", "/api/v1/faucet/"} {
		mux.HandleFunc(prefix+"wallet/intent-challenge", ownerLifecycleWallet6572(deps, handleNotFound))
		mux.HandleFunc(prefix+"wallet/operations/", ownerLifecycleWallet6572(deps, handleNotFound))
	}
	mux.HandleFunc("/api/v1/version", handleVersion(deps.VersionInfo))
	// Unknown /api/ paths get a JSON 404; everything else is served by the frontend.
	mux.HandleFunc("/api/", handleNotFound)
	mux.Handle("/", frontend.Handler())

	// Admin routes — all protected by bearer-token auth.
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("/api/v1/admin/owner-lifecycle/", ownerLifecycleAdmin6572(deps))
	adminMux.HandleFunc("/api/v1/admin/whoami", handleAdminWhoAmI6519)
	adminMux.HandleFunc("/api/v1/admin/dashboard", handleAdminDashboard(deps.AdminService))
	adminMux.HandleFunc("/api/v1/admin/canonical-alerts", handleAdminCanonicalAlerts2952(deps.CanonicalAlertReader))
	adminMux.HandleFunc("/api/v1/admin/canonical-alerts/summary", handleAdminCanonicalAlertSummary2956(deps.CanonicalAlertReader))
	adminMux.HandleFunc("/api/v1/admin/canonical-audit/health", handleAdminCanonicalAuditHealth2959(deps.CanonicalAlertReader))
	adminMux.HandleFunc("/api/v1/admin/runtime", handleAdminRuntime(deps.AdminService, deps.ReadinessChecks, deps.Metrics, deps.WalletRuntimeProvider))
	adminMux.HandleFunc("/api/v1/admin/wallet", handleAdminWallet(deps.WalletRuntimeProvider))
	adminMux.HandleFunc("/api/v1/admin/tokens", handleAdminTokens(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/publication", handleAdminPublication6569(deps.ReadService, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/verified-revocation", handleVerifiedRevocation5352(deps))
	adminMux.HandleFunc("/api/v1/admin/tokens/", ownerLifecycleLegacyAdmin6572(deps, "token", handleAdminTokenDispatch(deps.AdminService, deps.Logger, deps.TrustedProxy, "/api/v1/admin/tokens/")))
	adminMux.HandleFunc("/api/v1/admin/token-registrations", handleAdminTokenRegistrations(deps.AdminService))
	adminMux.HandleFunc("/api/v1/admin/token-registrations/", handleAdminTokenRegistrationDispatch(deps.AdminService, deps.Logger, deps.TrustedProxy, "/api/v1/admin/token-registrations/"))
	adminMux.HandleFunc("/api/v1/admin/queue", handleAdminQueue(deps.AdminService))
	adminMux.HandleFunc("/api/v1/admin/queue/", handleAdminQueueDispatch(deps.AdminService, deps.Logger, deps.TrustedProxy, "/api/v1/admin/queue/"))
	adminMux.HandleFunc("/api/v1/admin/metrics", handleAdminMetrics(deps.Metrics))
	adminMux.HandleFunc("/api/v1/admin/metrics/prometheus", handleAdminPrometheusMetrics(deps.Metrics))
	adminMux.HandleFunc("/api/v1/admin/claims", handleAdminListClaims(deps.AdminService))
	adminMux.HandleFunc("/api/v1/admin/claim/", handleAdminClaimDispatch(deps.AdminService, deps.Logger, deps.TrustedProxy, "/api/v1/admin/claim/"))
	adminMux.HandleFunc("/api/v1/admin/faucet/mode", handleAdminSetMode(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/policy", handleAdminPolicy(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/blocklist", handleAdminBlocklist(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/campaigns", handleAdminCampaigns(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/campaigns/export.csv", handleAdminCampaignsCSV(deps.AdminService))
	adminMux.HandleFunc("/api/v1/admin/campaigns/", ownerLifecycleLegacyAdmin6572(deps, "campaign", handleAdminCampaignDispatch(deps.AdminService, deps.Logger, deps.TrustedProxy, "/api/v1/admin/campaigns/")))
	adminMux.HandleFunc("/api/v1/admin/invitations", handleAdminInvitations(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/allowlist", handleAdminAllowlist(deps.AdminService, deps.Logger, deps.TrustedProxy))
	adminMux.HandleFunc("/api/v1/admin/audit", handleAdminAuditLog(deps.AdminService))
	// Iter5285: an explicitly configured admin-role credential is also a
	// role-auth configuration, even without operator/viewer credentials.
	// Previously admin-only role-token deployments silently fell back to the
	// legacy empty AdminToken and disabled the entire admin API.
	if deps.AdminRoleTokens[admin.RoleAdmin] != "" || deps.AdminRoleTokens[admin.RoleOperator] != "" || deps.AdminRoleTokens[admin.RoleViewer] != "" {
		roleTokens := make(map[admin.Role]string, len(deps.AdminRoleTokens)+1)
		for role, token := range deps.AdminRoleTokens {
			roleTokens[role] = token
		}
		if deps.AdminToken != "" {
			roleTokens[admin.RoleAdmin] = deps.AdminToken
		}
		mux.Handle("/api/v1/admin/", admin.RoleAuthMiddleware(roleTokens, adminMux))
	} else {
		mux.Handle("/api/v1/admin/", admin.TokenAuthMiddleware(deps.AdminToken, adminMux))
	}

	var handler http.Handler = mux
	if deps.Logger != nil {
		handler = RequestLoggingMiddleware(handler, deps.Logger, deps.TrustedProxy)
	}
	return RequestIDMiddleware(SecurityHeadersMiddleware(CORSHandler(RequestBodyLimitMiddleware(handler), deps.CORSOrigins)))
}

func handleHealth(metrics *observability.RuntimeMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		now := time.Now().UTC()
		snapshot := metrics.Snapshot(now)
		WriteJSON(w, http.StatusOK, healthResponse{
			Status:        "ok",
			Time:          now.Format(time.RFC3339),
			UptimeSeconds: snapshot.UptimeSeconds,
			Build:         snapshot.Build,
		})
	}
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, http.StatusNotFound, "not_found", "not found", nil)
}

func handleReady(checks []ready.Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		result := ready.Evaluate(r.Context(), checks)
		statusCode := http.StatusOK
		if result.Status != ready.StatusOK {
			statusCode = http.StatusServiceUnavailable
		}

		WriteJSON(w, statusCode, result)
	}
}

func handleVersion(info version.Info) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		WriteJSON(w, http.StatusOK, info)
	}
}

func handleFaucetStatus(readService faucet.ReadService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		status, err := readService.Status(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "status_unavailable", "status unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, status)
	}
}

func handleFaucetConfig(readService faucet.ReadService, lifecycle ...*sqlite.OwnerLifecycle6572) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		cfg, err := readService.Config(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "config_unavailable", "config unavailable", nil)
			return
		}
		if len(lifecycle) > 0 && lifecycle[0] != nil {
			cfg.OwnerEconomicLifecycle6572 = lifecycle[0].Capability(r.Context())
		}
		WriteJSON(w, http.StatusOK, cfg)
	}
}

func handleFaucetTokens(readService faucet.ReadService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		tokens, err := readService.Tokens(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "tokens_unavailable", "tokens unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{
			"tokens": tokens,
		})
	}
}

func handleAddressDispatch(readService faucet.ReadService, prefix, statusSuffix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/history") {
			handleAddressHistory(readService, prefix, "/history").ServeHTTP(w, r)
			return
		}
		handleAddressStatus(readService, prefix, statusSuffix).ServeHTTP(w, r)
	}
}

func handleAddressHistory(readService faucet.ReadService, prefix, suffix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reject malformed resources before checking the verb, so an invalid
		// address route cannot advertise an available operation via 405.
		addressText, ok := pathMiddle(r.URL.Path, prefix, suffix)
		if !ok {
			handleNotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		address, err := domain.ValidateAddress(addressText)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", map[string]any{
				"reason": err.Error(),
			})
			return
		}

		limit, offset, ok := paginationParams(w, r)
		if !ok {
			return
		}
		history, err := readService.AddressHistory(r.Context(), address, limit, offset)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "address_history_unavailable", "address history unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, history)
	}
}

func paginationParams(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, err := intQueryParam(r, "limit", 25)
	if err != nil {
		WriteError(w, r, http.StatusBadRequest, "invalid_pagination", "invalid pagination", map[string]any{"field": "limit"})
		return 0, 0, false
	}
	offset, err := intQueryParam(r, "offset", 0)
	if err != nil {
		WriteError(w, r, http.StatusBadRequest, "invalid_pagination", "invalid pagination", map[string]any{"field": "offset"})
		return 0, 0, false
	}
	if limit < 0 || offset < 0 {
		WriteError(w, r, http.StatusBadRequest, "invalid_pagination", "invalid pagination", nil)
		return 0, 0, false
	}
	return limit, offset, true
}

func intQueryParam(r *http.Request, key string, fallback int) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	return value, nil
}

func handleAddressStatus(readService faucet.ReadService, prefix, suffix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reject malformed resources before checking the verb, so an invalid
		// address route cannot advertise an available operation via 405.
		addressText, ok := pathMiddle(r.URL.Path, prefix, suffix)
		if !ok {
			handleNotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		address, err := domain.ValidateAddress(addressText)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", map[string]any{
				"reason": err.Error(),
			})
			return
		}

		// Iter5614: the Wallet eligibility endpoint and the claim writer must
		// reject the same unspendable zero recipient. Do not query the store
		// or return a 200 eligibility document for an unusable address.
		if address == (common.Address{}) {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", nil)
			return
		}

		status, err := readService.AddressStatus(r.Context(), address)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "address_status_unavailable", "address status unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, status)
	}
}

func handleWalletChallenge(readService faucet.ReadService, walletAllowedOrigins []string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if !allowWalletOrigin(w, r, walletAllowedOrigins) {
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		// 5494: do not ask any adapter to create a challenge after the
		// caller has already canceled the request.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_challenge_unavailable", "wallet challenge unavailable", nil)
			return
		}
		var body walletChallengeRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		address, err := domain.ValidateAddress(body.Address)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", map[string]any{"reason": err.Error()})
			return
		}
		// Iter5534: a zero address has no EVM private key and cannot satisfy
		// the returned signature challenge. Reject before allocating a durable
		// challenge, while preserving the general address-parser contract.
		if address == (common.Address{}) {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", nil)
			return
		}
		started6560 := time.Now()
		issueCtx, issueTrace := domain.WithWalletChallengeIssueTrace6571(r.Context())
		challenge, err := readService.CreateWalletChallenge(issueCtx, faucet.WalletChallengeRequest{Address: address})
		if issueTrace.PrewriteBusy > 0 && len(loggers) > 0 && loggers[0] != nil {
			loggers[0].Info("wallet challenge reservation timing 6571", map[string]any{"request_id": walletSafeRequestID6560(RequestID(r)), "attempts": issueTrace.Attempts, "prewrite_busy": issueTrace.PrewriteBusy, "reservation_ms": issueTrace.ReservationTime.Milliseconds(), "writer_returned_success": err == nil})
		}
		if err != nil {
			walletInfraDiagnostic6560(loggers, r, "challenge.create", err, time.Since(started6560))
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_challenge_unavailable", "wallet challenge unavailable", nil)
			return
		}
		// A nonconforming adapter may return success after cancellation.
		// Never acknowledge the now-canceled request as successful.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_challenge_unavailable", "wallet challenge unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusCreated, challenge)
	}
}

func allowWalletOrigin(w http.ResponseWriter, r *http.Request, allowed []string) bool {
	allowed = normalizeOrigins(allowed)
	if len(allowed) == 0 {
		return true
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	for _, candidate := range allowed {
		if origin == candidate {
			return true
		}
	}
	WriteError(w, r, http.StatusForbidden, "origin_not_allowed", "origin not allowed", nil)
	return false
}

func normalizeOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func handleCreateClaim(readService faucet.ReadService, trustedProxy string, walletAllowedOrigins []string, logger *observability.Logger, metrics *observability.RuntimeMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		if !requireJSONContentType(w, r) {
			return
		}

		var body claimRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}

		if !faucet.ValidClaimAdmissionMode6567(body.AdmissionMode) {
			WriteError(w, r, http.StatusBadRequest, "invalid_claim_admission_mode", "invalid claim admission mode", nil)
			return
		}
		if walletProofRequested(body) && !allowWalletOrigin(w, r, walletAllowedOrigins) {
			return
		}

		address, err := domain.ValidateAddress(body.Address)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", map[string]any{
				"reason": err.Error(),
			})
			return
		}

		// Iter5536: never allow a zero payout recipient into the claim
		// queue. The address parser remains backward-compatible for other APIs.
		if address == (common.Address{}) {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", nil)
			return
		}

		// Iter3712: reject malformed accounting identities at the HTTP boundary
		// instead of silently rewriting their token/campaign/invitation scope.
		if body.TokenID != strings.TrimSpace(body.TokenID) ||
			body.CampaignID != strings.TrimSpace(body.CampaignID) ||
			body.InvitationCode != strings.TrimSpace(body.InvitationCode) {
			WriteError(w, r, http.StatusBadRequest, "noncanonical_claim_identity", "noncanonical claim identity", nil)
			return
		}

		// Iter5540: a repeated or noncanonical payout key cannot silently
		// select one header value or reach an adapter with different rules.
		// Preserve the historical trimming of one well-formed public key.
		claimKey, keyOK := publicClaimIdempotencyKey5540(r)
		if !keyOK {
			WriteError(w, r, http.StatusBadRequest, "invalid_request_key", "invalid idempotency key", nil)
			return
		}

		claimRequest := faucet.ClaimRequest{
			Address:           address,
			TokenID:           strings.TrimSpace(body.TokenID),
			IdempotencyKey:    claimKey,
			RemoteIP:          iputil.RealIP(r, trustedProxy),
			UserAgent:         r.UserAgent(),
			CaptchaToken:      strings.TrimSpace(body.CaptchaToken),
			AdmissionMode:     body.AdmissionMode,
			BrowserRequest:    browserClaimRequest6567(r),
			Fingerprint:       strings.TrimSpace(body.Fingerprint),
			Honeypot:          strings.TrimSpace(body.Honeypot),
			CampaignID:        strings.TrimSpace(body.CampaignID),
			InvitationCode:    strings.TrimSpace(body.InvitationCode),
			WalletChallengeID: strings.TrimSpace(body.WalletChallengeID),
			WalletSignature:   strings.TrimSpace(body.WalletSignature),
		}

		claimDiag6488 := newClaimDiagnosticTrace6488()
		claimCtx6488 := faucet.WithClaimStageObserver(r.Context(), claimDiag6488.observe)
		claim, err := readService.CreateClaim(claimCtx6488, claimRequest)
		// 5551: a storage adapter may commit then cancel (or cancel while
		// returning an error). Never advertise a successful live claim or
		// count a client disconnect as an ordinary rejection. If the commit
		// happened, the durable claim remains discoverable by its request key.
		if r.Context().Err() != nil {
			// 6568: retain known committed identity even when cancellation
			// suppresses success; the response remains 503 and never retries.
			if writeClaimCommittedError6568(w, r, err, logger, claimDiag6488) {
				return
			}
			// A canceled request can have committed before the cancellation.
			// Log a safe diagnostic but never claim that it was rejected.
			if logger != nil {
				fields := claimLogFields(r, claimRequest)
				for k, v := range claimDiag6488.fields() {
					fields[k] = v
				}
				logger.Error("claim outcome unconfirmed", fields)
			}
			WriteError(w, r, http.StatusServiceUnavailable, "claim_unavailable", "claim unavailable", nil)
			return
		}
		if err != nil {
			// Iter6568: postcommit infrastructure failures are not claim
			// rejections. Preserve the committed identity for read-only recovery
			// and do not increment the rejected counter for an accepted intent.
			if writeClaimCommittedError6568(w, r, err, logger, claimDiag6488) {
				return
			}
			metricCode := claimMetricCode(err)
			metrics.IncClaimRejectedForToken(observedMetricsTokenID(claimRequest.TokenID, metricCode), metricCode)
			logClaimRejected(logger, r, claimRequest, err, claimDiag6488)
			handleCreateClaimError(w, r, err)
			return
		}

		metrics.IncClaimAcceptedForToken(observedRequestTokenID(claimRequest.TokenID))
		logClaimAccepted(logger, r, claimRequest, claim, claimDiag6488)
		WriteJSON(w, http.StatusAccepted, claim)
	}
}

// publicClaimIdempotencyKey5540 keeps the optional public claim key distinct
// from the mandatory admin mutation key. Only one header is accepted; a blank
// explicit header is not the same thing as omitting the header entirely.
func publicClaimIdempotencyKey5540(r *http.Request) (string, bool) {
	values := r.Header.Values(idempotencyKeyHeader)
	if len(values) == 0 {
		return "", true
	}
	if len(values) != 1 {
		return "", false
	}
	key := strings.TrimSpace(values[0])
	return key, validAdminIdempotencyKey4270(key)
}

func walletProofRequested(body claimRequest) bool {
	return strings.TrimSpace(body.WalletChallengeID) != "" || strings.TrimSpace(body.WalletSignature) != ""
}

func handleCreateClaimError(w http.ResponseWriter, r *http.Request, err error) {
	details := claimErrorDetails(err)
	switch {
	case errors.Is(err, faucet.ErrFaucetUnavailable):
		WriteError(w, r, http.StatusServiceUnavailable, "faucet_unavailable", "faucet unavailable", details)
	case errors.Is(err, faucet.ErrCaptchaFailed):
		WriteError(w, r, http.StatusUnprocessableEntity, "captcha_failed", "captcha failed", details)
	case errors.Is(err, faucet.ErrClaimRejected):
		WriteError(w, r, http.StatusForbidden, "claim_rejected", "claim rejected", details)
	case errors.Is(err, faucet.ErrDailyBudgetExceeded):
		WriteError(w, r, http.StatusTooManyRequests, "daily_budget_exceeded", "daily budget exceeded", details)
	case errors.Is(err, faucet.ErrCooldownActive), errors.Is(err, faucet.ErrRateLimited):
		WriteError(w, r, http.StatusTooManyRequests, "rate_limited", "rate limited", details)
	default:
		WriteError(w, r, http.StatusInternalServerError, "claim_unavailable", "claim unavailable", nil)
	}
}

func claimErrorDetails(err error) map[string]any {
	var claimErr *faucet.ClaimError
	if !errors.As(err, &claimErr) {
		return nil
	}

	details := map[string]any{}
	if reason := publicClaimReason5491(claimErr.Reason); reason != "" {
		details["reason"] = reason
	}
	if claimErr.RetryAfterSeconds > 0 {
		details["retry_after_seconds"] = claimErr.RetryAfterSeconds
	}
	if len(details) == 0 {
		return nil
	}
	return details
}

func logClaimAccepted(logger *observability.Logger, r *http.Request, request faucet.ClaimRequest, claim faucet.ClaimResponse, diagnostic *claimDiagnosticTrace6488) {
	if logger == nil {
		return
	}
	fields := claimLogFields(r, request)
	for k, v := range diagnostic.fields() {
		fields[k] = v
	}
	if fields["diagnostic_outcome"] == "unknown" {
		fields["diagnostic_outcome"] = "ok"
	}
	fields["claim_id"] = claim.ID
	fields["token_id"] = claim.TokenID
	fields["claim_status"] = string(claim.Status)
	fields["event"] = "token_claim_accepted"
	logger.Info("claim accepted", fields)
}

func logClaimRejected(logger *observability.Logger, r *http.Request, request faucet.ClaimRequest, err error, diagnostic *claimDiagnosticTrace6488) {
	if logger == nil {
		return
	}
	fields := claimLogFields(r, request)
	for k, v := range diagnostic.fields() {
		fields[k] = v
	}
	fields["error_code"] = claimErrorCode(err)
	fields["token_id"] = observedRequestTokenID(request.TokenID)
	if details := claimErrorDetails(err); details != nil {
		if reason, ok := details["reason"].(string); ok && reason != "" {
			fields["reason"] = reason
			if reason == "invalid_token" {
				fields["event"] = "token_validation_failed"
			}
		}
		if retryAfter, ok := details["retry_after_seconds"]; ok {
			fields["retry_after_seconds"] = retryAfter
		}
	}
	logger.Info("claim rejected", fields)
}

func claimLogFields(r *http.Request, request faucet.ClaimRequest) map[string]any {
	return map[string]any{
		"request_id":            RequestID(r),
		"correlation_id":        CorrelationID(r),
		"remote_ip":             request.RemoteIP,
		"has_idempotency_key":   request.IdempotencyKey != "",
		"has_fingerprint":       request.Fingerprint != "",
		"captcha_token_present": request.CaptchaToken != "",
		"admission_mode":        claimAdmissionLogMode6567(request.AdmissionMode),
	}
}

func observedRequestTokenID(tokenID string) string {
	trimmed := strings.TrimSpace(tokenID)
	if trimmed == "" {
		return "default"
	}
	return sanitizeTokenID(trimmed)
}

func observedMetricsTokenID(tokenID, metricCode string) string {
	switch metricCode {
	case "invalid_token":
		return "invalid"
	case "faucet_unavailable", "claim_unavailable":
		return "default"
	default:
		return observedRequestTokenID(tokenID)
	}
}

// sanitizeTokenID strips non-printable ASCII characters and truncates to 64 bytes
// to prevent log contamination from adversarial token_id values.
func sanitizeTokenID(id string) string {
	const maxLen = 64
	out := make([]byte, 0, len(id))
	for i := 0; i < len(id) && len(out) < maxLen; i++ {
		if id[i] >= 0x20 && id[i] < 0x7f {
			out = append(out, id[i])
		}
	}
	return string(out)
}

func claimMetricCode(err error) string {
	if errors.Is(err, faucet.ErrClaimRejected) {
		if claimErr, ok := claimErrorAs(err); ok {
			switch claimErr.Reason {
			case "invalid_token":
				return "invalid_token"
			case "blocked by abuse policy":
				return "blocklist_rejected"
			}
		}
	}
	return claimErrorCode(err)
}

func claimErrorCode(err error) string {
	switch {
	case errors.Is(err, faucet.ErrFaucetUnavailable):
		return "faucet_unavailable"
	case errors.Is(err, faucet.ErrCaptchaFailed):
		return "captcha_failed"
	case errors.Is(err, faucet.ErrClaimRejected):
		if claimErr, ok := claimErrorAs(err); ok && claimErr.Reason == "invalid_token" {
			return "invalid_token"
		}
		return "claim_rejected"
	case errors.Is(err, faucet.ErrDailyBudgetExceeded):
		return "daily_budget_exceeded"
	case errors.Is(err, faucet.ErrCooldownActive), errors.Is(err, faucet.ErrRateLimited):
		return "rate_limited"
	default:
		return "claim_unavailable"
	}
}

func claimErrorAs(err error) (*faucet.ClaimError, bool) {
	var claimErr *faucet.ClaimError
	if errors.As(err, &claimErr) {
		return claimErr, true
	}
	return nil, false
}

func handleGetClaim(readService faucet.ReadService, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		id, ok := pathRemainder(r.URL.Path, prefix)
		if !ok {
			handleNotFound(w, r)
			return
		}

		claim, found, err := readService.GetClaim(r.Context(), id)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "claim_unavailable", "claim unavailable", nil)
			return
		}
		if !found {
			WriteError(w, r, http.StatusNotFound, "claim_not_found", "claim not found", nil)
			return
		}

		WriteJSON(w, http.StatusOK, claim)
	}
}

// RequestIDMiddleware ensures each request carries stable request and correlation IDs.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := strings.TrimSpace(r.Header.Get(requestIDHeader))
		if requestID == "" {
			requestID = newRequestID()
		}

		correlationID := strings.TrimSpace(r.Header.Get(correlationIDHeader))
		if correlationID == "" {
			correlationID = requestID
		}

		w.Header().Set(requestIDHeader, requestID)
		w.Header().Set(correlationIDHeader, correlationID)

		ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
		ctx = context.WithValue(ctx, correlationIDContextKey{}, correlationID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestID returns the request ID attached by RequestIDMiddleware.
func RequestID(r *http.Request) string {
	requestID, _ := r.Context().Value(requestIDContextKey{}).(string)
	return requestID
}

// CorrelationID returns the correlation ID attached by RequestIDMiddleware.
func CorrelationID(r *http.Request) string {
	correlationID, _ := r.Context().Value(correlationIDContextKey{}).(string)
	return correlationID
}

// WriteJSON writes body as JSON with the provided HTTP status code.
func WriteJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteError writes a normalized JSON error response.
func WriteError(w http.ResponseWriter, r *http.Request, statusCode int, code, message string, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}

	WriteJSON(w, statusCode, ErrorEnvelope{
		Code:      code,
		Message:   message,
		Details:   details,
		RequestID: RequestID(r),
	})
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UTC().UnixNano())
	}
	return fmt.Sprintf("%x", b[:])
}

func pathMiddle(path, prefix, suffix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return "", false
	}
	middle := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	if middle == "" || strings.Contains(middle, "/") {
		return "", false
	}
	return middle, true
}

func pathRemainder(path, prefix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	remainder := strings.TrimPrefix(path, prefix)
	if remainder == "" || strings.Contains(remainder, "/") {
		return "", false
	}
	return remainder, true
}

func configDefaults() config.Config {
	return config.Defaults()
}

func decodeNoTrailingTokens(decoder *json.Decoder, v any) error {
	if err := decoder.Decode(v); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON")
		}
		return err
	}
	return nil
}

// --- Admin handlers --------------------------------------------------------

func handleAdminRuntime(svc admin.AdminService, checks []ready.Check, metrics *observability.RuntimeMetrics, walletProvider WalletRuntimeProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		dashboard, err := svc.Dashboard(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "runtime_unavailable", "runtime unavailable", nil)
			return
		}

		now := time.Now().UTC()
		WriteJSON(w, http.StatusOK, adminRuntimeResponse{
			Time:      now.Format(time.RFC3339),
			Dashboard: dashboard,
			Readiness: ready.Evaluate(r.Context(), checks),
			Metrics:   metrics.Snapshot(now),
			Wallet:    walletRuntime(r.Context(), walletProvider),
		})
	}
}

func handleAdminWallet(provider WalletRuntimeProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		WriteJSON(w, http.StatusOK, walletRuntime(r.Context(), provider))
	}
}

func walletRuntime(ctx context.Context, provider WalletRuntimeProvider) AdminWalletRuntime {
	if provider == nil {
		return AdminWalletRuntime{Enabled: false, Status: "disabled"}
	}
	return provider.WalletRuntime(ctx)
}

func adminListLimitFromQuery(r *http.Request, fallback int) int {
	limit := fallback
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxAdminListLimit {
		return maxAdminListLimit
	}
	return limit
}

// ownerCampaignOffset3917 validates pagination before consuming a single-use
// wallet proof. The storage layer applies the offset after owner filtering.
func ownerCampaignOffset3917(r *http.Request) (int, error) {
	if values, exists := r.URL.Query()["offset"]; exists && len(values) != 1 {
		return 0, fmt.Errorf("invalid owner campaign offset")
	}
	offset, err := intQueryParam(r, "offset", 0)
	if err != nil || offset < 0 {
		return 0, fmt.Errorf("invalid owner campaign offset")
	}
	return offset, nil
}

func parseAdminBlocklistKeyType(value string) (abuse.KeyType, bool) {
	switch abuse.KeyType(strings.TrimSpace(value)) {
	case abuse.KeyTypeIP:
		return abuse.KeyTypeIP, true
	case abuse.KeyTypeAddress:
		return abuse.KeyTypeAddress, true
	case abuse.KeyTypeFingerprint:
		return abuse.KeyTypeFingerprint, true
	default:
		return "", false
	}
}

func handleAdminQueue(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		limit := adminListLimitFromQuery(r, 50)
		queue, err := svc.Queue(r.Context(), limit)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "queue_unavailable", "queue unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, queue)
	}
}

func handleAdminMetrics(metrics *observability.RuntimeMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		WriteJSON(w, http.StatusOK, metrics.Snapshot(time.Now().UTC()))
	}
}

func handleAdminPrometheusMetrics(metrics *observability.RuntimeMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, metrics.PrometheusText(time.Now().UTC()))
	}
}

func actorFromRequest(r *http.Request, trustedProxy string) string {
	return iputil.RealIP(r, trustedProxy)
}

func logAdminAudit(logger *observability.Logger, r *http.Request, action, actor, target string, fields map[string]any) {
	if logger == nil {
		return
	}
	entry := map[string]any{
		"request_id":     RequestID(r),
		"correlation_id": CorrelationID(r),
		"admin_action":   action,
		"actor":          actor,
		"target":         target,
		"path":           redactAccessLogPath(r.URL.EscapedPath()),
	}
	for k, v := range fields {
		entry[k] = v
	}
	logger.Info("admin audit", entry)
}

func handleAdminDashboard(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		dash, err := svc.Dashboard(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "dashboard_unavailable", "dashboard unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, dash)
	}
}

// handleAdminQueueDispatch exposes queue-oriented control actions without
// changing the existing claim-specific admin endpoints.
//   - POST /api/v1/admin/queue/retry  {"id":"<claim_id>"}
//   - POST /api/v1/admin/queue/cancel {"id":"<claim_id>"}
//
// claimControlKey4247 validates the optional key without treating a valid key
// as evidence of durable support. The adapter is checked at mutation time.
// validAdminIdempotencyKey4270 rejects ambiguous comma-separated values and
// non-printable or non-ASCII bytes before a key reaches any durable ledger.
// A single ASCII visible-token key remains compatible with existing clients.
func validAdminIdempotencyKey4270(raw string) bool {
	key := raw
	if key == "" || len(key) > 128 || key != strings.TrimSpace(key) {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e || key[i] == ',' {
			return false
		}
	}
	return true
}

func claimControlKey4247(w http.ResponseWriter, r *http.Request) (string, bool, bool) {
	values, present := r.Header[http.CanonicalHeaderKey(idempotencyKeyHeader)]
	if !present {
		return "", false, true
	}
	if len(values) != 1 || !validAdminIdempotencyKey4270(values[0]) {
		WriteError(w, r, http.StatusBadRequest, "invalid_request_key", "invalid idempotency key", nil)
		return "", true, false
	}
	return strings.TrimSpace(values[0]), true, true
}

func runClaimControlKey4247(svc admin.AdminService, ctx context.Context, retry bool, id, actor, key string) error {
	adapter, ok := svc.(interface {
		ClaimControlWithAuditKey(context.Context, bool, string, string, string) error
	})
	if !ok {
		return admin.ErrAtomicAuditRequired
	}
	return adapter.ClaimControlWithAuditKey(ctx, retry, id, actor, key)
}

func writeClaimControlKeyError4247(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case errors.Is(err, sqlite.ErrClaimControlRequestKeyConflict), errors.Is(err, sqlite.ErrClaimControlReplayStateConflict), errors.Is(err, sqlite.ErrClaimControlNotEligible):
		WriteError(w, r, http.StatusConflict, "queue_idempotency_conflict", "claim control request conflicts with persisted result or current state", nil)
	case errors.Is(err, admin.ErrAtomicAuditRequired):
		WriteError(w, r, http.StatusServiceUnavailable, "queue_idempotency_unavailable", "durable queue idempotency unavailable", nil)
	default:
		return false
	}
	return true
}

func handleAdminQueueDispatch(svc admin.AdminService, logger *observability.Logger, trustedProxy, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Preserve empty path segments: //retry is not the retry resource.
		action := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		switch action {
		case "retry", "cancel":
		default:
			handleNotFound(w, r)
			return
		}

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}

		key, keyed, valid := claimControlKey4247(w, r)
		if !valid {
			return
		}

		if !requireJSONContentType(w, r) {
			return
		}

		var body admin.QueueControlRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		body.ID = strings.TrimSpace(body.ID)
		if body.ID == "" {
			WriteError(w, r, http.StatusBadRequest, "missing_id", "id is required", nil)
			return
		}

		actor := actorFromRequest(r, trustedProxy)
		switch action {
		case "retry":
			var err error
			if keyed {
				err = runClaimControlKey4247(svc, r.Context(), true, body.ID, actor, key)
			} else {
				err = svc.RetryClaim(r.Context(), body.ID, actor)
			}
			if err != nil {
				if keyed && writeClaimControlKeyError4247(w, r, err) {
					return
				}
				handleAdminServiceError(w, r, err)
				return
			}
			logAdminAudit(logger, r, "queue_retry", actor, body.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "retried", "id": body.ID})
		case "cancel":
			var err error
			if keyed {
				err = runClaimControlKey4247(svc, r.Context(), false, body.ID, actor, key)
			} else {
				err = svc.CancelClaim(r.Context(), body.ID, actor)
			}
			if err != nil {
				if keyed && writeClaimControlKeyError4247(w, r, err) {
					return
				}
				handleAdminServiceError(w, r, err)
				return
			}
			logAdminAudit(logger, r, "queue_cancel", actor, body.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "cancelled", "id": body.ID})
		}
	}
}

func handleAdminListClaims(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		limit := adminListLimitFromQuery(r, 50)
		offset := 0
		if v := r.URL.Query().Get("offset"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				offset = n
			}
		}
		claims, err := svc.ListClaims(r.Context(), limit, offset)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "list_claims_unavailable", "list claims unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"claims": claims})
	}
}

// handleAdminClaimDispatch dispatches based on the path after the prefix:
//   - GET  {id}         → claim detail
//   - POST {id}/retry   → retry claim
//   - POST {id}/cancel  → cancel claim
func handleAdminClaimDispatch(svc admin.AdminService, logger *observability.Logger, trustedProxy, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tail := strings.TrimPrefix(r.URL.Path, prefix)
		parts := strings.SplitN(tail, "/", 2)
		id := parts[0]
		if id == "" {
			handleNotFound(w, r)
			return
		}

		if len(parts) == 1 {
			// GET /api/v1/admin/claim/{id}
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
				return
			}
			c, found, err := svc.GetClaim(r.Context(), id)
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "get_claim_unavailable", "get claim unavailable", nil)
				return
			}
			if !found {
				WriteError(w, r, http.StatusNotFound, "claim_not_found", "claim not found", nil)
				return
			}
			WriteJSON(w, http.StatusOK, c)
			return
		}

		action := parts[1]
		// Validate the resource before its method. Unknown actions and empty
		// segments must not be advertised as actionable endpoints via 405.
		if action != "retry" && action != "cancel" {
			handleNotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		key, keyed, valid := claimControlKey4247(w, r)
		if !valid {
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		switch action {
		case "retry":
			var err error
			if keyed {
				err = runClaimControlKey4247(svc, r.Context(), true, id, actor, key)
			} else {
				err = svc.RetryClaim(r.Context(), id, actor)
			}
			if err != nil {
				if keyed && writeClaimControlKeyError4247(w, r, err) {
					return
				}
				handleAdminServiceError(w, r, err)
				return
			}
			logAdminAudit(logger, r, "claim_retry", actor, id, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "retried"})
		case "cancel":
			var err error
			if keyed {
				err = runClaimControlKey4247(svc, r.Context(), false, id, actor, key)
			} else {
				err = svc.CancelClaim(r.Context(), id, actor)
			}
			if err != nil {
				if keyed && writeClaimControlKeyError4247(w, r, err) {
					return
				}
				handleAdminServiceError(w, r, err)
				return
			}
			logAdminAudit(logger, r, "claim_cancel", actor, id, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
		default:
			handleNotFound(w, r)
		}
	}
}

func handleAdminSetMode(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}

		var body admin.SetModeRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		body.Mode = strings.TrimSpace(body.Mode)
		if body.Mode == "" {
			WriteError(w, r, http.StatusBadRequest, "missing_mode", "mode is required", nil)
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		key, present, valid := claimControlKey4247(w, r)
		if !valid {
			return
		}
		var setErr error
		if present {
			if durable, ok := svc.(interface {
				SetModeWithAuditKey(context.Context, string, string, string) error
			}); ok {
				setErr = durable.SetModeWithAuditKey(r.Context(), body.Mode, actor, key)
			} else {
				WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable idempotency is not available for this admin mutation", nil)
				return
			}
		} else {
			setErr = svc.SetMode(r.Context(), body.Mode, actor)
		}
		if err := setErr; err != nil {
			if errors.Is(err, admin.ErrAtomicAuditRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable idempotency is not available for this admin mutation", nil)
				return
			}
			if errors.Is(err, admin.ErrModeReconciliationRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "mode_reconciliation_required", "mode result may be committed; retry with the same idempotency key after service recovery", nil)
				return
			}
			if errors.Is(err, admin.ErrModeRequestConflict) {
				WriteError(w, r, http.StatusConflict, "mode_request_conflict", "idempotency key conflicts with an existing or superseded mode transition", nil)
				return
			}
			if errors.Is(err, admin.ErrModeConflict) {
				WriteError(w, r, http.StatusConflict, "mode_conflict", "faucet mode changed concurrently; refresh and retry", nil)
				return
			}
			if errors.Is(err, admin.ErrInvalidMode) {
				WriteError(w, r, http.StatusBadRequest, "invalid_mode", "mode must be active, paused, or maintenance", nil)
				return
			}
			WriteError(w, r, http.StatusInternalServerError, "set_mode_failed", "set mode failed", nil)
			return
		}
		logAdminAudit(logger, r, "set_mode", actor, "faucet", map[string]any{"result": "success", "mode": body.Mode})
		WriteJSON(w, http.StatusOK, map[string]string{"mode": body.Mode})
	}
}

func handleAdminPolicy(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			policy, err := svc.RuntimePolicy(r.Context())
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "runtime_policy_unavailable", "runtime policy unavailable", nil)
				return
			}
			WriteJSON(w, http.StatusOK, policy)
		case http.MethodPut:
			key, keyed, valid := claimControlKey4247(w, r)
			if !valid {
				return
			}
			if !requireJSONContentType(w, r) {
				return
			}
			var body admin.SetRuntimePolicyRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var policy admin.RuntimePolicyResponse
			var err error
			if keyed {
				adapter, ok := svc.(interface {
					RuntimePolicyWithAuditKey(context.Context, bool, admin.SetRuntimePolicyRequest, string, string) (admin.RuntimePolicyResponse, error)
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable policy idempotency unavailable", nil)
					return
				}
				policy, err = adapter.RuntimePolicyWithAuditKey(r.Context(), false, body, actor, key)
			} else {
				policy, err = svc.SetRuntimePolicy(r.Context(), body, actor)
			}
			if keyed && writePolicyKeyError4260(w, r, err) {
				return
			}
			if err != nil {
				if errors.Is(err, admin.ErrInvalidRuntimePolicy) {
					WriteError(w, r, http.StatusBadRequest, "invalid_runtime_policy", "runtime policy values must be non-negative integers", nil)
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "runtime_policy_update_failed", "runtime policy update failed", nil)
				return
			}
			logAdminAudit(logger, r, "set_runtime_policy", actor, "policy", map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, policy)
		case http.MethodDelete:
			key, keyed, valid := claimControlKey4247(w, r)
			if !valid {
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var err error
			if keyed {
				adapter, ok := svc.(interface {
					RuntimePolicyWithAuditKey(context.Context, bool, admin.SetRuntimePolicyRequest, string, string) (admin.RuntimePolicyResponse, error)
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable policy idempotency unavailable", nil)
					return
				}
				_, err = adapter.RuntimePolicyWithAuditKey(r.Context(), true, admin.SetRuntimePolicyRequest{}, actor, key)
			} else {
				err = svc.ClearRuntimePolicy(r.Context(), actor)
			}
			if keyed && writePolicyKeyError4260(w, r, err) {
				return
			}
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "runtime_policy_clear_failed", "runtime policy clear failed", nil)
				return
			}
			logAdminAudit(logger, r, "clear_runtime_policy", actor, "policy", map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
		default:
			w.Header().Set("Allow", "GET, PUT, DELETE")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		}
	}
}

func keyedBlocklistMutation(ctx context.Context, svc admin.AdminService, add bool, kt abuse.KeyType, value, reason, actor, key string) error {
	adapter, ok := svc.(interface {
		BlocklistWithAuditKey(context.Context, bool, abuse.KeyType, string, string, string, string) error
	})
	if !ok {
		return admin.ErrAtomicAuditRequired
	}
	return adapter.BlocklistWithAuditKey(ctx, add, kt, value, reason, actor, key)
}

func writeBlocklistKeyError(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case errors.Is(err, sqlite.ErrBlocklistRequestKeyConflict), errors.Is(err, sqlite.ErrBlocklistReplayStateConflict):
		WriteError(w, r, http.StatusConflict, "blocklist_idempotency_conflict", "blocklist request conflicts with persisted result or current state", nil)
	case errors.Is(err, admin.ErrAtomicAuditRequired):
		WriteError(w, r, http.StatusServiceUnavailable, "blocklist_idempotency_unavailable", "durable blocklist idempotency unavailable", nil)
	default:
		return false
	}
	return true
}

func handleAdminBlocklist(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			entries, err := svc.BlocklistList(r.Context())
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "blocklist_unavailable", "blocklist unavailable", nil)
				return
			}
			WriteJSON(w, http.StatusOK, map[string]any{"entries": entries})

		case http.MethodPost:
			requestKey, keyed, validKey := claimControlKey4247(w, r)
			if !validKey {
				return
			}
			if !requireJSONContentType(w, r) {
				return
			}

			var body admin.BlocklistAddRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			if body.KeyType == "" || body.Value == "" {
				WriteError(w, r, http.StatusBadRequest, "missing_fields", "key_type and value are required", nil)
				return
			}
			kt, ok := parseAdminBlocklistKeyType(body.KeyType)
			if !ok {
				WriteError(w, r, http.StatusBadRequest, "invalid_key_type", "key_type must be ip, address, or fingerprint", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var err error
			if keyed {
				err = keyedBlocklistMutation(r.Context(), svc, true, kt, body.Value, body.Reason, actor, requestKey)
			} else {
				err = svc.BlocklistAdd(r.Context(), kt, body.Value, body.Reason, actor)
			}
			if err != nil {
				if writeBlocklistKeyError(w, r, err) {
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "blocklist_add_failed", "blocklist add failed", nil)
				return
			}
			logAdminAudit(logger, r, "blocklist_add", actor, "blocklist", map[string]any{"result": "success", "key_type": string(kt), "has_reason": body.Reason != ""})
			WriteJSON(w, http.StatusCreated, map[string]string{"status": "blocked"})

		case http.MethodDelete:
			requestKey, keyed, validKey := claimControlKey4247(w, r)
			if !validKey {
				return
			}
			// Accept key_type and value as query parameters for DELETE.
			kt := r.URL.Query().Get("key_type")
			value := r.URL.Query().Get("value")
			if kt == "" || value == "" {
				WriteError(w, r, http.StatusBadRequest, "missing_fields", "key_type and value query params are required", nil)
				return
			}
			keyType, ok := parseAdminBlocklistKeyType(kt)
			if !ok {
				WriteError(w, r, http.StatusBadRequest, "invalid_key_type", "key_type must be ip, address, or fingerprint", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var err error
			if keyed {
				err = keyedBlocklistMutation(r.Context(), svc, false, keyType, value, "", actor, requestKey)
			} else {
				err = svc.BlocklistRemove(r.Context(), keyType, value, actor)
			}
			if err != nil {
				if writeBlocklistKeyError(w, r, err) {
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "blocklist_remove_failed", "blocklist remove failed", nil)
				return
			}
			logAdminAudit(logger, r, "blocklist_remove", actor, "blocklist", map[string]any{"result": "success", "key_type": string(keyType)})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "unblocked"})

		default:
			w.Header().Set("Allow", "GET, POST, DELETE")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		}
	}
}

func handleAdminAuditLog(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		limit := adminListLimitFromQuery(r, 100)
		entries, err := svc.RecentAuditLog(r.Context(), limit)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "audit_log_unavailable", "audit log unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"entries": entries})
	}
}

func handleAdminCampaigns(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			limit := adminListLimitFromQuery(r, 100)
			offset := 0
			if v := r.URL.Query().Get("offset"); v != "" {
				if n, err := strconv.Atoi(v); err == nil && n >= 0 {
					offset = n
				}
			}
			campaigns, err := svc.ListCampaigns(r.Context(), limit, offset)
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "campaigns_unavailable", "campaigns unavailable", nil)
				return
			}
			WriteJSON(w, http.StatusOK, map[string]any{"campaigns": campaigns})
		case http.MethodPost:
			if !requireJSONContentType(w, r) {
				return
			}
			var body admin.CampaignRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			campaign, err := svc.CreateCampaign(r.Context(), body, actor)
			if err != nil {
				if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_create_audit_unavailable", "durable campaign audit unavailable", nil)
					return
				}
				if errors.Is(err, admin.ErrInvalidCampaign) {
					WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "campaign_create_failed", "campaign create failed", nil)
				return
			}
			logAdminAudit(logger, r, "campaign_create", actor, campaign.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusCreated, campaign)
		default:
			w.Header().Set("Allow", "GET, POST")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		}
	}
}

func handleAdminCampaignDispatch(svc admin.AdminService, logger *observability.Logger, trustedProxy, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Reject empty leading campaign ID segments rather than normalizing them.
		tail := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		parts := strings.Split(tail, "/")
		if len(parts) == 1 && parts[0] != "" {
			if r.Method != http.MethodPut {
				w.Header().Set("Allow", http.MethodPut)
				WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
				return
			}
			key, keyed, valid := claimControlKey4247(w, r)
			if !valid {
				return
			}
			if keyed {
				if _, ok := svc.(interface {
					UpdateCampaignKey4402(context.Context, string, admin.CampaignRequest, string, string) (domain.Campaign, error)
				}); !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_idempotency_unavailable", "durable campaign update idempotency unavailable", nil)
					return
				}
			}
			if !requireJSONContentType(w, r) {
				return
			}
			var body admin.CampaignRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var campaign domain.Campaign
			var err error
			if keyed {
				adapter, ok := svc.(interface {
					UpdateCampaignKey4402(context.Context, string, admin.CampaignRequest, string, string) (domain.Campaign, error)
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_idempotency_unavailable", "durable campaign update idempotency unavailable", nil)
					return
				}
				campaign, err = adapter.UpdateCampaignKey4402(r.Context(), parts[0], body, actor, key)
			} else {
				campaign, err = svc.UpdateCampaign(r.Context(), parts[0], body, actor)
			}
			if err != nil {
				if errors.Is(err, sqlite.ErrCampaignMutationKeyConflict4399) {
					WriteError(w, r, http.StatusConflict, "campaign_idempotency_conflict", "campaign update key conflict", nil)
					return
				}
				if errors.Is(err, sqlite.ErrCampaignUpdateReplayStale4427) {
					WriteError(w, r, http.StatusConflict, "campaign_update_superseded", "campaign changed after the original update", nil)
					return
				}
				if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_update_audit_unavailable", "durable campaign audit unavailable", nil)
					return
				}
				if keyed && !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, admin.ErrNotFound) && !errors.Is(err, admin.ErrInvalidCampaign) {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_update_uncertain", "retry campaign update with same key", nil)
					return
				}
				if errors.Is(err, domain.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "campaign_not_found", "campaign not found", nil)
					return
				}
				if errors.Is(err, admin.ErrInvalidCampaign) {
					WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
					return
				}
				WriteError(w, r, http.StatusInternalServerError, "campaign_update_failed", "campaign update failed", nil)
				return
			}
			logAdminAudit(logger, r, "campaign_update", actor, campaign.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, campaign)
			return
		}
		if len(parts) == 2 && parts[0] != "" && parts[1] == "enable-verified" {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", http.MethodPost)
				WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
				return
			}
			key, keyed, valid := claimControlKey4247(w, r)
			if !valid {
				return
			}
			if keyed {
				adapter, ok := svc.(interface {
					EnableVerifiedCampaignKey4331(context.Context, string, string, string) error
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable verified activation unavailable", nil)
					return
				}
				actor := actorFromRequest(r, trustedProxy)
				if err := adapter.EnableVerifiedCampaignKey4331(r.Context(), parts[0], actor, key); err != nil {
					if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
						WriteError(w, r, http.StatusNotFound, "verified_campaign_not_found", "verified campaign not found", nil)
					} else if errors.Is(err, admin.ErrAtomicAuditRequired) {
						WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_audit_unavailable", "durable activation audit unavailable", nil)
					} else if errors.Is(err, sqlite.ErrVerifiedActivationKeyConflict4330) {
						WriteError(w, r, http.StatusConflict, "admin_idempotency_key_conflict", "activation key conflict", nil)
					} else if errors.Is(err, sqlite.ErrVerifiedActivationReplayStale4438) {
						WriteError(w, r, http.StatusConflict, "verified_activation_superseded", "activation was subsequently revoked", nil)
					} else {
						WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_retry_required", "retry with the same idempotency key", nil)
					}
					return
				}
				WriteJSON(w, http.StatusOK, map[string]string{"status": "enabled", "id": parts[0]})
				return
			}
			activation, ok := svc.(admin.AuthorityActivationService)
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "authority_activation_unavailable", "authority activation unavailable", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			if err := activation.EnableVerifiedCampaign(r.Context(), parts[0], actor); err != nil {
				if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "verified_campaign_not_found", "verified campaign not found", nil)
				} else if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_audit_unavailable", "durable activation audit unavailable", nil)
				} else {
					WriteError(w, r, http.StatusConflict, "authority_revalidation_failed", "authority revalidation or activation failed", nil)
				}
				return
			}
			logAdminAudit(logger, r, "campaign_enable_authority_revalidated", actor, parts[0], map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "enabled", "id": parts[0]})
			return
		}
		if len(parts) != 2 || parts[0] == "" || parts[1] != "disable" {
			handleNotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		key, keyed, valid := claimControlKey4247(w, r)
		if !valid {
			return
		}
		if keyed {
			adapter, ok := svc.(interface {
				DisableCampaignKey4399(context.Context, string, string, string) error
			})
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "campaign_idempotency_unavailable", "durable campaign disable idempotency unavailable", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			if err := adapter.DisableCampaignKey4399(r.Context(), parts[0], actor, key); err != nil {
				if errors.Is(err, sqlite.ErrCampaignMutationKeyConflict4399) {
					WriteError(w, r, http.StatusConflict, "admin_idempotency_key_conflict", "campaign disable key conflict", nil)
				} else if errors.Is(err, sqlite.ErrCampaignDisableReplayStale4431) {
					WriteError(w, r, http.StatusConflict, "campaign_disable_superseded", "campaign was re-enabled after the original disable", nil)
				} else if errors.Is(err, sqlite.ErrCampaignAlreadyDisabled4424) {
					WriteError(w, r, http.StatusConflict, "campaign_already_disabled", "campaign already disabled without matching receipt", nil)
				} else if errors.Is(err, domain.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "campaign_not_found", "campaign not found", nil)
				} else {
					WriteError(w, r, http.StatusServiceUnavailable, "campaign_disable_retry_required", "retry with the same idempotency key", nil)
				}
				return
			}
			WriteJSON(w, http.StatusOK, map[string]string{"status": "disabled", "id": parts[0]})
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		if err := svc.DisableCampaign(r.Context(), parts[0], actor); err != nil {
			if errors.Is(err, admin.ErrAtomicAuditRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "campaign_disable_audit_unavailable", "durable campaign audit unavailable", nil)
				return
			}
			if errors.Is(err, domain.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
				WriteError(w, r, http.StatusNotFound, "campaign_not_found", "campaign not found", nil)
				return
			}
			if errors.Is(err, admin.ErrInvalidCampaign) {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
				return
			}
			WriteError(w, r, http.StatusInternalServerError, "campaign_disable_failed", "campaign disable failed", nil)
			return
		}
		logAdminAudit(logger, r, "campaign_disable", actor, parts[0], map[string]any{"result": "success"})
		WriteJSON(w, http.StatusOK, map[string]string{"status": "disabled", "id": parts[0]})
	}
}

func handleAdminInvitations(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		requestKey, keyedRequest, validKey := claimControlKey4247(w, r)
		if !validKey {
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		var body admin.InvitationCodeRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		var code domain.InvitationCode
		var err error
		if keyedRequest {
			keyed, ok := svc.(interface {
				CreateInvitationCodeWithKey(context.Context, admin.InvitationCodeRequest, string, string) (domain.InvitationCode, error)
			})
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "invitation_idempotency_unavailable", "durable invitation idempotency unavailable", nil)
				return
			}
			code, err = keyed.CreateInvitationCodeWithKey(r.Context(), body, actor, requestKey)
		} else {
			code, err = svc.CreateInvitationCode(r.Context(), body, actor)
		}
		if err != nil {
			if errors.Is(err, sqlite.ErrAdminInvitationRequestKeyConflict) {
				WriteError(w, r, http.StatusConflict, "invitation_request_key_conflict", "invitation request key conflict", nil)
				return
			}
			if errors.Is(err, sqlite.ErrAdminInvitationReplayStateConflict) {
				WriteError(w, r, http.StatusConflict, "invitation_replay_state_conflict", "invitation replay state conflict", nil)
				return
			}
			if errors.Is(err, admin.ErrAtomicAuditRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "invitation_idempotency_unavailable", "durable invitation idempotency unavailable", nil)
				return
			}
			if errors.Is(err, admin.ErrInvalidCampaign) {
				WriteError(w, r, http.StatusBadRequest, "invalid_invitation", "invalid invitation", nil)
				return
			}
			WriteError(w, r, http.StatusInternalServerError, "invitation_create_failed", "invitation create failed", nil)
			return
		}
		logAdminAudit(logger, r, "invitation_create", actor, code.Code, map[string]any{"result": "success", "campaign_id": code.CampaignID})
		WriteJSON(w, http.StatusCreated, code)
	}
}

func handleAdminAllowlist(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		requestKey, keyedRequest, validKey := claimControlKey4247(w, r)
		if !validKey {
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		var body admin.AllowlistAddRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		var err error
		if keyedRequest {
			keyed, ok := svc.(interface {
				AddAllowlistEntryWithKey(context.Context, admin.AllowlistAddRequest, string, string) error
			})
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "allowlist_idempotency_unavailable", "durable allowlist idempotency unavailable", nil)
				return
			}
			err = keyed.AddAllowlistEntryWithKey(r.Context(), body, actor, requestKey)
		} else {
			err = svc.AddAllowlistEntry(r.Context(), body, actor)
		}
		if err != nil {
			if errors.Is(err, sqlite.ErrAllowlistRequestKeyConflict) || errors.Is(err, sqlite.ErrAllowlistReplayStateConflict) {
				WriteError(w, r, http.StatusConflict, "allowlist_request_conflict", "allowlist idempotency conflict", nil)
				return
			}
			if errors.Is(err, admin.ErrAtomicAuditRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "allowlist_idempotency_unavailable", "durable allowlist idempotency unavailable", nil)
				return
			}
			if errors.Is(err, admin.ErrInvalidCampaign) {
				WriteError(w, r, http.StatusBadRequest, "invalid_allowlist_entry", "invalid allowlist entry", nil)
				return
			}
			WriteError(w, r, http.StatusInternalServerError, "allowlist_add_failed", "allowlist add failed", nil)
			return
		}
		logAdminAudit(logger, r, "campaign_allowlist_add", actor, strings.TrimSpace(body.CampaignID), map[string]any{"result": "success"})
		WriteJSON(w, http.StatusCreated, map[string]string{"status": "allowlisted"})
	}
}

func handleAdminCampaignsCSV(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		campaigns, err := svc.ListCampaigns(r.Context(), adminListLimitFromQuery(r, 500), 0)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "campaign_export_failed", "campaign export failed", nil)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=campaigns.csv")
		w.WriteHeader(http.StatusOK)
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "name", "token_id", "scope", "budget_wei", "enabled", "starts_at", "ends_at", "created_at", "updated_at"})
		for _, c := range campaigns {
			budget := ""
			if c.BudgetWei != nil {
				budget = c.BudgetWei.String()
			}
			starts, ends := "", ""
			if c.StartsAt != nil {
				starts = c.StartsAt.UTC().Format(time.RFC3339)
			}
			if c.EndsAt != nil {
				ends = c.EndsAt.UTC().Format(time.RFC3339)
			}
			_ = cw.Write([]string{csvSafe(c.ID), csvSafe(c.Name), csvSafe(c.TokenID), string(c.Scope), budget, strconv.FormatBool(c.Enabled), starts, ends, c.CreatedAt.UTC().Format(time.RFC3339), c.UpdatedAt.UTC().Format(time.RFC3339)})
		}
		cw.Flush()
	}
}

func csvSafe(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@':
		return "'" + v
	}
	return v
}

// handleAdminServiceError maps admin sentinel errors to HTTP status codes.
func handleAdminServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, admin.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "not_found", "not found", nil)
	case errors.Is(err, admin.ErrNotRetryable):
		WriteError(w, r, http.StatusConflict, "not_retryable", "claim is not in a retryable state", nil)
	case errors.Is(err, admin.ErrNotCancellable):
		WriteError(w, r, http.StatusConflict, "not_cancellable", "claim cannot be cancelled in its current state", nil)
	default:
		WriteError(w, r, http.StatusInternalServerError, "internal_error", "internal error", nil)
	}
}

type walletProofVerifier interface {
	VerifyWalletProof(context.Context, common.Address, string, string) error
}
type tokenRegistrationSubmitter interface {
	SubmitTokenRegistration(context.Context, faucet.TokenRegistrationRequest) (domain.FaucetTokenRegistration, error)
}

type walletTokenRegistrationRequest struct {
	OwnerAddress      string `json:"owner_address"`
	TokenID           string `json:"token_id"`
	Symbol            string `json:"symbol"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	Address           string `json:"address"`
	Decimals          int    `json:"decimals"`
	AmountWei         string `json:"amount_wei"`
	DailyBudgetWei    string `json:"daily_budget_wei"`
	WalletChallengeID string `json:"wallet_challenge_id"`
	WalletSignature   string `json:"wallet_signature"`
	Fingerprint       string `json:"fingerprint"`
}

type walletOwnerCampaignRequest struct {
	admin.CampaignRequest
	OwnerAddress      string `json:"owner_address"`
	WalletChallengeID string `json:"wallet_challenge_id"`
	WalletSignature   string `json:"wallet_signature"`
}

func handleWalletTokenRegistration(read faucet.ReadService, trustedProxy string, allowedOrigins []string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		started := time.Now()
		ctx, trace := faucet.WithRegistrationTrace6570(r.Context())
		diagnostic := func(stage string, err error, outcome string) {
			registrationDiagnostic6570(loggers, r, trace, stage, err, outcome, time.Since(started))
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if !allowWalletOrigin(w, r, allowedOrigins) {
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		if r.Context().Err() != nil {
			diagnostic("http.context", r.Context().Err(), "unavailable")
			WriteError(w, r, http.StatusServiceUnavailable, "token_registration_unavailable", "token registration unavailable", nil)
			return
		}
		submitter, ok := read.(tokenRegistrationSubmitter)
		if !ok {
			diagnostic("http.submitter.binding", errors.New("registration adapter missing"), "unavailable")
			WriteError(w, r, http.StatusServiceUnavailable, "token_registration_unavailable", "token registration unavailable", nil)
			return
		}
		var body walletTokenRegistrationRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		owner, ok := parseHexAddress(body.OwnerAddress)
		if !ok {
			WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
			return
		}
		var tokenAddr common.Address
		if strings.TrimSpace(body.Address) != "" {
			var valid bool
			tokenAddr, valid = parseHexAddress(body.Address)
			if !valid {
				WriteError(w, r, http.StatusBadRequest, "invalid_token_address", "invalid token address", nil)
				return
			}
		}
		amount, ok := parseDecimalBig(body.AmountWei)
		if !ok || amount.Sign() <= 0 {
			WriteError(w, r, http.StatusBadRequest, "invalid_amount", "invalid amount", nil)
			return
		}
		var budget *big.Int
		if strings.TrimSpace(body.DailyBudgetWei) != "" {
			var valid bool
			budget, valid = parseDecimalBig(body.DailyBudgetWei)
			if !valid || budget.Sign() < 0 {
				WriteError(w, r, http.StatusBadRequest, "invalid_daily_budget", "invalid daily budget", nil)
				return
			}
		}
		reg, err := submitter.SubmitTokenRegistration(ctx, faucet.TokenRegistrationRequest{OwnerAddress: owner, TokenID: body.TokenID, Symbol: body.Symbol, Name: body.Name, Type: domain.TokenType(strings.TrimSpace(body.Type)), Address: tokenAddr, Decimals: body.Decimals, AmountWei: amount, DailyBudgetWei: budget, WalletChallengeID: body.WalletChallengeID, WalletSignature: body.WalletSignature, RemoteIP: iputil.RealIP(r, trustedProxy), Fingerprint: body.Fingerprint})
		if err != nil {
			diagnostic("http.submit", err, "failed")
			writeWalletRegistrationError5487(w, r, err)
			return
		}
		// Even when a custom adapter ignores context cancellation, the
		// HTTP boundary must not advertise a canceled submission as accepted.
		if r.Context().Err() != nil {
			diagnostic("http.response", r.Context().Err(), "unavailable")
			WriteError(w, r, http.StatusServiceUnavailable, "token_registration_unavailable", "token registration unavailable", nil)
			return
		}
		// The commit is durable even if encoding/writing the response fails.
		// Never try to emit a second HTTP status or resubmit the registration.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(reg); err != nil {
			diagnostic("http.response.write", err, "unavailable")
			return
		}
		if err := flushRegistrationResponse6571(w); err != nil {
			diagnostic("http.response.write", err, "unavailable")
			return
		}
		diagnostic("http.response", nil, string(reg.Status))
	}
}

func handleAdminTokens(svc admin.AdminService, logger *observability.Logger, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Validate the HTTP method before resolving the optional token service.
		// Otherwise an unsupported verb incorrectly becomes 503 when disabled.
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		tokenSvc, ok := svc.(admin.TokenAdminService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "tokens_unavailable", "tokens unavailable", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			includeDisabled := r.URL.Query().Get("include_disabled") == "true"
			tokens, err := tokenSvc.ListTokens(r.Context(), includeDisabled, adminListLimitFromQuery(r, 100), 0)
			if err != nil {
				WriteError(w, r, http.StatusInternalServerError, "tokens_unavailable", "tokens unavailable", nil)
				return
			}
			WriteJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
		case http.MethodPost:
			keyedValue, keyPresent, validKey := claimControlKey4247(w, r)
			if !validKey {
				return
			}
			if !requireJSONContentType(w, r) {
				return
			}
			var body admin.TokenRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var token domain.FaucetTokenCatalogEntry
			var err error
			if keyPresent {
				keyed, ok := tokenSvc.(interface {
					CreateTokenWithKey(context.Context, admin.TokenRequest, string, string) (domain.FaucetTokenCatalogEntry, error)
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "token_create_idempotency_unavailable", "durable token creation idempotency unavailable", nil)
					return
				}
				token, err = keyed.CreateTokenWithKey(r.Context(), body, actor, keyedValue)
			} else {
				token, err = tokenSvc.CreateToken(r.Context(), body, actor)
			}
			if err != nil {
				if errors.Is(err, sqlite.ErrAuthorityRevalidationRequired) {
					WriteError(w, r, http.StatusConflict, "token_activation_verification_required", "use verified activation to re-enable a disabled token", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenRequestKeyConflict) {
					WriteError(w, r, http.StatusConflict, "token_request_key_conflict", "token request key conflict", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenReplayStateConflict) {
					WriteError(w, r, http.StatusConflict, "token_replay_state_conflict", "token replay state conflict", nil)
					return
				}
				if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "token_create_idempotency_unavailable", "durable token creation idempotency unavailable", nil)
					return
				}
				WriteError(w, r, http.StatusBadRequest, "token_create_failed", "token create failed", nil)
				return
			}
			logAdminAudit(logger, r, "token_create", actor, token.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusCreated, token)
		default:
			w.Header().Set("Allow", "GET, POST")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		}
	}
}

func handleAdminTokenDispatch(svc admin.AdminService, logger *observability.Logger, trustedProxy, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tail := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		parts := strings.Split(tail, "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] == "enable-verified" {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", http.MethodPost)
				WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
				return
			}
			key, keyed, valid := claimControlKey4247(w, r)
			if !valid {
				return
			}
			if keyed {
				adapter, ok := svc.(interface {
					EnableVerifiedTokenKey4331(context.Context, string, string, string) error
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable verified activation unavailable", nil)
					return
				}
				actor := actorFromRequest(r, trustedProxy)
				if err := adapter.EnableVerifiedTokenKey4331(r.Context(), parts[0], actor, key); err != nil {
					if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
						WriteError(w, r, http.StatusNotFound, "verified_token_not_found", "verified token not found", nil)
					} else if errors.Is(err, admin.ErrAtomicAuditRequired) {
						WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_audit_unavailable", "durable activation audit unavailable", nil)
					} else if errors.Is(err, sqlite.ErrVerifiedActivationKeyConflict4330) {
						WriteError(w, r, http.StatusConflict, "admin_idempotency_key_conflict", "activation key conflict", nil)
					} else if errors.Is(err, sqlite.ErrVerifiedActivationReplayStale4438) {
						WriteError(w, r, http.StatusConflict, "verified_activation_superseded", "activation was subsequently revoked", nil)
					} else {
						WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_retry_required", "retry with the same idempotency key", nil)
					}
					return
				}
				WriteJSON(w, http.StatusOK, map[string]string{"status": "enabled", "id": parts[0]})
				return
			}
			activation, ok := svc.(admin.AuthorityActivationService)
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "authority_activation_unavailable", "authority activation unavailable", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			if err := activation.EnableVerifiedToken(r.Context(), parts[0], actor); err != nil {
				// Match the keyed route for missing resources and unavailable durable
				// persistence; authority validation failures remain conflicts.
				if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "verified_token_not_found", "verified token not found", nil)
				} else if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "verified_activation_audit_unavailable", "durable activation audit unavailable", nil)
				} else {
					WriteError(w, r, http.StatusConflict, "authority_revalidation_failed", "authority revalidation or activation failed", nil)
				}
				return
			}
			logAdminAudit(logger, r, "token_enable_authority_revalidated", actor, parts[0], map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "enabled", "id": parts[0]})
			return
		}
		// Distinguish malformed resources (404), unsupported verbs (405),
		// and unavailable optional capabilities (503), in that order.
		validUpdate := len(parts) == 1 && parts[0] != ""
		validDisable := len(parts) == 2 && parts[0] != "" && parts[1] == "disable"
		if !validUpdate && !validDisable {
			handleNotFound(w, r)
			return
		}
		allowedMethod := http.MethodPut
		if validDisable {
			allowedMethod = http.MethodPost
		}
		if r.Method != allowedMethod {
			w.Header().Set("Allow", allowedMethod)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		tokenSvc, ok := svc.(admin.TokenAdminService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "tokens_unavailable", "tokens unavailable", nil)
			return
		}
		if len(parts) == 1 && parts[0] != "" && r.Method == http.MethodPut {
			keyedValue, keyPresent, validKey := claimControlKey4247(w, r)
			if !validKey {
				return
			}
			if !requireJSONContentType(w, r) {
				return
			}
			var body admin.TokenRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			actor := actorFromRequest(r, trustedProxy)
			var token domain.FaucetTokenCatalogEntry
			var err error
			if keyPresent {
				keyed, ok := tokenSvc.(interface {
					UpdateTokenKey(context.Context, string, admin.TokenRequest, string, string) (domain.FaucetTokenCatalogEntry, error)
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "token_update_idempotency_unavailable", "durable token update idempotency unavailable", nil)
					return
				}
				token, err = keyed.UpdateTokenKey(r.Context(), parts[0], body, actor, keyedValue)
			} else {
				token, err = tokenSvc.UpdateToken(r.Context(), parts[0], body, actor)
			}
			if err != nil {
				// Preserve the store's distinction between a missing resource,
				// an idempotency-key collision and a stale/blocked catalog state.
				// Conflating these errors hides actionable conflicts from clients.
				if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "token_not_found", "token not found", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAuthorityRevalidationRequired) {
					WriteError(w, r, http.StatusConflict, "token_activation_verification_required", "use verified activation to re-enable a disabled token", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenRequestKeyConflict) {
					WriteError(w, r, http.StatusConflict, "token_request_key_conflict", "token request key conflict", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenReplayStateConflict) {
					WriteError(w, r, http.StatusConflict, "token_replay_state_conflict", "token state changed or update was rejected", nil)
					return
				}
				if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "token_update_audit_unavailable", "atomic token update audit unavailable", nil)
					return
				}
				WriteError(w, r, http.StatusBadRequest, "token_update_failed", "token update failed", nil)
				return
			}
			logAdminAudit(logger, r, "token_update", actor, token.ID, map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, token)
			return
		}
		if len(parts) == 2 && parts[1] == "disable" && r.Method == http.MethodPost {
			actor := actorFromRequest(r, trustedProxy)
			requestKey, keyPresent, validKey := claimControlKey4247(w, r)
			if !validKey {
				return
			}
			var err error
			if keyPresent {
				keyed, ok := tokenSvc.(interface {
					DisableTokenKey(context.Context, string, string, string) error
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "token_idempotency_unavailable", "durable token idempotency unavailable", nil)
					return
				}
				err = keyed.DisableTokenKey(r.Context(), parts[0], actor, requestKey)
			} else {
				err = tokenSvc.DisableToken(r.Context(), parts[0], actor)
			}
			if err != nil {
				if errors.Is(err, sqlite.ErrNotFound) || errors.Is(err, admin.ErrNotFound) {
					WriteError(w, r, http.StatusNotFound, "token_not_found_or_disabled", "token not found or already disabled", nil)
					return
				}
				// Iter5106: a malformed imported chronology is a state
				// conflict for both keyed and ordinary disable, not a
				// client-input error or a misleading replay-only failure.
				if errors.Is(err, sqlite.ErrTokenDisableChronologyConflict) {
					WriteError(w, r, http.StatusConflict, "token_disable_chronology_conflict", "token or dependent campaign chronology is inconsistent", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenReplayStateConflict) {
					WriteError(w, r, http.StatusConflict, "token_replay_state_conflict", "token state changed since the idempotent request", nil)
					return
				}
				if errors.Is(err, sqlite.ErrAdminTokenRequestKeyConflict) {
					WriteError(w, r, http.StatusConflict, "token_request_key_conflict", "idempotency key reused for another operation", nil)
					return
				}
				// A persistent store without atomic audit support is unavailable,
				// not an invalid client request. This distinction also applies
				// to unkeyed disables, which must never silently use fallback.
				if errors.Is(err, admin.ErrAtomicAuditRequired) {
					WriteError(w, r, http.StatusServiceUnavailable, "token_disable_audit_unavailable", "atomic token disable audit unavailable", nil)
					return
				}
				// Iter5063: malformed token IDs, actor or replay keys are client
				// errors, not an authority conflict. Check the specific sentinel
				// before the legacy ErrInvalidCampaign umbrella.
				if errors.Is(err, admin.ErrInvalidTokenDisableInput) {
					WriteError(w, r, http.StatusBadRequest, "token_disable_invalid_input", "invalid token disable input", nil)
					return
				}
				// Iter5009: an existing token blocked by verified authority or live
				// campaigns is a state conflict, not malformed input. Preserve the
				// same HTTP contract for keyed and unkeyed disable requests.
				if errors.Is(err, sqlite.ErrTokenDisableAuthorityConflict) || errors.Is(err, admin.ErrInvalidCampaign) {
					WriteError(w, r, http.StatusConflict, "token_disable_state_conflict", "token cannot be disabled in its current state", nil)
					return
				}
				WriteError(w, r, http.StatusBadRequest, "token_disable_failed", "token disable failed", nil)
				return
			}
			logAdminAudit(logger, r, "token_disable", actor, parts[0], map[string]any{"result": "success"})
			WriteJSON(w, http.StatusOK, map[string]string{"status": "disabled", "id": parts[0]})
			return
		}
		handleNotFound(w, r)
	}
}

func handleAdminTokenRegistrations(svc admin.AdminService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// The HTTP method contract is independent of optional backend support.
		// A disabled registration service must not turn an invalid method into 503.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		tokenSvc, ok := svc.(admin.TokenAdminService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "token_registrations_unavailable", "token registrations unavailable", nil)
			return
		}
		regs, err := tokenSvc.ListTokenRegistrations(r.Context(), r.URL.Query().Get("status"), adminListLimitFromQuery(r, 100), 0)
		if err != nil {
			WriteError(w, r, http.StatusInternalServerError, "token_registrations_unavailable", "token registrations unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"registrations": regs})
	}
}

func handleAdminTokenRegistrationDispatch(svc admin.AdminService, logger *observability.Logger, trustedProxy, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Keep empty leading path segments invalid; trim at most one trailing slash.
		tail := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		parts := strings.Split(tail, "/")
		// A recognized review resource must report 405 for unsupported methods,
		// rather than disguising a valid route as an unknown resource. Reject
		// empty identifiers before reaching the store to avoid ambiguous writes.
		if len(parts) != 2 || parts[0] == "" || parts[1] != "review" {
			handleNotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		// Resolve capability only after route and method validation: an absent
		// optional store cannot mask a malformed URL or unsupported HTTP verb.
		key, hasKey, validKey := claimControlKey4247(w, r)
		if !validKey {
			return
		}
		if hasKey {
			if _, ok := svc.(interface {
				ReviewTokenRegistrationWithAuditKey4306(context.Context, string, admin.RegistrationReviewRequest, string, string) (domain.FaucetTokenRegistration, error)
			}); !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable registration review idempotency unavailable", nil)
				return
			}
		}
		tokenSvc, ok := svc.(admin.TokenAdminService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "token_registrations_unavailable", "token registrations unavailable", nil)
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		var body admin.RegistrationReviewRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		actor := actorFromRequest(r, trustedProxy)
		var reg domain.FaucetTokenRegistration
		var err error
		if hasKey {
			adapter, ok := svc.(interface {
				ReviewTokenRegistrationWithAuditKey4306(context.Context, string, admin.RegistrationReviewRequest, string, string) (domain.FaucetTokenRegistration, error)
			})
			if !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable registration review idempotency unavailable", nil)
				return
			}
			reg, err = adapter.ReviewTokenRegistrationWithAuditKey4306(r.Context(), parts[0], body, actor, key)
			if errors.Is(err, sqlite.ErrRegistrationReviewKeyConflict4305) {
				WriteError(w, r, http.StatusConflict, "registration_review_key_conflict", "registration review key conflicts with persisted decision", nil)
				return
			}
			if errors.Is(err, admin.ErrAtomicAuditRequired) {
				WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable registration review idempotency unavailable", nil)
				return
			}
		} else {
			reg, err = tokenSvc.ReviewTokenRegistration(r.Context(), parts[0], body, actor)
		}
		if err != nil {
			// With a durable request key, a storage/commit error may occur
			// after the decision was committed. Do not label the outcome as
			// a bad request: the caller must retry the *same* key to recover
			// the receipt without creating a second decision.
			if hasKey {
				WriteError(w, r, http.StatusServiceUnavailable, "registration_review_retry_required", "registration review outcome uncertain; retry with the same idempotency key", nil)
				return
			}
			WriteError(w, r, http.StatusBadRequest, "token_registration_review_failed", "token registration review failed", nil)
			return
		}
		logAdminAudit(logger, r, "token_registration_review", actor, reg.ID, map[string]any{"status": reg.Status})
		WriteJSON(w, http.StatusOK, reg)
	}
}

// writeOwnerCampaignMutationError intentionally does not expose backend errors.
// A storage or ownership failure may contain private token/campaign identifiers,
// SQL details, or allowlist membership. Wallet callers receive a stable code.
func writeOwnerCampaignMutationError(w http.ResponseWriter, r *http.Request, code, message string) {
	WriteError(w, r, http.StatusBadRequest, code, message, nil)
}

// writeOwnerCampaignUpdateError maps stale optimistic writes to a stable 409
// without exposing SQL or wallet ownership details.
// writeOwnerCampaignServiceError5500 keeps durable domain rejections opaque,
// but distinguishes them from transient persistence/adapter failures. Returning
// 400 for SQLite outages made clients incorrectly treat retries as invalid.
func writeOwnerCampaignServiceError5500(w http.ResponseWriter, r *http.Request, err error, code, message string) {
	if errors.Is(err, admin.ErrInvalidCampaign) || errors.Is(err, admin.ErrNotFound) || errors.Is(err, domain.ErrNotFound) {
		writeOwnerCampaignMutationError(w, r, code, message)
		return
	}
	WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
}

func writeOwnerCampaignUpdateError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, sqlite.ErrCampaignVersionConflict) {
		WriteError(w, r, http.StatusConflict, "campaign_version_conflict", "campaign version conflict", nil)
		return
	}
	if errors.Is(err, sqlite.ErrCampaignRequestKeyConflict) {
		WriteError(w, r, http.StatusConflict, "campaign_request_key_conflict", "campaign request key conflict", nil)
		return
	}
	writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_update_failed", "owner campaign update failed")
}

// ownerCampaignCanceled5502 prevents a canceled request from reaching wallet
// proof or a campaign adapter, and suppresses stale success from adapters that
// disregard cancellation. It does not roll back an already committed write.
func ownerCampaignCanceled5502(w http.ResponseWriter, r *http.Request) bool {
	if r.Context().Err() == nil {
		return false
	}
	WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
	return true
}

func handleWalletOwnerCampaigns(read faucet.ReadService, svc admin.AdminService, trustedProxy string, allowedOrigins []string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if ownerCampaignCanceled5502(w, r) {
			return
		}
		ownerSvc, ok := svc.(admin.OwnerCampaignService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
			return
		}
		if r.Method == http.MethodPost {
			if !allowWalletOrigin(w, r, allowedOrigins) || !requireJSONContentType(w, r) {
				return
			}
			var body walletOwnerCampaignRequest
			if err := decodeJSONBody(w, r, &body); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
				return
			}
			owner, ok := parseHexAddress(body.OwnerAddress)
			if !ok {
				WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
				return
			}
			if body.RequestKey != "" && !domain.ValidTokenDisableReplayKey5086(body.RequestKey) {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign_request_key", "invalid campaign request key", nil)
				return
			}
			// 5515: creation has no previous CAS version. Reject before
			// consuming a one-use wallet challenge.
			if body.ExpectedUpdatedAt != "" {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
				return
			}
			if err := admin.ValidateOwnerCampaignRequest3932(body.CampaignRequest); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
				return
			}
			// Iter5784: reject unsupported atomic/keyed storage before burning
			// the owner's one-use proof; the writer still verifies permissions.
			if !ownerCampaignMutationReady5784(w, r, ownerSvc, "create", body.RequestKey != "", body.ExpectedUpdatedAt != "") {
				return
			}
			if !ownerCampaignStoreCompatible5809(w, r, read, ownerSvc, loggers...) {
				return
			}
			if !ownerCampaignBusinessReady5791(w, r, read, ownerSvc, owner, body.WalletChallengeID, body.WalletSignature, "create", body.CampaignRequest.ID, body.CampaignRequest, loggers...) {
				return
			}
			var campaign domain.Campaign
			var err error
			mutationStarted6561 := time.Now()
			if atomic, ok := ownerCampaignAtomicWriterFor5801(read, ownerSvc); ok {
				campaign, err = atomic.CreateOwnerCampaignWalletAtomic5801(r.Context(), owner, body.WalletChallengeID, body.WalletSignature, body.CampaignRequest, owner.Hex())
			} else {
				if !verifyWalletOwnerProof(w, r, read, owner, body.WalletChallengeID, body.WalletSignature, loggers...) {
					return
				}
				campaign, err = ownerSvc.CreateOwnerCampaign(r.Context(), owner, body.CampaignRequest, owner.Hex())
			}
			if ownerCampaignCanceled5502(w, r) {
				return
			}
			if ownerCampaignAtomicProofError5801(w, r, err) {
				return
			}
			if errors.Is(err, sqlite.ErrCampaignRequestKeyConflict) {
				WriteError(w, r, http.StatusConflict, "campaign_request_key_conflict", "campaign request key conflict", nil)
				return
			}
			// Iter5825: a keyed create receipt superseded by a newer campaign
			// version is a definitive conflict, not a transient SQLite outage.
			if errors.Is(err, sqlite.ErrCampaignVersionConflict) {
				WriteError(w, r, http.StatusConflict, "campaign_version_conflict", "campaign version conflict", nil)
				return
			}
			if err != nil {
				if !errors.Is(err, admin.ErrInvalidCampaign) && !errors.Is(err, admin.ErrNotFound) && !errors.Is(err, domain.ErrNotFound) {
					ownerCampaignDiagnostic6561(loggers, r, "create.mutation", err, time.Since(mutationStarted6561))
				}
				writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_create_failed", "owner campaign create failed")
				return
			}
			WriteJSON(w, http.StatusCreated, campaign)
			return
		}
		ownerRaw, challengeID, signature, proofErr := ownerCampaignProofQuery3923(r)
		if proofErr != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_wallet_proof_query", "invalid wallet proof query", nil)
			return
		}
		owner, ok := parseHexAddress(ownerRaw)
		if !ok {
			WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
			return
		}
		offset, err := ownerCampaignOffset3917(r)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_pagination", "invalid pagination", nil)
			return
		}
		limit, err := ownerCampaignLimit3920(r)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_pagination", "invalid pagination", nil)
			return
		}
		if !allowWalletOrigin(w, r, allowedOrigins) || !verifyWalletOwnerProof(w, r, read, owner, challengeID, signature, loggers...) {
			return
		}
		campaigns, err := ownerSvc.ListOwnerCampaigns(r.Context(), owner, limit, offset)
		if ownerCampaignCanceled5502(w, r) {
			return
		}
		if err != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"campaigns": campaigns})
	}
}

func handleWalletOwnerCampaignDispatch(read faucet.ReadService, svc admin.AdminService, trustedProxy string, allowedOrigins []string, prefix string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Parse the resource before resolving optional service capabilities or
		// verifying a wallet proof. A malformed URL must remain 404, and a
		// valid resource with the wrong verb must remain 405 even offline.
		tail := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		parts := strings.Split(tail, "/")
		validUpdate := len(parts) == 1 && parts[0] != ""
		validDisable := len(parts) == 2 && parts[0] != "" && parts[1] == "disable"
		if !validUpdate && !validDisable {
			handleNotFound(w, r)
			return
		}
		allowedMethod := http.MethodPut
		if validDisable {
			allowedMethod = http.MethodPost
		}
		if r.Method != allowedMethod {
			w.Header().Set("Allow", allowedMethod)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if ownerCampaignCanceled5502(w, r) {
			return
		}
		ownerSvc, ok := svc.(admin.OwnerCampaignService)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
			return
		}
		if !allowWalletOrigin(w, r, allowedOrigins) || !requireJSONContentType(w, r) {
			return
		}
		var body walletOwnerCampaignRequest
		if err := decodeJSONBody(w, r, &body); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		owner, ok := parseHexAddress(body.OwnerAddress)
		if !ok {
			WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
			return
		}
		// 5516: disable has no versioned CAS adapter; do not imply that a
		// supplied optimistic precondition was enforced.
		if validDisable && body.ExpectedUpdatedAt != "" {
			WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
			return
		}
		if validDisable && ownerCampaignUpdateID3929(parts[0], body.ID) != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_campaign_id", "invalid campaign id", nil)
			return
		}
		if validUpdate && ownerCampaignUpdateID3929(parts[0], body.ID) != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_campaign_id", "invalid campaign id", nil)
			return
		}
		if validUpdate {
			candidate := body.CampaignRequest
			if candidate.ID == "" {
				candidate.ID = parts[0]
			}
			if err := admin.ValidateOwnerCampaignRequest3932(candidate); err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
				return
			}
		}
		if (validDisable || validUpdate) && body.RequestKey != "" && !domain.ValidTokenDisableReplayKey5086(body.RequestKey) {
			WriteError(w, r, http.StatusBadRequest, "invalid_campaign_request_key", "invalid campaign request key", nil)
			return
		}
		// Iter5781: a keyed disable needs a dedicated durable capability.
		// Reject an unsupported adapter before consuming the owner's one-use
		// wallet proof; otherwise a retriable 503 burns a valid challenge.
		if validDisable && body.RequestKey != "" {
			if _, ok := ownerSvc.(interface {
				DisableOwnerCampaignKey(context.Context, common.Address, string, string, string) error
			}); !ok {
				WriteError(w, r, http.StatusServiceUnavailable, "owner_campaign_key_unavailable", "owner campaign keyed mutation unavailable", nil)
				return
			}
		}
		// 5515: a keyed update is only durable with an explicit CAS version.
		// Validate the version before consuming the wallet challenge.
		if validUpdate {
			version := strings.TrimSpace(body.ExpectedUpdatedAt)
			if body.RequestKey != "" && version == "" {
				WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
				return
			}
			if body.ExpectedUpdatedAt != "" {
				if _, err := time.Parse(time.RFC3339Nano, version); err != nil {
					WriteError(w, r, http.StatusBadRequest, "invalid_campaign", "invalid campaign", nil)
					return
				}
			}
		}
		operation := "update"
		if validDisable {
			operation = "disable"
		}
		if !ownerCampaignMutationReady5784(w, r, ownerSvc, operation, body.RequestKey != "", body.ExpectedUpdatedAt != "") {
			return
		}
		if !ownerCampaignStoreCompatible5809(w, r, read, ownerSvc, loggers...) {
			return
		}
		if !ownerCampaignBusinessReady5791(w, r, read, ownerSvc, owner, body.WalletChallengeID, body.WalletSignature, operation, parts[0], body.CampaignRequest, loggers...) {
			return
		}
		atomicWriter, atomicOwner := ownerCampaignAtomicWriterFor5801(read, ownerSvc)
		if !atomicOwner && !verifyWalletOwnerProof(w, r, read, owner, body.WalletChallengeID, body.WalletSignature, loggers...) {
			return
		}
		switch {
		case len(parts) == 1 && r.Method == http.MethodPut:
			var campaign domain.Campaign
			var err error
			if atomicOwner {
				campaign, err = atomicWriter.UpdateOwnerCampaignWalletAtomic5801(r.Context(), owner, body.WalletChallengeID, body.WalletSignature, parts[0], body.CampaignRequest, owner.Hex())
			} else {
				campaign, err = ownerSvc.UpdateOwnerCampaign(r.Context(), owner, parts[0], body.CampaignRequest, owner.Hex())
			}
			if ownerCampaignCanceled5502(w, r) {
				return
			}
			if ownerCampaignAtomicProofError5801(w, r, err) {
				return
			}
			if err != nil {
				writeOwnerCampaignUpdateError(w, r, err)
				return
			}
			WriteJSON(w, http.StatusOK, campaign)
		case len(parts) == 2 && parts[1] == "disable" && r.Method == http.MethodPost:
			var err error
			if atomicOwner {
				err = atomicWriter.DisableOwnerCampaignWalletAtomic5801(r.Context(), owner, body.WalletChallengeID, body.WalletSignature, parts[0], owner.Hex(), body.RequestKey)
			} else if body.RequestKey != "" {
				keyed, ok := ownerSvc.(interface {
					DisableOwnerCampaignKey(context.Context, common.Address, string, string, string) error
				})
				if !ok {
					WriteError(w, r, http.StatusServiceUnavailable, "owner_campaign_key_unavailable", "owner campaign keyed mutation unavailable", nil)
					return
				}
				err = keyed.DisableOwnerCampaignKey(r.Context(), owner, parts[0], owner.Hex(), body.RequestKey)
			} else {
				err = ownerSvc.DisableOwnerCampaign(r.Context(), owner, parts[0], owner.Hex())
			}
			if ownerCampaignCanceled5502(w, r) {
				return
			}
			if ownerCampaignAtomicProofError5801(w, r, err) {
				return
			}
			if err != nil {
				if errors.Is(err, sqlite.ErrCampaignRequestKeyConflict) {
					WriteError(w, r, http.StatusConflict, "campaign_request_key_conflict", "campaign request key conflict", nil)
					return
				}
				// Iter5825: the durable disable receipt no longer describes
				// current state after a later reactivation or update.
				if errors.Is(err, sqlite.ErrCampaignDisableReplayStale4431) {
					WriteError(w, r, http.StatusConflict, "campaign_disable_superseded", "campaign disable superseded", nil)
					return
				}
				writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_disable_failed", "owner campaign disable failed")
				return
			}
			WriteJSON(w, http.StatusOK, map[string]string{"status": "disabled", "id": parts[0]})
		default:
			w.Header().Set("Allow", "PUT, POST")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		}
	}
}

// Only built-in adapters exposing a reliable read-only preflight participate.
// This reduces deterministic proof burns, but is never a substitute for the
// transactional ownership/uniqueness checks performed by the final writer.
func ownerCampaignBusinessReady5791(w http.ResponseWriter, r *http.Request, read faucet.ReadService, svc admin.OwnerCampaignService, owner common.Address, challengeID, signature, action, id string, req admin.CampaignRequest, loggers ...*observability.Logger) bool {
	// Never reveal owner resource existence, token ownership or duplicate IDs
	// to callers that have not yet demonstrated a valid signed challenge.
	// External readers lacking this read-only contract retain previous behavior.
	proof, ok := read.(interface {
		CheckWalletProof(context.Context, common.Address, string, string) error
	})
	if !ok {
		return true
	}
	if err := proof.CheckWalletProof(r.Context(), owner, challengeID, signature); err != nil {
		return true // consuming verifier handles authentication and error mapping
	}

	checker, ok := svc.(interface {
		OwnerCampaignMutationPreflight(context.Context, common.Address, string, string, admin.CampaignRequest) error
	})
	if !ok {
		return true
	}
	preflightStarted6561 := time.Now()
	err := checker.OwnerCampaignMutationPreflight(r.Context(), owner, action, id, req)
	if err == nil {
		return true
	}
	if errors.Is(err, admin.ErrOwnerCampaignPreflightStale5794) {
		if ownerCampaignCanceled5502(w, r) {
			return false
		}
		WriteError(w, r, http.StatusConflict, "campaign_version_conflict", "campaign version conflict", nil)
		return false
	}
	if ownerCampaignCanceled5502(w, r) {
		return false
	}
	if !errors.Is(err, admin.ErrInvalidCampaign) && !errors.Is(err, admin.ErrNotFound) && !errors.Is(err, domain.ErrNotFound) {
		ownerCampaignDiagnostic6561(loggers, r, action+".preflight", err, time.Since(preflightStarted6561))
	}
	switch action {
	case "create":
		writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_create_failed", "owner campaign create failed")
	case "update":
		writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_update_failed", "owner campaign update failed")
	case "disable":
		writeOwnerCampaignServiceError5500(w, r, err, "owner_campaign_disable_failed", "owner campaign disable failed")
	default:
		WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
	}
	return false
}

// Optional capability inspection avoids consuming one-use proofs when our
// built-in admin adapters cannot guarantee the requested atomic mutation.
// External adapters without the optional contract retain their old behavior.
func ownerCampaignMutationReady5784(w http.ResponseWriter, r *http.Request, svc admin.OwnerCampaignService, action string, keyed, versioned bool) bool {
	if capability, ok := svc.(interface {
		OwnerCampaignMutationAvailable(string, bool, bool) bool
	}); ok && !capability.OwnerCampaignMutationAvailable(action, keyed, versioned) {
		WriteError(w, r, http.StatusServiceUnavailable, "owner_campaign_mutation_unavailable", "owner campaign mutation unavailable", nil)
		return false
	}
	return true
}

func verifyWalletOwnerProof(w http.ResponseWriter, r *http.Request, read faucet.ReadService, owner common.Address, challengeID, signature string, loggers ...*observability.Logger) bool {
	if ownerCampaignCanceled5502(w, r) {
		return false
	}
	verifier, ok := read.(walletProofVerifier)
	if !ok {
		walletInfraDiagnostic6560(loggers, r, "proof.adapter_missing", errors.New("adapter not available"), 0)
		WriteError(w, r, http.StatusServiceUnavailable, "wallet_proof_unavailable", "wallet proof unavailable", nil)
		return false
	}
	started6560 := time.Now()
	err := verifier.VerifyWalletProof(r.Context(), owner, challengeID, signature)
	if ownerCampaignCanceled5502(w, r) {
		return false
	}
	if err != nil {
		// 5501: cryptographic rejection is 401; a failing challenge store
		// is an outage, not evidence that the owner's signature is invalid.
		if errors.Is(err, faucet.ErrClaimRejected) || errors.Is(err, faucet.ErrWalletChallengeInvalid) {
			WriteError(w, r, http.StatusUnauthorized, "invalid_wallet_proof", "invalid wallet proof", nil)
		} else {
			walletInfraDiagnostic6560(loggers, r, "proof.verify", err, time.Since(started6560))
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_proof_unavailable", "wallet proof unavailable", nil)
		}
		return false
	}
	return true
}

func parseHexAddress(text string) (common.Address, bool) {
	if !common.IsHexAddress(strings.TrimSpace(text)) {
		return common.Address{}, false
	}
	return common.HexToAddress(strings.TrimSpace(text)), true
}
func parseDecimalBig(text string) (*big.Int, bool) {
	v, ok := new(big.Int).SetString(strings.TrimSpace(text), 10)
	return v, ok
}
