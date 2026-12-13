package abuse

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

type enforcerCounter65694 struct {
	count  int
	err    error
	calls  int
	filter domain.AbuseSignalFilter
}

func (c *enforcerCounter65694) CountRecentAbuseSignals(_ context.Context, filter domain.AbuseSignalFilter) (int, error) {
	c.calls++
	c.filter = filter
	return c.count, c.err
}

func enforcerScopeConfig65694(t *testing.T, scope string) config.Config {
	t.Helper()
	cfg := config.Defaults()
	cfg.AbuseEnforcementEnabled = true
	cfg.AbuseEnforcementWindowSeconds = 3600
	cfg.AbuseEnforcementIPThreshold = 0
	cfg.AbuseEnforcementAddressThreshold = 0
	cfg.AbuseEnforcementFingerprintThreshold = 0
	cfg.AbuseBurstThreshold = 0
	cfg.AbuseRotatingIPThreshold = 0
	cfg.AbuseAddressClusterThreshold = 0
	switch scope {
	case "ip":
		cfg.AbuseEnforcementIPThreshold = 3
	case "address":
		cfg.AbuseEnforcementAddressThreshold = 3
	case "fingerprint":
		cfg.AbuseEnforcementFingerprintThreshold = 3
	default:
		t.Fatalf("unknown test scope %q", scope)
	}
	return cfg
}

func assertEnforcerScopeLookup65694(t *testing.T, counter *enforcerCounter65694, scope string, input domain.RiskInput, now time.Time) {
	t.Helper()
	if counter.calls != 1 {
		t.Fatalf("counter calls = %d, want one lookup for enabled scope", counter.calls)
	}
	wantAddress := common.Address{}
	wantIP, wantFingerprint := "", ""
	switch scope {
	case "ip":
		wantIP = input.RemoteIP
	case "address":
		wantAddress = input.Address
	case "fingerprint":
		wantFingerprint = input.Fingerprint
	}
	f := counter.filter
	if f.Address != wantAddress || f.RemoteIP != wantIP || f.Fingerprint != wantFingerprint {
		t.Fatalf("lookup is not isolated to %s: %#v", scope, f)
	}
	if !f.Since.Equal(now.Add(-time.Hour)) {
		t.Fatalf("lookup window = %v, want %v", f.Since, now.Add(-time.Hour))
	}
	// Successful claims must not become negative evidence merely because the
	// obsolete wrapper is removed. Check the categories through public Evaluate.
	negative := map[domain.AbuseSignalKind]bool{
		domain.AbuseSignalCaptchaFailed:       true,
		domain.AbuseSignalRiskRejected:        true,
		domain.AbuseSignalRateLimited:         true,
		domain.AbuseSignalCooldownActive:      true,
		domain.AbuseSignalDailyBudgetExceeded: true,
	}
	if len(f.Kinds) != len(negative) {
		t.Fatalf("negative evidence categories = %v", f.Kinds)
	}
	for _, kind := range f.Kinds {
		if !negative[kind] {
			t.Fatalf("unexpected or repeated negative evidence category %q", kind)
		}
		delete(negative, kind)
	}
}

func TestIter65694ProgressiveEnforcerThresholdsAcrossScopes(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	input := domain.RiskInput{
		Address:     common.HexToAddress("0x1111111111111111111111111111111111111111"),
		RemoteIP:    "192.0.2.19",
		Fingerprint: "test-fingerprint-65694",
	}
	for _, scope := range []string{"ip", "address", "fingerprint"} {
		for _, tc := range []struct {
			name    string
			count   int
			allowed bool
		}{
			{name: "below_threshold", count: 2, allowed: true},
			{name: "at_threshold", count: 3, allowed: false},
		} {
			t.Run(scope+"/"+tc.name, func(t *testing.T) {
				counter := &enforcerCounter65694{count: tc.count}
				e := NewProgressiveEnforcer(enforcerScopeConfig65694(t, scope), counter).
					WithClock(func() time.Time { return now })
				got, err := e.Evaluate(context.Background(), input)
				if err != nil {
					t.Fatalf("evaluate: %v", err)
				}
				assertEnforcerScopeLookup65694(t, counter, scope, input, now)
				if got.Allowed != tc.allowed {
					t.Fatalf("decision = %#v, want allowed=%t", got, tc.allowed)
				}
				if tc.allowed {
					if got.Score != 0 || got.Review {
						t.Fatalf("below-threshold evidence escalated: %#v", got)
					}
				} else if !got.Review || got.Score != tc.count ||
					got.Reason != "progressive abuse enforcement: "+scope+" threshold exceeded" {
					t.Fatalf("threshold rejection lost its safe category: %#v", got)
				}
			})
		}
	}
}

func TestIter65694ProgressiveEnforcerCounterFailuresAcrossScopes(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	input := domain.RiskInput{
		Address:     common.HexToAddress("0x1111111111111111111111111111111111111111"),
		RemoteIP:    "192.0.2.19",
		Fingerprint: "test-fingerprint-65694",
	}
	cause := errors.New("test counter unavailable")
	for _, scope := range []string{"ip", "address", "fingerprint"} {
		t.Run(scope, func(t *testing.T) {
			counter := &enforcerCounter65694{err: cause}
			e := NewProgressiveEnforcer(enforcerScopeConfig65694(t, scope), counter).
				WithClock(func() time.Time { return now })
			got, err := e.Evaluate(context.Background(), input)
			if !errors.Is(err, cause) {
				t.Fatalf("counter failure was lost: %v", err)
			}
			if got.Allowed {
				t.Fatal("counter failure must not grant admission")
			}
			assertEnforcerScopeLookup65694(t, counter, scope, input, now)
		})
	}
}
