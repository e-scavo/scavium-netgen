// Package app wires faucet configuration into the top-level HTTP application.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/captcha"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/httpapi"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/ready"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/version"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
)

// App holds the runtime configuration and root HTTP handler for the faucet.
type App struct {
	Config  config.Config
	Handler http.Handler

	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	closeOnce  sync.Once
	closeErr   error
	closeFuncs []func(context.Context) error
}

type senderBundle struct {
	sender       domain.Sender
	chainClient  chain.ClosableChainClient
	signer       chain.Signer
	selectedRPC  string
	selectedRPCN int
}

type walletRuntimeProvider struct {
	cfg           config.Config
	catalog       domain.FaucetTokenCatalogStore
	client        chain.ChainClient
	pendingNoncer chain.PendingNonceClient
	caller        chain.ContractCaller
	signer        chain.Signer
}

// New constructs the faucet application with its configured HTTP handler tree.
func New(cfg config.Config) (*App, error) {
	return NewWithLogger(cfg, nil)
}

// NewWithLogger constructs the faucet application and wires request logging when logger is provided.
func NewWithLogger(cfg config.Config, logger *observability.Logger) (*App, error) {
	ctx, cancel := context.WithCancel(context.Background())

	store, err := openStore(cfg.DatabasePath)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("open sqlite store: %w", err)
	}
	if _, err := abuse.PruneSignalsByRetention(ctx, store, cfg.AbuseSignalRetentionDays, time.Now().UTC()); err != nil {
		_ = store.Close()
		cancel()
		return nil, fmt.Errorf("prune abuse signals: %w", err)
	}

	senderBundle, err := newSender(ctx, cfg)
	if err != nil {
		_ = store.Close()
		cancel()
		return nil, err
	}

	if !cfg.DryRun {
		// Reconcile only receipts that are successful and sufficiently confirmed.
		// Missing receipts, reverted transfers, RPC failures, and malformed journal
		// evidence must never permit a second payment after restart.
		if senderBundle.chainClient == nil {
			_ = store.Close()
			cancel()
			return nil, fmt.Errorf("live payout startup requires a chain client for reconciliation")
		}
		// Validate the complete local journal before reconciliation can change
		// persisted claim or journal state. A corrupt historical entry must not
		// be masked by a successful receipt for an unrelated attempt.
		if _, inspectErr := store.InspectSendingRecoveryEvidence(ctx); inspectErr != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("live payout pre-reconciliation journal inspection failed: %w", inspectErr)
		}
		if _, reconcileErr := store.ReconcileConfirmedSignedTransactions(ctx, senderBundle.chainClient, cfg.MinConfirmations); reconcileErr != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("signed transaction startup reconciliation failed: %w", reconcileErr)
		}
		// Never restart a payout worker while any signed attempt remains
		// unresolved. Absence of a receipt is not proof of non-broadcast.
		pending, pendingErr := store.UnresolvedSignedTransactionCount(ctx)
		if pendingErr != nil || pending != 0 {
			_ = store.Close()
			if senderBundle.chainClient != nil {
				senderBundle.chainClient.Close()
			}
			cancel()
			return nil, fmt.Errorf("signed transaction startup reconciliation required (unresolved=%d): %v", pending, pendingErr)
		}
		// A claim left in sending without an unresolved journal may represent
		// an interrupted reservation or a legacy broadcast. Never silently
		// resume payouts while its provenance remains unknown. This check is
		// read-only; operator investigation is required before any release.
		// The strict inspector also fails closed on detached or malformed signed
		// journal evidence, even when no sending reservation remains.
		reservations, inspectErr := store.InspectSendingRecoveryEvidence(ctx)
		if livePayoutInspectionBlocksWorker(cfg.WorkerEnabled, len(reservations), inspectErr) {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("live payout startup blocked by journal integrity or sending reservations (count=%d, worker_enabled=%t): %v", len(reservations), cfg.WorkerEnabled, inspectErr)
		}
		if liveSender, ok := senderBundle.sender.(*chain.EthSender); ok {
			liveSender.SetJournal(store)
		}
	}
	readService := faucet.NewPersistentReadService(cfg, store, store, store)
	if cfg.TokenAutoApprove {
		if reader, ok := senderBundle.chainClient.(chain.AuthorityReader); ok {
			readService.SetTokenAuthorityReader(reader)
		}
	}
	readService.SetAbuseSignalRecorder(store)
	readService.SetCampaignStore(store)
	readService.SetRiskEngine(abuse.NewProgressiveEnforcer(cfg, store))
	captchaVerifier, err := newCaptchaVerifier(cfg)
	if err != nil {
		_ = store.Close()
		if senderBundle.chainClient != nil {
			senderBundle.chainClient.Close()
		}
		cancel()
		return nil, err
	}
	readService.SetCaptchaVerifier(captchaVerifier)
	adminService := admin.NewSQLiteReadAdminService(store)
	if reader, ok := senderBundle.chainClient.(chain.AuthorityReader); ok {
		adminService.ConfigureAuthorityActivation(reader, cfg.ChainID, cfg.MinConfirmations, cfg.TokenAuthorityRole)
	}
	adminService.SetReservedTokenIDs(configTokenIDs(cfg))
	adminService.SetModeController(readService)
	readinessChecks := runtimeChecks(cfg, store, senderBundle.chainClient, senderBundle.signer)
	metrics := observability.NewRuntimeMetrics(version.Current())
	app := &App{
		Config: cfg,
		Handler: httpapi.NewHandler(httpapi.Dependencies{
			ReadinessChecks:       readinessChecks,
			ReadService:           readService,
			AdminService:          adminService,
			AdminToken:            cfg.AdminToken,
			TrustedProxy:          cfg.TrustedProxy,
			CORSOrigins:           cfg.CORSAllowedOrigins,
			WalletAllowedOrigins:  cfg.WalletAllowedOrigins,
			Logger:                logger,
			Metrics:               metrics,
			WalletRuntimeProvider: newWalletRuntimeProvider(cfg, senderBundle, store),
		}),
		ctx:    ctx,
		cancel: cancel,
	}

	app.closeFuncs = append(app.closeFuncs, func(context.Context) error {
		return store.Close()
	})
	if senderBundle.chainClient != nil {
		app.closeFuncs = append(app.closeFuncs, func(context.Context) error {
			senderBundle.chainClient.Close()
			return nil
		})
	}

	if cfg.WorkerEnabled {
		workerCfg := worker.DefaultConfig()
		workerCfg.PollInterval = time.Duration(cfg.WorkerPollSeconds) * time.Second
		w := worker.NewWithMetrics(store, senderBundle.sender, workerCfg, nil, metrics)
		app.start("worker", w.Run)
	}

	if !cfg.DryRun && cfg.WatcherEnabled && senderBundle.chainClient != nil {
		watcherCfg := chain.DefaultWatcherConfig()
		watcherCfg.PollInterval = time.Duration(cfg.WatcherPollSeconds) * time.Second
		watcherCfg.MinConfirmations = cfg.MinConfirmations
		w := chain.NewWatcherWithMetrics(store, senderBundle.chainClient, watcherCfg, nil, metrics)
		app.start("watcher", w.Run)
	}

	return app, nil
}

