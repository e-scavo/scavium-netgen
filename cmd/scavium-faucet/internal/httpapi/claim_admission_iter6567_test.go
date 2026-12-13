package httpapi

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Synthetic keys, isolated SQLite and an in-process verifier: no external
// CAPTCHA request, chain transaction or running worker is involved.
type captchaAdmission6567 struct{ calls atomic.Int64 }

func (c *captchaAdmission6567) Verify(_ context.Context, token, _ string) (domain.CaptchaDecision, error) {
	c.calls.Add(1)
	return domain.CaptchaDecision{Passed: token == "test-human-pass", Reason: "test captcha decision"}, nil
}

type riskAdmission6567 struct {
	evaluate func(context.Context, domain.RiskInput) (domain.RiskDecision, error)
}

func (r riskAdmission6567) Evaluate(ctx context.Context, input domain.RiskInput) (domain.RiskDecision, error) {
	return r.evaluate(ctx, input)
}

type admissionFixture6567 struct {
	db      *sqlite.Store
	cfg     config.Config
	read    *faucet.PersistentReadService
	captcha *captchaAdmission6567
	handler http.Handler
	key     *ecdsa.PrivateKey
	address common.Address
}

func newAdmissionFixture6567(t *testing.T, policy string) *admissionFixture6567 {
	t.Helper()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "admission-6567.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	f := &admissionFixture6567{db: db, key: key, address: crypto.PubkeyToAddress(key.PublicKey), captcha: &captchaAdmission6567{}}
	f.cfg = config.Config{FaucetMode: "active", ChainID: 1987374788, DefaultTokenID: "native", CaptchaProvider: "turnstile", CaptchaSiteKey: "test-public-key", ClaimAdmissionPolicy: policy, RateLimitAddrPerDay: 1000, RateLimitIPPerHour: 1000, DailyBudgetWei: big.NewInt(100), Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}}
	f.rebuild()
	return f
}
func (f *admissionFixture6567) rebuild() {
	f.read = faucet.NewPersistentReadService(f.cfg, f.db, f.db, f.db)
	f.read.SetCaptchaVerifier(f.captcha)
	f.read.SetCampaignStore(f.db)
	f.handler = NewHandler(Dependencies{ReadService: f.read})
}
func admissionSend6567(handler http.Handler, method, path string, body map[string]any, key string, headers http.Header) *httptest.ResponseRecorder {
	return admissionSendFrom6567(handler, method, path, body, key, headers, "192.0.2.67:1234")
}
func admissionSendFrom6567(handler http.Handler, method, path string, body map[string]any, key string, headers http.Header, remote string) *httptest.ResponseRecorder {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.RemoteAddr = remote
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set(idempotencyKeyHeader, key)
	}
	for k, v := range headers {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
func (f *admissionFixture6567) proof(t *testing.T) (map[string]any, string) {
	t.Helper()
	rec := admissionSend6567(f.handler, http.MethodPost, "/api/v1/wallet/challenge", map[string]any{"address": f.address.Hex()}, "", nil)
	if rec.Code != 201 {
		t.Fatalf("issue proof HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var ch faucet.WalletChallengeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ch); err != nil {
		t.Fatal(err)
	}
	return f.signedChallenge(t, ch.ID, ch.Message), ch.ID
}
func (f *admissionFixture6567) signedChallenge(t *testing.T, id, message string) map[string]any {
	t.Helper()
	sig, err := crypto.Sign(accounts.TextHash([]byte(message)), f.key)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"address": f.address.Hex(), "token_id": "native", "admission_mode": "wallet_proof", "wallet_challenge_id": id, "wallet_signature": "0x" + common.Bytes2Hex(sig), "fingerprint": "synthetic-6567"}
}
func admissionWant6567(t *testing.T, rec *httptest.ResponseRecorder, status int, fragment string) {
	t.Helper()
	if rec.Code != status || (fragment != "" && !strings.Contains(rec.Body.String(), fragment)) {
		t.Fatalf("HTTP %d want %d %q: %s", rec.Code, status, fragment, rec.Body.String())
	}
}
func (f *admissionFixture6567) unconsumed(t *testing.T, id string) {
	t.Helper()
	if _, err := f.db.GetWalletChallenge(context.Background(), id, f.address, time.Now()); err != nil {
		t.Fatalf("denial consumed proof: %v", err)
	}
}
func (f *admissionFixture6567) count(t *testing.T, want int) {
	t.Helper()
	claims, err := f.db.ListClaimsByAddress(context.Background(), f.address, 100)
	if err != nil || len(claims) != want {
		t.Fatalf("claims=%d want=%d err=%v", len(claims), want, err)
	}
}

func TestIter6567AdmissionDefaultAndUnknownPreserveCaptcha(t *testing.T) {
	f := newAdmissionFixture6567(t, "")
	body, ch := f.proof(t)
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "default-disabled", nil), 403, "wallet_proof_admission_disabled")
	body["admission_mode"] = "unknown-future-mode"
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "unknown-mode", nil), 400, "invalid_claim_admission_mode")
	body["admission_mode"] = "captcha"
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "legacy-no-captcha", nil), 422, "captcha_failed")
	delete(body, "admission_mode")
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "legacy-omitted-mode", nil), 422, "captcha_failed")
	f.unconsumed(t, ch)
	f.count(t, 0)
	body["captcha_token"] = "test-human-pass"
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/faucet/claim", body, "legacy-valid-captcha", nil), 202, "")
	f.count(t, 1)
}

