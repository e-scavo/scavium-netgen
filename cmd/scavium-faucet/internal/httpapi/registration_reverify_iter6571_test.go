package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// A series of individually successful RPCs can exceed the old total 5s
// budget. Preserve every canonical, proxy, metadata and owner read.
type slowAuthority6571 struct {
	registrationAuthority6570
	delay              time.Duration
	blockUntilDeadline bool
}

func (a slowAuthority6571) wait(ctx context.Context) error {
	if a.blockUntilDeadline {
		<-ctx.Done()
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(a.delay):
		return nil
	}
}
func (a slowAuthority6571) ChainID(ctx context.Context) (*big.Int, error) {
	if err := a.wait(ctx); err != nil {
		return nil, err
	}
	return a.registrationAuthority6570.ChainID(ctx)
}
func (a slowAuthority6571) BlockNumber(ctx context.Context) (uint64, error) {
	if err := a.wait(ctx); err != nil {
		return 0, err
	}
	return a.registrationAuthority6570.BlockNumber(ctx)
}
func (a slowAuthority6571) HeaderByNumber(ctx context.Context, n *big.Int) (*types.Header, error) {
	if err := a.wait(ctx); err != nil {
		return nil, err
	}
	return a.registrationAuthority6570.HeaderByNumber(ctx, n)
}
func (a slowAuthority6571) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	if err := a.wait(ctx); err != nil {
		return chain.CanonicalRPCBlock6488_18{}, err
	}
	return a.registrationAuthority6570.CanonicalRPCBlockByNumber6488_18(ctx, n)
}
func (a slowAuthority6571) CodeAt(ctx context.Context, addr common.Address, n *big.Int) ([]byte, error) {
	if err := a.wait(ctx); err != nil {
		return nil, err
	}
	return a.registrationAuthority6570.CodeAt(ctx, addr, n)
}
func (a slowAuthority6571) StorageAt(ctx context.Context, addr common.Address, slot common.Hash, n *big.Int) ([]byte, error) {
	if err := a.wait(ctx); err != nil {
		return nil, err
	}
	return a.registrationAuthority6570.StorageAt(ctx, addr, slot, n)
}
func (a slowAuthority6571) CallContract(ctx context.Context, m ethereum.CallMsg, n *big.Int) ([]byte, error) {
	if err := a.wait(ctx); err != nil {
		return nil, err
	}
	return a.registrationAuthority6570.CallContract(ctx, m, n)
}

func registrationWire6571(t *testing.T, handler http.Handler, fixed bool) *httptest.Server {
	t.Helper()
	if fixed {
		handler = RegistrationTiming6571(handler)
	}
	s := httptest.NewUnstartedServer(handler)
	s.Config.WriteTimeout = 10 * time.Second // exact previous production global deadline
	s.Config.ReadTimeout = 10 * time.Second
	s.Start()
	t.Cleanup(s.Close)
	s.Client().Timeout = 40 * time.Second
	return s
}
func wirePost6571(s *httptest.Server, path string, body any) (int, []byte, error) {
	payload, e := json.Marshal(body)
	if e != nil {
		return 0, nil, e
	}
	r, e := s.Client().Post(s.URL+path, "application/json", bytes.NewReader(payload))
	if e != nil {
		return 0, nil, e
	}
	defer r.Body.Close()
	b, e := io.ReadAll(r.Body)
	return r.StatusCode, b, e
}

