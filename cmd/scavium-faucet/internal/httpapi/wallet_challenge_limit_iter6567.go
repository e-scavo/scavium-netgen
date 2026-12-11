package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

const (
	walletChallengeWindow6567      = time.Minute
	walletChallengeIPLimit6567     = 60
	walletChallengeGlobalLimit6567 = 600
	walletChallengeMaxIPs6567      = 4096
)

type walletChallengeWindowCount6567 struct {
	start time.Time
	count int
}

// walletChallengeLimiter6567 bounds unauthenticated challenge issuance in one
// HTTP server process. Both URL aliases must share this instance. This is a
// resource guard, not application attestation or the financial claim limiter.
// A restart resets these counters; the existing proxy and claim controls remain
// independent. Address quotas are deliberately absent: an unauthenticated caller
// must not be able to exhaust another owner's quota merely by naming its address.
type walletChallengeLimiter6567 struct {
	mu          sync.Mutex
	now         func() time.Time
	window      time.Duration
	perIPLimit  int
	globalLimit int
	maxIPs      int
	global      walletChallengeWindowCount6567
	ips         map[string]walletChallengeWindowCount6567
}

func newWalletChallengeLimiter6567() *walletChallengeLimiter6567 {
	return &walletChallengeLimiter6567{
		now: time.Now, window: walletChallengeWindow6567,
		perIPLimit: walletChallengeIPLimit6567, globalLimit: walletChallengeGlobalLimit6567,
		maxIPs: walletChallengeMaxIPs6567,
		ips:    make(map[string]walletChallengeWindowCount6567),
	}
}

func challengeRetryAfter6567(until, now time.Time) int {
	remaining := until.Sub(now)
	if remaining <= 0 {
		return 1
	}
	return int((remaining + time.Second - 1) / time.Second)
}

// allow returns zero on admission, otherwise a positive retry delay. Counters
// and capacity are checked together under a mutex; a denial does not consume
// the global budget or evict another active IP. Expired entries alone are pruned.
func (l *walletChallengeLimiter6567) allow(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if l.global.start.IsZero() || !now.Before(l.global.start.Add(l.window)) {
		l.global = walletChallengeWindowCount6567{start: now}
		for ip, bucket := range l.ips {
			if !now.Before(bucket.start.Add(l.window)) {
				delete(l.ips, ip)
			}
		}
	}

	bucket, exists := l.ips[key]
	if exists && !now.Before(bucket.start.Add(l.window)) {
		delete(l.ips, key)
		exists = false
	}
	if exists && bucket.count >= l.perIPLimit {
		return challengeRetryAfter6567(bucket.start.Add(l.window), now)
	}
	if l.global.count >= l.globalLimit {
		return challengeRetryAfter6567(l.global.start.Add(l.window), now)
	}
	if !exists && len(l.ips) >= l.maxIPs {
		soonest := now.Add(l.window)
		for ip, entry := range l.ips {
			expires := entry.start.Add(l.window)
			if !now.Before(expires) {
				delete(l.ips, ip)
			} else if expires.Before(soonest) {
				soonest = expires
			}
		}
		if len(l.ips) >= l.maxIPs {
			return challengeRetryAfter6567(soonest, now)
		}
	}
	if !exists {
		bucket = walletChallengeWindowCount6567{start: now}
	}
	bucket.count++
	l.ips[key] = bucket
	l.global.count++
	return 0
}

// limitWalletChallenges6567 charges only POST attempts before decoding or
// allocating a durable challenge. Identity is the canonical peer IP resolved by
// the existing trusted-proxy policy. Unusable peer identities share one bucket;
// arbitrary strings or forged forwarding headers cannot create unlimited keys.
func limitWalletChallenges6567(next http.HandlerFunc, limiter *walletChallengeLimiter6567, trustedProxy string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next(w, r)
			return
		}
		if r.Context().Err() != nil || limiter == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_challenge_unavailable", "wallet challenge unavailable", nil)
			return
		}
		key := "invalid-peer"
		if ip := net.ParseIP(iputil.RealIP(r, trustedProxy)); ip != nil {
			key = ip.String()
		}
		if delay := limiter.allow(key); delay > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(delay))
			WriteError(w, r, http.StatusTooManyRequests, "wallet_challenge_rate_limited", "wallet challenge rate limited", nil)
			return
		}
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_challenge_unavailable", "wallet challenge unavailable", nil)
			return
		}
		next(w, r)
	}
}
