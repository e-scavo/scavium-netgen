package faucet

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// A prospective in-memory limit charge is only persisted after a claim and
// its optional one-use wallet challenge have committed under the same mutex.
// This adapter is process-local; the SQLite-backed service uses its durable
// rate limiter and remains authoritative in production.
type inMemoryRateLimitCharge5661 struct {
	key    string
	active []time.Time
	window time.Duration
}

// planInMemoryRateLimits5661 is called while holding s.mu. It is intentionally
// read-only, so a failed claim, invalid proof or canceled context leaves no
// rate-limit reservation. A successful claim commits every configured key.
func (s *InMemoryReadService) planInMemoryRateLimits5661(request ClaimRequest, tokenID string, now time.Time) ([]inMemoryRateLimitCharge5661, error) {
	scope := "token:" + strings.ToLower(strings.TrimSpace(tokenID)) + ":"
	checks := []rateLimitCheck{
		{key: rateLimitKey(scope, "ip", request.RemoteIP), limit: s.cfg.RateLimitIPPerHour, window: time.Hour, reason: "IP rate limit exceeded"},
		{key: rateLimitKey(scope, "addr", request.Address.Hex()), limit: s.cfg.RateLimitAddrPerDay, window: 24 * time.Hour, reason: "address rate limit exceeded"},
		{key: rateLimitKey(scope, "fp", request.Fingerprint), limit: s.cfg.RateLimitIPPerHour, window: time.Hour, reason: "fingerprint rate limit exceeded"},
	}
	charges := make([]inMemoryRateLimitCharge5661, 0, len(checks))
	for _, check := range checks {
		if check.limit <= 0 || check.key == "" {
			continue
		}
		events := s.acceptedRateLimitEvents5661[check.key]
		active := make([]time.Time, 0, len(events))
		var firstExpiry time.Time
		for _, at := range events {
			// A clock adjustment backwards must not create free quota.
			if !now.Before(at) && now.Sub(at) >= check.window {
				continue
			}
			active = append(active, at)
			expiry := at.Add(check.window)
			if firstExpiry.IsZero() || expiry.Before(firstExpiry) {
				firstExpiry = expiry
			}
		}
		if len(active) >= check.limit {
			remaining := int(math.Ceil(firstExpiry.Sub(now).Seconds()))
			if remaining < 1 {
				remaining = 1
			}
			return nil, claimRetryError(ErrRateLimited, fmt.Sprintf("%s: retry after %d seconds", check.reason, remaining), remaining)
		}
		charges = append(charges, inMemoryRateLimitCharge5661{key: check.key, active: active, window: check.window})
	}
	return charges, nil
}

func (s *InMemoryReadService) commitInMemoryRateLimits5661(charges []inMemoryRateLimitCharge5661, now time.Time) {
	if s.acceptedRateLimitEvents5661 == nil {
		s.acceptedRateLimitEvents5661 = make(map[string][]time.Time)
	}
	if s.acceptedRateWindow5678 == nil {
		s.acceptedRateWindow5678 = make(map[string]time.Duration)
	}
	for _, charge := range charges {
		s.acceptedRateLimitEvents5661[charge.key] = append(charge.active, now)
		s.acceptedRateWindow5678[charge.key] = charge.window
	}
	// Iter5678: a completed rolling window must not leave a permanent map
	// entry for every distinct address, IP and fingerprint ever accepted.
	// Amortize cleanup so high-cardinality traffic is not O(all keys) on
	// every claim. A clock rollback cannot expire future-dated quota events.
	s.rateLimitCommits5678++
	if s.rateLimitCommits5678%32 == 0 {
		for key, events := range s.acceptedRateLimitEvents5661 {
			window := s.acceptedRateWindow5678[key]
			if window <= 0 {
				continue
			}
			active := events[:0]
			for _, at := range events {
				if !now.Before(at) && now.Sub(at) >= window {
					continue
				}
				active = append(active, at)
			}
			if len(active) == 0 {
				delete(s.acceptedRateLimitEvents5661, key)
				delete(s.acceptedRateWindow5678, key)
			} else {
				s.acceptedRateLimitEvents5661[key] = active
			}
		}
	}
}

// addressRateLimitUntil5673 applies the same rolling-window and clock-rollback
// rules as planInMemoryRateLimits5661, without modifying quota state. It is
// deliberately address-only: Wallet status has no trusted peer IP/fingerprint.
func addressRateLimitUntil5673(events []time.Time, now time.Time, limit int) (time.Time, bool) {
	if limit <= 0 {
		return time.Time{}, false
	}
	count := 0
	var firstExpiry time.Time
	for _, at := range events {
		if !now.Before(at) && now.Sub(at) >= 24*time.Hour {
			continue
		}
		count++
		expiry := at.Add(24 * time.Hour)
		if firstExpiry.IsZero() || expiry.Before(firstExpiry) {
			firstExpiry = expiry
		}
	}
	return firstExpiry, count >= limit
}
