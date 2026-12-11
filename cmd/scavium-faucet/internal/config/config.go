// Package config loads and validates faucet runtime configuration.
package config

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Environment variable names consumed by the faucet configuration loader.
const (
	EnvBindAddr                             = "SCAVIUM_FAUCET_BIND_ADDR"
	EnvPublicBaseURL                        = "SCAVIUM_FAUCET_PUBLIC_BASE_URL"
	EnvRPCURL                               = "SCAVIUM_FAUCET_RPC_URL"
	EnvRPCSecondaryURLs                     = "SCAVIUM_FAUCET_RPC_SECONDARY_URLS"
	EnvTokenAutoApprove                     = "SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE"
	EnvTokenAuthorityRole                   = "SCAVIUM_FAUCET_TOKEN_AUTHORITY_ROLE"
	EnvChainID                              = "SCAVIUM_FAUCET_CHAIN_ID"
	EnvNetworkName                          = "SCAVIUM_FAUCET_NETWORK_NAME"
	EnvSymbol                               = "SCAVIUM_FAUCET_SYMBOL"
	EnvExplorerTxURL                        = "SCAVIUM_FAUCET_EXPLORER_TX_URL"
	EnvWalletPublicRPCURL                   = "SCAVIUM_FAUCET_WALLET_PUBLIC_RPC_URL"
	EnvAmountWei                            = "SCAVIUM_FAUCET_AMOUNT_WEI"
	EnvTokensJSON                           = "SCAVIUM_FAUCET_TOKENS_JSON"
	EnvDefaultTokenID                       = "SCAVIUM_FAUCET_DEFAULT_TOKEN_ID"
	EnvCooldownSeconds                      = "SCAVIUM_FAUCET_COOLDOWN_SECONDS"
	EnvDryRun                               = "SCAVIUM_FAUCET_DRY_RUN"
	EnvDatabasePath                         = "SCAVIUM_FAUCET_DATABASE_PATH"
	EnvRateLimitIPPerHour                   = "SCAVIUM_FAUCET_RATE_LIMIT_IP_PER_HOUR"
	EnvRateLimitAddrPerDay                  = "SCAVIUM_FAUCET_RATE_LIMIT_ADDR_PER_DAY"
	EnvDailyBudgetWei                       = "SCAVIUM_FAUCET_DAILY_BUDGET_WEI"
	EnvAbuseEnforcementEnabled              = "SCAVIUM_FAUCET_ABUSE_ENFORCEMENT_ENABLED"
	EnvAbuseEnforcementWindowSeconds        = "SCAVIUM_FAUCET_ABUSE_ENFORCEMENT_WINDOW_SECONDS"
	EnvAbuseEnforcementIPThreshold          = "SCAVIUM_FAUCET_ABUSE_ENFORCEMENT_IP_THRESHOLD"
	EnvAbuseEnforcementAddressThreshold     = "SCAVIUM_FAUCET_ABUSE_ENFORCEMENT_ADDRESS_THRESHOLD"
	EnvAbuseEnforcementFingerprintThreshold = "SCAVIUM_FAUCET_ABUSE_ENFORCEMENT_FINGERPRINT_THRESHOLD"
	EnvAbuseRiskScoreRejectThreshold        = "SCAVIUM_FAUCET_ABUSE_RISK_SCORE_REJECT_THRESHOLD"
	EnvAbuseBurstThreshold                  = "SCAVIUM_FAUCET_ABUSE_BURST_THRESHOLD"
	EnvAbuseBurstWindowSeconds              = "SCAVIUM_FAUCET_ABUSE_BURST_WINDOW_SECONDS"
	EnvAbuseRotatingIPThreshold             = "SCAVIUM_FAUCET_ABUSE_ROTATING_IP_THRESHOLD"
	EnvAbuseAddressClusterThreshold         = "SCAVIUM_FAUCET_ABUSE_ADDRESS_CLUSTER_THRESHOLD"
	EnvAbuseHoneypotEnabled                 = "SCAVIUM_FAUCET_ABUSE_HONEYPOT_ENABLED"
	EnvAbuseSignalRetentionDays             = "SCAVIUM_FAUCET_ABUSE_SIGNAL_RETENTION_DAYS"
	EnvTrustedProxy                         = "SCAVIUM_FAUCET_TRUSTED_PROXY"
	EnvCORSAllowedOrigins                   = "SCAVIUM_FAUCET_CORS_ALLOWED_ORIGINS"
	EnvWalletAllowedOrigins                 = "SCAVIUM_FAUCET_WALLET_ALLOWED_ORIGINS"
	EnvWorkerEnabled                        = "SCAVIUM_FAUCET_WORKER_ENABLED"
	EnvWorkerPollSeconds                    = "SCAVIUM_FAUCET_WORKER_POLL_SECONDS"
	EnvCanonicalAuditEnabled                = "SCAVIUM_FAUCET_CANONICAL_AUDIT_ENABLED"
	EnvCanonicalAuditBatchSize              = "SCAVIUM_FAUCET_CANONICAL_AUDIT_BATCH_SIZE"
	EnvWorkerAuditReadFailoverEnabled       = "SCAVIUM_FAUCET_WORKER_AUDIT_READ_FAILOVER_ENABLED"
	EnvWatcherEnabled                       = "SCAVIUM_FAUCET_WATCHER_ENABLED"
	EnvWatcherReadFailoverEnabled           = "SCAVIUM_FAUCET_WATCHER_READ_FAILOVER_ENABLED"
	EnvWatcherPollSeconds                   = "SCAVIUM_FAUCET_WATCHER_POLL_SECONDS"
	EnvMinConfirmations                     = "SCAVIUM_FAUCET_MIN_CONFIRMATIONS"
	// EnvPrivateKey holds the hex-encoded private key used to sign transactions.
	// Never log this value.
	EnvPrivateKey = "SCAVIUM_FAUCET_PRIVATE_KEY"

	// Captcha configuration.
	// EnvCaptchaProvider selects the captcha backend: "disabled", "dev",
	// "hcaptcha", "recaptcha", or "turnstile".
	EnvCaptchaProvider  = "SCAVIUM_FAUCET_CAPTCHA_PROVIDER"
	EnvCaptchaSiteKey   = "SCAVIUM_FAUCET_CAPTCHA_SITE_KEY"
	EnvCaptchaSecret    = "SCAVIUM_FAUCET_CAPTCHA_SECRET"
	EnvCaptchaVerifyURL = "SCAVIUM_FAUCET_CAPTCHA_VERIFY_URL"

	// EnvFaucetMode controls the operational mode: "active", "paused", or
	// "maintenance".
	EnvFaucetMode = "SCAVIUM_FAUCET_MODE"

	// EnvAdminToken is the bearer token required to access admin endpoints.
	// If empty, admin endpoints are disabled.  Never log this value.
	EnvAdminToken         = "SCAVIUM_FAUCET_ADMIN_TOKEN"
	EnvAdminOperatorToken = "SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN"
	EnvAdminViewerToken   = "SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN"
	// A separately controlled Ed25519 approver key; empty disables extraordinary revocations.
	EnvExtraordinaryApproverPublicKey = "SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_PUBLIC_KEY"
	// Explicit standby key for a controlled two-key rollover; empty disables it.
	EnvExtraordinaryApproverNextPublicKey = "SCAVIUM_FAUCET_EXTRAORDINARY_APPROVER_NEXT_PUBLIC_KEY"
)