func TestIter6567AdmissionOptInRequiresExplicitModeAndRealSignature(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	delete(body, "admission_mode")
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "optin-legacy", nil), 422, "captcha_failed")
	f.unconsumed(t, ch)
	calls := f.captcha.calls.Load()
	body["admission_mode"] = "wallet_proof"
	rec := admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "signed-6567", http.Header{"User-Agent": {"Mozilla/5.0 synthetic browser string"}})
	admissionWant6567(t, rec, 202, "")
	if f.captcha.calls.Load() != calls {
		t.Fatal("signed API called CAPTCHA provider")
	}
	var first faucet.ClaimResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	// Recovery of an already committed claim is preserved, independently of
	// a one-use challenge. This does not authorize another claim.
	rec = admissionSend6567(f.handler, "POST", "/api/v1/faucet/claim", body, "signed-6567", nil)
	admissionWant6567(t, rec, 202, first.ID)
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "signed-6567-reuse", nil), 403, "invalid_wallet_challenge")
	f.count(t, 1)
	if _, err := f.db.GetWalletChallenge(context.Background(), ch, f.address, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("successful claim did not consume proof: %v", err)
	}
}

func TestIter6567AdmissionInvalidProofNeverBypassesCaptcha(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	valid, ch := f.proof(t)
	other, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	stored, err := f.db.GetWalletChallenge(context.Background(), ch, f.address, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := crypto.Sign(accounts.TextHash([]byte(stored.Message)), other)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, reason string
		change       func(map[string]any)
	}{
		{"absent", "wallet_proof_incomplete", func(b map[string]any) { delete(b, "wallet_challenge_id"); delete(b, "wallet_signature") }},
		{"id_only", "wallet_proof_incomplete", func(b map[string]any) { delete(b, "wallet_signature") }},
		{"signature_only", "wallet_proof_incomplete", func(b map[string]any) { delete(b, "wallet_challenge_id") }},
		{"malformed_signature", "invalid_wallet_signature", func(b map[string]any) { b["wallet_signature"] = "0xdead" }},
		{"different_signer", "wallet_signature_mismatch", func(b map[string]any) { b["wallet_signature"] = "0x" + common.Bytes2Hex(wrong) }},
		{"different_recipient", "invalid_wallet_challenge", func(b map[string]any) { b["address"] = crypto.PubkeyToAddress(other.PublicKey).Hex() }},
		{"missing_challenge", "invalid_wallet_challenge", func(b map[string]any) { b["wallet_challenge_id"] = "no-such-challenge" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := make(map[string]any)
			for k, v := range valid {
				b[k] = v
			}
			tc.change(b)
			rec := admissionSend6567(f.handler, "POST", "/api/v1/claim", b, "invalid-"+tc.name, http.Header{"User-Agent": {"SCAVIUM Android Desktop Official"}, "X-Platform": {"android"}, "X-Scavium-Wallet": {"true"}})
			admissionWant6567(t, rec, 403, tc.reason)
			f.unconsumed(t, ch)
		})
	}
	if f.captcha.calls.Load() != 0 {
		t.Fatal("invalid signed mode reached CAPTCHA fallback")
	}
	f.count(t, 0)
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", valid, "valid-after-invalid", nil), 202, "")
}

