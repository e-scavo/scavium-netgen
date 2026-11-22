package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1729: Ack must never promote a corrupted sending reservation to sent,
// including dry-run acknowledgements without a transaction hash.
func TestAck1729RejectsCorruptSendingEvidenceAtomically(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"zero-amount", "amount_wei", "0"},
		{"noncanonical-amount", "amount_wei", "001"},
		{"negative-retries", "retry_count", "-1"},
		{"future-created", "created_at", time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339Nano)},
		{"future-updated", "updated_at", time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339Nano)},
		{"malformed-created", "created_at", "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("ack1729")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			switch tc.column {
			case "amount_wei":
				_, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id='ack1729'`, tc.value)
				if err != nil {
					t.Fatal(err)
				}
			case "retry_count":
				_, err := s.db.ExecContext(ctx, `UPDATE requests SET retry_count=? WHERE id='ack1729'`, tc.value)
				if err != nil {
					t.Fatal(err)
				}
			case "created_at":
				_, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id='ack1729'`, tc.value)
				if err != nil {
					t.Fatal(err)
				}
			case "updated_at":
				_, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id='ack1729'`, tc.value)
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Ack(ctx, "ack1729", domain.Transaction{}); err == nil {
				t.Fatal("corrupt sending evidence acknowledged")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack1729'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='ack1729'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("transactions=%d err=%v", n, err)
			}
		})
	}
}