// TokenConfig describes one claimable faucet asset.
type TokenConfig struct {
	ID             string
	Symbol         string
	Type           domain.TokenType
	Address        common.Address
	Decimals       int
	AmountWei      *big.Int
	DailyBudgetWei *big.Int
}

type tokenConfigJSON struct {
	ID             string `json:"id"`
	Symbol         string `json:"symbol"`
	Type           string `json:"type"`
	Address        string `json:"address"`
	Decimals       int    `json:"decimals"`
	AmountWei      string `json:"amount_wei"`
	DailyBudgetWei string `json:"daily_budget_wei"`
}

// Config is the validated runtime configuration required by the faucet service.
type Config struct {
	BindAddr           string
	PublicBaseURL      string
	RPCURL             string
	RPCSecondaryURLs   []string
	ChainID            int64
	TokenAutoApprove   bool
	TokenAuthorityRole common.Hash
	NetworkName        string
	Symbol             string
	Tokens             []TokenConfig
	DefaultTokenID     string
	ExplorerTxURL      string
	// WalletPublicRPCURL is an explicitly published wallet onboarding endpoint.
	// It must never default to the sender RPC (which may contain secrets).
	WalletPublicRPCURL                   string
	AmountWei                            *big.Int
	CooldownSeconds                      int
	DryRun                               bool
	DatabasePath                         string
	RateLimitIPPerHour                   int
	RateLimitAddrPerDay                  int
	DailyBudgetWei                       *big.Int
	AbuseEnforcementEnabled              bool
	AbuseEnforcementWindowSeconds        int
	AbuseEnforcementIPThreshold          int
	AbuseEnforcementAddressThreshold     int
	AbuseEnforcementFingerprintThreshold int
	AbuseRiskScoreRejectThreshold        int
	AbuseBurstThreshold                  int
	AbuseBurstWindowSeconds              int
	AbuseRotatingIPThreshold             int
	AbuseAddressClusterThreshold         int
	AbuseHoneypotEnabled                 bool
	AbuseSignalRetentionDays             int
	TrustedProxy                         string
	CORSAllowedOrigins                   []string
	WalletAllowedOrigins                 []string
	WorkerEnabled                        bool
	WorkerPollSeconds                    int
	CanonicalAuditEnabled                bool
	CanonicalAuditBatchSize              int
	WorkerAuditReadFailoverEnabled       bool
	WatcherEnabled                       bool
	WatcherReadFailoverEnabled           bool
	WatcherPollSeconds                   int
	MinConfirmations                     uint64
	// PrivateKeyHex is the hex-encoded signer key. Not required when DryRun=true.
	// Never log this value.
	PrivateKeyHex string

	// Captcha settings.
	// CaptchaProvider selects the backend.  Defaults to "disabled".
	CaptchaProvider string
	// CaptchaSiteKey is the public browser-side site key for the chosen provider.
	CaptchaSiteKey string
	// CaptchaSecret is the server-side secret for the chosen provider.
	// Never log this value.
	CaptchaSecret    string
	CaptchaVerifyURL string
	// ClaimAdmissionPolicy preserves CAPTCHA by default; opt-in is server-side.
	ClaimAdmissionPolicy string

	// FaucetMode is the operational mode of the faucet ("active", "paused", or
	// "maintenance").  Defaults to "active".
	FaucetMode string

	// AdminToken is the bearer token for admin endpoints.
	// Empty means admin API is disabled.  Never log this value.
	AdminToken         string
	AdminOperatorToken string
	AdminViewerToken   string
	// Hex-encoded public key only; private key must NEVER be loaded by this server.
	ExtraordinaryApproverPublicKey     string
	ExtraordinaryApproverNextPublicKey string
}

