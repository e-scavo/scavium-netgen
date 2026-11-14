package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/ready"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestCloseCancelsRuntimeContext(t *testing.T) {
	application := newTestApp(t, testConfig(t))

	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}

	select {
	case <-application.ctx.Done():
	default:
		t.Fatal("runtime context was not cancelled")
	}
}

func TestCloseRunsRegisteredClosers(t *testing.T) {
	application := newTestApp(t, testConfig(t))
	called := false
	application.closeFuncs = append(application.closeFuncs, func(context.Context) error {
		called = true
		return nil
	})

	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
	if !called {
		t.Fatal("registered closer was not called")
	}
}

func TestNewUsesPersistentStore(t *testing.T) {
	cfg := testConfig(t)
	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck

	created := createClaim(t, application, "0x52908400098527886E0F7030069857D2E4169EE7")

	reopened := newTestApp(t, cfg)
	defer reopened.Close(context.Background()) //nolint:errcheck

	req := httptest.NewRequest(http.MethodGet, "/api/v1/claim/"+created.ID, nil)
	rec := httptest.NewRecorder()
	reopened.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var got faucet.ClaimResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode claim: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("got id = %q, want %q", got.ID, created.ID)
	}
}

func TestPublicClaimSurvivesAppCloseReopen(t *testing.T) {
	cfg := testConfig(t)
	application := newTestApp(t, cfg)
	created := createClaim(t, application, "0x52908400098527886E0F7030069857D2E4169EE7")
	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("close first app: %v", err)
	}

	reopened := newTestApp(t, cfg)
	defer reopened.Close(context.Background()) //nolint:errcheck

	req := httptest.NewRequest(http.MethodGet, "/api/v1/claim/"+created.ID, nil)
	rec := httptest.NewRecorder()
	reopened.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminTokenIsPassedToHandler(t *testing.T) {
	cfg := testConfig(t)
	cfg.AdminToken = "test-admin-token"
	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+cfg.AdminToken)
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestCORSAllowedOriginsArePassedToHandler(t *testing.T) {
	cfg := testConfig(t)
	cfg.CORSAllowedOrigins = []string{"https://wallet.example.test"}
	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck

	req := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	req.Header.Set("Origin", "https://wallet.example.test")
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://wallet.example.test" {
		t.Fatalf("access-control-allow-origin = %q", got)
	}
}

func TestDryRunStartsWithoutRPCOrPrivateKey(t *testing.T) {
	cfg := testConfig(t)
	cfg.DryRun = true
	cfg.RPCURL = "http://127.0.0.1:1"
	cfg.PrivateKeyHex = ""
	cfg.WorkerEnabled = true
	cfg.WorkerPollSeconds = 1

	application := newTestApp(t, cfg)
	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("close app: %v", err)
	}
}

func TestDryRunReadinessOKWithoutRPCOrPrivateKey(t *testing.T) {
	cfg := testConfig(t)
	cfg.DryRun = true
	cfg.RPCURL = "http://127.0.0.1:1"
	cfg.PrivateKeyHex = ""

	application := newTestApp(t, cfg)
	defer application.Close(context.Background()) //nolint:errcheck

	rec, result := getReady(t, application)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if result.Status != ready.StatusOK {
		t.Fatalf("ready status = %q, want ok", result.Status)
	}
	if got := checkNames(result); len(got) != 2 || got[0] != "db" || got[1] != "queue" {
		t.Fatalf("check names = %v, want [db queue]", got)
	}
}

func TestReadinessDegradesAfterDBClose(t *testing.T) {
	application := newTestApp(t, testConfig(t))
	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("close app: %v", err)
	}

	rec, result := getReady(t, application)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503: %s", rec.Code, rec.Body.String())
	}
	if result.Status != ready.StatusDegraded {
		t.Fatalf("ready status = %q, want degraded", result.Status)
	}
	if got := checkNames(result); len(got) != 2 || got[0] != "db" || got[1] != "queue" {
		t.Fatalf("check names = %v, want [db queue]", got)
	}
}

