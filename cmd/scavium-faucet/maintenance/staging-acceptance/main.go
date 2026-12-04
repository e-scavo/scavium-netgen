// staging-acceptance is an opt-in PX5.1/PX5.2 operator acceptance client.
// It never sends Ethereum transactions or reads the sender's private key.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const maxResponse = 1 << 20

type options struct {
	baseURL          string
	expectedHost     string
	expectedChainID  int64
	allowLocalHTTP   bool
	signedClaim      bool
	confirmTestFunds string
	keyFile          string
	expectedAddress  string
	captchaFile      string
	expectedCaptcha  string
	tokenID          string
	expectedDryRun   string
}

type publicConfig struct {
	ChainID            int64  `json:"chain_id"`
	DryRun             bool   `json:"dry_run"`
	CaptchaProvider    string `json:"captcha_provider"`
	WalletPublicRPCURL string `json:"wallet_public_rpc_url"`
}

type challenge struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Message   string `json:"message"`
	ExpiresAt string `json:"expires_at"`
	Nonce     string `json:"nonce"`
	CreatedAt string `json:"created_at"`
}

type claimResult struct {
	ID string `json:"id"`
}

type acceptance struct {
	Status          string   `json:"status"`
	Scope           string   `json:"scope"`
	PublicChecks    []string `json:"public_checks"`
	ChainID         int64    `json:"chain_id"`
	CaptchaProvider string   `json:"captcha_provider"`
	SignedClaim     string   `json:"signed_claim"`
	ClaimID         string   `json:"claim_id,omitempty"`
}

func parseOptions(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("staging-acceptance", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.baseURL, "base-url", "", "public HTTPS faucet URL")
	fs.StringVar(&o.expectedHost, "expect-host", "", "exact testing hostname")
	fs.Int64Var(&o.expectedChainID, "expect-chain-id", 0, "expected EVM chain ID")
	fs.BoolVar(&o.allowLocalHTTP, "allow-loopback-http", false, "only for local integration tests")
	fs.BoolVar(&o.signedClaim, "submit-test-claim", false, "explicitly create ONE testing claim")
	fs.StringVar(&o.confirmTestFunds, "confirm-test-funds", "", "must equal YES_TEST_FUNDS to submit")
	fs.StringVar(&o.keyFile, "wallet-key-file", "", "local 0600 test-wallet key file (never upload)")
	fs.StringVar(&o.expectedAddress, "expect-wallet-address", "", "exact derived test-wallet address")
	fs.StringVar(&o.captchaFile, "captcha-token-file", "", "local 0600 single-use CAPTCHA token")
	fs.StringVar(&o.expectedCaptcha, "expect-captcha-provider", "", "required captcha provider for a live test")
	fs.StringVar(&o.tokenID, "token-id", "", "testing token from /api/v1/tokens")
	fs.StringVar(&o.expectedDryRun, "expect-dry-run", "", "true or false; required for a live claim")
	if err := fs.Parse(args); err != nil {
		return o, fmt.Errorf("invalid command options")
	}
	if fs.NArg() != 0 {
		return o, errors.New("unexpected arguments")
	}
	if _, err := validateTarget(o); err != nil {
		return o, err
	}
	if !o.signedClaim {
		if o.keyFile != "" || o.captchaFile != "" || o.confirmTestFunds != "" || o.expectedAddress != "" || o.tokenID != "" || o.expectedDryRun != "" || o.expectedCaptcha != "" {
			return o, errors.New("claim-only arguments require --submit-test-claim")
		}
		return o, nil
	}
	if o.confirmTestFunds != "YES_TEST_FUNDS" {
		return o, errors.New("explicit --confirm-test-funds YES_TEST_FUNDS is required")
	}
	if o.keyFile == "" || o.captchaFile == "" || o.tokenID == "" || o.expectedDryRun == "" || o.expectedAddress == "" || o.expectedCaptcha == "" {
		return o, errors.New("live claim requires key file, captcha file, token ID, expected wallet address and expected dry-run state")
	}
	if o.expectedCaptcha != "disabled" && o.expectedCaptcha != "dev" && o.expectedCaptcha != "turnstile" && o.expectedCaptcha != "hcaptcha" && o.expectedCaptcha != "recaptcha" {
		return o, errors.New("unknown expected CAPTCHA provider")
	}
	if o.expectedDryRun != "true" && o.expectedDryRun != "false" {
		return o, errors.New("expect-dry-run must be true or false")
	}
	if !common.IsHexAddress(o.expectedAddress) || common.HexToAddress(o.expectedAddress) == (common.Address{}) {
		return o, errors.New("invalid expected wallet address")
	}
	if strings.TrimSpace(o.tokenID) != o.tokenID || len(o.tokenID) > 64 || strings.ContainsAny(o.tokenID, "\n\r\t /\\") {
		return o, errors.New("invalid token ID")
	}
	return o, nil
}

