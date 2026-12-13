package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// The legacy adapter exposes claim writes and durable audit separately, but
// deliberately hides the SQLite transaction that combines both.
type legacyClaimIter4023 struct {
	ReadStore
	ControlStore
	AuditStore
}

func TestAdmin4023ClaimTransitionsRequireAtomicAudit(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "claims.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	legacy := NewSQLiteReadAdminService(legacyClaimIter4023{ReadStore: db, ControlStore: db, AuditStore: db})
	atomic := NewSQLiteReadAdminService(db)
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
		action func(*SQLiteReadAdminService, string) error
	}{
		{"retry", domain.ClaimStatusFailed, func(s *SQLiteReadAdminService, id string) error { return s.RetryClaim(ctx, id, "operator") }},
		{"cancel", domain.ClaimStatusQueued, func(s *SQLiteReadAdminService, id string) error { return s.CancelClaim(ctx, id, "operator") }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			claim := testClaim("iter4023-"+tc.id, tc.status)
			if _, err := db.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			before, err := db.GetClaim(ctx, claim.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.action(legacy, claim.ID); !errors.Is(err, ErrAtomicAuditRequired) {
				t.Fatalf("legacy error: %v", err)
			}
			after, err := db.GetClaim(ctx, claim.ID)
			if err != nil {
				t.Fatal(err)
			}
			if after.Status != before.Status || after.Reason != before.Reason {
				t.Fatalf("legacy changed claim: before=%+v after=%+v", before, after)
			}
			audits, err := legacy.RecentAuditLog(ctx, 100)
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range audits {
				if a.Target == claim.ID {
					t.Fatalf("legacy wrote audit: %+v", a)
				}
			}
			if err := tc.action(atomic, claim.ID); err != nil {
				t.Fatalf("atomic action: %v", err)
			}
			audits, err = atomic.RecentAuditLog(ctx, 100)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for _, a := range audits {
				if a.Target == claim.ID {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("audits for %s: %d, want 1", claim.ID, n)
			}
		})
	}
}

// A persistent claim must never be transitioned only in the in-memory fallback
// when the storage adapter lacks the control interface.
type readOnlyClaimIter4024 struct{ ReadStore }

func TestAdmin4024PersistedClaimWithoutControlDoesNotFallback(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "readonly.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(readOnlyClaimIter4024{ReadStore: db})
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
		action func(string) error
	}{
		{"retry", domain.ClaimStatusFailed, func(id string) error { return svc.RetryClaim(ctx, id, "operator") }},
		{"cancel", domain.ClaimStatusQueued, func(id string) error { return svc.CancelClaim(ctx, id, "operator") }},
	} {
		claim := testClaim("iter4024-"+tc.id, tc.status)
		if _, err := db.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if err := tc.action(claim.ID); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("%s: %v", tc.id, err)
		}
		got, err := db.GetClaim(ctx, claim.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != claim.Status {
			t.Fatalf("%s status changed: %s", tc.id, got.Status)
		}
	}
}
