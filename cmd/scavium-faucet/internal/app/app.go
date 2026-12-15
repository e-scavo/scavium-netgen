// Package app wires faucet configuration into the top-level HTTP application.
package app

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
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
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/httpapi"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/ready"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/version"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// App holds the runtime configuration and root HTTP handler for the faucet.
type App struct {
	Config  config.Config
	Handler http.Handler

	ctx              context.Context
	cancel           context.CancelFunc
	wg               sync.WaitGroup
	closeOnce        sync.Once
	closeErr         error
	closeFuncs       []func(context.Context) error
	backgroundErrors chan error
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

	// Iter580: obtain a non-expiring OS process lock BEFORE any live store
	// mutation, RPC startup recovery, or worker initialization.
	var liveLock *liveSenderLock582
	var signerIdentityLock *liveSenderLock582
	if !cfg.DryRun {
		var identityErr error
		signerIdentityLock, identityErr = acquireSignerIdentityLock588(cfg.ChainID, cfg.PrivateKeyHex)
		if identityErr != nil {
			cancel()
			return nil, fmt.Errorf("acquire exclusive signer identity: %w", identityErr)
		}

		var lockErr error
		liveLock, lockErr = acquireLiveSenderLock582(cfg.DatabasePath)
		if lockErr != nil {
			_ = signerIdentityLock.Close()
			cancel()
			return nil, fmt.Errorf("acquire exclusive live sender: %w", lockErr)
		}
	}
	// On startup failures release the lock; after successful construction App
	// owns it until all background components have stopped.
	lockTransferred := false
	defer func() {
		if !lockTransferred {
			if liveLock != nil {
				_ = liveLock.Close()
			}
			if signerIdentityLock != nil {
				_ = signerIdentityLock.Close()
			}
		}
	}()

	// Iter601: verify both lock pathnames remain bound to the held inodes
	// before touching durable state. A replaced pathname must fail closed.
	if !cfg.DryRun {
		if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
			cancel()
			return nil, fmt.Errorf("verify signer lock: %w", err)
		}
		if err := liveLock.VerifyLiveLockPath601(); err != nil {
			cancel()
			return nil, fmt.Errorf("verify database lock: %w", err)
		}
	}

	store, err := openStore(cfg.DatabasePath)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("open sqlite store: %w", err)
	}
	// Iter607: SQLite may create the database on open. Pin its inode now,
	// and reject replacement or hardlink aliases before any live operation.
	if !cfg.DryRun {
		if err := liveLock.BindLiveDatabaseIdentity607(); err != nil {
			_ = store.Close()
			cancel()
			return nil, fmt.Errorf("bind live database identity: %w", err)
		}
	}
	// Classify the candidate catalog before static configuration can win over
	// an existing managed/blocked ID or an alias of its contract.
	if err := store.PrepareOwnerLifecycle6572(ctx); err != nil {
		_ = store.Close()
		cancel()
		return nil, fmt.Errorf("prepare owner lifecycle: %w", err)
	}
	for _, token := range cfg.NormalizedTokens() {
		if err := store.CheckOwnerLifecycleStaticToken6572(ctx, token.ID, token.Address); err != nil {
			_ = store.Close()
			cancel()
			return nil, err
		}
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

	// 6562: only the configured live chain reader may validate funding deposits.
	// No owner-supplied RPC URL and no signer/private key are exposed to Wallet.
	var ownerFunding6562 *funding.Processor
	if !cfg.DryRun && senderBundle.chainClient != nil && senderBundle.signer != nil {
		verifier, okVerifier := senderBundle.chainClient.(funding.ChainReader)
		balances, okBalances := senderBundle.chainClient.(funding.BalanceReader)
		if okVerifier && okBalances {
			ownerFunding6562 = funding.NewProcessor(store, verifier, balances, senderBundle.signer.Address(), cfg.ChainID, cfg.MinConfirmations, nil)
		}
		if liveSender, ok := senderBundle.sender.(*chain.EthSender); ok {
			liveSender.SetFundingGuard6562(store)
		}
	}
	// Bind managed lifecycle before startup recovery or worker activation. A
	// disabled or incomplete configuration never enables managed distribution.
	var ownerLifecycle6572 *sqlite.OwnerLifecycle6572
	if !cfg.DryRun && cfg.TokenAutoApprove && ownerFunding6562 != nil && ownerintent.ValidAudience(cfg.PublicBaseURL) {
		ownerLifecycle6572, err = sqlite.NewOwnerLifecycle6572(ctx, store, ownerFunding6562, cfg.PublicBaseURL, cfg.TokenAuthorityRole)
	} else {
		err = store.DisableOwnerLifecycleRuntime6572(ctx)
	}
	if err != nil {
		_ = store.Close()
		if senderBundle.chainClient != nil {
			senderBundle.chainClient.Close()
		}
		cancel()
		return nil, fmt.Errorf("owner lifecycle binding: %w", err)
	}

	if !cfg.DryRun {
		if err := liveLock.VerifyLiveDatabaseIdentity608(); err != nil {
			_ = store.Close()
			cancel()
			return nil, fmt.Errorf("database changed before recovery: %w", err)
		}
		// Reconcile only receipts that are successful and sufficiently confirmed.
		// Missing receipts, reverted transfers, RPC failures, and malformed journal
		// evidence must never permit a second payment after restart.
		if senderBundle.chainClient == nil {
			_ = store.Close()
			cancel()
			return nil, fmt.Errorf("live payout startup requires a chain client for reconciliation")
		}
		// Iter475-477: a single fenced startup path owns all reconciliation.
		// The previous unfenced reconciliation could mutate journal evidence
		// before the renewable lease was acquired. Never do that on startup.
		if recoveryErr := liveStartupRecovery475(ctx, cfg, store, senderBundle.chainClient); recoveryErr != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("live payout startup recovery failed: %w", recoveryErr)
		}
		// Iter605: startup recovery may take time; do not activate any live
		// component if either exclusive lock was replaced during recovery.
		if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("signer lock lost during startup recovery: %w", err)
		}
		if err := liveLock.VerifyLiveLockPath601(); err != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("database lock lost during startup recovery: %w", err)
		}
		if err := liveLock.VerifyLiveDatabaseIdentity608(); err != nil {
			_ = store.Close()
			senderBundle.chainClient.Close()
			cancel()
			return nil, fmt.Errorf("database changed during startup recovery: %w", err)
		}
		if liveSender, ok := senderBundle.sender.(*chain.EthSender); ok {
			liveSender.SetJournal(store)
			liveSender.RequireDurableLiveSafety()
		}
	}
	readService := faucet.NewPersistentReadService(cfg, store, store, store)
	authorityReader, authorityAvailable := senderBundle.chainClient.(chain.AuthorityReader)
	if cfg.TokenAutoApprove && authorityAvailable {
		readService.SetTokenAuthorityReader(authorityReader)
	}
	if logger != nil {
		logger.Info("token registration authority binding 6570", map[string]any{
			"auto_approve":               cfg.TokenAutoApprove,
			"authority_reader_available": authorityAvailable,
			"registration_reader_bound":  cfg.TokenAutoApprove && authorityAvailable,
		})
	}
	readService.SetAbuseSignalRecorder(store)
	readService.SetCampaignStore(store)
	if ownerFunding6562 != nil {
		readService.SetOwnerFundingQuote6562(ownerFunding6562.PriceQuote)
	}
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
	var extraordinaryKey, extraordinaryNextKey ed25519.PublicKey
	if cfg.ExtraordinaryApproverPublicKey != "" {
		key, keyErr := hex.DecodeString(cfg.ExtraordinaryApproverPublicKey)
		if keyErr != nil || len(key) != ed25519.PublicKeySize {
			_ = store.Close()
			if senderBundle.chainClient != nil {
				senderBundle.chainClient.Close()
			}
			cancel()
			return nil, fmt.Errorf("invalid independent extraordinary approver key")
		}
		extraordinaryKey = ed25519.PublicKey(key)
	}
	if cfg.ExtraordinaryApproverNextPublicKey != "" {
		key, keyErr := hex.DecodeString(cfg.ExtraordinaryApproverNextPublicKey)
		if keyErr != nil || len(key) != ed25519.PublicKeySize || len(extraordinaryKey) != ed25519.PublicKeySize || string(key) == string(extraordinaryKey) {
			_ = store.Close()
			if senderBundle.chainClient != nil {
				senderBundle.chainClient.Close()
			}
			cancel()
			return nil, fmt.Errorf("invalid independent extraordinary next approver key")
		}
		extraordinaryNextKey = ed25519.PublicKey(key)
	}
	if reader, ok := senderBundle.chainClient.(chain.AuthorityReader); ok {
		adminService.ConfigureAuthorityActivation(reader, cfg.ChainID, cfg.MinConfirmations, cfg.TokenAuthorityRole)
	}
	adminService.SetReservedTokenIDs(configTokenIDs(cfg))
	adminService.SetModeController(readService)
	if err := adminService.RestoreAuditedMode(ctx); err != nil {
		_ = store.Close()
		if senderBundle.chainClient != nil {
			senderBundle.chainClient.Close()
		}
		cancel()
		return nil, fmt.Errorf("restore audited faucet mode: %w", err)
	}

	readinessChecks := runtimeChecks(cfg, store, senderBundle.chainClient, senderBundle.signer)
	metrics := observability.NewRuntimeMetrics(version.Current())
	app := &App{
		Config: cfg,
		Handler: httpapi.NewHandler(httpapi.Dependencies{
			ReadinessChecks:              readinessChecks,
			ReadService:                  readService,
			AdminService:                 adminService,
			ExtraordinaryRevocationStore: store,
			ExtraordinaryApproverKey:     extraordinaryKey,
			ExtraordinaryApproverNextKey: extraordinaryNextKey,
			ExtraordinaryChainID:         uint64(cfg.ChainID),
			CanonicalAlertReader:         store,
			AdminToken:                   cfg.AdminToken,
			AdminRoleTokens: map[admin.Role]string{
				admin.RoleOperator: cfg.AdminOperatorToken,
				admin.RoleViewer:   cfg.AdminViewerToken,
			},
			TrustedProxy:          cfg.TrustedProxy,
			CORSOrigins:           cfg.CORSAllowedOrigins,
			WalletAllowedOrigins:  cfg.WalletAllowedOrigins,
			Logger:                logger,
			Metrics:               metrics,
			WalletRuntimeProvider: newWalletRuntimeProvider(cfg, senderBundle, store),
			CampaignFunding6562:   ownerFunding6562,
			OwnerLifecycle6572:    ownerLifecycle6572,
		}),
		ctx:              ctx,
		cancel:           cancel,
		backgroundErrors: make(chan error, 1),
	}

	if signerIdentityLock != nil {
		// This closer is registered first and therefore released last.
		app.closeFuncs = append(app.closeFuncs, func(context.Context) error { return signerIdentityLock.Close() })
	}
	if liveLock != nil {
		// Closers execute in reverse order. Release exclusivity LAST.
		app.closeFuncs = append(app.closeFuncs, func(context.Context) error { return liveLock.Close() })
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

	// Iter4045: automatically reconcile mode committed by other active instances.
	// Unexpected persistent read errors fail-stop through App.start.
	app.start("audited-mode-sync", func(ctx context.Context) error {
		return runAuditedModeSync4045(ctx, adminService, 2*time.Second)
	})

	if cfg.WorkerEnabled {
		workerCfg := worker.DefaultConfig()
		workerCfg.PollInterval = time.Duration(cfg.WorkerPollSeconds) * time.Second
		w := worker.NewWithMetrics(store, senderBundle.sender, workerCfg, nil, metrics)
		// Iter472: a live worker must inspect and reconcile canonical signed
		// evidence before EVERY batch. Dry-run does not need an RPC preflight.
		if !cfg.DryRun {
			preflight, preflightErr := liveRecoveryCallback472(cfg, store, senderBundle.chainClient)
			if preflightErr != nil {
				_ = app.Close(context.Background())
				return nil, fmt.Errorf("configure live worker preflight: %w", preflightErr)
			}
			// Iter602: guard every reservation cycle against a replaced or
			// unlinked lock pathname. Fail-stop rather than sending unfenced.
			canonicalPreflight := liveWorkerRecoveryPreflight2782(cfg, store, senderBundle.chainClient, preflight)
			preflight = func(ctx context.Context) error {
				if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("signer lock lost: %w", err)
				}
				if err := liveLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("database lock lost: %w", err)
				}
				if err := liveLock.VerifyLiveDatabaseIdentity608(); err != nil {
					return fmt.Errorf("database identity lost: %w", err)
				}
				if err := canonicalPreflight(ctx); err != nil {
					return err
				}
				if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("signer lock lost after recovery: %w", err)
				}
				if err := liveLock.VerifyLiveLockPath601(); err != nil {
					return err
				}
				return liveLock.VerifyLiveDatabaseIdentity608()
			}
			w.WithConfirmedRecovery422(preflight)
			// Iter6488.17: distinguish this worker's just-created sending
			// reservation from a stranded sending row found at startup.
			// Retain every signer/database identity lock check around the
			// separate, fenced post-reservation SQLite readback.
			var postOwnerEntropy [16]byte
			if _, err := rand.Read(postOwnerEntropy[:]); err != nil {
				_ = app.Close(context.Background())
				return nil, fmt.Errorf("post-reservation fence owner entropy: %w", err)
			}
			postOwner := "faucet-reserved-" + hex.EncodeToString(postOwnerEntropy[:])
			w.WithPostReservationGuard6488_17(func(ctx context.Context, claim domain.Claim) error {
				if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("signer lock lost: %w", err)
				}
				if err := liveLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("database lock lost: %w", err)
				}
				if err := liveLock.VerifyLiveDatabaseIdentity608(); err != nil {
					return fmt.Errorf("database identity lost: %w", err)
				}
				if err := store.ValidatePostReservationForPayout6488_17(ctx, claim, postOwner, liveRecoveryLeaseTTL6488_11); err != nil {
					return err
				}
				if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("signer lock lost after reservation gate: %w", err)
				}
				if err := liveLock.VerifyLiveLockPath601(); err != nil {
					return fmt.Errorf("database lock lost after reservation gate: %w", err)
				}
				return liveLock.VerifyLiveDatabaseIdentity608()
			})
		}
		// Iter2946: explicit opt-in. Reuse the already authenticated live RPC
		// and durable store; never open another client or broadcast from audit.
		if cfg.CanonicalAuditEnabled {
			if senderBundle.chainClient == nil {
				_ = app.Close(context.Background())
				return nil, errors.New("canonical audit enabled without live RPC")
			}
			canonicalRPC, ok := senderBundle.chainClient.(interface {
				TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
				HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
			})
			if !ok {
				_ = app.Close(context.Background())
				return nil, errors.New("canonical audit requires RPC receipt and header inspection")
			}
			// Iter6400: the audit may use a pinned, independently validated standby
			// for READS only. The worker's recovery preflight, sender and nonce
			// management stay on the selected startup RPC.
			if cfg.WorkerAuditReadFailoverEnabled {
				observer, observerErr := workerAuditReadClient6400(ctx, cfg, senderBundle.selectedRPC, senderBundle.chainClient)
				if observerErr != nil {
					_ = app.Close(context.Background())
					return nil, observerErr
				}
				canonicalRPC = observer.(interface {
					TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
					HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
				})
			}
			w.WithCanonicalAudit2944(func(ctx context.Context) error {
				_, err := store.RunCanonicalAuditCycleLeased2948(ctx, canonicalRPC, cfg.CanonicalAuditBatchSize)
				return err
			})
		}
		app.start("worker", w.Run)
	}

	if !cfg.DryRun && cfg.WatcherEnabled && senderBundle.chainClient != nil {
		watcherCfg := chain.DefaultWatcherConfig()
		watcherCfg.PollInterval = time.Duration(cfg.WatcherPollSeconds) * time.Second
		watcherCfg.MinConfirmations = cfg.MinConfirmations
		watcherRPC := chain.ChainClient(senderBundle.chainClient)
		// Iter6391: optional runtime failover for watcher READS ONLY. Sender,
		// nonce, startup recovery and worker fences remain pinned to the
		// originally selected RPC. There is never a broadcast retry here.
		if cfg.WatcherReadFailoverEnabled {
			urls := chain.CandidateRPCURLs(cfg.RPCURL, cfg.RPCSecondaryURLs)
			standbys := make([]string, 0, len(urls))
			for _, url := range urls {
				if url != senderBundle.selectedRPC {
					standbys = append(standbys, url)
				}
			}
			anchorCtx, anchorCancel := context.WithTimeout(ctx, 10*time.Second)
			fallback, fallbackErr := chain.NewWatcherReadFallback6388(anchorCtx, watcherRPC, standbys, cfg.ChainID, 12)
			anchorCancel()
			if fallbackErr != nil {
				_ = app.Close(context.Background())
				return nil, fmt.Errorf("configure watcher read failover: %w", fallbackErr)
			}
			watcherRPC = fallback
		}
		w := chain.NewWatcherWithMetrics(store, watcherRPC, watcherCfg, nil, metrics)
		// Iter610-612: the watcher can mutate terminal journal state even with
		// the payout worker disabled. Guard its reads and terminal writes too.
		w.RequireReceiptFence642().WithSafetyGuard612(func(ctx context.Context) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := signerIdentityLock.VerifyLiveLockPath601(); err != nil {
				return fmt.Errorf("signer lock: %w", err)
			}
			if err := liveLock.VerifyLiveLockPath601(); err != nil {
				return fmt.Errorf("database lock: %w", err)
			}
			return liveLock.VerifyLiveDatabaseIdentity608()
		})
		app.start("watcher", w.Run)
	}

	lockTransferred = true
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
		// Iter581: never release the process lock while a sender goroutine may
		// still be inside RPC. A forced shutdown must terminate the process.
		return ctx.Err()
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

