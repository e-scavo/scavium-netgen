package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1995: a second connection must observe the committed corruption and
// neither unsigned exit may commit a state change until it is repaired.
func TestDirectUnsigned1995CommittedMetadataCorruption(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC().Add(-time.Minute))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, "direct-1995", "0x0000000000000000000000000000000000001234", "1", "sending", now, now); err != nil {
		t.Fatal(err)
	}
	// A distinct SQL connection uses a committed transaction, rather than a
	// mutation on the same connection as the recovery call.
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	tx, err := writer.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET campaign_id=CAST('bad' AS BLOB) WHERE id='direct-1995'`); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, "direct-1995"); err == nil || !strings.Contains(err.Error(), "metadata storage") {
		t.Fatalf("release accepted committed BLOB: %v", err)
	}
	if err := s.Fail(ctx, "direct-1995", "retry", 3); err == nil || !strings.Contains(err.Error(), "metadata storage") {
		t.Fatalf("fail accepted committed BLOB: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='direct-1995'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status changed: %q %v", status, err)
	}
	if _, err := writer.ExecContext(ctx, `UPDATE requests SET campaign_id='repaired' WHERE id='direct-1995'`); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, "direct-1995"); err != nil {
		t.Fatalf("repair rejected: %v", err)
	}
}
