package httpapi

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

const registrationToken6570 = "sctest-provisional-1"
const registrationName6570 = "SCAVIUM Provisional Test 1"
const registrationSymbol6570 = "SCPROV1"

var registrationContract6570 = common.HexToAddress("0x5bD9C106c62c47c19B61613E03E38AB952ef765e")

// The mock supplies a published block identity, not a locally derived hash.
// Real authority verification, production service, HTTP handler and SQLite
// writer are exercised; the owner's private key is generated for the test.
type registrationAuthority6570 struct {
	owner         common.Address
	unavailable   bool
	wrongMetadata bool
	badCanonical  bool
}

func (a registrationAuthority6570) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(1987374788), nil
}
func (a registrationAuthority6570) BlockNumber(context.Context) (uint64, error) { return 100, nil }
func (a registrationAuthority6570) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}
func (a registrationAuthority6570) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	h, err := a.HeaderByNumber(ctx, n)
	hash := common.HexToHash("0x6570")
	if a.badCanonical {
		hash = common.Hash{}
	}
	return chain.CanonicalRPCBlock6488_18{Header: h, Hash: hash}, err
}
func (a registrationAuthority6570) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	if a.unavailable {
		return nil, errors.New("private RPC marker 6570")
	}
	return []byte{0x60, 0x00}, nil
}
func (a registrationAuthority6570) StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error) {
	return make([]byte, 32), nil
}
func (a registrationAuthority6570) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	if msg.To == nil || *msg.To != registrationContract6570 {
		return nil, errors.New("unexpected contract")
	}
	for _, m := range []struct{ method, value string }{{"name()", registrationName6570}, {"symbol()", registrationSymbol6570}} {
		if bytes.Equal(msg.Data, crypto.Keccak256([]byte(m.method))[:4]) {
			value := m.value
			if a.wrongMetadata {
				value = "Different"
			}
			out := make([]byte, 96)
			out[31] = 32
			out[63] = byte(len(value))
			copy(out[64:], value)
			return out, nil
		}
	}
	out := make([]byte, 32)
	switch {
	case bytes.Equal(msg.Data, crypto.Keccak256([]byte("owner()"))[:4]):
		copy(out[12:], a.owner.Bytes())
	case bytes.Equal(msg.Data, crypto.Keccak256([]byte("decimals()"))[:4]):
		out[31] = 18
	case bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]):
		out[31] = 100
	case len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]):
		out[31] = 100
	default:
		return nil, errors.New("unexpected call")
	}
	return out, nil
}

// Fixture setup is outside the operation context. All writes retain the
// production SQLite settings, including WAL, busy timeout and synchronous FULL.
type registrationFixture6570 struct {
	t       *testing.T
	path    string
	store   *sqlite.Store
	db      *sql.DB
	read    *faucet.PersistentReadService
	key     *ecdsa.PrivateKey
	owner   common.Address
	logs    bytes.Buffer
	handler http.Handler
}