// BackgroundErrors reports the first unexpected terminal worker or watcher
// failure. The channel is not closed; callers should also watch shutdown.
func (a *App) BackgroundErrors() <-chan error {
	return a.backgroundErrors
}

func (a *App) start(name string, run func(context.Context) error) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		err := run(a.ctx)
		// Cancellation is a normal shutdown only when our own context has
		// been cancelled. A background component returning unexpectedly, even
		// with nil, must never leave a live HTTP server advertising health.
		if a.ctx.Err() != nil {
			return
		}
		if err == nil {
			err = errors.New("background component exited unexpectedly")
		}
		failure := fmt.Errorf("%s stopped: %w", name, err)
		select {
		case a.backgroundErrors <- failure:
		default:
		}
		a.cancel()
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

// liveRecoveryClientAvailable550 rejects typed-nil RPC implementations. A
// non-nil interface can still contain a nil pointer, which otherwise passes
// the canonical RPC type assertion and panics during startup reconciliation.
func liveRecoveryClientAvailable550(client chain.ChainClient) bool {
	if client == nil {
		return false
	}
	value := reflect.ValueOf(client)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !value.IsNil()
	}
	return true
}

// liveRecoveryLeaseTTL6488_11 exceeds both SQLite's 5s busy timeout and
// the renewal deadline (TTL/2), with enough margin for scheduling jitter.
// This does not relax fencing: every lease is still checked for ownership,
// generation, exact expiry and uninterrupted renewal before any mutation.
const liveRecoveryLeaseTTL6488_11 = 30 * time.Second

