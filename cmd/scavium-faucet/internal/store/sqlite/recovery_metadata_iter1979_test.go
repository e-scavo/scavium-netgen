package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1979: a committed corruption from another SQLite connection must be
// rejected by the recovery snapshot; after a committed repair it can recover.
func TestStuckSending1979CommittedMetadataCorruptionCrossHandle(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-valid", "z-corrupt"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234', '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `UPDATE requests SET token_symbol=CAST('SCAV' AS BLOB) WHERE id='z-corrupt'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
		t.Fatalf("cross-connection corruption accepted: %v %v", claims, err)
	}
	if _, err := conn.ExecContext(ctx, `UPDATE requests SET token_symbol='SCAV' WHERE id='z-corrupt'`); err != nil {
		t.Fatal(err)
	}
	claims, err = s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
		t.Fatalf("repaired row not recoverable: %v %v", claims, err)
	}
}