func registrationSetup6570(t *testing.T) *registrationFixture6570 {
	t.Helper()
	f := &registrationFixture6570{t: t, path: filepath.Join(t.TempDir(), "registration6570.sqlite")}
	var err error
	f.store, err = testfixture.Open(t, f.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.store.Close() })
	f.db, err = sql.Open("sqlite", f.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.db.Close() })
	f.key, err = crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	f.owner = crypto.PubkeyToAddress(f.key.PublicKey)
	f.bind(registrationAuthority6570{owner: f.owner})
	return f
}
func (f *registrationFixture6570) bind(reader chain.AuthorityReader) {
	cfg := config.Defaults()
	cfg.ChainID = 1987374788
	cfg.MinConfirmations = 1
	cfg.TokenAutoApprove = true
	f.bindStore(cfg, reader, f.store)
}
func (f *registrationFixture6570) bindStore(cfg config.Config, reader chain.AuthorityReader, store domain.ClaimStore) {
	f.read = faucet.NewPersistentReadService(cfg, store, f.store, f.store)
	f.read.SetTokenAuthorityReader(reader)
	f.handler = NewHandler(Dependencies{ReadService: f.read, Logger: observability.NewLogger(&f.logs)})
}
func (f *registrationFixture6570) proof(key *ecdsa.PrivateKey) (string, string) {
	f.t.Helper()
	c, err := f.read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: crypto.PubkeyToAddress(key.PublicKey)})
	if err != nil {
		f.t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
	if err != nil {
		f.t.Fatal(err)
	}
	return c.ID, "0x" + hex.EncodeToString(sig)
}
func (f *registrationFixture6570) body() map[string]any {
	id, sig := f.proof(f.key)
	return map[string]any{"owner_address": f.owner.Hex(), "token_id": registrationToken6570, "name": registrationName6570, "symbol": registrationSymbol6570, "type": "erc20", "address": registrationContract6570.Hex(), "decimals": 18, "amount_wei": "1000000000000000000", "daily_budget_wei": "2000000000000000000", "wallet_challenge_id": id, "wallet_signature": sig}
}
func (f *registrationFixture6570) post(ctx context.Context, body map[string]any) *httptest.ResponseRecorder {
	payload, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", bytes.NewReader(payload)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}
func (f *registrationFixture6570) count(query string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.db.QueryRow(query, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}
func (f *registrationFixture6570) state(body map[string]any, approved, pending bool) {
	f.t.Helper()
	want := 0
	if approved || pending {
		want = 1
	}
	for _, q := range []string{"SELECT count(*) FROM token_registrations WHERE token_id=?", "SELECT count(*) FROM admin_audit_logs WHERE action LIKE 'token_registration_%'"} {
		args := []any{}
		if strings.Contains(q, "?") {
			args = append(args, registrationToken6570)
		}
		if got := f.count(q, args...); got != want {
			f.t.Fatalf("%s: %d want %d", q, got, want)
		}
	}
	if got := f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", body["wallet_challenge_id"]); got != want {
		f.t.Fatalf("consumed=%d want %d", got, want)
	}
	expected := 0
	if approved {
		expected = 1
	}
	if got := f.count("SELECT count(*) FROM faucet_tokens WHERE id=? AND enabled=0", registrationToken6570); got != expected {
		f.t.Fatalf("disabled token=%d want %d", got, expected)
	}
	if got := f.count("SELECT count(*) FROM wallet_token_publication_6569 WHERE token_id=? AND listed=1 AND curation_status='provisional'", registrationToken6570); got != expected {
		f.t.Fatalf("publication=%d want %d", got, expected)
	}
	if f.count("SELECT count(*) FROM faucet_tokens WHERE id=? AND enabled=1", registrationToken6570) != 0 {
		f.t.Fatal("distribution enabled")
	}
}
func (f *registrationFixture6570) recover(key *ecdsa.PrivateKey) *httptest.ResponseRecorder {
	id, sig := f.proof(key)
	q := url.Values{"owner_address": {crypto.PubkeyToAddress(key.PublicKey).Hex()}, "wallet_challenge_id": {id}, "wallet_signature": {sig}, "limit": {"100"}, "offset": {"0"}}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/wallet/token-registrations?"+q.Encode(), nil))
	return rec
}

func TestIter6570RegistrationWaitsForWriter(t *testing.T) {
	for _, approved := range []bool{true, false} {
		name := "manual"
		if approved {
			name = "verified"
		}
		t.Run(name, func(t *testing.T) {
			f := registrationSetup6570(t)
			if !approved {
				f.bind(registrationAuthority6570{owner: f.owner, unavailable: true})
			}
			body := f.body()
			conn, err := f.db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
				t.Fatal(err)
			}
			defer func() { _, _ = conn.ExecContext(context.Background(), "ROLLBACK") }()
			if _, err = conn.ExecContext(context.Background(), "UPDATE wallet_challenges SET nonce=nonce WHERE id=?", body["wallet_challenge_id"]); err != nil {
				t.Fatal(err)
			}
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- f.post(context.Background(), body) }()
			select {
			case rec := <-done:
				f.state(body, false, false)
				t.Fatalf("registration returned during writer hold: HTTP %d %s", rec.Code, rec.Body.String())
			case <-time.After(300 * time.Millisecond):
			}
			if _, err = conn.ExecContext(context.Background(), "COMMIT"); err != nil {
				t.Fatal(err)
			}
			select {
			case rec := <-done:
				if rec.Code != 202 {
					t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
				}
				var reg domain.FaucetTokenRegistration
				if err = json.Unmarshal(rec.Body.Bytes(), &reg); err != nil {
					t.Fatal(err)
				}
				want := domain.TokenRegistrationPending
				if approved {
					want = domain.TokenRegistrationApproved
				}
				if reg.Status != want {
					t.Fatalf("status=%s", reg.Status)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("registration did not finish after writer release")
			}
			f.state(body, approved, !approved)
		})
	}
}

