package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStuckSending1980RejectsIdentityAndReasonBlobOutsidePage(t *testing.T) {
	for _, column := range []string{"id", "reason"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-valid", "z-corrupt"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST('z-corrupt' AS BLOB) WHERE id='z-corrupt'`); err != nil {
				t.Fatal(err)
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
				t.Fatalf("accepted BLOB %s: %v %v", column, claims, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`='z-corrupt' WHERE CAST(id AS TEXT)='z-corrupt'`); err != nil {
				t.Fatal(err)
			}
			claims, err = s.ListStuckSending(ctx, time.Hour, 1)
			if err != nil || len(claims) != 1 || claims[0].ID != "a-valid" {
				t.Fatalf("repair rejected: %v %v", claims, err)
			}
		})
	}
}
