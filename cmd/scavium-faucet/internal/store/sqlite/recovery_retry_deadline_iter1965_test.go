package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1966-1967: retry timestamps outside LIMIT must be canonical TEXT or
// NULL; neither alternate time-zone encodings nor coerced BLOBs are safe.
func TestStuckSending1966RejectsNoncanonicalRetryDeadlineOutsidePage(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		blob        bool
	}{
		{"offset", "2026-01-02T00:00:00+00:00", false},
		{"fraction", "2026-01-02T00:00:00.000Z", false},
		{"blob", "2026-01-02T00:00:00Z", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-valid", "z-corrupt"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id='z-corrupt'`, tc.value); err != nil {
				t.Fatal(err)
			}
			if tc.blob {
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=CAST(next_attempt_at AS BLOB) WHERE id='z-corrupt'`); err != nil {
					t.Fatal(err)
				}
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			want := "noncanonical unsigned sending retry deadline"
			if tc.blob {
				want = "invalid SQLite storage types"
			}
			if err == nil || !strings.Contains(err.Error(), want) || claims != nil {
				t.Fatalf("accepted invalid retry deadline: claims=%v err=%v", claims, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2026-01-02T00:00:00Z' WHERE id='z-corrupt'`); err != nil {
				t.Fatal(err)
			}
			claims, err = s.ListStuckSending(ctx, time.Hour, 1)
			if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
				t.Fatalf("repaired inventory: claims=%v err=%v", claims, err)
			}
		})
	}
}

// Iter1968: a NULL retry deadline is a valid durable representation. The
// strict check must not block legacy unsigned reservations with no retry.
func TestStuckSending1968AllowsNullRetryDeadline(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,next_attempt_at) VALUES('null-retry',?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z',NULL)`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	claims, err := s.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "null-retry" || claims[0].NextAttemptAt != nil {
		t.Fatalf("null retry rejected: claims=%v err=%v", claims, err)
	}
}
