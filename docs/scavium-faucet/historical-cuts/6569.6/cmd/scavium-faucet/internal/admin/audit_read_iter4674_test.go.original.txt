package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type auditReaderPartial4674 struct{ ReadStore }

func TestAdmin4674PersistentAuditReadFailsClosed(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(auditReaderPartial4674{ReadStore: db})
	svc.fallback.auditLog.Append(AuditEntry{Action: "transient", Actor: "operator"})
	entries, err := svc.RecentAuditLog(ctx, 10)
	if !errors.Is(err, ErrAtomicAuditRequired) || len(entries) != 0 {
		t.Fatalf("persistent audit leaked fallback: %v %+v", err, entries)
	}
	memory := NewSQLiteReadAdminService(nil)
	memory.fallback.auditLog.Append(AuditEntry{Action: "memory", Actor: "operator"})
	entries, err = memory.RecentAuditLog(ctx, 10)
	if err != nil || len(entries) != 1 || entries[0].Action != "memory" {
		t.Fatalf("memory audit regression: %v %+v", err, entries)
	}
}

func TestAdmin4675PersistentAuditWriteFailsClosed(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "audit-write.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(auditReaderPartial4674{ReadStore: db})
	if err := svc.appendAudit(context.Background(), AuditEntry{Action: "should-not-commit", Actor: "operator"}); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("write: %v", err)
	}
	if got := svc.fallback.auditLog.Recent(10); len(got) != 0 {
		t.Fatalf("audit leaked to memory: %+v", got)
	}
	memory := NewSQLiteReadAdminService(nil)
	if err := memory.appendAudit(context.Background(), AuditEntry{Action: "memory", Actor: "operator"}); err != nil {
		t.Fatal(err)
	}
	if got := memory.fallback.auditLog.Recent(10); len(got) != 1 {
		t.Fatalf("memory audit lost: %+v", got)
	}
}
