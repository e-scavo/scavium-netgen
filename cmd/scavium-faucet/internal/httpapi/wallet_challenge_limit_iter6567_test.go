package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func challengeRequest6567(h http.Handler, path, peer, forwarded string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7"}`))
	r.RemoteAddr = peer
	r.Header.Set("Content-Type", "application/json")
	if forwarded != "" {
		r.Header.Set("X-Forwarded-For", forwarded)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestIter6567ChallengeLimitsSharedAliasesAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	lim := newWalletChallengeLimiter6567()
	lim.now = func() time.Time { return now }
	lim.perIPLimit, lim.globalLimit = 2, 3
	calls := 0
	next := limitWalletChallenges6567(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusCreated)
	}, lim, "")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/wallet/challenge", next)
	mux.HandleFunc("/api/v1/faucet/wallet/challenge", next)
	for _, path := range []string{"/api/v1/wallet/challenge", "/api/v1/faucet/wallet/challenge"} {
		if w := challengeRequest6567(mux, path, "192.0.2.1:1234", ""); w.Code != http.StatusCreated {
			t.Fatalf("initial: %d %s", w.Code, w.Body.String())
		}
	}
	limited := challengeRequest6567(mux, "/api/v1/wallet/challenge", "192.0.2.1:9999", "203.0.113.5")
	if limited.Code != http.StatusTooManyRequests || limited.Header().Get("Retry-After") != "60" ||
		!strings.Contains(limited.Body.String(), `"code":"wallet_challenge_rate_limited"`) {
		t.Fatalf("IP limit: %d %s %s", limited.Code, limited.Header(), limited.Body.String())
	}
	if w := challengeRequest6567(mux, "/api/v1/wallet/challenge", "192.0.2.2:1", ""); w.Code != http.StatusCreated {
		t.Fatalf("second IP: %d", w.Code)
	}
	if w := challengeRequest6567(mux, "/api/v1/faucet/wallet/challenge", "192.0.2.3:1", ""); w.Code != http.StatusTooManyRequests {
		t.Fatalf("global limit: %d", w.Code)
	}
	now = now.Add(30*time.Second + time.Millisecond)
	if w := challengeRequest6567(mux, "/api/v1/wallet/challenge", "192.0.2.3:1", ""); w.Header().Get("Retry-After") != "30" {
		t.Fatalf("retry delay rounded up: %s", w.Header())
	}
	now = now.Add(30 * time.Second)
	if w := challengeRequest6567(mux, "/api/v1/faucet/wallet/challenge", "192.0.2.1:1", ""); w.Code != http.StatusCreated {
		t.Fatalf("expired window: %d", w.Code)
	}
	if calls != 4 || lim.global.count != 1 || len(lim.ips) != 1 {
		t.Fatalf("denials allocated challenges or expiry failed: calls=%d global=%d keys=%d", calls, lim.global.count, len(lim.ips))
	}
}

func TestIter6567ChallengeLimitActualRouterAliases(t *testing.T) {
	h := NewHandler(Dependencies{ReadService: testReadService()})
	for i := 0; i < walletChallengeIPLimit6567; i++ {
		path := "/api/v1/wallet/challenge"
		if i%2 == 0 {
			path = "/api/v1/faucet/wallet/challenge"
		}
		if w := challengeRequest6567(h, path, "192.0.2.99:1234", ""); w.Code != http.StatusCreated {
			t.Fatalf("challenge %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	if w := challengeRequest6567(h, "/api/v1/faucet/wallet/challenge", "192.0.2.99:5678", ""); w.Code != http.StatusTooManyRequests {
		t.Fatalf("router aliases must share one limiter: %d %s", w.Code, w.Body.String())
	}
}

func TestIter6567ChallengeLimitConcurrent(t *testing.T) {
	for _, global := range []bool{false, true} {
		t.Run(fmt.Sprintf("global_%t", global), func(t *testing.T) {
			lim := newWalletChallengeLimiter6567()
			lim.perIPLimit = 7
			if global {
				lim.globalLimit = 7
			}
			var calls atomic.Int32
			h := limitWalletChallenges6567(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(http.StatusCreated)
			}, lim, "")
			var wg sync.WaitGroup
			codes := make(chan int, 64)
			for i := 0; i < 64; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					peer := "192.0.2.1:123"
					if global {
						peer = fmt.Sprintf("192.0.2.%d:123", i+1)
					}
					codes <- challengeRequest6567(h, "/", peer, "").Code
				}(i)
			}
			wg.Wait()
			close(codes)
			successes := 0
			for status := range codes {
				switch status {
				case http.StatusCreated:
					successes++
				case http.StatusTooManyRequests:
				default:
					t.Fatalf("unexpected status %d", status)
				}
			}
			if successes != 7 || calls.Load() != 7 || lim.global.count != 7 {
				t.Fatalf("oversubscription: successes=%d calls=%d global=%d", successes, calls.Load(), lim.global.count)
			}
		})
	}
}

