package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1962: even a reservation outside the requested recovery page must not
// carry an alternative textual encoding of a valid instant. Otherwise a
// timestamp-text SQL predicate can disagree with Go's canonical UTC instant.
func TestStuckSending1962RejectsNoncanonicalTimestampsOutsidePage(t *testing.T) {
	for _, tc := range []struct {
		name, column, value string
	}{
		{"created_offset", "created_at", "2025-12-31T21:00:00-03:00"},
		{"updated_offset", "updated_at", "2026-01-01T21:00:00-03:00"},
		{"created_fraction", "created_at", "2026-01-01T00:00:00.000Z"},
		{"updated_fraction", "updated_at", "2026-01-02T00:00:00.000Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			address := common.HexToAddress("0x1234").Hex()
			for _, id := range []string{"a-valid", "z-corrupt"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, address); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='z-corrupt'`, tc.value); err != nil {
				t.Fatal(err)
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			if err == nil || !strings.Contains(err.Error(), "noncanonical unsigned sending reservation timestamps") || claims != nil {
				t.Fatalf("accepted noncanonical timestamp outside page: claims=%v err=%v", claims, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='z-corrupt'`, map[string]string{"created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-02T00:00:00Z"}[tc.column]); err != nil {
				t.Fatal(err)
			}
			claims, err = s.ListStuckSending(ctx, time.Hour, 1)
			if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
				t.Fatalf("repaired recovery inventory: claims=%v err=%v", claims, err)
			}
		})
	}
}