// liveRecoveryCallback472 is the sole production binding for the canonical,
// lease-renewed payout recovery gate. Each callback has its own random owner;
// neither startup nor a worker batch can bypass the strict SQLite inventory.
func liveRecoveryCallback472(cfg config.Config, store *sqlite.Store, client chain.ChainClient) (func(context.Context) error, error) {
	if store == nil || !liveRecoveryClientAvailable550(client) {
		return nil, errors.New("live recovery requires store and chain client")
	}
	if _, ok := client.(chain.CanonicalHeaderClient); !ok {
		return nil, errors.New("live recovery requires canonical header RPC")
	}
	if cfg.MinConfirmations == 0 {
		return nil, errors.New("live recovery requires positive confirmations")
	}
	// Iter553: a recovery gate must never be configured for an invalid
	// chain, even when the database currently has no signed attempts.
	// This is a configuration invariant, not an RPC chain identity check.
	if cfg.ChainID <= 0 {
		return nil, errors.New("live recovery requires positive chain ID")
	}
	var entropy [16]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return nil, fmt.Errorf("live recovery owner entropy: %w", err)
	}
	return store.ConfirmedRecoveryPreflight422(sqlite.ConfirmedRecoveryPreflightConfig422{
		Client: client, MinConfirmations: cfg.MinConfirmations,
		Owner: "faucet-live-" + hex.EncodeToString(entropy[:]),
		// Corte6488.11: SQLite's busy_timeout is 5s. A 3s lease can
		// expire before an otherwise recoverable competing writer returns,
		// causing a fail-closed restart loop on a busy live faucet. Keep
		// the heartbeat and strict per-generation expiration checks; this
		// only allows longer bounded recovery under real SQLite contention.
		LeaseTTL: liveRecoveryLeaseTTL6488_11, MaxClaims: 1000,
	}), nil
}

