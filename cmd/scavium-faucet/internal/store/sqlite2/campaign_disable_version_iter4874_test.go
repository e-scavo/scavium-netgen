package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4874DirectDisableMonotonicAndInvalidVersion(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.CreateCampaign(ctx, domain.Campaign{ID: "disable-4874", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(48 * time.Hour)
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at = ? WHERE id = ?`, formatTime(future), "disable-4874"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err = s.DisableCampaign(ctx, "disable-4874"); err != nil {
			t.Fatal(err)
		}
		got, e := s.GetCampaign(ctx, "disable-4874")
		if e != nil {
			t.Fatal(e)
		}
		if got.Enabled || !got.UpdatedAt.After(future) {
			t.Fatalf("disable %d did not preserve version: %+v", i, got)
		}
		future = got.UpdatedAt
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled = 1, updated_at = 'bad-version' WHERE id = ?`, "disable-4874"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableCampaign(ctx, "disable-4874"); err == nil {
		t.Fatal("invalid persisted version accepted")
	}
	var enabled int
	var version string
	if err = s.db.QueryRowContext(ctx, `SELECT enabled,updated_at FROM campaigns WHERE id = ?`, "disable-4874").Scan(&enabled, &version); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || version != "bad-version" {
		t.Fatalf("invalid version modified row: %d %q", enabled, version)
	}
	if err = s.DisableCampaign(ctx, "missing-4874"); err != ErrNotFound {
		t.Fatalf("missing campaign: %v", err)
	}
}

// Iter4875: The version fence must remain effective across a fresh SQLite
// connection, not only while the original Store instance is alive.
func TestCampaign4875DirectDisableVersionSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign-4875.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "disable-4875", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(72 * time.Hour)
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at = ? WHERE id = ?`, formatTime(future), "disable-4875"); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.DisableCampaign(ctx, "disable-4875"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, "disable-4875")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || !got.UpdatedAt.After(future) {
		t.Fatalf("reopen disable lost version: %+v", got)
	}
}
