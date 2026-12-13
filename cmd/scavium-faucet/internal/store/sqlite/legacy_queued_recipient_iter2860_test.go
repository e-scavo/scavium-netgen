package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestLegacy2860QueuedRecipientStorageFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, address string
		blob          bool
	}{
		{"blob_valid_address", "0x1234567890123456789012345678901234567890", true},
		{"zero_address", "0x0000000000000000000000000000000000000000", false},
		{"invalid_address", "not-an-evm-address", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES('eligible-2860','0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			expr := "?"
			if tc.blob {
				expr = "CAST(? AS BLOB)"
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,next_attempt_at) VALUES('deferred-2860',`+expr+`,'1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','2099-01-01T00:00:00Z')`, tc.address)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "invalid stored claim recipient") {
				t.Fatalf("accepted invalid recipient: %v", err)
			}
			var sending int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation: %d, %v", sending, err)
			}
		})
	}
}