// LoadFromEnv loads configuration from the process environment and validates it.
func LoadFromEnv() (Config, error) {
	cfg, err := FromEnv(getenv)
	if err != nil {
		return Config{}, err
	}
	return cfg, cfg.Validate()
}

// FromEnv loads configuration values through lookup, applying Defaults first.
func FromEnv(lookup func(string) string) (Config, error) {
	cfg := Defaults()

	cfg.BindAddr = envOrDefault(lookup, EnvBindAddr, cfg.BindAddr)
	cfg.PublicBaseURL = envOrDefault(lookup, EnvPublicBaseURL, cfg.PublicBaseURL)
	cfg.RPCURL = envOrDefault(lookup, EnvRPCURL, cfg.RPCURL)
	cfg.RPCSecondaryURLs = splitCommaList(lookup(EnvRPCSecondaryURLs))
	cfg.NetworkName = envOrDefault(lookup, EnvNetworkName, cfg.NetworkName)
	cfg.Symbol = envOrDefault(lookup, EnvSymbol, cfg.Symbol)
	cfg.ExplorerTxURL = envOrDefault(lookup, EnvExplorerTxURL, cfg.ExplorerTxURL)
	cfg.WalletPublicRPCURL = strings.TrimSpace(lookup(EnvWalletPublicRPCURL))

	if raw := strings.TrimSpace(lookup(EnvTokenAutoApprove)); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvTokenAutoApprove, err)
		}
		cfg.TokenAutoApprove = value
	}
	if raw := strings.TrimSpace(lookup(EnvTokenAuthorityRole)); raw != "" {
		if len(raw) != 66 || !strings.HasPrefix(raw, "0x") || !isAuthorityRoleHex(raw) {
			return Config{}, fmt.Errorf("%s: expected nonzero 0x-prefixed 32-byte role hash", EnvTokenAuthorityRole)
		}
		cfg.TokenAuthorityRole = common.HexToHash(raw)
		if cfg.TokenAuthorityRole == (common.Hash{}) {
			return Config{}, fmt.Errorf("%s: DEFAULT_ADMIN_ROLE is not allowed", EnvTokenAuthorityRole)
		}
	}
	if raw := strings.TrimSpace(lookup(EnvChainID)); raw != "" {
		chainID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvChainID, err)
		}
		cfg.ChainID = chainID
	}

	if raw := strings.TrimSpace(lookup(EnvAmountWei)); raw != "" {
		amount, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			return Config{}, fmt.Errorf("%s: invalid integer", EnvAmountWei)
		}
		cfg.AmountWei = amount
	}

	if raw := strings.TrimSpace(lookup(EnvDefaultTokenID)); raw != "" {
		cfg.DefaultTokenID = raw
	}
	if raw := strings.TrimSpace(lookup(EnvTokensJSON)); raw != "" {
		tokens, err := parseTokensJSON(raw)
		if err == nil && len(tokens) == 0 {
			err = errors.New("explicit token catalog must not be empty")
		}
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvTokensJSON, err)
		}
		cfg.Tokens = tokens
	}

	if raw := strings.TrimSpace(lookup(EnvCooldownSeconds)); raw != "" {
		cooldown, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvCooldownSeconds, err)
		}
		cfg.CooldownSeconds = cooldown
	}

	if raw := strings.TrimSpace(lookup(EnvDryRun)); raw != "" {
		dryRun, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvDryRun, err)
		}
		cfg.DryRun = dryRun
	}

	cfg.DatabasePath = envOrDefault(lookup, EnvDatabasePath, cfg.DatabasePath)

	if raw := strings.TrimSpace(lookup(EnvRateLimitIPPerHour)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvRateLimitIPPerHour, err)
		}
		cfg.RateLimitIPPerHour = v
	}

	if raw := strings.TrimSpace(lookup(EnvRateLimitAddrPerDay)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvRateLimitAddrPerDay, err)
		}
		cfg.RateLimitAddrPerDay = v
	}

	if raw := strings.TrimSpace(lookup(EnvDailyBudgetWei)); raw != "" {
		v, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			return Config{}, fmt.Errorf("%s: invalid integer", EnvDailyBudgetWei)
		}
		cfg.DailyBudgetWei = v
	}

	if raw := strings.TrimSpace(lookup(EnvAbuseEnforcementEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseEnforcementEnabled, err)
		}
		cfg.AbuseEnforcementEnabled = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseEnforcementWindowSeconds)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseEnforcementWindowSeconds, err)
		}
		cfg.AbuseEnforcementWindowSeconds = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseEnforcementIPThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseEnforcementIPThreshold, err)
		}
		cfg.AbuseEnforcementIPThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseEnforcementAddressThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseEnforcementAddressThreshold, err)
		}
		cfg.AbuseEnforcementAddressThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseEnforcementFingerprintThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseEnforcementFingerprintThreshold, err)
		}
		cfg.AbuseEnforcementFingerprintThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseRiskScoreRejectThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseRiskScoreRejectThreshold, err)
		}
		cfg.AbuseRiskScoreRejectThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseBurstThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseBurstThreshold, err)
		}
		cfg.AbuseBurstThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseBurstWindowSeconds)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseBurstWindowSeconds, err)
		}
		cfg.AbuseBurstWindowSeconds = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseRotatingIPThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseRotatingIPThreshold, err)
		}
		cfg.AbuseRotatingIPThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseAddressClusterThreshold)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseAddressClusterThreshold, err)
		}
		cfg.AbuseAddressClusterThreshold = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseHoneypotEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseHoneypotEnabled, err)
		}
		cfg.AbuseHoneypotEnabled = v
	}
	if raw := strings.TrimSpace(lookup(EnvAbuseSignalRetentionDays)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvAbuseSignalRetentionDays, err)
		}
		cfg.AbuseSignalRetentionDays = v
	}

	cfg.TrustedProxy = strings.TrimSpace(lookup(EnvTrustedProxy))
	cfg.CORSAllowedOrigins = splitCommaList(lookup(EnvCORSAllowedOrigins))
	cfg.WalletAllowedOrigins = splitCommaList(lookup(EnvWalletAllowedOrigins))
	cfg.PrivateKeyHex = strings.TrimSpace(lookup(EnvPrivateKey))

	if raw := strings.TrimSpace(lookup(EnvWorkerEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWorkerEnabled, err)
		}
		cfg.WorkerEnabled = v
	}
	if raw := strings.TrimSpace(lookup(EnvWorkerPollSeconds)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWorkerPollSeconds, err)
		}
		cfg.WorkerPollSeconds = v
	}
	if raw := strings.TrimSpace(lookup(EnvCanonicalAuditEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvCanonicalAuditEnabled, err)
		}
		cfg.CanonicalAuditEnabled = v
	}
	if raw := strings.TrimSpace(lookup(EnvCanonicalAuditBatchSize)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvCanonicalAuditBatchSize, err)
		}
		cfg.CanonicalAuditBatchSize = v
	}
	if raw := strings.TrimSpace(lookup(EnvWorkerAuditReadFailoverEnabled)); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWorkerAuditReadFailoverEnabled, err)
		}
		cfg.WorkerAuditReadFailoverEnabled = enabled
	}
	if raw := strings.TrimSpace(lookup(EnvWatcherEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWatcherEnabled, err)
		}
		cfg.WatcherEnabled = v
	} else if !cfg.DryRun {
		cfg.WatcherEnabled = true
	}
	if raw := strings.TrimSpace(lookup(EnvWatcherReadFailoverEnabled)); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWatcherReadFailoverEnabled, err)
		}
		cfg.WatcherReadFailoverEnabled = v
	}
	if raw := strings.TrimSpace(lookup(EnvWatcherPollSeconds)); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvWatcherPollSeconds, err)
		}
		cfg.WatcherPollSeconds = v
	}
	if raw := strings.TrimSpace(lookup(EnvMinConfirmations)); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvMinConfirmations, err)
		}
		cfg.MinConfirmations = v
	}

	cfg.ClaimAdmissionPolicy = strings.TrimSpace(envOrDefault(lookup, EnvClaimAdmissionPolicy6567, cfg.ClaimAdmissionPolicy))
	cfg.CaptchaProvider = strings.ToLower(envOrDefault(lookup, EnvCaptchaProvider, cfg.CaptchaProvider))
	cfg.CaptchaSiteKey = strings.TrimSpace(lookup(EnvCaptchaSiteKey))
	cfg.CaptchaSecret = strings.TrimSpace(lookup(EnvCaptchaSecret))
	cfg.CaptchaVerifyURL = envOrDefault(lookup, EnvCaptchaVerifyURL, cfg.CaptchaVerifyURL)
	cfg.FaucetMode = envOrDefault(lookup, EnvFaucetMode, cfg.FaucetMode)
	cfg.AdminToken = strings.TrimSpace(lookup(EnvAdminToken))
	cfg.AdminOperatorToken = strings.TrimSpace(lookup(EnvAdminOperatorToken))
	cfg.AdminViewerToken = strings.TrimSpace(lookup(EnvAdminViewerToken))
	cfg.ExtraordinaryApproverPublicKey = strings.TrimSpace(lookup(EnvExtraordinaryApproverPublicKey))
	cfg.ExtraordinaryApproverNextPublicKey = strings.TrimSpace(lookup(EnvExtraordinaryApproverNextPublicKey))

	return cfg, nil
}

