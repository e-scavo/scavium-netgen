package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2024: a cryptographically valid signed journal cannot authorize an Ack
// whose optional transfer fields contradict the actual signed transaction.
func TestAck2024RejectsContradictorySignedTransferEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*domain.Transaction)
	}{
		{"sender", func(tx *domain.Transaction) { tx.From = common.HexToAddress("0x1234") }},
		{"recipient", func(tx *domain.Transaction) { tx.To = common.HexToAddress("0x5678") }},
		{"value", func(tx *domain.Transaction) { tx.ValueWei = big.NewInt(999999) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack-evidence-2024-" + tc.name
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, raw, sender := signedFixture93(t, 7)
			if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			var signed types.Transaction
			if err := signed.UnmarshalBinary(raw); err != nil {
				t.Fatal(err)
			}
			evidence := domain.Transaction{Hash: hash}
			tc.change(&evidence)
			if err := s.Ack(ctx, id, evidence); !errors.Is(err, ErrUnresolvedSignedTransaction) {
				t.Fatalf("contradictory evidence accepted: %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("reservation mutated: %q", status)
			}
			// Iter2025: correct complete evidence must remain acceptable after refusal.
			repaired := domain.Transaction{Hash: hash, From: sender, ValueWei: new(big.Int).Set(signed.Value())}
			if signed.To() != nil {
				repaired.To = *signed.To()
			}
			if err := s.Ack(ctx, id, repaired); err != nil {
				t.Fatalf("repaired Ack: %v", err)
			}
		})
	}
}
