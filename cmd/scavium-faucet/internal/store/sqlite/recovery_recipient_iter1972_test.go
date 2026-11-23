package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1972: every unsigned payout reservation must have a valid recipient
// and TEXT storage, even when the bad row is outside the requested page.
func TestStuckSending1972RejectsBlobRecipientOutsidePage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-valid", "z-blob"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=CAST(address AS BLOB) WHERE id='z-blob'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
		t.Fatalf("blob recipient accepted: %v %v", claims, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address='0x0000000000000000000000000000000000001234' WHERE id='z-blob'`); err != nil {
		t.Fatal(err)
	}
	claims, err = s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
		t.Fatalf("repaired recipient rejected: %v %v", claims, err)
	}
}