func TestIter6571SlowAuthorityWireDeadline(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		name := "old_socket_deadline"
		if fixed {
			name = "bounded_route_deadline"
		}
		t.Run(name, func(t *testing.T) {
			f := registrationSetup6570(t)
			// With the unchanged authority algorithm this models 0.32s per
			// logical RPC rather than one artificial blocking call.
			f.bind(slowAuthority6571{registrationAuthority6570: registrationAuthority6570{owner: f.owner}, delay: 320 * time.Millisecond})
			body := f.body()
			s := registrationWire6571(t, f.handler, fixed)
			start := time.Now()
			status, b, err := wirePost6571(s, "/api/v1/wallet/tokens/register", body)
			elapsed := time.Since(start)
			t.Logf("wire fixed=%t HTTP=%d elapsed=%s error=%v", fixed, status, elapsed, err)
			if elapsed <= 10*time.Second || elapsed >= 25*time.Second {
				t.Fatalf("unexpected elapsed %s", elapsed)
			}
			if fixed {
				if err != nil || status != 202 {
					t.Fatalf("HTTP %d %v %s", status, err, b)
				}
				var reg domain.FaucetTokenRegistration
				if e := json.Unmarshal(b, &reg); e != nil || reg.Status != domain.TokenRegistrationApproved {
					t.Fatalf("response %s %v", b, e)
				}
			} else if err == nil {
				t.Fatalf("old transport unexpectedly delivered response: HTTP %d %s", status, b)
			}
			f.state(body, true, false)
			// Recovery reads persisted state, not the original POST response.
			rec := f.recover(f.key)
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"approved"`) {
				t.Fatalf("recovery %d %s", rec.Code, rec.Body.String())
			}
			for _, line := range strings.Split(f.logs.String(), "\n") {
				if strings.Contains(line, "token registration diagnostic 6570") {
					t.Log(line)
				}
			}
			if !strings.Contains(f.logs.String(), `"authority_rpc_calls":`) || !strings.Contains(f.logs.String(), `"authority_rpc_ms_by_method":`) {
				t.Fatal("missing RPC timing diagnostics")
			}
		})
	}
}

func pendingRegistration6571(t *testing.T, f *registrationFixture6570) domain.FaucetTokenRegistration {
	t.Helper()
	f.bind(nil)
	body := f.body()
	rec := f.post(context.Background(), body)
	if rec.Code != 202 {
		t.Fatalf("pending HTTP %d %s", rec.Code, rec.Body.String())
	}
	var reg domain.FaucetTokenRegistration
	if err := json.Unmarshal(rec.Body.Bytes(), &reg); err != nil || reg.Status != domain.TokenRegistrationPending {
		t.Fatalf("pending %v %s", err, rec.Body.String())
	}
	f.state(body, false, true)
	f.bind(registrationAuthority6570{owner: f.owner})
	return reg
}
func reverifyPayload6571(f *registrationFixture6570) map[string]any {
	id, sig := f.proof(f.key)
	return map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": id, "wallet_signature": sig}
}
func reverifyPost6571(f *registrationFixture6570, regID string, body map[string]any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/v1/wallet/token-registrations/"+regID+"/reverify", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}
func assertPendingUnchanged6571(t *testing.T, f *registrationFixture6570, original domain.FaucetTokenRegistration, proofID string) {
	t.Helper()
	got, e := f.store.GetTokenRegistration(context.Background(), original.ID)
	if e != nil || got.Status != domain.TokenRegistrationPending || got.Reason != original.Reason || got.WalletChallengeID != original.WalletChallengeID || !got.UpdatedAt.Equal(original.UpdatedAt) {
		t.Fatalf("pending changed %+v %v", got, e)
	}
	if f.count("SELECT count(*) FROM faucet_tokens WHERE id=?", original.TokenID) != 0 || f.count("SELECT count(*) FROM wallet_token_publication_6569 WHERE token_id=?", original.TokenID) != 0 || f.count("SELECT count(*) FROM admin_audit_logs WHERE action='token_registration_auto_reverified_6571'") != 0 {
		t.Fatal("partial recovery")
	}
	if proofID != "" && f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", proofID) != 0 {
		t.Fatal("fresh proof consumed on failure")
	}
}
func assertApprovedSame6571(t *testing.T, f *registrationFixture6570, original domain.FaucetTokenRegistration, proofID string) {
	t.Helper()
	got, e := f.store.GetTokenRegistration(context.Background(), original.ID)
	if e != nil || got.Status != domain.TokenRegistrationApproved || got.Reason != "verified_owner_onchain" || got.WalletChallengeID != original.WalletChallengeID || !got.CreatedAt.Equal(original.CreatedAt) || got.TokenID != original.TokenID || got.Address != original.Address || got.OwnerAddress != original.OwnerAddress || got.Name != original.Name || got.Symbol != original.Symbol || got.Decimals != original.Decimals || got.AmountWei.Cmp(original.AmountWei) != 0 || got.DailyBudgetWei.Cmp(original.DailyBudgetWei) != 0 {
		t.Fatalf("wrong original registration %+v %v", got, e)
	}
	for _, q := range []string{"SELECT count(*) FROM token_registrations WHERE token_id=?", "SELECT count(*) FROM faucet_tokens WHERE id=? AND enabled=0", "SELECT count(*) FROM wallet_token_publication_6569 WHERE token_id=? AND listed=1 AND curation_status='provisional'"} {
		if f.count(q, original.TokenID) != 1 {
			t.Fatal(q)
		}
	}
	for _, action := range []string{"token_registration_submit", "token_registration_auto_reverified_6571"} {
		if f.count("SELECT count(*) FROM admin_audit_logs WHERE target=? AND action=?", original.ID, action) != 1 {
			t.Fatal(action)
		}
	}
	for _, id := range []string{original.WalletChallengeID, proofID} {
		if f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", id) != 1 {
			t.Fatal("proof not consumed exactly once")
		}
	}
	if f.count("SELECT count(*) FROM faucet_tokens WHERE id=? AND enabled=1", original.TokenID) != 0 {
		t.Fatal("enabled distribution")
	}
}

func TestIter6571TimeoutPendingAndAuthorizedReverify(t *testing.T) {
	f := registrationSetup6570(t)
	f.bind(slowAuthority6571{registrationAuthority6570: registrationAuthority6570{owner: f.owner}, blockUntilDeadline: true})
	body := f.body()
	server := registrationWire6571(t, f.handler, true)
	start := time.Now()
	status, b, err := wirePost6571(server, "/api/v1/wallet/tokens/register", body)
	if err != nil || status != 202 || time.Since(start) < 18*time.Second {
		t.Fatalf("timeout fallback HTTP %d %v %s elapsed=%s", status, err, b, time.Since(start))
	}
	var original domain.FaucetTokenRegistration
	if err = json.Unmarshal(b, &original); err != nil || original.Status != domain.TokenRegistrationPending {
		t.Fatalf("pending %v %s", err, b)
	}
	f.state(body, false, true)
	if !strings.Contains(f.logs.String(), `"authority":"verification_timeout"`) {
		t.Fatal("timeout classification missing")
	}
	// Reopen the same on-disk database, simulating restart before recovery.
	if err = f.store.Close(); err != nil {
		t.Fatal(err)
	}
	f.store, err = sqlite.Open(f.path)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := f.store.GetTokenRegistration(context.Background(), original.ID)
	if err != nil || persisted.Status != domain.TokenRegistrationPending || persisted.WalletChallengeID != original.WalletChallengeID {
		t.Fatalf("pending not durable after reopen: %+v %v", persisted, err)
	}
	// No second registration POST. This is a new, explicit owner action on ID.
	f.bind(slowAuthority6571{registrationAuthority6570: registrationAuthority6570{owner: f.owner}, delay: 180 * time.Millisecond})
	proof := reverifyPayload6571(f)
	server2 := registrationWire6571(t, f.handler, true)
	status, b, err = wirePost6571(server2, "/api/v1/wallet/token-registrations/"+original.ID+"/reverify", proof)
	if err != nil || status != 200 || !strings.Contains(string(b), `"status":"approved"`) {
		t.Fatalf("reverify HTTP %d %v %s", status, err, b)
	}
	assertApprovedSame6571(t, f, original, proof["wallet_challenge_id"].(string))
	newProof := reverifyPayload6571(f)
	rec := reverifyPost6571(f, original.ID, newProof)
	if rec.Code != 409 || f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", newProof["wallet_challenge_id"]) != 0 {
		t.Fatalf("duplicate %d %s", rec.Code, rec.Body.String())
	}
	if f.count("SELECT count(*) FROM token_registrations WHERE token_id=?", original.TokenID) != 1 {
		t.Fatal("duplicated registration")
	}
	for _, path := range []string{"/api/v1/tokens", "/api/v1/catalog/tokens"} {
		rec = httptest.NewRecorder()
		f.handler.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		want := path == "/api/v1/catalog/tokens"
		if rec.Code != 200 || strings.Contains(rec.Body.String(), original.TokenID) != want {
			t.Fatalf("catalog %s %s", path, rec.Body.String())
		}
	}
	rec = f.recover(f.key)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), original.ID) || !strings.Contains(rec.Body.String(), `"status":"approved"`) {
		t.Fatalf("owner recovery %d %s", rec.Code, rec.Body.String())
	}
}

type driftReverify6571 struct {
	registrationAuthority6570
	calls int
}

func (a *driftReverify6571) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	a.calls++
	b, e := a.registrationAuthority6570.CanonicalRPCBlockByNumber6488_18(ctx, n)
	if a.calls >= 4 {
		b.Hash = common.HexToHash("0x6571")
	}
	return b, e
}

func TestIter6571ReverifyFailuresAtomic(t *testing.T) {
	for _, kind := range []string{"wrong_owner", "invalid_signature", "auto_disabled", "rpc_error", "metadata_mismatch", "commit_reorg", "alias", "registration", "token", "publication", "audit"} {
		t.Run(kind, func(t *testing.T) {
			f := registrationSetup6570(t)
			original := pendingRegistration6571(t, f)
			body := reverifyPayload6571(f)
			want := 503
			switch kind {
			case "wrong_owner":
				k, e := crypto.GenerateKey()
				if e != nil {
					t.Fatal(e)
				}
				id, sig := f.proof(k)
				body = map[string]any{"owner_address": crypto.PubkeyToAddress(k.PublicKey).Hex(), "wallet_challenge_id": id, "wallet_signature": sig}
				want = 404
			case "invalid_signature":
				body["wallet_signature"] = "invalid"
				want = 401
			case "auto_disabled":
				cfg := config.Defaults()
				cfg.ChainID = 1987374788
				cfg.MinConfirmations = 1
				cfg.TokenAutoApprove = false
				f.bindStore(cfg, registrationAuthority6570{owner: f.owner}, f.store)
				want = 409
			case "rpc_error":
				f.bind(registrationAuthority6570{owner: f.owner, unavailable: true})
			case "metadata_mismatch":
				f.bind(registrationAuthority6570{owner: f.owner, wrongMetadata: true})
				want = 409
			case "commit_reorg":
				f.bind(&driftReverify6571{registrationAuthority6570: registrationAuthority6570{owner: f.owner}})
			case "alias":
				_, err := f.db.Exec(`INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'alias6571','alias6571',symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE id=?`, original.ID)
				if err != nil {
					t.Fatal(err)
				}
				want = 409
			default:
				table, verb := "", "INSERT"
				switch kind {
				case "registration":
					table, verb = "token_registrations", "UPDATE"
				case "token":
					table = "faucet_tokens"
				case "publication":
					table = "wallet_token_publication_6569"
				case "audit":
					table = "admin_audit_logs"
				}
				if _, err := f.db.Exec("CREATE TRIGGER reject6571 BEFORE " + verb + " ON " + table + " BEGIN SELECT RAISE(ABORT,'PRIVATE-REVERIFY-6571'); END"); err != nil {
					t.Fatal(err)
				}
			}
			rec := reverifyPost6571(f, original.ID, body)
			if rec.Code != want {
				t.Fatalf("HTTP %d want %d %s", rec.Code, want, rec.Body.String())
			}
			assertPendingUnchanged6571(t, f, original, body["wallet_challenge_id"].(string))
			if strings.Contains(f.logs.String(), "PRIVATE-REVERIFY-6571") || strings.Contains(f.logs.String(), body["wallet_signature"].(string)) || strings.Contains(rec.Body.String(), "PRIVATE-REVERIFY-6571") {
				t.Fatal("private diagnostics leaked")
			}
		})
	}
}

func TestIter6571ReverifyConcurrentSingleTransition(t *testing.T) {
	f := registrationSetup6570(t)
	original := pendingRegistration6571(t, f)
	// Suppress the fixture's shared byte buffer logger during parallel requests.
	f.handler = NewHandler(Dependencies{ReadService: f.read})
	proofs := []map[string]any{reverifyPayload6571(f), reverifyPayload6571(f)}
	var wg sync.WaitGroup
	results := make([]int, 2)
	start := make(chan struct{})
	for i := range proofs {
		wg.Add(1)
		go func(i int) { defer wg.Done(); <-start; results[i] = reverifyPost6571(f, original.ID, proofs[i]).Code }(i)
	}
	close(start)
	wg.Wait()
	winner := -1
	for i, status := range results {
		if status == 200 {
			if winner != -1 {
				t.Fatal("two approvals")
			}
			winner = i
		} else if status != 409 {
			t.Fatalf("unexpected HTTP %d", status)
		}
	}
	if winner < 0 {
		t.Fatal("no approval")
	}
	assertApprovedSame6571(t, f, original, proofs[winner]["wallet_challenge_id"].(string))
	if f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", proofs[1-winner]["wallet_challenge_id"]) != 0 {
		t.Fatal("losing proof consumed")
	}
}

func TestIter6571ChallengeBusyBeyondFiveSeconds(t *testing.T) {
	f := registrationSetup6570(t)
	conn, err := f.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), "ROLLBACK") }()
	server := registrationWire6571(t, f.handler, true)
	type result struct {
		status int
		body   []byte
		err    error
	}
	done := make(chan result, 1)
	start := time.Now()
	go func() {
		status, b, e := wirePost6571(server, "/api/v1/wallet/challenge", map[string]any{"address": f.owner.Hex()})
		done <- result{status, b, e}
	}()
	select {
	case r := <-done:
		t.Fatalf("returned before writer released: HTTP %d %v %s", r.status, r.err, r.body)
	case <-time.After(5500 * time.Millisecond):
	}
	if _, err = conn.ExecContext(context.Background(), "COMMIT"); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.err != nil || r.status != 201 || time.Since(start) < 5*time.Second {
			t.Fatalf("HTTP %d %v %s", r.status, r.err, r.body)
		}
		var c faucet.WalletChallengeResponse
		if err = json.Unmarshal(r.body, &c); err != nil || c.ID == "" {
			t.Fatal("invalid challenge response")
		}
		if f.count("SELECT count(*) FROM wallet_challenges WHERE lower(address)=lower(?)", f.owner.Hex()) != 1 {
			t.Fatal("duplicate challenge")
		}
		if !strings.Contains(f.logs.String(), `"attempts":2`) || !strings.Contains(f.logs.String(), `"prewrite_busy":1`) {
			t.Fatalf("reservation retry not evidenced: %s", f.logs.String())
		}
		t.Logf("challenge HTTP 201 after %s", time.Since(start))
		for _, line := range strings.Split(f.logs.String(), "\n") {
			if strings.Contains(line, "wallet challenge reservation timing 6571") {
				t.Log(line)
			}
		}
	case <-time.After(15 * time.Second):
		t.Fatal("challenge did not recover")
	}
}

// A 202 body that cannot be observed is already covered by the real-socket
// test. A lost reverify reply must also be recoverable without a second write.
func TestIter6571ReverifyLostReply(t *testing.T) {
	f := registrationSetup6570(t)
	original := pendingRegistration6571(t, f)
	body := reverifyPayload6571(f)
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/v1/wallet/token-registrations/"+original.ID+"/reverify", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	f.handler.ServeHTTP(lostRegistrationResponse6570{httptest.NewRecorder()}, req)
	assertApprovedSame6571(t, f, original, body["wallet_challenge_id"].(string))
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	var err error
	f.store, err = sqlite.Open(f.path)
	if err != nil {
		t.Fatal(err)
	}
	f.bind(registrationAuthority6570{owner: f.owner})
	rec := f.recover(f.key)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), original.ID) || !strings.Contains(rec.Body.String(), `"status":"approved"`) {
		t.Fatalf("recovery %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(f.logs.String(), `"writer_returned_success":true`) || !strings.Contains(f.logs.String(), `"operation":"http.response.write"`) {
		t.Fatal("lost reply diagnostic missing")
	}
	if strings.Contains(f.logs.String(), "PRIVATE-RESPONSE-FAILURE-6570") {
		t.Fatal("error leaked")
	}
}

// Isolate the previous 5s authority budget without altering the verifier.
func TestIter6571LegacyAuthorityBudgetExhausted(t *testing.T) {
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := time.Now()
	_, err := chain.VerifyERC20Authority(ctx, slowAuthority6571{registrationAuthority6570: registrationAuthority6570{owner: owner}, delay: 320 * time.Millisecond}, 1987374788, registrationContract6570, owner, 1, common.Hash{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected legacy total-budget exhaustion: %v", err)
	}
	t.Logf("legacy authority budget exhausted after %s; no authority granted", time.Since(started))
}

type timingRecorder6571 struct {
	*httptest.ResponseRecorder
	deadline time.Time
	calls    int
}

func (w *timingRecorder6571) SetWriteDeadline(d time.Time) error {
	w.calls++
	w.deadline = d
	return nil
}
func TestIter6571TimingOnlyKnownRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		op, write    time.Duration
	}{
		{"POST", "/api/v1/wallet/challenge", 12 * time.Second, 15 * time.Second},
		{"POST", "/api/v1/faucet/wallet/challenge", 12 * time.Second, 15 * time.Second},
		{"POST", "/api/v1/wallet/tokens/register", 25 * time.Second, 28 * time.Second},
		{"POST", "/api/v1/faucet/wallet/tokens/register", 25 * time.Second, 28 * time.Second},
		{"POST", "/api/v1/wallet/token-registrations/tokreg_123/reverify", 25 * time.Second, 28 * time.Second},
		{"POST", "/api/v1/faucet/wallet/token-registrations/tokreg_123/reverify", 25 * time.Second, 28 * time.Second},
		{"GET", "/api/v1/wallet/tokens/register", 0, 0},
		{"POST", "/api/v1/wallet/token-registrations/a/b/reverify", 0, 0},
		{"POST", "/api/v1/claim", 0, 0},
		{"GET", "/health", 0, 0},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			writer := &timingRecorder6571{ResponseRecorder: httptest.NewRecorder()}
			var deadline time.Time
			var has bool
			h := RegistrationTiming6571(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				deadline, has = r.Context().Deadline()
				w.WriteHeader(204)
			}))
			started := time.Now()
			h.ServeHTTP(writer, httptest.NewRequest(tc.method, tc.path, nil))
			if writer.Code != 204 {
				t.Fatalf("status %d", writer.Code)
			}
			if tc.op == 0 {
				if has || writer.calls != 0 {
					t.Fatal("unrelated timeout changed")
				}
				return
			}
			if !has || writer.calls != 1 || deadline.Sub(started) < tc.op-time.Millisecond || deadline.Sub(started) > tc.op+time.Second || writer.deadline.Sub(started) < tc.write-time.Millisecond || writer.deadline.Sub(started) > tc.write+time.Second {
				t.Fatalf("incorrect budgets op=%s write=%s", deadline.Sub(started), writer.deadline.Sub(started))
			}
		})
	}
}
