package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A malformed unsigned sending reservation must never silently disappear
// from the recovery inventory just because SQLite cannot parse its timestamp.
func TestStuckSending1055CorruptChronologyFailsClosedAcrossHandles(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"valid-stuck-1055", "corrupt-stuck-1055"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', updated_at=? WHERE id='valid-stuck-1055'`, formatTime(time.Now().UTC().Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', updated_at='bad-timestamp' WHERE id='corrupt-stuck-1055'`); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	claims, err := other.ListStuckSending(ctx, 5*time.Minute, 1)
	if err == nil || len(claims) != 0 || !strings.Contains(err.Error(), "time") {
		t.Fatalf("corrupt sending reservation hidden: claims=%v err=%v", claims, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='corrupt-stuck-1055'`, formatTime(time.Now().UTC().Add(-2*time.Hour))); err != nil {
		t.Fatal(err)
	}
	claims, err = other.ListStuckSending(ctx, 5*time.Minute, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "corrupt-stuck-1055" {
		t.Fatalf("repaired exact ordering: claims=%v err=%v", claims, err)
	}
}