func TestIter6567ChallengeLimitTrustedProxyAndCanonicalIP(t *testing.T) {
	cases := []struct {
		name, trusted, peer1, peer2, xff1, xff2 string
		wantSecond                              int
	}{
		{"spoofed_untrusted", "127.0.0.1", "192.0.2.1:1", "192.0.2.1:2", "198.51.100.1", "198.51.100.2", http.StatusTooManyRequests},
		{"trusted_observed_client", "127.0.0.1", "127.0.0.1:1", "127.0.0.1:2", "198.51.100.1", "198.51.100.2", http.StatusCreated},
		{"forged_leftmost", "127.0.0.1", "127.0.0.1:1", "127.0.0.1:2", "198.51.100.8, 198.51.100.1", "198.51.100.9, 198.51.100.1", http.StatusTooManyRequests},
		{"ipv6", "", "[2001:db8::1]:1", "[2001:0db8:0:0:0:0:0:1]:2", "", "", http.StatusTooManyRequests},
		{"mapped_ipv4", "", "192.0.2.1:1", "[::ffff:192.0.2.1]:2", "", "", http.StatusTooManyRequests},
		{"invalid_peer_collapses", "", "invalid-peer-one", "invalid-peer-two", "198.51.100.1", "198.51.100.2", http.StatusTooManyRequests},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lim := newWalletChallengeLimiter6567()
			lim.perIPLimit = 1
			h := limitWalletChallenges6567(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) }, lim, tc.trusted)
			if w := challengeRequest6567(h, "/", tc.peer1, tc.xff1); w.Code != http.StatusCreated {
				t.Fatalf("first: %d", w.Code)
			}
			if w := challengeRequest6567(h, "/", tc.peer2, tc.xff2); w.Code != tc.wantSecond {
				t.Fatalf("second: %d, want %d", w.Code, tc.wantSecond)
			}
		})
	}
}

func TestIter6567ChallengeLimitCapacityAndClockRollback(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	start := now
	lim := newWalletChallengeLimiter6567()
	lim.now = func() time.Time { return now }
	lim.maxIPs, lim.perIPLimit = 2, 1
	if retry := lim.allow("one"); retry != 0 {
		t.Fatal(retry)
	}
	now = now.Add(10 * time.Second)
	if retry := lim.allow("two"); retry != 0 {
		t.Fatal(retry)
	}
	now = now.Add(10 * time.Second)
	if retry := lim.allow("three"); retry != 40 || len(lim.ips) != 2 || lim.global.count != 2 {
		t.Fatalf("capacity must deny without eviction or quota charge: retry=%d keys=%d global=%d", retry, len(lim.ips), lim.global.count)
	}
	now = start.Add(-time.Minute)
	if lim.allow("one") == 0 || lim.allow("three") == 0 || len(lim.ips) != 2 {
		t.Fatal("clock rollback must not refill or evict active quotas")
	}
	now = start.Add(time.Minute)
	if retry := lim.allow("three"); retry != 0 || len(lim.ips) != 2 {
		t.Fatalf("expired entry must release capacity: retry=%d keys=%d", retry, len(lim.ips))
	}
	if _, ok := lim.ips["two"]; !ok || lim.allow("two") == 0 {
		t.Fatal("unexpired entry must retain quota across global reset")
	}
}

func TestIter6567ChallengeLimitCanceledAndOtherMethods(t *testing.T) {
	lim := newWalletChallengeLimiter6567()
	calls := 0
	h := limitWalletChallenges6567(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	}, lim, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	h(w, r)
	if w.Code != http.StatusServiceUnavailable || calls != 0 || len(lim.ips) != 0 || lim.global.count != 0 {
		t.Fatalf("canceled request allocated work: %d calls=%d keys=%d", w.Code, calls, len(lim.ips))
	}
	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		w = httptest.NewRecorder()
		h(w, httptest.NewRequest(method, "/", nil))
		if w.Code != http.StatusNoContent {
			t.Fatalf("method %s not delegated: %d", method, w.Code)
		}
	}
	if calls != 2 || len(lim.ips) != 0 || lim.global.count != 0 {
		t.Fatal("non-POST requests consumed issuance quota")
	}
}