func newTestApp(t *testing.T, cfg config.Config) *App {
	t.Helper()
	application, err := New(cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	return application
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg := config.Defaults()
	cfg.DatabasePath = filepath.Join(t.TempDir(), "faucet.db") + "?_pragma=synchronous(OFF)"
	cfg.WorkerEnabled = false
	cfg.WatcherEnabled = false
	cfg.CooldownSeconds = 0
	return cfg
}

func createClaim(t *testing.T, application *App, address string) faucet.ClaimResponse {
	t.Helper()
	body := []byte(`{"address":"` + address + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body.String())
	}

	var created faucet.ClaimResponse
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode claim: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created claim id is empty")
	}
	return created
}

func getReady(t *testing.T, application *App) (*httptest.ResponseRecorder, ready.Result) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)

	var result ready.Result
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("decode ready: %v", err)
	}
	return rec, result
}

func checkNames(result ready.Result) []string {
	names := make([]string, 0, len(result.Checks))
	for _, check := range result.Checks {
		names = append(names, check.Name)
	}
	return names
}

func TestCloseIsIdempotent(t *testing.T) {
	application := newTestApp(t, testConfig(t))
	calls := 0
	application.closeFuncs = append(application.closeFuncs, func(context.Context) error {
		calls++
		return nil
	})

	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := application.Close(context.Background()); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if calls != 1 {
		t.Fatalf("closer calls = %d, want 1", calls)
	}
}

type walletRuntimeFakeClient struct {
	pendingNonceCalls int
	nonceCalls        int
}

func (f *walletRuntimeFakeClient) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(31337), nil
}
func (f *walletRuntimeFakeClient) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return big.NewInt(123), nil
}
func (f *walletRuntimeFakeClient) NonceAt(context.Context, common.Address, *big.Int) (uint64, error) {
	f.nonceCalls++
	return 4, nil
}
func (f *walletRuntimeFakeClient) PendingNonceAt(context.Context, common.Address) (uint64, error) {
	f.pendingNonceCalls++
	return 9, nil
}
func (f *walletRuntimeFakeClient) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1), nil
}
func (f *walletRuntimeFakeClient) SendTransaction(context.Context, *types.Transaction) error {
	return nil
}
func (f *walletRuntimeFakeClient) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return nil, nil
}
func (f *walletRuntimeFakeClient) BlockNumber(context.Context) (uint64, error) { return 1, nil }

type walletRuntimeFakeSigner struct{ address common.Address }

func (s walletRuntimeFakeSigner) Address() common.Address { return s.address }
func (s walletRuntimeFakeSigner) Sign(tx *types.Transaction, _ int64) (*types.Transaction, error) {
	return tx, nil
}

func TestWalletRuntimeUsesPendingNonceWhenAvailable(t *testing.T) {
	client := &walletRuntimeFakeClient{}
	provider := walletRuntimeProvider{
		cfg:           config.Defaults(),
		client:        client,
		pendingNoncer: client,
		signer:        walletRuntimeFakeSigner{address: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")},
	}

	snapshot := provider.WalletRuntime(context.Background())
	if snapshot.PendingNonce != 9 {
		t.Fatalf("pending nonce = %d, want 9", snapshot.PendingNonce)
	}
	if client.pendingNonceCalls != 1 || client.nonceCalls != 0 {
		t.Fatalf("pending calls=%d nonce calls=%d, want pending only", client.pendingNonceCalls, client.nonceCalls)
	}
}

// Iter132: a disabled worker is not an exemption from journal-integrity
// failures, but it may leave a sending reservation untouched for investigation.
func TestLivePayoutInspectionStartupPolicy132(t *testing.T) {
	for _, tc := range []struct {
		name        string
		worker      bool
		sending     int
		err         error
		wantBlocked bool
	}{
		{"worker clean", true, 0, nil, false},
		{"worker stranded", true, 1, nil, true},
		{"disabled worker stranded", false, 1, nil, false},
		{"disabled worker corrupt", false, 0, errors.New("journal corrupt"), true},
		{"enabled worker corrupt", true, 0, errors.New("journal corrupt"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := livePayoutInspectionBlocksWorker(tc.worker, tc.sending, tc.err); got != tc.wantBlocked {
				t.Fatalf("blocked=%t, want %t", got, tc.wantBlocked)
			}
		})
	}
}