func TestIter6570RegistrationAuthorityFallback(t *testing.T) {
	for _, kind := range []string{"approved", "missing_reader", "rpc_failure", "metadata_mismatch", "missing_published_hash", "wrong_owner"} {
		t.Run(kind, func(t *testing.T) {
			f := registrationSetup6570(t)
			a := registrationAuthority6570{owner: f.owner}
			var reader chain.AuthorityReader = a
			switch kind {
			case "missing_reader":
				reader = nil
			case "rpc_failure":
				a.unavailable = true
				reader = a
			case "metadata_mismatch":
				a.wrongMetadata = true
				reader = a
			case "missing_published_hash":
				a.badCanonical = true
				reader = a
			case "wrong_owner":
				a.owner = common.HexToAddress("0x1111111111111111111111111111111111111111")
				reader = a
			}
			f.bind(reader)
			body := f.body()
			rec := f.post(context.Background(), body)
			if rec.Code != 202 {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
			}
			approved := kind == "approved"
			var reg domain.FaucetTokenRegistration
			if err := json.Unmarshal(rec.Body.Bytes(), &reg); err != nil {
				t.Fatal(err)
			}
			want := domain.TokenRegistrationPending
			if approved {
				want = domain.TokenRegistrationApproved
			}
			if reg.Status != want {
				t.Fatalf("status=%s", reg.Status)
			}
			f.state(body, approved, !approved)
			expectedAuthority := "verification_failed"
			switch kind {
			case "approved":
				expectedAuthority = "verified"
			case "missing_reader":
				expectedAuthority = "reader_unavailable"
			case "metadata_mismatch":
				expectedAuthority = "metadata_mismatch"
			}
			if !strings.Contains(f.logs.String(), `"authority":"`+expectedAuthority+`"`) {
				t.Fatalf("missing authority classification: %s", f.logs.String())
			}
			if strings.Contains(f.logs.String(), "private RPC marker 6570") {
				t.Fatal("RPC error leaked")
			}
			// Both legacy and new catalog APIs retain their distinct meanings.
			rec = httptest.NewRecorder()
			f.handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/tokens", nil))
			if rec.Code != 200 || strings.Contains(rec.Body.String(), registrationToken6570) {
				t.Fatalf("disabled token distributed: %s", rec.Body.String())
			}
			rec = httptest.NewRecorder()
			f.handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/catalog/tokens", nil))
			if rec.Code != 200 || strings.Contains(rec.Body.String(), registrationToken6570) != approved {
				t.Fatalf("discovery: %s", rec.Body.String())
			}
		})
	}
}

