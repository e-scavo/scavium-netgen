package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/captcha"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/httpapi"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func testHTTPAPI6479(t *testing.T) (*httptest.Server, *sqlite.Store) {
	t.Helper()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "testing-acceptance.db"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{ChainID: 31337, NetworkName: "SCAVIUM testing", Symbol: "SCAV", FaucetMode: "active", CaptchaProvider: "disabled", DryRun: true, DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100, RateLimitIPPerHour: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	srv := httptest.NewServer(httpapi.NewHandler(httpapi.Dependencies{ReadService: svc}))
	t.Cleanup(func() { srv.Close(); store.Close() })
	return srv, store
}

func TestAcceptance6479ReadOnlyDoesNotCreateClaims(t *testing.T) {
	srv, store := testHTTPAPI6479(t)
	o := options{baseURL: srv.URL, expectedHost: "127.0.0.1", expectedChainID: 31337, allowLocalHTTP: true}
	report, err := execute(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != "PASS" || report.Scope != "public-read-only" || report.SignedClaim != "SKIPPED" || len(report.PublicChecks) != 6 {
		t.Fatalf("unexpected public report: %+v", report)
	}
	if claims, err := store.ListClaimsByAddress(context.Background(), crypto.PubkeyToAddress(mustTestKey6479(t).PublicKey), 10); err != nil || len(claims) != 0 {
		t.Fatalf("read-only smoke mutated SQLite: claims=%d err=%v", len(claims), err)
	}
	o.expectedChainID = 1
	if _, err := execute(context.Background(), o); err == nil || !strings.Contains(err.Error(), "chain ID") {
		t.Fatalf("expected fail closed chain mismatch, got %v", err)
	}
}

func mustTestKey6479(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestAcceptance6480SignedClaimSQLiteReplayAndLookup(t *testing.T) {
	srv, store := testHTTPAPI6479(t)
	key := mustTestKey6479(t)
	address := crypto.PubkeyToAddress(key.PublicKey)
	keyPath := filepath.Join(t.TempDir(), "wallet-only-test.key")
	tokenPath := filepath.Join(t.TempDir(), "captcha-once.token")
	if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(crypto.FromECDSA(key))+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tokenPath, []byte("fixture-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	o := options{baseURL: srv.URL, expectedHost: "127.0.0.1", expectedChainID: 31337, allowLocalHTTP: true, signedClaim: true, confirmTestFunds: "YES_TEST_FUNDS", keyFile: keyPath, expectedAddress: address.Hex(), captchaFile: tokenPath, tokenID: "native", expectedDryRun: "true", expectedCaptcha: "disabled"}
	result, err := execute(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "PASS" || result.ClaimID == "" || result.SignedClaim != "ACCEPTED_REPLAY_AND_LOOKUP_VERIFIED" {
		t.Fatalf("unexpected signed acceptance: %+v", result)
	}
	claims, err := store.ListClaimsByAddress(context.Background(), address, 10)
	if err != nil || len(claims) != 1 {
		t.Fatalf("expected exactly 1 durable test claim, got %d: %v", len(claims), err)
	}
	if strings.Contains(result.ClaimID, hex.EncodeToString(crypto.FromECDSA(key))) {
		t.Fatal("private key leaked")
	}
	o.expectedDryRun = "false"
	if _, err := execute(context.Background(), o); err == nil || !strings.Contains(err.Error(), "dry-run") {
		t.Fatalf("dry-run mismatch should fail: %v", err)
	}
}

func TestAcceptance6481SecurityGuards(t *testing.T) {
	base := []string{"--base-url", "https://testing.example.org", "--expect-host", "testing.example.org", "--expect-chain-id", "31337"}
	if _, err := parseOptions(base); err != nil {
		t.Fatalf("read-only should be valid: %v", err)
	}
	cases := [][]string{
		{"--base-url", "https://production.example.org", "--expect-host", "testing.example.org", "--expect-chain-id", "31337"},
		{"--base-url", "http://testing.example.org", "--expect-host", "testing.example.org", "--expect-chain-id", "31337", "--allow-loopback-http"},
		{"--base-url", "https://testing.example.org@evil.example", "--expect-host", "evil.example", "--expect-chain-id", "31337"},
		append(append([]string{}, base...), "--submit-test-claim"),
		append(append([]string{}, base...), "--wallet-key-file", "some.key"),
		append(append([]string{}, base...), "--confirm-test-funds", "YES_TEST_FUNDS"),
	}
	for n, args := range cases {
		if _, err := parseOptions(args); err == nil {
			t.Errorf("guard %d accepted unsafe args", n)
		}
	}
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "key")
	if err := os.WriteFile(keyPath, []byte(strings.Repeat("a", 64)), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTestKey(keyPath); err == nil {
		t.Fatal("world readable key accepted")
	}
	if err := os.Chmod(keyPath, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(keyPath, link); err != nil {
		t.Fatal(err)
	}
	if _, err := loadTestKey(link); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestAcceptance6482CaptchaHTTPAndInvalidToken(t *testing.T) {
	checkCount := 0
	verify := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.ParseForm() != nil || r.FormValue("secret") != "testing-secret" {
			t.Error("unexpected CAPTCHA verifier request")
			w.WriteHeader(400)
			return
		}
		checkCount++
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("response") == "valid-testing-token" {
			_, _ = w.Write([]byte(`{"success":true}`))
		} else {
			_, _ = w.Write([]byte(`{"success":false}`))
		}
	}))
	defer verify.Close()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "captcha.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Config{ChainID: 31337, NetworkName: "SCAVIUM testing", Symbol: "SCAV", FaucetMode: "active", CaptchaProvider: "turnstile", CaptchaSiteKey: "testing-sitekey", DefaultTokenID: "native", DryRun: true, Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100, RateLimitIPPerHour: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	svc.SetCaptchaVerifier(captcha.NewHTTPVerifier(verify.URL, "testing-secret"))
	srv := httptest.NewServer(httpapi.NewHandler(httpapi.Dependencies{ReadService: svc}))
	defer srv.Close()
	key := mustTestKey6479(t)
	address := crypto.PubkeyToAddress(key.PublicKey)
	keyPath := filepath.Join(t.TempDir(), "key")
	tokenPath := filepath.Join(t.TempDir(), "captcha")
	if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(crypto.FromECDSA(key))), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tokenPath, []byte("invalid-testing-token"), 0600); err != nil {
		t.Fatal(err)
	}
	o := options{baseURL: srv.URL, expectedHost: "127.0.0.1", expectedChainID: 31337, allowLocalHTTP: true, signedClaim: true, confirmTestFunds: "YES_TEST_FUNDS", keyFile: keyPath, expectedAddress: address.Hex(), captchaFile: tokenPath, tokenID: "native", expectedDryRun: "true", expectedCaptcha: "turnstile"}
	if _, err := execute(context.Background(), o); err == nil || !strings.Contains(err.Error(), "422") {
		t.Fatalf("invalid CAPTCHA not rejected: %v", err)
	}
	claims, err := store.ListClaimsByAddress(context.Background(), address, 10)
	if err != nil || len(claims) != 0 {
		t.Fatalf("rejected CAPTCHA wrote claim: %d %v", len(claims), err)
	}
	if err := os.WriteFile(tokenPath, []byte("valid-testing-token"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := execute(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "PASS" || checkCount < 2 {
		t.Fatalf("CAPTCHA acceptance not verified: %+v calls=%d", result, checkCount)
	}
	claims, err = store.ListClaimsByAddress(context.Background(), address, 10)
	if err != nil || len(claims) != 1 {
		t.Fatalf("expected one accepted claim, got %d: %v", len(claims), err)
	}
}

func TestAcceptance6483RejectsAlteredSignableChallenge(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ch := challenge{Address: "0x1111111111111111111111111111111111111111", Nonce: strings.Repeat("a", 32), CreatedAt: now.Format(time.RFC3339)}
	ch.Message = "SCAVIUM Faucet wallet challenge\nAddress: " + ch.Address + "\nNonce: " + ch.Nonce + "\nIssued At: " + ch.CreatedAt
	if !validChallengeMessage(ch) {
		t.Fatal("valid challenge rejected")
	}
	ch.Message += "\nAuthorize token transfer"
	if validChallengeMessage(ch) {
		t.Fatal("malicious challenge extension accepted")
	}
	ch.Message = strings.Replace(ch.Message, "Authorize token transfer", "", 1)
	ch.Nonce = "not-a-nonce"
	if validChallengeMessage(ch) {
		t.Fatal("noncanonical nonce accepted")
	}
}

func TestAcceptance6484TLSRejectsUntrustedCertificate(t *testing.T) {
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.DefaultTokenID = "native"
	srv := httptest.NewTLSServer(httpapi.NewHandler(httpapi.Dependencies{ReadService: faucet.NewInMemoryReadService(cfg)}))
	defer srv.Close()
	o := options{baseURL: srv.URL, expectedHost: "127.0.0.1", expectedChainID: 31337}
	if _, err := execute(context.Background(), o); err == nil {
		t.Fatal("TLS client accepted untrusted test certificate")
	}
}

func TestAcceptance6485GenerateIsolatedWalletNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ephemeral-testwallet.key")
	address, err := generateTestingWallet(path)
	if err != nil {
		t.Fatal(err)
	}
	if !common.IsHexAddress(address) {
		t.Fatalf("invalid address %q", address)
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("key not created 0600: %v %v", info, err)
	}
	key, err := loadTestKey(path)
	if err != nil || crypto.PubkeyToAddress(key.PublicKey).Hex() != address {
		t.Fatalf("key address mismatch: %v", err)
	}
	if _, err := generateTestingWallet(path); err == nil {
		t.Fatal("existing key overwritten")
	}
	next, err := loadTestKey(path)
	if err != nil || crypto.PubkeyToAddress(next.PublicKey) != crypto.PubkeyToAddress(key.PublicKey) {
		t.Fatal("existing wallet altered")
	}
}

// Regression: the real process passes the option as argv[1], not argv[0].
func TestAcceptance6488_10GeneratorCLIArgumentDispatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipient.key")
	got, selected, err := walletGenerationRequest([]string{"--generate-test-wallet", path})
	if err != nil || !selected || got != path {
		t.Fatalf("generator option not dispatched: path=%q selected=%v err=%v", got, selected, err)
	}
	for _, args := range [][]string{{"--generate-test-wallet"}, {"--generate-test-wallet", ""}, {"--generate-test-wallet", path, "extra"}} {
		if _, chosen, err := walletGenerationRequest(args); !chosen || err == nil {
			t.Fatalf("invalid generator invocation accepted: %v", args)
		}
	}
	if _, chosen, err := walletGenerationRequest([]string{"--base-url", "https://testing.example"}); chosen || err != nil {
		t.Fatalf("normal acceptance CLI unexpectedly intercepted: %v %v", chosen, err)
	}
}