// Close stops background work and releases resources owned by the app.
func (a *App) Close(ctx context.Context) error {
	a.closeOnce.Do(func() {
		a.closeErr = a.close(ctx)
	})
	return a.closeErr
}

func (a *App) close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if a.cancel != nil {
		a.cancel()
	}

	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()

	var errs []error
	select {
	case <-done:
	case <-ctx.Done():
		errs = append(errs, ctx.Err())
	}

	for i := len(a.closeFuncs) - 1; i >= 0; i-- {
		closeFn := a.closeFuncs[i]
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		if closeFn == nil {
			continue
		}
		if err := closeFn(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (a *App) start(name string, run func(context.Context) error) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		if err := run(a.ctx); err != nil && !errors.Is(err, context.Canceled) {
			// Step 11.1.3 keeps background supervision minimal. Worker/watcher internals
			// log per-cycle failures; unexpected terminal errors are intentionally ignored
			// here to preserve existing HTTP server behavior.
			_ = name
		}
	}()
}

func openStore(path string) (*sqlite.Store, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}
	return sqlite.Open(path)
}

func newCaptchaVerifier(cfg config.Config) (domain.CaptchaVerifier, error) {
	switch strings.TrimSpace(strings.ToLower(cfg.CaptchaProvider)) {
	case "", "disabled":
		return nil, nil
	case "dev":
		return captcha.DevAlwaysPass{}, nil
	case "hcaptcha", "recaptcha", "turnstile":
		verifyURL := strings.TrimSpace(cfg.CaptchaVerifyURL)
		if verifyURL == "" {
			verifyURL = defaultCaptchaVerifyURL(strings.TrimSpace(strings.ToLower(cfg.CaptchaProvider)))
		}
		if strings.TrimSpace(cfg.CaptchaSecret) == "" {
			return nil, fmt.Errorf("captcha provider %q requires secret", cfg.CaptchaProvider)
		}
		return captcha.NewHTTPVerifier(verifyURL, cfg.CaptchaSecret), nil
	default:
		return nil, fmt.Errorf("unsupported captcha provider %q", cfg.CaptchaProvider)
	}
}

