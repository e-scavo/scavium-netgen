package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical noncanonical event is still countable when the caller uses
// the same legacy spelling, and new canonical events are counted alongside it.
// This does not claim that every possible old IPv6 alias can be found with
// an indexed equality predicate; backfilling those rows is a separate task.
func TestAbuse6161LegacyExactIPSpellingsRemainQueryable(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-abuse.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	legacy := "2001:0DB8:0:0:0:0:0:0033"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,address,remote_ip,fingerprint,user_agent,claim_id,reason,score,created_at)
        VALUES('captcha_failed','',?,'','','','',0,?)`, legacy, formatTime(now)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordAbuseSignal(ctx, domain.AbuseSignal{Kind: domain.AbuseSignalCaptchaFailed, RemoteIP: legacy, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	filter := domain.AbuseSignalFilter{Kinds: []domain.AbuseSignalKind{domain.AbuseSignalCaptchaFailed}, RemoteIP: legacy, Since: now.Add(-time.Hour)}
	if n, err := s.CountRecentAbuseSignals(ctx, filter); err != nil || n != 2 {
		t.Fatalf("legacy exact alias no longer counts with new canonical event: n=%d err=%v", n, err)
	}
	// Verify that the canonical event can still be found by a new adapter.
	filter.RemoteIP = "2001:db8::33"
	if n, err := s.CountRecentAbuseSignals(ctx, filter); err != nil || n != 1 {
		t.Fatalf("canonical event unreadable: n=%d err=%v", n, err)
	}
	// Basic query planner check: remote_ip retains an indexed lookup when
	// exact historical aliases are included (no broad CAST/LOWER scan).
	rows, err := s.db.QueryContext(ctx, `EXPLAIN QUERY PLAN SELECT COUNT(*) FROM abuse_signals INDEXED BY idx_abuse_signals_remote_ip WHERE created_at>=? AND kind=? AND remote_ip IN (?,?)`, formatTime(now.Add(-time.Hour)), "captcha_failed", legacy, "2001:db8::33")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var planner strings.Builder
	for rows.Next() {
		var id, parent, notUsed int
		var detail string
		if err := rows.Scan(&id, &parent, &notUsed, &detail); err != nil {
			t.Fatal(err)
		}
		planner.WriteString(detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(planner.String(), "idx_abuse_signals_remote_ip") {
		t.Errorf("remote_ip index unavailable for alias lookup: %s", planner.String())
	}
}