func TestIter6570RegistrationRollbackDiagnostic(t *testing.T) {
	for _, tc := range []struct {
		table, stage string
		manual       bool
	}{{"wallet_challenges", "sqlite.challenge.reserve", false}, {"token_registrations", "sqlite.verified.registration", false}, {"faucet_tokens", "sqlite.verified.token", false}, {"wallet_token_publication_6569", "sqlite.verified.publication", false}, {"admin_audit_logs", "sqlite.verified.audit", false}, {"token_registrations", "sqlite.manual.registration", true}, {"admin_audit_logs", "sqlite.manual.audit", true}} {
		name := tc.stage
		t.Run(name, func(t *testing.T) {
			f := registrationSetup6570(t)
			if tc.manual {
				f.bind(nil)
			}
			body := f.body()
			verb := "INSERT"
			if tc.table == "wallet_challenges" {
				verb = "UPDATE"
			}
			// Test-only fault injection at each actual persistence boundary.
			if _, err := f.db.Exec("CREATE TRIGGER reject_6570 BEFORE " + verb + " ON " + tc.table + " BEGIN SELECT RAISE(ABORT,'PRIVATE-DIAGNOSTIC-SECRET-6570'); END"); err != nil {
				t.Fatal(err)
			}
			rec := f.post(context.Background(), body)
			if rec.Code != 503 || !strings.Contains(rec.Body.String(), "token_registration_unavailable") {
				t.Fatalf("HTTP %d %s", rec.Code, rec.Body.String())
			}
			f.state(body, false, false)
			var envelope ErrorEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			logs := f.logs.String()
			if !strings.Contains(logs, `"operation":"`+tc.stage+`"`) || !strings.Contains(logs, `"sqlite_primary":19`) || !strings.Contains(logs, `"request_id":"`+envelope.RequestID+`"`) {
				t.Fatalf("wrong diagnostic: %s", logs)
			}
			for _, secret := range []string{"PRIVATE-DIAGNOSTIC-SECRET-6570", body["wallet_challenge_id"].(string), body["wallet_signature"].(string)} {
				if strings.Contains(logs, secret) || strings.Contains(rec.Body.String(), secret) {
					t.Fatal("sensitive data leaked")
				}
			}
			if _, err := f.db.Exec("DROP TRIGGER reject_6570"); err != nil {
				t.Fatal(err)
			}
			// This is an authorized synthetic retry, never a production automatic retry.
			rec = f.post(context.Background(), body)
			if rec.Code != 202 {
				t.Fatalf("retry after rollback: %d %s", rec.Code, rec.Body.String())
			}
			f.state(body, !tc.manual, tc.manual)
		})
	}
}

type lostRegistrationResponse6570 struct{ *httptest.ResponseRecorder }

func (w lostRegistrationResponse6570) Write([]byte) (int, error) {
	return 0, errors.New("PRIVATE-RESPONSE-FAILURE-6570")
}

func TestIter6570RegistrationLostResponseRecovery(t *testing.T) {
	for _, approved := range []bool{false, true} {
		name := "pending"
		if approved {
			name = "approved"
		}
		t.Run(name, func(t *testing.T) {
			f := registrationSetup6570(t)
			if !approved {
				f.bind(nil)
			}
			body := f.body()
			payload, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			f.handler.ServeHTTP(lostRegistrationResponse6570{rec}, req)
			if rec.Code != 202 || rec.Body.Len() != 0 {
				t.Fatalf("lost response not reproduced: %d %s", rec.Code, rec.Body.String())
			}
			f.state(body, approved, !approved)
			logs := f.logs.String()
			if !strings.Contains(logs, `"operation":"http.response.write"`) || !strings.Contains(logs, `"writer_returned_success":true`) || strings.Contains(logs, "PRIVATE-RESPONSE-FAILURE-6570") {
				t.Fatalf("response diagnostic: %s", logs)
			}
			if err = f.store.Close(); err != nil {
				t.Fatal(err)
			}
			f.store, err = sqlite.Open(f.path)
			if err != nil {
				t.Fatal(err)
			}
			f.bind(registrationAuthority6570{owner: f.owner})
			// Owner-scoped, fresh signed GET recovers the original immutable intent
			// even after restart. No POST, RPC authority request or second registration.
			recovered := f.recover(f.key)
			var result struct {
				Registrations []domain.OwnerRegistration6569 `json:"registrations"`
			}
			if recovered.Code != 200 || json.Unmarshal(recovered.Body.Bytes(), &result) != nil || len(result.Registrations) != 1 {
				t.Fatalf("recovery: %d %s", recovered.Code, recovered.Body.String())
			}
			row := result.Registrations[0]
			want := "pending"
			if approved {
				want = "approved"
			}
			if row.ID == "" || row.TokenID != registrationToken6570 || row.Address != registrationContract6570.Hex() || row.Symbol != registrationSymbol6570 || row.Name != registrationName6570 || row.Status != want || row.TokenType != "erc20" || row.Decimals != 18 || row.AmountWei != body["amount_wei"] || row.DailyBudgetWei != body["daily_budget_wei"] {
				t.Fatalf("recovered intent mismatch: %+v", row)
			}
			other, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			recovered = f.recover(other)
			if recovered.Code != 200 || strings.Contains(recovered.Body.String(), registrationToken6570) {
				t.Fatalf("other owner leakage: %s", recovered.Body.String())
			}
			// A consumed challenge cannot authorize a second registration.
			if rec = f.post(context.Background(), body); rec.Code != 400 {
				t.Fatalf("old proof HTTP %d: %s", rec.Code, rec.Body.String())
			}
			// A fresh challenge cannot create a duplicate existing pending/approved ID.
			duplicate := f.body()
			rec = f.post(context.Background(), duplicate)
			expected := 409
			if approved {
				expected = 400
			}
			if rec.Code != expected {
				t.Fatalf("duplicate HTTP %d: %s", rec.Code, rec.Body.String())
			}
			if f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", duplicate["wallet_challenge_id"]) != 0 {
				t.Fatal("duplicate consumed proof")
			}
			f.state(body, approved, !approved)
		})
	}
}

