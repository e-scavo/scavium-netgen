package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2565-2566: direct SQLite ACK callers must obey the same submission
// boundary as the worker. A failed ACK must roll back both the reservation
// transition and its transaction insert; the original claim stays recoverable.
func TestAck2565SubmissionEvidenceAtomicRollback(t *testing.T) {
	now := time.Now().UTC().Add(-time.Second)
	cases := []struct {
		name    string
		mutate  func(*domain.Transaction)
		message string
	}{
		{"premature-block", func(tx *domain.Transaction) { tx.BlockNumber = 1 }, "mined block"},
		{"premature-gas", func(tx *domain.Transaction) { tx.GasUsed = 21000 }, "mined block"},
		{"created-only", func(tx *domain.Transaction) { tx.UpdatedAt = time.Time{} }, "both present"},
		{"updated-only", func(tx *domain.Transaction) { tx.CreatedAt = time.Time{} }, "both present"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := "ack2565"
			if _, err := s.CreateClaim(ctx, testClaim(claim)); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			tx := domain.Transaction{Hash: common.HexToHash("0x2565"), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			tc.mutate(&tx)
			if err := s.Ack(ctx, claim, tx); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected %q rejection, got %v", tc.message, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil || count != 0 {
				t.Fatalf("transactions=%d err=%v", count, err)
			}
			// After the rejected evidence, the same durable reservation can
			// still be acknowledged with a valid submission witness.
			tx.BlockNumber, tx.GasUsed, tx.CreatedAt, tx.UpdatedAt = 0, 0, now, now
			if err := s.Ack(ctx, claim, tx); err != nil {
				t.Fatalf("valid retry: %v", err)
			}
		})
	}
}