func validateTarget(o options) (*url.URL, error) {
	u, err := url.Parse(o.baseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.Opaque != "" || u.RawPath != "" {
		return nil, errors.New("base URL must be an absolute HTTPS origin without credentials, path or query")
	}
	host := u.Hostname()
	if host == "" || host != o.expectedHost || strings.ContainsAny(o.expectedHost, "/\r\n@") {
		return nil, errors.New("testing hostname must exactly match --expect-host")
	}
	if o.expectedChainID <= 0 {
		return nil, errors.New("expected chain ID must be positive")
	}
	if u.Scheme == "https" {
		return u, nil
	}
	ip := net.ParseIP(host)
	if u.Scheme == "http" && o.allowLocalHTTP && ((ip != nil && ip.IsLoopback()) || host == "localhost") {
		return u, nil
	}
	return nil, errors.New("HTTPS is required; HTTP is allowed only on loopback with explicit opt-in")
}

func readProtected(path string, limit int64) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", errors.New("credential file is unavailable")
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() < 1 || info.Size() > limit {
		return "", errors.New("credential file must be a regular, non-symlink file with mode 0600 and bounded size")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("credential file is unreadable")
	}
	value := strings.TrimSpace(string(content))
	if value == "" {
		return "", errors.New("credential file is empty")
	}
	return value, nil
}

func loadTestKey(path string) (*ecdsa.PrivateKey, error) {
	value, err := readProtected(path, 128)
	if err != nil {
		return nil, err
	}
	value = strings.TrimPrefix(value, "0x")
	if len(value) != 64 {
		return nil, errors.New("invalid test wallet key format")
	}
	key, err := crypto.HexToECDSA(value)
	if err != nil {
		return nil, errors.New("invalid test wallet key")
	}
	return key, nil
}

var challengeNonce6480 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Verify the exact known personal_sign payload before handing any message to
// the test key. A remote server cannot turn this client into an arbitrary
// personal-sign oracle even if its JSON response is malformed or compromised.
func validChallengeMessage(ch challenge) bool {
	if !challengeNonce6480.MatchString(ch.Nonce) {
		return false
	}
	created, err := time.Parse(time.RFC3339, ch.CreatedAt)
	if err != nil || created.After(time.Now().Add(30*time.Second)) || created.Before(time.Now().Add(-6*time.Minute)) {
		return false
	}
	expected := "SCAVIUM Faucet wallet challenge\nAddress: " + ch.Address + "\nNonce: " + ch.Nonce + "\nIssued At: " + ch.CreatedAt
	return ch.Message == expected
}

type client struct {
	base string
	http *http.Client
}

func newClient(base string) client {
	return client{base: base, http: &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c client) request(ctx context.Context, method, path string, input any, output any, headers map[string]string, expectedStatus int) error {
	var content io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return errors.New("request encoding failed")
		}
		content = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, content)
	if err != nil {
		return errors.New("HTTP request cannot be prepared")
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return errors.New("HTTP request failed (check network, TLS or timeout)")
	}
	defer res.Body.Close()
	if res.StatusCode != expectedStatus {
		return fmt.Errorf("unexpected HTTP status %d (expected %d)", res.StatusCode, expectedStatus)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil || len(data) > maxResponse {
		return errors.New("response is unavailable or too large")
	}
	if output != nil && json.Unmarshal(data, output) != nil {
		return errors.New("invalid JSON response")
	}
	return nil
}

