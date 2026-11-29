package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestToken4503CascadeReplayReopenAndMultipleDependents(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4503"
	seedToken4459(t, s, id)
	now := formatTime(time.Now().UTC())
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES(?,'Second',?,'public',1,?,?)`, id+"-second", id, now, now); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4503"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4503"); err != nil {
		t.Fatal(err)
	}
	later := formatTime(time.Now().UTC().Add(time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, later, id+"-second"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4503"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("second dependent changed: %v", err)
	}
}

func TestToken4504CascadeReplayMalformedDependentVersionFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token4504"
	seedToken4459(t, s, id)
	if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4504"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='invalid-timestamp' WHERE id=?`, id+"-campaign"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, id, "admin", "key4504"); err == nil {
		t.Fatal("malformed campaign version accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count %d %v", count, err)
	}
}
