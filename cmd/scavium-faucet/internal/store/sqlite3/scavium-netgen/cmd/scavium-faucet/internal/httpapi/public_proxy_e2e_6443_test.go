package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/captcha"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// This is an HTTP/TLS reverse-proxy integration rehearsal, not a real nginx,
// public CA, browser, wallet, or external CAPTCHA acceptance test. It exercises
// the same XFF append and loopback forwarding contract as the nginx template.
func TestPublicHTTPSProxyCaptchaClaimAndResume6443(t *testing.T) {
	var mu sync.Mutex
	var ips []string
	verifier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.ParseForm() != nil || r.FormValue("secret") != "fixture-secret" {
			t.Errorf("unexpected CAPTCHA request")
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		mu.Lock()
		ips = append(ips, r.FormValue("remoteip"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("response") != "solved" {
			_, _ = io.WriteString(w, `{"success":false}`)
			return
		}
		_, _ = io.WriteString(w, `{"success":true}`)
	}))
	defer verifier.Close()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "proxy-rehearsal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Config{FaucetMode: "active", CaptchaProvider: "turnstile", CaptchaSiteKey: "public-fixture-key", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitIPPerHour: 100, RateLimitAddrPerDay: 100, CooldownSeconds: 3600}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	svc.SetCaptchaVerifier(captcha.NewHTTPVerifier(verifier.URL, "fixture-secret"))
	backend := httptest.NewServer(NewHandler(Dependencies{ReadService: svc, TrustedProxy: "127.0.0.1"}))
	defer backend.Close()
	target, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	// Emulate nginx's $proxy_add_x_forwarded_for and $remote_addr; the incoming
	// "client" has a fixed external IP for reproducibility. A forged XFF prefix
	// MUST NOT override the last address appended by the trusted proxy.
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		forged := req.Header.Get("X-Forwarded-For")
		client := "198.51.100.87"
		if forged != "" {
			req.Header.Set("X-Forwarded-For", forged+", "+client)
		} else {
			req.Header.Set("X-Forwarded-For", client)
		}
		req.Header.Set("X-Real-IP", client)
		req.Host = "faucet.example"
	}
	// NewSingleHostReverseProxy would append the loopback of this test server
	// after the Director. Install the trusted proxy's exact forwarding behavior
	// as a RoundTripper so only the simulated nginx append reaches the backend.
	proxy.Transport = transport6443{base: http.DefaultTransport}
	public := httptest.NewTLSServer(proxy)
	defer public.Close()
	client := public.Client()
	get := func(path string) []byte {
		t.Helper()
		resp, e := client.Get(public.URL + path)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, resp.StatusCode, body)
		}
		return body
	}
	var conf struct {
		CaptchaProvider string `json:"captcha_provider"`
		CaptchaSiteKey  string `json:"captcha_site_key"`
	}
	if err := json.Unmarshal(get("/api/v1/config"), &conf); err != nil {
		t.Fatal(err)
	}
	if conf.CaptchaProvider != "turnstile" || conf.CaptchaSiteKey != "public-fixture-key" {
		t.Fatalf("web config through proxy: %+v", conf)
	}
	if body := get("/static/faucet.js"); !bytes.Contains(body, []byte("setupCaptcha")) {
		t.Fatalf("web asset not served through HTTPS proxy")
	}
	submit := func(key, token string) (int, []byte) {
		t.Helper()
		payload, _ := json.Marshal(map[string]string{"address": "0x1111111111111111111111111111111111111111", "token_id": "native", "captcha_token": token})
		req, _ := http.NewRequest(http.MethodPost, public.URL+"/api/v1/claim", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("X-Forwarded-For", "203.0.113.242") // attacker-controlled prefix
		res, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, body
	}
	if status, body := submit("failed-6443", "invalid"); status != http.StatusUnprocessableEntity || !bytes.Contains(body, []byte("captcha_failed")) {
		t.Fatalf("failed captcha accepted: %d %s", status, body)
	}
	status, created := submit("valid-6443", "solved")
	if status != http.StatusAccepted {
		t.Fatalf("claim through TLS proxy: %d %s", status, created)
	}
	var first struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created, &first); err != nil || first.ID == "" {
		t.Fatalf("missing claim id: %s (%v)", created, err)
	}
	if status, other := submit("valid-6443", "solved"); status != http.StatusAccepted || !bytes.Equal(bytes.TrimSpace(created), bytes.TrimSpace(other)) {
		t.Fatalf("idempotent resume not preserved: %d %s", status, other)
	}
	if body := get("/api/v1/claim/" + first.ID); !strings.Contains(string(body), first.ID) {
		t.Fatalf("claim status missing: %s", body)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ips) < 2 {
		t.Fatalf("captcha verifier not called in both acceptance/rejection paths: %v", ips)
	}
	for _, ip := range ips {
		if ip != "198.51.100.87" {
			t.Fatalf("spoofed XFF used as CAPTCHA proof IP: %q, all %v", ip, ips)
		}
	}
}

// Go reverse proxy adds an implicit appended XFF after Director; for this
// nginx-specific rehearsal replace it with the already appended peer address.
type transport6443 struct{ base http.RoundTripper }

func (t transport6443) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	raw := clone.Header.Get("X-Forwarded-For")
	// The final loopback entry is injected by ReverseProxy after Director.
	if strings.HasSuffix(raw, ", 127.0.0.1") {
		clone.Header.Set("X-Forwarded-For", strings.TrimSuffix(raw, ", 127.0.0.1"))
	}
	return t.base.RoundTrip(clone)
}