// Defaults returns the development-safe faucet configuration baseline.
func Defaults() Config {
	return Config{
		BindAddr:                             "127.0.0.1:18080",
		PublicBaseURL:                        "http://127.0.0.1:18080",
		RPCURL:                               "http://127.0.0.1:18545",
		ChainID:                              31337,
		NetworkName:                          "scavium-dev",
		Symbol:                               "SCAV",
		DefaultTokenID:                       "native",
		ExplorerTxURL:                        "",
		AmountWei:                            big.NewInt(1_000_000_000_000_000_000),
		CooldownSeconds:                      int((24 * time.Hour).Seconds()),
		DryRun:                               true,
		DatabasePath:                         "cmd/scavium-faucet/data/scavium-faucet.db",
		RateLimitIPPerHour:                   10,
		RateLimitAddrPerDay:                  3,
		DailyBudgetWei:                       nil,
		AbuseEnforcementEnabled:              true,
		AbuseEnforcementWindowSeconds:        3600,
		AbuseEnforcementIPThreshold:          20,
		AbuseEnforcementAddressThreshold:     12,
		AbuseEnforcementFingerprintThreshold: 15,
		AbuseRiskScoreRejectThreshold:        5,
		AbuseBurstThreshold:                  25,
		AbuseBurstWindowSeconds:              300,
		AbuseRotatingIPThreshold:             8,
		AbuseAddressClusterThreshold:         12,
		AbuseHoneypotEnabled:                 false,
		AbuseSignalRetentionDays:             30,
		TrustedProxy:                         "",
		CORSAllowedOrigins:                   nil,
		WalletAllowedOrigins:                 nil,
		WorkerEnabled:                        true,
		WorkerPollSeconds:                    5,
		CanonicalAuditEnabled:                false,
		CanonicalAuditBatchSize:              20,
		WatcherEnabled:                       false,
		WatcherPollSeconds:                   15,
		MinConfirmations:                     1,
		ClaimAdmissionPolicy:                 ClaimAdmissionCaptcha6567,
		CaptchaProvider:                      "disabled",
		CaptchaVerifyURL:                     "",
		FaucetMode:                           "active",
	}
}

