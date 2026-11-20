package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolution759RejectsCrossClaimJournalConflictsAtomically(t *testing.T) {
	for _, tc := range []struct {
		name         string
		hashConflict bool
	}{
		{name: "same-hash", hashConflict: true},
		{name: "same-signer-chain-nonce"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			from := crypto.PubkeyToAddress(key.PublicKey)
			signed := signedReconciliationTestTx(t, key)
			payload, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"primary-759", "conflict-759"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.PrepareSignedTransaction(ctx, "primary-759", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
				t.Fatal(err)
			}
			otherHash := signed.Hash().Hex()
			if !tc.hashConflict {
				otherHash = "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z')`, "conflict-759", otherHash, payload, signed.Nonce(), from.Hex()); err == nil {
				t.Fatal("conflicting unresolved journal accepted by durable unique constraint")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("journal changed: %d %v", n, err)
			}
			// A rejected duplicate must leave the primary journal and reservation
			// untouched. The legitimate claim must still be resolvable.
			evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
			if err := s.ResolveConfirmedSignedAttempt(ctx, "primary-759", evidence); err != nil {
				t.Fatalf("valid primary resolution blocked after rejected collision: %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='primary-759'`).Scan(&status); err != nil || status != "confirmed" {
				t.Fatalf("primary resolution status: %q %v", status, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("unresolved journal after valid resolution: %d %v", n, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='primary-759'`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("primary transaction after resolution: %d %v", n, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='conflict-759'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("conflicting claim transaction unexpectedly created: %d %v", n, err)
			}
		})
	}
}

func TestResolution759RejectsHistoricalHashReuseAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"primary-history-759", "previous-history-759"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.PrepareSignedTransaction(ctx, "primary-history-759", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,'confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "previous-history-759", signed.Hash().Hex(), from.Hex(), from.Hex(), "1"); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "primary-history-759", evidence); err == nil || !strings.Contains(err.Error(), "already attributed") {
		t.Fatalf("expected historical collision: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='primary-history-759'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status changed: %q %v", status, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='primary-history-759' AND resolved_at IS NULL`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: %d %v", n, err)
	}
}
