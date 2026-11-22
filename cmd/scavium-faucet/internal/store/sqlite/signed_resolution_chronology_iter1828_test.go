package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter1828: the durable journal chronology must be compared as RFC3339Nano
// instants, not rounded SQLite Julian days. A resolution one nanosecond before
// preparation must fail closed; an equal or later resolution is admissible.
func TestSignedResolution1828NanosecondChronology(t *testing.T) {
	for _, tc := range []struct {
		name, prepared, resolved string
		invalid                  bool
	}{
		{"one-nanosecond-inversion", "2026-11-22T12:00:00.000000002Z", "2026-11-22T12:00:00.000000001Z", true},
		{"equal", "2026-11-22T12:00:00.000000002Z", "2026-11-22T12:00:00.000000002Z", false},
		{"offset-and-next-nanosecond", "2026-11-22T12:00:00.999999999Z", "2026-11-22T07:00:01-05:00", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, "historical1828", "0x"+strings.Repeat("1", 64), []byte{1}, 1828, "0x"+strings.Repeat("2", 40), 31337, tc.prepared, tc.resolved)
			if err != nil {
				t.Fatal(err)
			}
			err = rejectMalformedSignedResolution878(ctx, s.db)
			if (err != nil) != tc.invalid {
				t.Fatalf("invalid=%v, got error %v", tc.invalid, err)
			}
		})
	}
}