func isLimitedBroadcast5477(ip net.IP) bool {
	v4 := ip.To4()
	return v4 != nil && v4[0] == 255 && v4[1] == 255 && v4[2] == 255 && v4[3] == 255
}

// Validate reports configuration errors that would prevent the faucet from running safely.
func (c Config) Validate() error {
	var errs []error
	// Iter5427: iputil accepts exactly one trusted *literal* proxy IP.
	// Fail at startup instead of silently disabling forwarding identity
	// when the operator supplies a hostname, CIDR, port or comma-list.
	if c.TrustedProxy != "" {
		proxyIP := net.ParseIP(c.TrustedProxy)
		if strings.TrimSpace(c.TrustedProxy) != c.TrustedProxy || proxyIP == nil || proxyIP.IsUnspecified() || proxyIP.IsMulticast() || isLimitedBroadcast5477(proxyIP) {
			// 5477: a wildcard, multicast or broadcast address cannot be
			// the direct TCP peer acting as the single trusted proxy.
			// Detect this at startup, rather than silently accepting a
			// configuration that cannot establish an operator's trust model.
			errs = append(errs, fmt.Errorf("%s: expected one usable unicast IPv4/IPv6 proxy address (no CIDR, port or hostname)", EnvTrustedProxy))
		}
	}
	// 5442: the role middleware deliberately rejects a bearer token that
	// authenticates more than one role. Detect accidental role credential
	// reuse during startup rather than silently making both roles unusable.
	roleCredentials := []struct{ name, token string }{
		{EnvAdminToken, c.AdminToken},
		{EnvAdminOperatorToken, c.AdminOperatorToken},
		{EnvAdminViewerToken, c.AdminViewerToken},
	}
	for i := 0; i < len(roleCredentials); i++ {
		if roleCredentials[i].token == "" {
			continue
		}
		for j := i + 1; j < len(roleCredentials); j++ {
			if roleCredentials[i].token == roleCredentials[j].token {
				errs = append(errs, fmt.Errorf("admin role credentials must be distinct: %s and %s", roleCredentials[i].name, roleCredentials[j].name))
			}
		}
	}
	if c.ExtraordinaryApproverPublicKey != "" {
		key, err := hex.DecodeString(c.ExtraordinaryApproverPublicKey)
		if err != nil || len(key) != ed25519.PublicKeySize {
			errs = append(errs, fmt.Errorf("%s: expected exactly %d hex-encoded public-key bytes", EnvExtraordinaryApproverPublicKey, ed25519.PublicKeySize))
		}
	}

	if c.ExtraordinaryApproverNextPublicKey != "" {
		key, err := hex.DecodeString(c.ExtraordinaryApproverNextPublicKey)
		if err != nil || len(key) != ed25519.PublicKeySize {
			errs = append(errs, fmt.Errorf("%s: expected exactly %d hex-encoded public-key bytes", EnvExtraordinaryApproverNextPublicKey, ed25519.PublicKeySize))
		}
		// Rollover is opt-in and requires a distinct, configured primary key.
		if c.ExtraordinaryApproverPublicKey == "" || strings.EqualFold(c.ExtraordinaryApproverNextPublicKey, c.ExtraordinaryApproverPublicKey) {
			errs = append(errs, fmt.Errorf("%s: requires a distinct configured primary public key", EnvExtraordinaryApproverNextPublicKey))
		}
	}

	if strings.TrimSpace(c.BindAddr) == "" {
		errs = append(errs, errors.New("bind address is required"))
	}
	if strings.TrimSpace(c.PublicBaseURL) == "" {
		errs = append(errs, errors.New("public base URL is required"))
	}
	if strings.TrimSpace(c.RPCURL) == "" {
		errs = append(errs, errors.New("RPC URL is required"))
	} else if err := validateRPCURL(c.RPCURL); err != nil {
		errs = append(errs, fmt.Errorf("primary RPC URL: %w", err))
	}
	for _, rpcURL := range c.RPCSecondaryURLs {
		if strings.TrimSpace(rpcURL) == "" {
			errs = append(errs, errors.New("secondary RPC URLs must not be empty"))
		} else if err := validateRPCURL(rpcURL); err != nil {
			errs = append(errs, fmt.Errorf("secondary RPC URL: %w", err))
		}
		if strings.TrimSpace(rpcURL) == strings.TrimSpace(c.RPCURL) {
			errs = append(errs, errors.New("secondary RPC URLs must not duplicate primary RPC URL"))
		}
	}
	// Iter6463: only an explicit operator-published HTTPS endpoint may be
	// exported to untrusted browsers and injected wallets. Never expose RPCURL.
	if c.WalletPublicRPCURL != "" {
		if err := validateWalletPublicRPCURL6463(c.WalletPublicRPCURL); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", EnvWalletPublicRPCURL, err))
		}
	}
	if c.ChainID <= 0 {
		errs = append(errs, errors.New("chain ID must be positive"))
	}
	if strings.TrimSpace(c.NetworkName) == "" {
		errs = append(errs, errors.New("network name is required"))
	}
	if strings.TrimSpace(c.Symbol) == "" {
		errs = append(errs, errors.New("symbol is required"))
	}
	if c.AmountWei == nil || c.AmountWei.Sign() <= 0 {
		errs = append(errs, errors.New("amount wei must be positive"))
	}

	if err := c.validateTokens(); err != nil {
		errs = append(errs, err)
	}
	if c.CooldownSeconds < 0 {
		errs = append(errs, errors.New("cooldown seconds must be zero or positive"))
	}
	if c.CooldownSeconds > domain.MaxCooldownSeconds {
		errs = append(errs, errors.New("cooldown seconds exceed supported duration"))
	}
	if c.AbuseEnforcementWindowSeconds <= 0 {
		errs = append(errs, errors.New("abuse enforcement window seconds must be positive"))
	}
	if c.AbuseEnforcementIPThreshold < 0 {
		errs = append(errs, errors.New("abuse enforcement IP threshold must be zero or positive"))
	}
	if c.AbuseEnforcementAddressThreshold < 0 {
		errs = append(errs, errors.New("abuse enforcement address threshold must be zero or positive"))
	}
	if c.AbuseEnforcementFingerprintThreshold < 0 {
		errs = append(errs, errors.New("abuse enforcement fingerprint threshold must be zero or positive"))
	}
	if c.AbuseRiskScoreRejectThreshold < 0 {
		errs = append(errs, errors.New("abuse risk score reject threshold must be zero or positive"))
	}
	if c.AbuseBurstThreshold < 0 {
		errs = append(errs, errors.New("abuse burst threshold must be zero or positive"))
	}
	if c.AbuseBurstWindowSeconds <= 0 {
		errs = append(errs, errors.New("abuse burst window seconds must be positive"))
	}
	if c.AbuseRotatingIPThreshold < 0 {
		errs = append(errs, errors.New("abuse rotating IP threshold must be zero or positive"))
	}
	if c.AbuseAddressClusterThreshold < 0 {
		errs = append(errs, errors.New("abuse address cluster threshold must be zero or positive"))
	}
	if c.AbuseSignalRetentionDays < 0 {
		errs = append(errs, errors.New("abuse signal retention days must be zero or positive"))
	}
	if strings.TrimSpace(c.DatabasePath) == "" {
		errs = append(errs, errors.New("database path is required"))
	}
	for _, origin := range c.CORSAllowedOrigins {
		if strings.TrimSpace(origin) == "*" {
			errs = append(errs, errors.New("CORS allowed origins must not contain wildcard"))
		}
	}
	for _, origin := range c.WalletAllowedOrigins {
		if strings.TrimSpace(origin) == "*" {
			errs = append(errs, errors.New("wallet allowed origins must not contain wildcard"))
		}
	}
	if !ValidClaimAdmissionPolicy6567(c.ClaimAdmissionPolicy) {
		errs = append(errs, errors.New("unsupported claim admission policy"))
	}
	provider := strings.TrimSpace(strings.ToLower(c.CaptchaProvider))
	switch provider {
	case "", "disabled", "dev", "hcaptcha", "recaptcha", "turnstile":
	default:
		errs = append(errs, fmt.Errorf("unsupported captcha provider %q", c.CaptchaProvider))
	}
	if provider == "hcaptcha" || provider == "recaptcha" || provider == "turnstile" {
		if strings.TrimSpace(c.CaptchaSiteKey) == "" {
			errs = append(errs, fmt.Errorf("captcha provider %q requires site key", provider))
		}
		if strings.TrimSpace(c.CaptchaSecret) == "" {
			errs = append(errs, fmt.Errorf("captcha provider %q requires secret", provider))
		}
	}

	if c.WorkerPollSeconds <= 0 {
		errs = append(errs, errors.New("worker poll seconds must be positive"))
	}
	if c.CanonicalAuditBatchSize < 1 || c.CanonicalAuditBatchSize > 1000 {
		errs = append(errs, errors.New("canonical audit batch size must be 1..1000"))
	}
	if c.CanonicalAuditEnabled && (c.DryRun || !c.WorkerEnabled) {
		errs = append(errs, errors.New("canonical audit requires a live enabled worker"))
	}
	if c.WorkerAuditReadFailoverEnabled {
		if !c.CanonicalAuditEnabled || c.DryRun || !c.WorkerEnabled {
			errs = append(errs, errors.New("worker audit read failover requires live canonical audit and enabled worker"))
		}
		if len(c.RPCSecondaryURLs) == 0 {
			errs = append(errs, errors.New("worker audit read failover requires secondary RPC URL"))
		}
	}
	if c.WatcherReadFailoverEnabled {
		if c.DryRun || !c.WatcherEnabled || len(c.RPCSecondaryURLs) == 0 {
			errs = append(errs, errors.New("watcher read failover requires live watcher and secondary RPC URL"))
		}
	}
	if c.WatcherPollSeconds <= 0 {
		errs = append(errs, errors.New("watcher poll seconds must be positive"))
	}

	return errors.Join(errs...)
}

