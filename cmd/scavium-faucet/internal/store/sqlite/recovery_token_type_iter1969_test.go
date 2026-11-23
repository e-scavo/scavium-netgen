package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1969: an unsupported persisted transfer type outside the recovery page
// must block the entire unsigned inventory rather than silently returning
// an apparently safe earlier reservation.
func TestStuckSending1969RejectsUnknownTokenTypeOutsidePage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-valid", "z-corrupt"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234', '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type='unsupported' WHERE id='z-corrupt'`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "invalid unsigned sending token type") || claims != nil {
		t.Fatalf("corrupt inventory accepted: claims=%v err=%v", claims, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type='native' WHERE id='z-corrupt'`); err != nil {
		t.Fatal(err)
	}
	claims, err = s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
		t.Fatalf("repaired inventory rejected: claims=%v err=%v", claims, err)
	}
}