func newSender(ctx context.Context, cfg config.Config) (senderBundle, error) {
	if cfg.DryRun {
		return senderBundle{sender: chain.NewDryRunSender(common.Address{})}, nil
	}

	startupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	selection, err := chain.NewValidatedClient(startupCtx, cfg.RPCURL, cfg.RPCSecondaryURLs, cfg.ChainID)
	if err != nil {
		return senderBundle{}, fmt.Errorf("create validated chain client: %w", err)
	}
	client := selection.Client

	signer, err := chain.NewPrivateKeySigner(cfg.PrivateKeyHex)
	if err != nil {
		client.Close()
		return senderBundle{}, fmt.Errorf("create signer: %w", err)
	}

	return senderBundle{
		sender:       chain.NewEthSender(client, signer, cfg.ChainID, chain.GasPolicy{}),
		chainClient:  client,
		signer:       signer,
		selectedRPC:  selection.URL,
		selectedRPCN: selection.Index,
	}, nil
}

func newWalletRuntimeProvider(cfg config.Config, bundle senderBundle, catalog domain.FaucetTokenCatalogStore) httpapi.WalletRuntimeProvider {
	if cfg.DryRun || bundle.chainClient == nil || bundle.signer == nil {
		return walletRuntimeProvider{cfg: cfg, catalog: catalog}
	}
	caller, _ := bundle.chainClient.(chain.ContractCaller)
	pendingNoncer, _ := bundle.chainClient.(chain.PendingNonceClient)
	return walletRuntimeProvider{cfg: cfg, catalog: catalog, client: bundle.chainClient, pendingNoncer: pendingNoncer, caller: caller, signer: bundle.signer}
}