// NormalizedTokens returns the configured token list, falling back to the legacy
// single native token fields when SCAVIUM_FAUCET_TOKENS_JSON is not set.
func (c Config) NormalizedTokens() []TokenConfig {
	if len(c.Tokens) > 0 {
		out := make([]TokenConfig, 0, len(c.Tokens))
		for _, token := range c.Tokens {
			out = append(out, normalizeToken(token, c))
		}
		return out
	}
	return []TokenConfig{normalizeToken(TokenConfig{
		ID:        "native",
		Symbol:    c.Symbol,
		Type:      domain.TokenTypeNative,
		Decimals:  18,
		AmountWei: c.AmountWei,
	}, c)}
}

// DefaultToken returns the token used by backward-compatible claim requests that
// do not specify token_id.
func (c Config) DefaultToken() TokenConfig {
	tokens := c.NormalizedTokens()
	wanted := strings.TrimSpace(c.DefaultTokenID)
	if wanted == "" {
		wanted = "native"
	}
	for _, token := range tokens {
		if token.ID == wanted {
			return token
		}
	}
	if len(tokens) == 0 {
		return normalizeToken(TokenConfig{}, c)
	}
	return tokens[0]
}

// TokenByID resolves a configured token by id. Empty id resolves to DefaultToken.
func (c Config) TokenByID(id string) (TokenConfig, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return c.DefaultToken(), true
	}
	for _, token := range c.NormalizedTokens() {
		if token.ID == id {
			return token, true
		}
	}
	return TokenConfig{}, false
}