func TestIter6567AdmissionBrowserVetoAndLegacyWebCaptcha(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	for _, tc := range []struct {
		name    string
		headers http.Header
	}{
		{"origin", http.Header{"Origin": {"https://wallet.example"}}},
		{"opaque_origin", http.Header{"Origin": {"null"}}},
		{"empty_origin", http.Header{"Origin": {""}}},
		{"fetch_site", http.Header{"Sec-Fetch-Site": {"same-site"}}},
		{"fetch_mode", http.Header{"Sec-Fetch-Mode": {"cors"}}},
		{"fetch_dest", http.Header{"Sec-Fetch-Dest": {"empty"}}},
		{"fetch_user", http.Header{"Sec-Fetch-User": {"?1"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "browser-"+tc.name, tc.headers), 403, "captcha_required_for_browser")
			f.unconsumed(t, ch)
		})
	}
	if f.captcha.calls.Load() != 0 {
		t.Fatal("browser veto invoked CAPTCHA unexpectedly")
	}
	body["admission_mode"] = "captcha"
	body["captcha_token"] = "test-human-pass"
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "web-human", http.Header{"Origin": {"https://wallet.example"}, "Sec-Fetch-Mode": {"cors"}}), 202, "")
}

func TestIter6567AdmissionExpiredProofAndExpiryDuringRisk(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	issued := time.Now().UTC().Add(-10 * time.Minute)
	expired := domain.WalletChallenge{ID: "expired-proof-6567", Address: f.address, Nonce: "synthetic-expired", Message: "synthetic expired message", CreatedAt: issued, ExpiresAt: issued.Add(time.Minute)}
	if _, err := f.db.CreateWalletChallenge(context.Background(), expired); err != nil {
		t.Fatal(err)
	}
	body := f.signedChallenge(t, expired.ID, expired.Message)
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "expired-6567", nil), 403, "invalid_wallet_challenge")
	body, ch := f.proof(t)
	future := time.Now().UTC().Add(10 * time.Minute)
	// A risk decision can outlive a proof. Switch the service clock only
	// after successful early proof validation and before late validation.
	var afterRisk atomic.Bool
	f.read = faucet.NewPersistentReadServiceWithClock(f.cfg, f.db, f.db, f.db, func() time.Time {
		if afterRisk.Load() {
			return future
		}
		return time.Now().UTC()
	})
	f.read.SetCaptchaVerifier(f.captcha)
	f.read.SetRiskEngine(riskAdmission6567{evaluate: func(context.Context, domain.RiskInput) (domain.RiskDecision, error) {
		afterRisk.Store(true)
		return domain.RiskDecision{Allowed: true}, nil
	}})
	h := NewHandler(Dependencies{ReadService: f.read})
	admissionWant6567(t, admissionSend6567(h, "POST", "/api/v1/claim", body, "expires-during-admission", nil), 403, "invalid_wallet_challenge")
	f.unconsumed(t, ch)
	f.count(t, 0)
}

type proofStorageFault6567 struct{ *sqlite.Store }

func (s proofStorageFault6567) GetWalletChallenge(context.Context, string, common.Address, time.Time) (domain.WalletChallenge, error) {
	return domain.WalletChallenge{}, errors.New("synthetic storage unavailable")
}

func TestIter6567AdmissionInfrastructureFailsClosed(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	svc := faucet.NewPersistentReadService(f.cfg, proofStorageFault6567{f.db}, f.db, f.db)
	svc.SetCaptchaVerifier(f.captcha)
	rec := admissionSend6567(NewHandler(Dependencies{ReadService: svc}), "POST", "/api/v1/claim", body, "storage-unavailable", nil)
	admissionWant6567(t, rec, 503, "faucet_unavailable")
	if strings.Contains(rec.Body.String(), "synthetic storage") || strings.Contains(rec.Body.String(), body["wallet_signature"].(string)) {
		t.Fatal("infrastructure response leaked internal evidence")
	}
	f.unconsumed(t, ch)
	f.count(t, 0)
}

