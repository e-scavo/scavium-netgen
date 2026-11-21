package sqlite

import (
	"context"
	"testing"
)

// The durable terminal row is a second ledger representation of the signed
// transaction. A hash match alone must never certify a forged destination,
// sender or amount. Restore each mutation to prove the valid path still works.
func TestFencedConfirmationProofRejectsTerminalTransferDrift1395(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"sender", "from_address", "0x0000000000000000000000000000000000000001"},
		{"destination", "to_address", "0x0000000000000000000000000000000000000002"},
		{"amount", "value_wei", "999999999999"},
		{"noncanonical_amount", "value_wei", "000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.LoadFencedConfirmationProof(ctx, id); err != nil {
				t.Fatalf("baseline: %v", err)
			}
			var original string
			if err := s.db.QueryRowContext(ctx, "SELECT "+tc.column+" FROM transactions WHERE request_id=?", id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE transactions SET "+tc.column+"=? WHERE request_id=?", tc.value, id); err != nil {
				t.Fatal(err)
			}
			if _, err := s.LoadFencedConfirmationProof(ctx, id); err == nil {
				t.Fatal("accepted tampered terminal transfer")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE transactions SET "+tc.column+"=? WHERE request_id=?", original, id); err != nil {
				t.Fatal(err)
			}
			if _, err := s.LoadFencedConfirmationProof(ctx, id); err != nil {
				t.Fatalf("restored proof: %v", err)
			}
		})
	}
}