func execute(ctx context.Context, o options) (acceptance, error) {
	report := acceptance{Status: "FAIL", Scope: "public-read-only", SignedClaim: "SKIPPED"}
	u, err := validateTarget(o)
	if err != nil {
		return report, err
	}
	c := newClient(strings.TrimRight(u.String(), "/"))
	for _, path := range []string{"/health", "/ready", "/api/v1/status"} {
		var body map[string]any
		if err := c.request(ctx, "GET", path, nil, &body, nil, http.StatusOK); err != nil {
			return report, fmt.Errorf("%s: %w", path, err)
		}
		report.PublicChecks = append(report.PublicChecks, path)
	}
	var cfg publicConfig
	if err := c.request(ctx, "GET", "/api/v1/config", nil, &cfg, nil, http.StatusOK); err != nil {
		return report, fmt.Errorf("/api/v1/config: %w", err)
	}
	if cfg.ChainID != o.expectedChainID {
		return report, errors.New("faucet chain ID differs from the operator's expected network")
	}
	report.ChainID = cfg.ChainID
	report.CaptchaProvider = cfg.CaptchaProvider
	report.PublicChecks = append(report.PublicChecks, "/api/v1/config")
	var tokens struct {
		Tokens []struct {
			ID string `json:"id"`
		} `json:"tokens"`
	}
	if err := c.request(ctx, "GET", "/api/v1/tokens", nil, &tokens, nil, http.StatusOK); err != nil {
		return report, fmt.Errorf("/api/v1/tokens: %w", err)
	}
	if len(tokens.Tokens) == 0 {
		return report, errors.New("public token list is empty")
	}
	report.PublicChecks = append(report.PublicChecks, "/api/v1/tokens")
	// The public app is part of PX5.2; its asset must be routable by TLS proxy.
	if err := c.request(ctx, "GET", "/static/faucet.js", nil, nil, nil, http.StatusOK); err != nil {
		return report, fmt.Errorf("/static/faucet.js: %w", err)
	}
	report.PublicChecks = append(report.PublicChecks, "/static/faucet.js")
	if !o.signedClaim {
		report.Status = "PASS"
		return report, nil
	}
	report.Scope = "single-opt-in-signed-claim"
	expectedDry := o.expectedDryRun == "true"
	if cfg.CaptchaProvider != o.expectedCaptcha {
		return report, errors.New("CAPTCHA provider differs from operator expectation")
	}
	if u.Scheme == "https" && (cfg.CaptchaProvider == "disabled" || cfg.CaptchaProvider == "dev") {
		return report, errors.New("public HTTPS test claims require an enabled CAPTCHA provider")
	}
	tokenFound := false
	for _, token := range tokens.Tokens {
		if token.ID == o.tokenID {
			tokenFound = true
			break
		}
	}
	if !tokenFound {
		return report, errors.New("testing token is not offered by the deployed faucet")
	}
	if cfg.DryRun != expectedDry {
		return report, errors.New("faucet dry-run state differs from operator expectation")
	}
	key, err := loadTestKey(o.keyFile)
	if err != nil {
		return report, err
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	if address != common.HexToAddress(o.expectedAddress) {
		return report, errors.New("test key does not match expected wallet address")
	}
	captchaToken, err := readProtected(o.captchaFile, 2048)
	if err != nil {
		return report, err
	}
	// Proof-only: sign the returned personal_sign message; no eth_sendRawTransaction.
	var ch challenge
	if err := c.request(ctx, "POST", "/api/v1/wallet/challenge", map[string]string{"address": address.Hex()}, &ch, nil, http.StatusCreated); err != nil {
		return report, fmt.Errorf("challenge: %w", err)
	}
	deadline, err := time.Parse(time.RFC3339, ch.ExpiresAt)
	if err != nil || !deadline.After(time.Now()) || deadline.After(time.Now().Add(6*time.Minute)) || ch.ID == "" || ch.Address != address.Hex() || !validChallengeMessage(ch) {
		return report, errors.New("wallet challenge does not match expected address, text or TTL")
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		return report, errors.New("test wallet signing failed")
	}
	key = nil // prevent accidental reuse; only the test-message signature is sent.
	nonce := make([]byte, 16)
	if _, err = rand.Read(nonce); err != nil {
		return report, errors.New("request-key generation failed")
	}
	idempotency := "staging-" + hex.EncodeToString(nonce)
	claimBody := map[string]string{"address": address.Hex(), "token_id": o.tokenID, "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + hex.EncodeToString(signature), "captcha_token": captchaToken}
	headers := map[string]string{"Idempotency-Key": idempotency}
	var first claimResult
	if err := c.request(ctx, "POST", "/api/v1/claim", claimBody, &first, headers, http.StatusAccepted); err != nil {
		return report, fmt.Errorf("claim: %w", err)
	}
	if first.ID == "" || strings.ContainsAny(first.ID, "/?#") {
		return report, errors.New("claim response has invalid ID")
	}
	// Surface the durable ID even if a later read/replay fails. The operator
	// can investigate rather than submitting a fresh claim blindly.
	report.ClaimID = first.ID
	var duplicate claimResult
	if err := c.request(ctx, "POST", "/api/v1/claim", claimBody, &duplicate, headers, http.StatusAccepted); err != nil {
		return report, fmt.Errorf("idempotent replay: %w", err)
	}
	if duplicate.ID != first.ID {
		return report, errors.New("idempotency returned a different claim")
	}
	var observed claimResult
	if err := c.request(ctx, "GET", "/api/v1/claim/"+url.PathEscape(first.ID), nil, &observed, nil, http.StatusOK); err != nil {
		return report, fmt.Errorf("claim lookup: %w", err)
	}
	if observed.ID != first.ID {
		return report, errors.New("claim lookup returned different claim")
	}
	report.SignedClaim = "ACCEPTED_REPLAY_AND_LOOKUP_VERIFIED"
	report.ClaimID = first.ID
	report.Status = "PASS"
	return report, nil
}

// Create an isolated faucet recipient without ever printing its private key.
// This helper cannot generate a sender or transfer authority key.
func generateTestingWallet(path string) (string, error) {
	if path == "" {
		return "", errors.New("test wallet output path required")
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		return "", errors.New("unable to generate test wallet")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", errors.New("test wallet file already exists or cannot be created")
	}
	material := hex.EncodeToString(crypto.FromECDSA(key)) + "\n"
	if _, err = file.WriteString(material); err != nil {
		file.Close()
		os.Remove(path)
		return "", errors.New("unable to save test wallet")
	}
	if err = file.Close(); err != nil {
		os.Remove(path)
		return "", errors.New("unable to close test wallet")
	}
	return crypto.PubkeyToAddress(key.PublicKey).Hex(), nil
}

// Handle the optional wallet-generation subcommand before regular flag parsing.
// os.Args[0] is the executable path; the subcommand is in os.Args[1].
func walletGenerationRequest(args []string) (string, bool, error) {
	if len(args) == 0 || args[0] != "--generate-test-wallet" {
		return "", false, nil
	}
	if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
		return "", true, errors.New("usage: --generate-test-wallet /secure/new-wallet.key")
	}
	return args[1], true, nil
}

func main() {
	if path, selected, usageErr := walletGenerationRequest(os.Args[1:]); selected {
		if usageErr != nil {
			fmt.Fprintln(os.Stderr, "FAIL:", usageErr)
			os.Exit(2)
		}
		address, err := generateTestingWallet(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "FAIL:", err)
			os.Exit(1)
		}
		fmt.Println("TEST_WALLET_ADDRESS=" + address)
		fmt.Println("Private key saved locally with mode 0600; never upload or paste it into chat")
		return
	}
	o, err := parseOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		fmt.Fprintln(os.Stderr, "Usage: staging-acceptance --base-url https://testing.example --expect-host testing.example --expect-chain-id N [--submit-test-claim ...]")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	report, err := execute(ctx, o)
	if err != nil {
		report.Status = "FAIL"
		fmt.Fprintln(os.Stderr, "FAIL:", err)
	}
	// No credentials, challenges, captcha tokens or private keys in output.
	encoded, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(encoded))
	if err != nil {
		os.Exit(1)
	}
}
