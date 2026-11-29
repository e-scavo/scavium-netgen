package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestToken4506UnkeyedCascadeMonotonicFutureVersions(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4506"
	seedToken4459(t, s, id)
	future := formatTime(time.Now().UTC().Add(48 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "admin"); err != nil {
		t.Fatal(err)
	}
	var tokenAt, campaignAt string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, id).Scan(&tokenAt); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, id+"-campaign").Scan(&campaignAt); err != nil {
		t.Fatal(err)
	}
	if tokenAt != campaignAt {
		t.Fatalf("cascade versions diverged: %s %s", tokenAt, campaignAt)
	}
	got, err := parseTime(campaignAt)
	if err != nil {
		t.Fatal(err)
	}
	old, err := parseTime(future)
	if err != nil {
		t.Fatal(err)
	}
	if !got.After(old) {
		t.Fatalf("version regressed: %s <= %s", campaignAt, future)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=? AND created_at=?`, id, tokenAt).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit: %d %v", count, err)
	}
}

func TestCampaign4507UnkeyedDisableMonotonicFutureVersion(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4507"
	seedToken4459(t, s, id)
	future := formatTime(time.Now().UTC().Add(72 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, future, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignWithAudit(ctx, id+"-campaign", "admin"); err != nil {
		t.Fatal(err)
	}
	var version string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, id+"-campaign").Scan(&version); err != nil {
		t.Fatal(err)
	}
	got, err := parseTime(version)
	if err != nil {
		t.Fatal(err)
	}
	old, err := parseTime(future)
	if err != nil {
		t.Fatal(err)
	}
	if !got.After(old) {
		t.Fatalf("version regressed: %s <= %s", version, future)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target=? AND created_at=?`, id+"-campaign", version).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit: %d %v", count, err)
	}
}

func TestToken4508UnkeyedCascadeInvalidDependentVersionAtomic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4508"
	seedToken4459(t, s, id)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='invalid-version' WHERE id=?`, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "admin"); err == nil {
		t.Fatal("accepted invalid dependent version")
	}
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, id).Scan(&enabled); err != nil || enabled != 1 {
		t.Fatalf("token changed: %d %v", enabled, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, id+"-campaign").Scan(&enabled); err != nil || enabled != 1 {
		t.Fatalf("campaign changed: %d %v", enabled, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit: %d %v", count, err)
	}
}

func TestToken4509UnkeyedCascadeMultipleFutureCampaignVersions(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4509"
	seedToken4459(t, s, id)
	first := formatTime(time.Now().UTC().Add(24 * time.Hour))
	second := formatTime(time.Now().UTC().Add(96 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, first, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES(?,'Second',?,'public',1,?,?)`, id+"-second", id, first, second); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "admin"); err != nil {
		t.Fatal(err)
	}
	var tokenAt string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, id).Scan(&tokenAt); err != nil {
		t.Fatal(err)
	}
	got, err := parseTime(tokenAt)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := parseTime(second)
	if err != nil {
		t.Fatal(err)
	}
	if !got.After(prior) {
		t.Fatalf("token timestamp %s did not advance beyond %s", tokenAt, second)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE token_id=? AND enabled=0 AND updated_at=?`, id, tokenAt).Scan(&count); err != nil || count != 2 {
		t.Fatalf("cascade count: %d %v", count, err)
	}
}