func TestIter6567AdmissionRiskBlocklistBudgetAndCooldownRemainEffective(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	for _, tc := range []struct {
		name  string
		kind  abuse.KeyType
		value string
	}{
		{"ip", abuse.KeyTypeIP, "192.0.2.67"}, {"address", abuse.KeyTypeAddress, f.address.Hex()}, {"fingerprint", abuse.KeyTypeFingerprint, "synthetic-6567"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.db.AdminBlocklistAdd(context.Background(), tc.kind, tc.value, "synthetic test block"); err != nil {
				t.Fatal(err)
			}
			admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "blocked-"+tc.name, nil), 403, "claim_rejected")
			f.unconsumed(t, ch)
			if err := f.db.AdminBlocklistRemove(context.Background(), tc.kind, tc.value); err != nil {
				t.Fatal(err)
			}
		})
	}
	f.read.SetRiskEngine(riskAdmission6567{evaluate: func(context.Context, domain.RiskInput) (domain.RiskDecision, error) {
		return domain.RiskDecision{Allowed: false, Reason: "risk policy denied", Score: 100}, nil
	}})
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "risk-denied", nil), 403, "claim_rejected")
	f.unconsumed(t, ch)
	f.cfg.Tokens[0].DailyBudgetWei = big.NewInt(1)
	f.cfg.DailyBudgetWei = big.NewInt(1)
	f.rebuild()
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "budget-denied", nil), 429, "daily_budget_exceeded")
	f.unconsumed(t, ch)
	f.count(t, 0)
	f.cfg.Tokens[0].DailyBudgetWei = big.NewInt(100)
	f.cfg.DailyBudgetWei = big.NewInt(100)
	f.cfg.CooldownSeconds = 600
	f.rebuild()
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "after-denials", nil), 202, "")
	second, ch2 := f.proof(t)
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", second, "cooldown-denied", nil), 429, "rate_limited")
	f.unconsumed(t, ch2)
	f.count(t, 1)
}

type admissionErrors6567 struct {
	faucet.ReadService
	errors chan error
}

func (s admissionErrors6567) CreateClaim(ctx context.Context, req faucet.ClaimRequest) (faucet.ClaimResponse, error) {
	claim, err := s.ReadService.CreateClaim(ctx, req)
	s.errors <- err
	return claim, err
}

func TestIter6567AdmissionConcurrentProofIsSingleUse(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	errorsSeen := make(chan error, 2)
	f.handler = NewHandler(Dependencies{ReadService: admissionErrors6567{ReadService: f.read, errors: errorsSeen}})
	var start sync.WaitGroup
	start.Add(1)
	responses := make(chan *httptest.ResponseRecorder, 2)
	for _, key := range []string{"concurrent-one", "concurrent-two"} {
		go func(key string) {
			start.Wait()
			responses <- admissionSend6567(f.handler, "POST", "/api/v1/claim", body, key, nil)
		}(key)
	}
	start.Done()
	accepted := 0
	for i := 0; i < 2; i++ {
		rec := <-responses
		if rec.Code == 202 {
			accepted++
		} else if rec.Code != 403 && rec.Code != 500 && rec.Code != 503 {
			t.Fatalf("unexpected concurrent loser %d %s", rec.Code, rec.Body.String())
		}
	}
	for i := 0; i < 2; i++ {
		if err := <-errorsSeen; err != nil && !errors.Is(err, faucet.ErrClaimRejected) {
			var code interface{ Code() int }
			// Legacy enqueue is after the durable claim commit. SQLite may
			// report BUSY here (6568: explicit committed-outcome HTTP 503); that is an ambiguous result, not a
			// rollback. Only this known, typed condition is accepted below.
			if !strings.HasPrefix(err.Error(), "enqueue committed claim ") || !errors.As(err, &code) || (code.Code()&255 != 5 && code.Code()&255 != 6) {
				t.Fatalf("unexpected concurrent infrastructure failure: %v", err)
			}
		}
	}
	if accepted > 1 {
		t.Fatalf("duplicate HTTP admissions: %d", accepted)
	}
	f.count(t, 1)
	recovered := 0
	for _, key := range []string{"concurrent-one", "concurrent-two"} {
		claim, err := f.db.GetClaimByIdempotencyKey(context.Background(), key)
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, key, nil), 202, claim.ID)
		recovered++
	}
	if recovered != 1 {
		t.Fatalf("idempotent recovery count=%d want=1", recovered)
	}
	if _, err := f.db.GetWalletChallenge(context.Background(), ch, f.address, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proof still valid: %v", err)
	}
	if f.captcha.calls.Load() != 0 {
		t.Fatal("signed API called CAPTCHA")
	}
}

