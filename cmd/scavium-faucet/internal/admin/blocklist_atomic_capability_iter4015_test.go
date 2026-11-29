package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Deliberately exposes legacy durable interfaces without transactional audit methods.
type legacyBlocklistIter4015 struct {
	ReadStore
	BlocklistStore
	AuditStore
}

func TestAdmin4015BlocklistRequiresAtomicAuditCapability(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "blocklist.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	legacy := legacyBlocklistIter4015{ReadStore: db, BlocklistStore: db, AuditStore: db}
	svc := NewSQLiteReadAdminService(legacy)
	if err := svc.BlocklistAdd(ctx, abuse.KeyTypeIP, "203.0.113.31", "test", "admin"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy add: %v", err)
	}
	entries, err := db.ListAdminBlocklist(ctx)
	if err != nil || len(entries) != 0 {
		t.Fatalf("legacy add mutated state: %v %v", entries, err)
	}
	if err := db.AdminBlocklistAdd(ctx, abuse.KeyTypeIP, "203.0.113.32", "existing"); err != nil {
		t.Fatal(err)
	}
	if err := svc.BlocklistRemove(ctx, abuse.KeyTypeIP, "203.0.113.32", "admin"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy remove: %v", err)
	}
	entries, err = db.ListAdminBlocklist(ctx)
	if err != nil || len(entries) != 1 {
		t.Fatalf("legacy remove mutated state: %v %v", entries, err)
	}
	// The actual SQLite implementation must retain its atomic write path.
	atomic := NewSQLiteReadAdminService(db)
	if err := atomic.BlocklistAdd(ctx, abuse.KeyTypeIP, "203.0.113.33", "test", "admin"); err != nil {
		t.Fatalf("atomic add: %v", err)
	}
	if err := atomic.BlocklistRemove(ctx, abuse.KeyTypeIP, "203.0.113.32", "admin"); err != nil {
		t.Fatalf("atomic remove: %v", err)
	}
	audits, err := db.ListAdminAudit(ctx, 10)
	if err != nil || len(audits) != 2 {
		t.Fatalf("atomic audit count %d: %v", len(audits), err)
	}
}