func TestIter6570RegistrationApprovedBetweenPreflightAndWrite(t *testing.T) {
	// The atomic identity check must also handle an approval committed by an
	// independent writer between HTTP catalog preflight and persistence.
	f := registrationSetup6570(t)
	original := f.body()
	if rec := f.post(context.Background(), original); rec.Code != 202 {
		t.Fatal(rec.Body.String())
	}
	duplicate := f.body()
	now := time.Now().UTC()
	req := domain.FaucetTokenRegistration{ID: "conflict-6570", TokenID: registrationToken6570, OwnerAddress: f.owner, Symbol: registrationSymbol6570, Name: registrationName6570, Type: domain.TokenTypeERC20, Address: registrationContract6570, Decimals: 18, AmountWei: big.NewInt(1), Status: domain.TokenRegistrationPending, WalletChallengeID: duplicate["wallet_challenge_id"].(string), CreatedAt: now, UpdatedAt: now}
	_, err := f.store.CreateTokenRegistrationWithChallenge(context.Background(), req, domain.AdminAuditEntry{Action: "token_registration_submit", Actor: f.owner.Hex(), Target: req.ID, Detail: req.TokenID, CreatedAt: now.Format(time.RFC3339)}, now)
	if !errors.Is(err, domain.ErrTokenRegistrationExists6570) {
		t.Fatalf("late catalog conflict: %v", err)
	}
	if f.count("SELECT count(*) FROM wallet_challenges WHERE id=? AND consumed_at IS NOT NULL", duplicate["wallet_challenge_id"]) != 0 {
		t.Fatal("conflict consumed proof")
	}
	f.state(original, true, false)
}