func TestIter6567AdmissionPublicConfigurationMatchesPolicy(t *testing.T) {
	f := newAdmissionFixture6567(t, "")
	for _, policy := range []string{"captcha", "captcha_or_wallet_proof"} {
		f.cfg.ClaimAdmissionPolicy = policy
		f.rebuild()
		for _, path := range []string{"/api/v1/config", "/api/v1/faucet/config"} {
			rec := admissionSend6567(f.handler, "GET", path, nil, "", nil)
			admissionWant6567(t, rec, 200, "")
			var decoded map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded["captcha_provider"] != "turnstile" || decoded["captcha_site_key"] != "test-public-key" {
				t.Fatal("legacy CAPTCHA config changed")
			}
			admission, ok := decoded["claim_admission"].(map[string]any)
			if !ok {
				t.Fatalf("missing policy: %s", rec.Body.String())
			}
			if admission["version"] != "6567" || admission["policy"] != policy || admission["default_mode"] != "captcha" || admission["signed_api_mode"] != "wallet_proof" || admission["signed_api_enabled"] != (policy == "captcha_or_wallet_proof") || admission["signed_api_requires_wallet_proof"] != true || admission["web_captcha_required"] != true || admission["browser_requests_must_use_captcha"] != true || admission["platform_attested"] != false {
				t.Fatalf("incorrect policy %+v", admission)
			}
		}
	}
}

// A real funded wallet-registration token exercises the production gate and
// ledger reservation; the claimant is intentionally not the campaign owner.
func TestIter6567AdmissionFundedERC20ReservesTokenAndGas(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	ctx := context.Background()
	ownerKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(ownerKey.PublicKey)
	token := domain.FaucetTokenCatalogEntry{ID: "token-6567", Symbol: "T67", Name: "Synthetic funded claim", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x6567000000000000000000000000000000000001"), Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"}
	if _, err = f.db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	ownerProof := func() (string, string) {
		t.Helper()
		ch, err := f.read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), ownerKey)
		if err != nil {
			t.Fatal(err)
		}
		return ch.ID, "0x" + common.Bytes2Hex(sig)
	}
	id, sig := ownerProof()
	c := domain.Campaign{ID: "campaign-6567", Name: "Synthetic funded campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(8), Enabled: false}
	if err = f.db.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(inner context.Context) error {
		_, err := f.db.CreateOwnerCampaignWithAudit(inner, owner, c, owner.Hex())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for i, asset := range []string{"erc20", "scv"} {
		id, sig = ownerProof()
		amount := big.NewInt(8)
		if asset == "scv" {
			amount = big.NewInt(600)
		}
		evidence := funding.Evidence{TxHash: common.BigToHash(big.NewInt(int64(65670 + i))), CampaignID: c.ID, TokenID: token.ID, Asset: asset, Amount: amount, Owner: owner, Distributor: common.HexToAddress("0x6567000000000000000000000000000000000002"), ChainID: 1987374788, BlockNumber: 30, BlockHash: common.HexToHash("0x6567")}
		if err = f.db.CreditVerifiedFunding(ctx, owner, id, sig, evidence); err != nil {
			t.Fatal(err)
		}
	}
	f.read.SetOwnerFundingQuote6562(func(context.Context) (*big.Int, error) { return big.NewInt(300), nil })
	body, ch := f.proof(t)
	body["token_id"] = token.ID
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "erc20-needs-campaign", nil), 403, "claim_rejected")
	f.unconsumed(t, ch)
	body["campaign_id"] = "no-such-campaign-6567"
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "erc20-wrong-campaign", nil), 403, "invalid_campaign")
	f.unconsumed(t, ch)
	body["campaign_id"] = c.ID
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "erc20-disabled-campaign", nil), 403, "invalid_campaign")
	f.unconsumed(t, ch)
	id, sig = ownerProof()
	c.Enabled = true
	if err = f.db.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(inner context.Context) error {
		_, err := f.db.UpdateOwnerCampaignWithAudit(inner, owner, c, owner.Hex())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f.read.SetOwnerFundingQuote6562(func(context.Context) (*big.Int, error) { return nil, errors.New("synthetic gas quote unavailable") })
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "erc20-quote-unavailable", nil), 503, "faucet_unavailable")
	f.unconsumed(t, ch)
	f.count(t, 0)
	f.read.SetOwnerFundingQuote6562(func(context.Context) (*big.Int, error) { return big.NewInt(700), nil })
	// Existing financial API fails closed when the gas credit cannot cover
	// this quote. No challenge or reservation may be consumed on that path.
	admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "erc20-gas-insufficient", nil), 500, "claim_unavailable")
	f.unconsumed(t, ch)
	f.count(t, 0)
	unchanged, err := f.db.FundingSnapshot(ctx, owner, c.ID)
	if err != nil || unchanged.TokenAvailableWei != "8" || unchanged.GasAvailableWei != "600" {
		t.Fatalf("denial changed funding %+v %v", unchanged, err)
	}
	f.read.SetOwnerFundingQuote6562(func(context.Context) (*big.Int, error) { return big.NewInt(300), nil })
	rec := admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "funded-erc20-6567", nil)
	admissionWant6567(t, rec, 202, "")
	var claim faucet.ClaimResponse
	if err = json.Unmarshal(rec.Body.Bytes(), &claim); err != nil {
		t.Fatal(err)
	}
	reserved, err := f.db.FundingClaimReserved6562(ctx, claim.ID)
	if err != nil || !reserved {
		t.Fatalf("no funding reservation: %v %v", reserved, err)
	}
	snap, err := f.db.FundingSnapshot(ctx, owner, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snap.TokenAvailableWei != "4" || snap.GasAvailableWei != "300" {
		t.Fatalf("wrong remaining funding: %+v", snap)
	}
	if _, err := f.db.GetWalletChallenge(ctx, ch, f.address, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("claim proof not consumed: %v", err)
	}
	if f.captcha.calls.Load() != 0 {
		t.Fatal("funded signed API called CAPTCHA")
	}
}

