package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1970: a SQLite BLOB token_type can scan into a Go string, masking
// a storage-class corruption even when its bytes spell a valid token type.
func TestStuckSending1970RejectsBlobTokenTypeOutsidePage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-valid", "z-blob"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234', '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type = CAST('native' AS BLOB) WHERE id='z-blob'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
		t.Fatalf("blob token type accepted: claims=%v err=%v", claims, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type='native' WHERE id='z-blob'`); err != nil {
		t.Fatal(err)
	}
	claims, err = s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
		t.Fatalf("repaired token type rejected: claims=%v err=%v", claims, err)
	}
}