func (p walletRuntimeProvider) WalletRuntime(ctx context.Context) httpapi.AdminWalletRuntime {
	if p.client == nil || p.signer == nil {
		return httpapi.AdminWalletRuntime{Enabled: false, Status: "disabled"}
	}
	address := p.signer.Address()
	snapshot := httpapi.AdminWalletRuntime{
		Enabled: true,
		Status:  "ok",
		Address: address.Hex(),
	}
	balance, err := p.client.BalanceAt(ctx, address, nil)
	if err != nil {
		snapshot.Status = "degraded"
		snapshot.Error = "native balance unavailable"
	} else if balance != nil {
		snapshot.NativeBalanceWei = balance.String()
	}
	nonce, err := p.pendingNonce(ctx, address)
	if err != nil {
		snapshot.Status = "degraded"
		if snapshot.Error == "" {
			snapshot.Error = "pending nonce unavailable"
		}
	} else {
		snapshot.PendingNonce = nonce
	}

	tokens := p.cfg.NormalizedTokens()
	if p.catalog != nil {
		dynamic, err := p.catalog.ListFaucetTokens(ctx, false, 500, 0)
		if err == nil {
			seen := map[string]struct{}{}
			for _, token := range tokens {
				seen[token.ID] = struct{}{}
			}
			for _, token := range dynamic {
				if _, exists := seen[token.ID]; exists {
					continue
				}
				tokens = append(tokens, config.TokenConfig{ID: token.ID, Symbol: token.Symbol, Type: token.Type, Address: token.Address, Decimals: token.Decimals, AmountWei: token.AmountWei, DailyBudgetWei: token.DailyBudgetWei})
			}
		}
	}
	snapshot.Tokens = make([]httpapi.AdminWalletTokenRuntime, 0, len(tokens))
	for _, token := range tokens {
		tr := httpapi.AdminWalletTokenRuntime{
			TokenID: token.ID,
			Symbol:  token.Symbol,
			Type:    string(token.Type),
			Status:  "ok",
		}
		switch token.Type {
		case domain.TokenTypeNative:
			tr.BalanceWei = snapshot.NativeBalanceWei
			if snapshot.NativeBalanceWei == "" {
				tr.Status = "degraded"
				tr.Error = "native balance unavailable"
			}
		case domain.TokenTypeERC20:
			tr.Address = token.Address.Hex()
			balance, err := chain.ERC20BalanceOf(ctx, p.caller, token.Address, address)
			if err != nil {
				tr.Status = "degraded"
				tr.Error = "token balance unavailable"
				snapshot.Status = "degraded"
				if snapshot.Error == "" {
					snapshot.Error = "one or more token balances unavailable"
				}
			} else if balance != nil {
				tr.BalanceWei = balance.String()
			}
		default:
			tr.Status = "unsupported"
			tr.Error = "unsupported token type"
		}
		snapshot.Tokens = append(snapshot.Tokens, tr)
	}
	return snapshot
}

func (p walletRuntimeProvider) pendingNonce(ctx context.Context, address common.Address) (uint64, error) {
	if p.pendingNoncer != nil {
		return p.pendingNoncer.PendingNonceAt(ctx, address)
	}
	if p.client == nil {
		return 0, errors.New("chain client is not configured")
	}
	return p.client.NonceAt(ctx, address, nil)
}

func runtimeChecks(cfg config.Config, store *sqlite.Store, chainClient chain.ChainClient, signer chain.Signer) []ready.Check {
	checks := []ready.Check{
		ready.DBCheck(store),
		ready.QueueCheck(store),
	}
	if !cfg.DryRun && chainClient != nil {
		checks = append(checks, ready.RPCCheck(chainClient))
		if signer != nil {
			checks = append(checks, ready.WalletCheck(chainClient, signer))
		}
	}
	return checks
}

func defaultCaptchaVerifyURL(provider string) string {
	switch provider {
	case "hcaptcha":
		return "https://hcaptcha.com/siteverify"
	case "recaptcha":
		return "https://www.google.com/recaptcha/api/siteverify"
	case "turnstile":
		return "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	default:
		return ""
	}
}

func configTokenIDs(cfg config.Config) []string {
	tokens := cfg.NormalizedTokens()
	ids := make([]string, 0, len(tokens))
	for _, token := range tokens {
		ids = append(ids, token.ID)
	}
	return ids
}

// livePayoutInspectionBlocksWorker separates journal integrity from worker
// activation. A read error always blocks live startup; an unresolved sending
// reservation blocks worker activation, but not a disabled-worker read-only
// runtime that must remain available for operator investigation.
func livePayoutInspectionBlocksWorker(workerEnabled bool, sendingCount int, inspectErr error) bool {
	return inspectErr != nil || (workerEnabled && sendingCount != 0)
}
