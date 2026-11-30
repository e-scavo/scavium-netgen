package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter4877: direct campaign writes must not regress persisted versions, even
// when a future version was written by another administrative process.
func TestCampaign4877DirectUpdateVersionFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	initial, err := s.CreateCampaign(ctx, domain.Campaign{ID: "update-4877", Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(72 * time.Hour)
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, formatTime(future), initial.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		initial.Name = "After"
		got, e := s.UpdateCampaign(ctx, initial)
		if e != nil {
			t.Fatal(e)
		}
		if !got.UpdatedAt.After(future) {
			t.Fatalf("iteration %d: version regressed: %s <= %s", i, got.UpdatedAt, future)
		}
		future = got.UpdatedAt
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='invalid-version' WHERE id=?`, initial.ID); err != nil {
		t.Fatal(err)
	}
	initial.Name = "Must Not Persist"
	if _, err = s.UpdateCampaign(ctx, initial); err == nil {
		t.Fatal("accepted malformed version")
	}
	got, err := s.GetCampaign(ctx, initial.ID)
	if err == nil && got.Name == initial.Name {
		t.Fatal("failed update changed campaign")
	}
}

// Iter4878: a failed update must preserve the exact persisted row; a missing
// campaign must report not found without accidentally creating an entry.
func TestCampaign4878DirectUpdateMissingAndRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	campaign := domain.Campaign{ID: "missing-4878", Name: "New", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: time.Now().UTC()}
	if _, err := s.UpdateCampaign(ctx, campaign); err != ErrNotFound {
		t.Fatalf("missing campaign: %v", err)
	}
	created, err := s.CreateCampaign(ctx, domain.Campaign{ID: "existing-4878", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='invalid-version' WHERE id=?`, created.ID); err != nil {
		t.Fatal(err)
	}
	created.Name = "Changed"
	if _, err = s.UpdateCampaign(ctx, created); err == nil {
		t.Fatal("malformed version accepted")
	}
	var name, version string
	if err = s.db.QueryRowContext(ctx, `SELECT name,updated_at FROM campaigns WHERE id=?`, created.ID).Scan(&name, &version); err != nil {
		t.Fatal(err)
	}
	if name != "Original" || version != "invalid-version" {
		t.Fatalf("rollback lost: name=%q version=%q", name, version)
	}
}