// Exercise the real chain.Client JSON-RPC adapter, including published block
// hash decoding. No network outside the test loopback listener is involved.
func TestIter6570RegistrationProductionRPCAdapter(t *testing.T) {
	f := registrationSetup6570(t)
	a := registrationAuthority6570{owner: f.owner}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		var result any
		valid := true
		blockTag := func(i int) bool { return len(req.Params) > i && string(req.Params[i]) == `"0x63"` }
		switch req.Method {
		case "eth_chainId":
			result = hexutil.EncodeBig(big.NewInt(1987374788))
		case "eth_blockNumber":
			result = "0x64"
		case "eth_getBlockByNumber":
			valid = blockTag(0)
			h := &types.Header{Number: big.NewInt(99), Difficulty: big.NewInt(1), Extra: []byte("synthetic QBFT"), GasLimit: 30000000}
			raw, err := json.Marshal(h)
			if err != nil {
				t.Error(err)
				return
			}
			var fields map[string]any
			if err = json.Unmarshal(raw, &fields); err != nil {
				t.Error(err)
				return
			}
			fields["hash"] = common.HexToHash("0x6570").Hex()
			result = fields
		case "eth_getCode":
			valid = blockTag(1)
			result = "0x6000"
		case "eth_getStorageAt":
			valid = blockTag(2)
			result = hexutil.Encode(make([]byte, 32))
		case "eth_call":
			valid = blockTag(1)
			var call struct {
				To    common.Address `json:"to"`
				Input hexutil.Bytes  `json:"input"`
			}
			if len(req.Params) == 0 || json.Unmarshal(req.Params[0], &call) != nil {
				valid = false
			} else {
				b, err := a.CallContract(r.Context(), ethereum.CallMsg{To: &call.To, Data: call.Input}, big.NewInt(99))
				if err != nil {
					valid = false
				} else {
					result = hexutil.Encode(b)
				}
			}
		default:
			valid = false
		}
		w.Header().Set("Content-Type", "application/json")
		if !valid {
			t.Errorf("unexpected RPC call %s", req.Method)
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "unexpected call"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer server.Close()
	client, err := chain.NewClient(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	f.bind(client)
	body := f.body()
	rec := f.post(context.Background(), body)
	if rec.Code != 202 || !strings.Contains(rec.Body.String(), `"Status":"approved"`) {
		t.Fatalf("production adapter HTTP %d: %s; logs=%s", rec.Code, rec.Body.String(), f.logs.String())
	}
	f.state(body, true, false)
	var detail string
	if err = f.db.QueryRow("SELECT detail FROM admin_audit_logs WHERE action='token_registration_auto_approved'").Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "block_hash="+common.HexToHash("0x6570").Hex()) {
		t.Fatalf("published hash not retained: %s", detail)
	}
}

type registrationCancelAfterCommit6570 struct {
	*sqlite.Store
	cancel context.CancelFunc
}

func (s registrationCancelAfterCommit6570) CreateVerifiedTokenRegistrationWithChallenge(ctx context.Context, r domain.FaucetTokenRegistration, e chain.AuthorityEvidence, now time.Time) (domain.FaucetTokenRegistration, error) {
	v, err := s.Store.CreateVerifiedTokenRegistrationWithChallenge(ctx, r, e, now)
	if err == nil {
		s.cancel()
	}
	return v, err
}
func TestIter6570RegistrationCanceledAfterCommit(t *testing.T) {
	f := registrationSetup6570(t)
	body := f.body()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := config.Defaults()
	cfg.ChainID = 1987374788
	cfg.MinConfirmations = 1
	cfg.TokenAutoApprove = true
	f.bindStore(cfg, registrationAuthority6570{owner: f.owner}, registrationCancelAfterCommit6570{f.store, cancel})
	rec := f.post(ctx, body)
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "token_registration_unavailable") {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	f.state(body, true, false)
	if !strings.Contains(f.logs.String(), `"operation":"service.response.after_commit"`) || !strings.Contains(f.logs.String(), `"writer_returned_success":true`) {
		t.Fatalf("postcommit diagnosis: %s", f.logs.String())
	}
	rec = f.recover(f.key)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"approved"`) {
		t.Fatalf("recovery: %s", rec.Body.String())
	}
}

func TestIter6570RegistrationDiagnosticRedactsAdapterLabels(t *testing.T) {
	var logs bytes.Buffer
	logger := observability.NewLogger(&logs)
	secret := "PRIVATE-LABEL-6570"
	req := httptest.NewRequest("POST", "/api/v1/wallet/tokens/register", nil)
	req.Header.Set("X-Request-ID", secret)
	RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registrationDiagnostic6570([]*observability.Logger{logger}, r, &faucet.RegistrationTrace6570{Authority: secret}, secret, domain.RegistrationStage6570(secret, errors.New(secret)), secret, time.Second)
	})).ServeHTTP(httptest.NewRecorder(), req)
	if strings.Contains(logs.String(), secret) || !strings.Contains(logs.String(), `"operation":"unknown"`) {
		t.Fatalf("unsafe diagnostic %s", logs.String())
	}
}
