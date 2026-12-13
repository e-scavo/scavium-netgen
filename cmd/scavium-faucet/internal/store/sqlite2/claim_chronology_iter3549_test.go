package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Iter3549: reject inverted persisted chronology on direct claim reads, and
// confirm a restored record remains readable (no sticky in-memory failure).
func TestClaim3549PersistedChronology(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "chronology.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := testClaim("chronology-3549")
	c.CreatedAt = time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	c.UpdatedAt = c.CreatedAt
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, formatTime(c.CreatedAt.Add(-time.Nanosecond)), c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetClaim(ctx, c.ID); err == nil {
		t.Fatal("inverted persisted chronology accepted")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, formatTime(c.CreatedAt), c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetClaim(ctx, c.ID); err != nil {
		t.Fatalf("restored claim: %v", err)
	}
}
