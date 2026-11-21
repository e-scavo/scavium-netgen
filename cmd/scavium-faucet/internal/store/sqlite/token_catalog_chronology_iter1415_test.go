package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A privileged caller must not be able to backdate or future-date catalog
// mutations; the persisted token and audit record must share one instant.
func TestAuditedCatalogChronology1415(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	forged := time.Now().UTC().Add(365 * 24 * time.Hour)
	token := domain.FaucetTokenCatalogEntry{ID: "chronology-1415", Symbol: "CH", Name: "Chronology", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), Source: "admin", CreatedAt: forged, UpdatedAt: forged}
	before := time.Now().UTC().Add(-time.Second)
	created, err := s.CreateFaucetTokenWithAudit(ctx, token, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if created.CreatedAt.Before(before) || created.CreatedAt.After(time.Now().UTC()) || !created.CreatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("server-owned creation timestamps: %v %v", created.CreatedAt, created.UpdatedAt)
	}
	var auditCreated string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action = 'token_create' AND target = ? ORDER BY id DESC LIMIT 1`, token.ID).Scan(&auditCreated); err != nil {
		t.Fatal(err)
	}
	if auditCreated != formatTime(created.CreatedAt) {
		t.Fatalf("creation audit mismatch: %q vs %q", auditCreated, formatTime(created.CreatedAt))
	}
	created.UpdatedAt = forged.Add(-730 * 24 * time.Hour)
	created.Name = "Changed"
	updated, err := s.UpdateFaucetTokenWithAudit(ctx, created, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if updated.UpdatedAt.Before(before) || updated.UpdatedAt.After(time.Now().UTC()) || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("server-owned update timestamps: %v %v", updated.CreatedAt, updated.UpdatedAt)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action = 'token_update' AND target = ? ORDER BY id DESC LIMIT 1`, token.ID).Scan(&auditCreated); err != nil {
		t.Fatal(err)
	}
	if auditCreated != formatTime(updated.UpdatedAt) {
		t.Fatalf("update audit mismatch: %q vs %q", auditCreated, formatTime(updated.UpdatedAt))
	}
}
