package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2002: Ack must never resolve a journal with malformed durable time
// evidence. Each case is independently committed, then repaired and retried.
func TestAck2002RejectsCorruptSignedJournalTimestamps(t *testing.T) {
	cases := []struct {
		name, column string
		bad          any
	}{
		{"prepared blob", "prepared_at", []byte("2026-01-01T00:00:00Z")},
		{"prepared offset", "prepared_at", "2026-01-01T01:00:00+01:00"},
		{"prepared malformed", "prepared_at", "not-a-date"},
		{"resolved blob", "resolved_at", []byte("2026-01-01T00:00:00Z")},
		{"resolved offset", "resolved_at", "2026-01-01T01:00:00+01:00"},
		{"resolved malformed", "resolved_at", "not-a-date"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack-journal-2002"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			var original any
			if err := s.db.QueryRowContext(ctx, `SELECT `+tc.column+` FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id=?`, tc.bad, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
				t.Fatalf("corrupt journal accepted: %v", err)
			}
			var status string
			var unresolved int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("mutated status %q", status)
			}
			if tc.column == "prepared_at" && unresolved != 1 {
				t.Fatalf("resolved signed attempt unexpectedly: %d", unresolved)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id=?`, original, id); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("repaired journal: %v", err)
			}
		})
	}
}

// Iter2003: a resolved journal predating its own preparation is contradictory
// evidence even when both timestamps are valid canonical UTC TEXT.
func TestAck2003RejectsResolutionBeforePreparation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-journal-2003"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2020-01-01T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("accepted contradictory chronology: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("mutated claim: %s", status)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired chronology: %v", err)
	}
}