// liveStartupRecovery475 is the only startup reconciliation entrypoint.
// Enabled payout workers use the same fenced, renewable canonical receipt
// reconciler as their polling loop. Disabled workers inspect evidence without
// mutating the signed journal or issuing any RPC calls.
func liveStartupRecovery475(ctx context.Context, cfg config.Config, store *sqlite.Store, client chain.ChainClient) error {
	if ctx == nil {
		return errors.New("live startup recovery requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if store == nil || !liveRecoveryClientAvailable550(client) {
		return errors.New("live startup recovery requires store and chain client")
	}
	// Iter558: disabled workers must not bypass production chain/finality
	// configuration invariants merely because they perform read-only checks.
	if cfg.ChainID <= 0 || cfg.MinConfirmations == 0 {
		return errors.New("live startup recovery requires positive chain ID and confirmations")
	}
	if !cfg.WorkerEnabled {
		// Iter598: disabled startup uses the same fail-closed complete
		// inventory gate as enabled startup. This includes detached journals,
		// replayable claims with signed history, and nonce collisions, not
		// merely counts of active reservations.
		if err := verifyLiveRecoveryInventory592(ctx, store); err != nil {
			return fmt.Errorf("disabled worker recovery inventory: %w", err)
		}
		return ctx.Err()
	}
	// Iter2770: a crash during SendTransaction leaves a durable RPC marker.
	// Recover that marker ONLY with a canonical successful receipt, the
	// configured finality threshold and live ChainID, before entering the
	// existing fenced journal reconciler. Missing/ambiguous evidence stops
	// startup; it never authorizes a second broadcast.
	stranded, barrierErr := store.HasDurableBroadcastBarrier2770(ctx)
	if barrierErr != nil {
		return fmt.Errorf("inspect startup RPC barrier: %w", barrierErr)
	}
	if stranded {
		// Iter2776: the durable marker alone is not proof of a valid pending
		// signed broadcast. Validate its claim, signed bytes and journal before
		// making ANY external RPC request. Orphan or contradictory evidence
		// requires manual review and must never be cleared automatically.
		preflight, preflightErr := store.InspectBroadcastRecovery(ctx)
		if preflightErr != nil {
			return fmt.Errorf("stranded RPC barrier journal preflight: %w", preflightErr)
		}
		if !preflight.JournalPending || !preflight.ClaimSending || !preflight.JournalVerified {
			return errors.New("stranded RPC barrier lacks verified pending sending journal: manual review required")
		}
		// Iter2777: a cryptographically valid journal can still belong to a
		// different configured network. Reject before consulting any external
		// RPC endpoint; a later RPC ChainID check alone is not sufficient.
		if preflight.JournalChainID != cfg.ChainID {
			return errors.New("stranded RPC barrier signed journal chain does not match configured network")
		}
		// Iter2771: recovery may delete the durable RPC marker. Before any
		// mutation, verify that the live network matches the configured chain;
		// a journal matching the wrong configured network is not sufficient.
		liveChain, chainErr := client.ChainID(ctx)
		// Iter3422: a cancelled RPC may return a transport error or an invalid
		// response. Preserve cancellation semantics before classifying the chain.
		if err := ctx.Err(); err != nil {
			return err
		}
		if chainErr != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
			return errors.New("stranded RPC barrier chain identity does not match configured network")
		}
		// Iter3404: ChainID implementations may complete successfully after the
		// caller cancels the request. Never release a durable broadcast marker
		// using a network check obtained from a cancelled recovery cycle.
		if err := ctx.Err(); err != nil {
			return err
		}
		headerClient, ok := client.(chain.CanonicalHeaderClient)
		if !ok {
			return errors.New("stranded RPC barrier requires canonical header client")
		}
		reader := strictStartupBroadcastReader2770{ChainClient: client, CanonicalHeaderClient: headerClient}
		if err := store.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, cfg.MinConfirmations); err != nil {
			return fmt.Errorf("stranded RPC barrier remains blocked: %w", err)
		}
	}
	// Iter2779: the signed journal can survive a crash after the RPC marker
	// was removed (or after a response was lost). The normal reconciler must
	// not inspect or resolve those attempts against a different live chain.
	// Verify network identity for EVERY unresolved signed attempt, not only
	// when broadcast_inflight exists. A failed check leaves durable state intact.
	unresolved, inventoryErr := store.UnresolvedSignedTransactionCount(ctx)
	if inventoryErr != nil {
		return fmt.Errorf("inspect unresolved journal before RPC reconciliation: %w", inventoryErr)
	}
	if unresolved > 0 {
		// Iter2780: reject mixed-chain pending journals locally before any RPC.
		if err := store.VerifyUnresolvedSignedJournalNetwork2780(ctx, cfg.ChainID); err != nil {
			return fmt.Errorf("startup signed journal network preflight: %w", err)
		}
		liveChain, identityErr := client.ChainID(ctx)
		// Iter3420: cancellation takes precedence over an RPC transport error.
		// Otherwise shutdown can be misclassified as a network identity fault.
		if err := ctx.Err(); err != nil {
			return err
		}
		if identityErr != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
			return errors.New("unresolved signed journal RPC chain identity does not match configured network")
		}
	}
	// Iter3405: fail closed if the unresolved-journal RPC identity request
	// returned a plausible chain after cancellation. No reconciliation or
	// new nonce reservation may proceed on that cancelled context.
	if err := ctx.Err(); err != nil {
		return err
	}
	callback, err := liveRecoveryCallback472(cfg, store, client)
	if err != nil {
		return err
	}
	if err := callback(ctx); err != nil {
		return err
	}
	// Iter3416: startup recovery may span multiple RPC requests. A provider
	// can change networks after the initial identity check while canonical
	// reconciliation is running. Verify again before enabling reservations,
	// including when no unresolved journal existed at startup.
	if err := ctx.Err(); err != nil {
		return err
	}
	liveChain, identityErr := client.ChainID(ctx)
	// Iter3421: a cancelled final probe must report cancellation even when
	// the RPC provider returns an error or an invalid chain response.
	if err := ctx.Err(); err != nil {
		return err
	}
	if identityErr != nil || liveChain == nil || !liveChain.IsInt64() || liveChain.Int64() != cfg.ChainID {
		return errors.New("startup RPC chain identity changed during reconciliation")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter592: a successful canonical preflight is not sufficient if another
	// unresolved reservation remains. Re-read the durable inventory before
	// allowing the worker to start; never resolve or rebroadcast here.
	return verifyLiveRecoveryInventory592(ctx, store)
}