func (c Config) validateTokens() error {
	tokens := c.NormalizedTokens()
	if len(tokens) == 0 {
		return errors.New("at least one faucet token is required")
	}
	seen := map[string]struct{}{}
	var errs []error
	for _, token := range tokens {
		if strings.TrimSpace(token.ID) == "" {
			errs = append(errs, errors.New("token id is required"))
		}
		if _, exists := seen[token.ID]; exists {
			errs = append(errs, fmt.Errorf("duplicate token id %q", token.ID))
		}
		seen[token.ID] = struct{}{}
		if strings.TrimSpace(token.Symbol) == "" {
			errs = append(errs, fmt.Errorf("token %q symbol is required", token.ID))
		}
		if !domain.IsValidTokenType(token.Type) {
			errs = append(errs, fmt.Errorf("token %q has unsupported type %q", token.ID, token.Type))
		}
		if token.Type == domain.TokenTypeERC20 && token.Address == (common.Address{}) {
			errs = append(errs, fmt.Errorf("token %q ERC20 address is required", token.ID))
		}
		if token.Decimals < 0 {
			errs = append(errs, fmt.Errorf("token %q decimals must be zero or positive", token.ID))
		} else if token.Type == domain.TokenTypeERC20 && token.Decimals > 255 {
			errs = append(errs, fmt.Errorf("token %q ERC20 decimals must fit uint8 (0..255)", token.ID))
		}
		if token.AmountWei == nil || token.AmountWei.Sign() <= 0 {
			errs = append(errs, fmt.Errorf("token %q amount wei must be positive", token.ID))
		}
		if token.DailyBudgetWei != nil && token.DailyBudgetWei.Sign() < 0 {
			errs = append(errs, fmt.Errorf("token %q daily budget wei must be zero or positive", token.ID))
		}
	}
	if _, ok := c.TokenByID(c.DefaultTokenID); !ok {
		errs = append(errs, fmt.Errorf("default token %q is not configured", c.DefaultTokenID))
	}
	return errors.Join(errs...)
}

