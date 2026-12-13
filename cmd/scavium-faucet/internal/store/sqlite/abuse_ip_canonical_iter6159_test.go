package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAbuse6159IPv6AndMappedIPSignalsHaveSameCounterIdentity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "abuse-ip.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, ip := range []string{"2001:0DB8:0:0:0:0:0:0033", "2001:db8::33"} {
		if err := s.RecordAbuseSignal(ctx, domain.AbuseSignal{Kind: domain.AbuseSignalCaptchaFailed, RemoteIP: ip, Fingerprint: "browser-x", CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	filter := domain.AbuseSignalFilter{Kinds: []domain.AbuseSignalKind{domain.AbuseSignalCaptchaFailed}, RemoteIP: "2001:db8::33", Since: now.Add(-time.Hour)}
	if n, err := s.CountRecentAbuseSignals(ctx, filter); err != nil || n != 2 {
		t.Errorf("canonical IPv6 quota should count both aliases; count=%d err=%v", n, err)
	}
	filter.RemoteIP = "2001:0DB8:0:0:0:0:0:0033"
	if n, err := s.CountRecentAbuseSignals(ctx, filter); err != nil || n != 2 {
		t.Errorf("noncanonical IPv6 input must hit same quota; count=%d err=%v", n, err)
	}
	for _, ip := range []string{"::ffff:192.0.2.15", "192.0.2.15"} {
		if err := s.RecordAbuseSignal(ctx, domain.AbuseSignal{Kind: domain.AbuseSignalCaptchaFailed, RemoteIP: ip, Fingerprint: "browser-x", CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	filter.RemoteIP = ""
	filter.Fingerprint = "browser-x"
	if n, err := s.CountDistinctRecentAbuseSignalValues(ctx, filter, "remote_ip"); err != nil || n != 2 {
		t.Errorf("IPv6 and mapped-v4 aliases must not inflate rotating-IP heuristic; distinct=%d err=%v", n, err)
	}
}