func verifyLiveRecoveryInventory592(ctx context.Context, store *sqlite.Store) error {
	if ctx == nil {
		return errors.New("live recovery inventory requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if store == nil {
		return errors.New("live recovery inventory requires store")
	}
	// Iter2772: reconciliation may finish while an RPC barrier remains or
	// reappears. Do not activate the worker on a clean sending inventory alone.
	remainingBarrier, barrierErr := store.HasDurableBroadcastBarrier2770(ctx)
	if barrierErr != nil {
		return fmt.Errorf("post-recovery RPC barrier inspection: %w", barrierErr)
	}
	if remainingBarrier {
		return errors.New("post-recovery RPC barrier remains unresolved: manual review required")
	}
	evidence, err := store.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		return fmt.Errorf("post-recovery reservation inspection: %w", err)
	}
	if len(evidence) != 0 {
		return fmt.Errorf("post-recovery has %d unresolved sending reservations: manual review required", len(evidence))
	}
	// Iter595: a sending reservation is not the only durable uncertainty.
	// A signed attempt may remain unresolved even when its request no longer
	// appears in the sending inventory. Fail closed rather than starting a
	// new worker that might reserve the same signer nonce.
	pending, err := store.UnresolvedSignedTransactionCount(ctx)
	if err != nil {
		return fmt.Errorf("post-recovery signed journal inspection: %w", err)
	}
	if pending != 0 {
		return fmt.Errorf("post-recovery has %d unresolved signed attempts: manual review required", pending)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