func normalizeToken(token TokenConfig, cfg Config) TokenConfig {
	if strings.TrimSpace(token.ID) == "" {
		token.ID = "native"
	}
	token.ID = strings.TrimSpace(token.ID)
	if strings.TrimSpace(token.Symbol) == "" {
		token.Symbol = cfg.Symbol
	}
	token.Symbol = strings.TrimSpace(token.Symbol)
	if token.Type == "" {
		token.Type = domain.TokenTypeNative
	}
	token.Type = domain.TokenType(strings.ToLower(strings.TrimSpace(string(token.Type))))
	if token.Decimals == 0 && token.Type == domain.TokenTypeNative {
		token.Decimals = 18
	}
	if token.AmountWei == nil {
		token.AmountWei = copyBigInt(cfg.AmountWei)
	} else {
		token.AmountWei = copyBigInt(token.AmountWei)
	}
	if token.DailyBudgetWei == nil {
		token.DailyBudgetWei = copyBigIntOrNil(cfg.DailyBudgetWei)
	} else {
		token.DailyBudgetWei = copyBigInt(token.DailyBudgetWei)
	}
	return token
}

func parseTokensJSON(raw string) ([]TokenConfig, error) {
	var encoded []tokenConfigJSON
	if err := json.Unmarshal([]byte(raw), &encoded); err != nil {
		return nil, err
	}
	tokens := make([]TokenConfig, 0, len(encoded))
	for _, item := range encoded {
		amount, err := parseRequiredBigInt(item.AmountWei, "amount_wei")
		if err != nil {
			return nil, err
		}
		budget, err := parseOptionalBigInt(item.DailyBudgetWei, "daily_budget_wei")
		if err != nil {
			return nil, err
		}
		address := common.Address{}
		if strings.TrimSpace(item.Address) != "" {
			if !common.IsHexAddress(strings.TrimSpace(item.Address)) {
				return nil, fmt.Errorf("invalid token address %q", item.Address)
			}
			address = common.HexToAddress(strings.TrimSpace(item.Address))
		}
		tokens = append(tokens, TokenConfig{
			ID:             strings.TrimSpace(item.ID),
			Symbol:         strings.TrimSpace(item.Symbol),
			Type:           domain.TokenType(strings.ToLower(strings.TrimSpace(item.Type))),
			Address:        address,
			Decimals:       item.Decimals,
			AmountWei:      amount,
			DailyBudgetWei: budget,
		})
	}
	return tokens, nil
}

func parseRequiredBigInt(raw, field string) (*big.Int, error) {
	value, err := parseOptionalBigInt(raw, field)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, fmt.Errorf("%s is required", field)
	}
	return value, nil
}

func parseOptionalBigInt(raw, field string) (*big.Int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		return nil, fmt.Errorf("%s: invalid integer", field)
	}
	return value, nil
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

func getenv(key string) string {
	return os.Getenv(key)
}

func envOrDefault(lookup func(string) string, key, fallback string) string {
	if value := strings.TrimSpace(lookup(key)); value != "" {
		return value
	}
	return fallback
}

func splitCommaList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			values = append(values, value)
		}
	}
	return values
}

// isAuthorityRoleHex enforces an exact 32-byte hex role without silent padding.
func isAuthorityRoleHex(raw string) bool {
	if len(raw) != 66 || !strings.HasPrefix(raw, "0x") {
		return false
	}
	for _, ch := range raw[2:] {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return false
		}
	}
	return true
}

// validateRPCURL rejects ambiguous endpoints before an operator-configured RPC
// client can interpret them. This validates syntax, not chain identity or trust:
// runtime ChainID and canonical evidence checks remain mandatory.
func validateRPCURL(raw string) error {
	if raw != strings.TrimSpace(raw) {
		return errors.New("leading or trailing whitespace is not allowed")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil {
		return errors.New("invalid URL")
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" || parsed.Opaque != "" {
		return errors.New("expected absolute HTTP(S) URL with host, without credentials or fragment")
	}
	// Iter1632: url.Parse accepts port zero and ports beyond the TCP range.
	// Reject these at configuration time rather than deferring failure to an
	// RPC dial (which may happen after other startup side effects).
	if port := parsed.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("RPC URL port must be between 1 and 65535")
		}
	}
	return nil
}

// validateWalletPublicRPCURL6463 is deliberately stricter than the operator's
// backend RPC URL: this value is sent to arbitrary site visitors' wallets.
// A private/credential-bearing sender endpoint must never leak to clients.
func validateWalletPublicRPCURL6463(raw string) error {
	if raw != strings.TrimSpace(raw) || len(raw) > 1024 {
		return errors.New("wallet RPC URL must be trimmed and at most 1024 bytes")
	}
	u, err := url.Parse(raw)
	if err != nil || u == nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery || u.Opaque != "" {
		return errors.New("wallet RPC URL must be an absolute HTTPS URL without userinfo, query or fragment")
	}
	if err := validateRPCURL(raw); err != nil {
		return err
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return errors.New("wallet RPC URL must use a publicly reachable hostname")
	}
	if ip := net.ParseIP(host); ip != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback()) {
		return errors.New("wallet RPC URL cannot target a private, loopback or reserved IP")
	}
	return nil
}
