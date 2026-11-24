package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2158: a signed attempt can own a payment before its transaction row
// exists. A different sending claim must not Ack that hash, including a
// case-variant journal hash or an already-resolved journal entry.
func TestAck2158RejectsOtherClaimSignedHash(t *testing.T) {
	for _, resolved := range []bool{false, true} {
		name := "unresolved"
		if resolved {
			name = "resolved"
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 7)
			const owner = "signed-owner-2158"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, owner, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, owner, hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, "0x"+strings.ToUpper(hash.Hex()[2:]), owner); err != nil {
				t.Fatal(err)
			}
			if resolved {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, time.Now().UTC().Format(time.RFC3339Nano), owner); err != nil {
					t.Fatal(err)
				}
			}
			const candidate = "unsigned-candidate-2158"
			if _, err := s.CreateClaim(ctx, testClaim(candidate)); err != nil {
				t.Fatal(err)
			}
			// Direct Ack must defend itself even when a legacy caller bypasses
			// the normal dequeue inventory gates. The journal is durable.
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, candidate); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			evidence := domain.Transaction{Hash: hash, Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			if err := s.Ack(ctx, candidate, evidence); err == nil {
				t.Fatal("Ack stole a payment reserved by a signed journal")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, candidate).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("partial Ack: %s", status)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, candidate).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("partial transaction insert: %d", count)
			}
		})
	}
}

// Iter2159: historical SQLite BLOB hash storage must not bypass ownership
// checks by exploiting the TEXT-only representation expected by normal
// signed preparation. This test also covers the exact case-variant hash.
func TestAck2159RejectsBlobSignedHashOwnership(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, sender := signedFixture93(t, 9)
	const owner = "blob-signed-owner-2159"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, owner, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, owner, hash, signed, 9, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=?,resolved_at=? WHERE claim_id=?`, []byte("0x"+strings.ToUpper(hash.Hex()[2:])), time.Now().UTC().Format(time.RFC3339Nano), owner); err != nil {
		t.Fatal(err)
	}
	const candidate = "blob-candidate-2159"
	if _, err := s.CreateClaim(ctx, testClaim(candidate)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, candidate); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := s.Ack(ctx, candidate, domain.Transaction{Hash: hash, Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}); err == nil {
		t.Fatal("Ack stole a BLOB-encoded signed hash")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, candidate).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("partial Ack: %s", status)
	}
}
