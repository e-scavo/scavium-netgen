package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReceivedRecovery1052ExactChronologyAcrossHandles(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"precise-a-1052", "precise-b-1052"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// SQLite julianday rounds these values to the same millisecond; B is older.
	for id, stamp := range map[string]string{
		"precise-a-1052": "2026-01-01T00:00:00.123456789Z",
		"precise-b-1052": "2026-01-01T00:00:00.123456788Z",
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, stamp, id); err != nil {
			t.Fatal(err)
		}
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
	n, err := other.RecoverReceivedClaims(ctx, 1)
	if err != nil || n != 1 {
		t.Fatalf("first recovery n=%d err=%v", n, err)
	}
	for id, want := range map[string]domain.ClaimStatus{"precise-a-1052": domain.ClaimStatusReceived, "precise-b-1052": domain.ClaimStatusQueued} {
		c, err := s.GetClaim(ctx, id)
		if err != nil || c.Status != want {
			t.Fatalf("%s status=%s want=%s err=%v", id, c.Status, want, err)
		}
	}
	n, err = s.RecoverReceivedClaims(ctx, 2)
	if err != nil || n != 1 {
		t.Fatalf("second recovery n=%d err=%v", n, err)
	}
}

func TestReceivedRecovery1052MalformedTimestampAtomicRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"valid-1052", "corrupt-1052"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusReceived
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='not-a-time' WHERE id='corrupt-1052'`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("expected atomic fail closed: n=%d err=%v", n, err)
	}
	c, err := s.GetClaim(ctx, "valid-1052")
	if err != nil || c.Status != domain.ClaimStatusReceived {
		t.Fatalf("valid claim mutated: %+v %v", c, err)
	}
	repairedAt := formatTime(time.Now().UTC())
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id='corrupt-1052'`, repairedAt, repairedAt); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 2); n != 2 || err != nil {
		t.Fatalf("repair n=%d err=%v", n, err)
	}
}