func TestIter6567AdmissionIPRecipientAndFingerprintRateLimits(t *testing.T) {
	for _, kind := range []string{"ip", "address", "fingerprint"} {
		t.Run(kind, func(t *testing.T) {
			f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
			if kind == "address" {
				f.cfg.RateLimitAddrPerDay = 1
			} else {
				f.cfg.RateLimitIPPerHour = 1
			}
			f.rebuild()
			body, _ := f.proof(t)
			admissionWant6567(t, admissionSend6567(f.handler, "POST", "/api/v1/claim", body, "rate-first-"+kind, nil), 202, "")
			if kind != "address" {
				key, err := crypto.GenerateKey()
				if err != nil {
					t.Fatal(err)
				}
				f.key = key
				f.address = crypto.PubkeyToAddress(key.PublicKey)
			}
			body, ch := f.proof(t)
			remote := "192.0.2.67:1234"
			if kind == "ip" {
				body["fingerprint"] = "other-fingerprint"
			}
			if kind == "fingerprint" {
				remote = "192.0.2.68:1234"
			}
			admissionWant6567(t, admissionSendFrom6567(f.handler, "POST", "/api/v1/claim", body, "rate-denied-"+kind, nil, remote), 429, "rate_limited")
			f.unconsumed(t, ch)
			expected := 0
			if kind == "address" {
				expected = 1
			}
			f.count(t, expected)
		})
	}
}

func TestIter6567AdmissionDiagnosticsExcludeProofAndCaptchaSecrets(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, ch := f.proof(t)
	body["captcha_token"] = "PRIVATE_CAPTCHA_6567"
	var logs bytes.Buffer
	svc := faucet.NewPersistentReadService(f.cfg, proofStorageFault6567{f.db}, f.db, f.db)
	svc.SetCaptchaVerifier(f.captcha)
	handler := NewHandler(Dependencies{ReadService: svc, Logger: observability.NewLogger(&logs)})
	rec := admissionSend6567(handler, "POST", "/api/v1/claim?wallet_signature=PRIVATE_QUERY_6567", body, "logging-6567", http.Header{"X-Request-Id": {"admission-6567-safe-id"}})
	admissionWant6567(t, rec, 503, "faucet_unavailable")
	for _, secret := range []string{ch, body["wallet_signature"].(string), "PRIVATE_CAPTCHA_6567", "PRIVATE_QUERY_6567", "synthetic storage unavailable"} {
		if strings.Contains(logs.String(), secret) || strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("diagnostic exposed secret marker %q", secret)
		}
	}
	found := false
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry["admission_mode"] == "wallet_proof" && entry["request_id"] == "admission-6567-safe-id" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing correlated admission diagnostic: %s", logs.String())
	}
	f.unconsumed(t, ch)
	f.count(t, 0)
}
