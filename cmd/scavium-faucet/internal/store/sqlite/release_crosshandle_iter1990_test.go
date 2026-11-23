package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingExit1990DetectsCommittedCrossHandleCorruption(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('cross-1990','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	// A separate SQLite connection persists the corrupted metadata before the
	// unsigned-exit transaction reads it. This exercises durable evidence rather
	// than only an uncommitted update on the same connection.
	other, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = other.ExecContext(ctx, `UPDATE requests SET token_symbol=CAST('SCV' AS BLOB) WHERE id='cross-1990'`)
	if closeErr := other.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseUnsentClaim(ctx, "cross-1990"); err == nil || !strings.Contains(err.Error(), "evidence") {
		t.Fatalf("release accepted committed corruption: %v", err)
	}
	if err = s.Fail(ctx, "cross-1990", "retry", 3); err == nil || !strings.Contains(err.Error(), "evidence") {
		t.Fatalf("fail accepted committed corruption: %v", err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='cross-1990'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("status changed: %s", status)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE requests SET token_symbol='SCV' WHERE id='cross-1990'`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseUnsentClaim(ctx, "cross-1990"); err != nil {
		t.Fatalf("repaired release: %v", err)
	}
}
