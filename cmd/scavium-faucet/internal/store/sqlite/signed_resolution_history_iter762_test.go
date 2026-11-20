package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

// A resolved journal entry is durable attribution evidence independently of
// the transactions table. Recovery must not resolve a second claim against it.
func TestResolution762RejectsResolvedJournalCollisionWithoutTransactionRow(t *testing.T) {
	for _, tc := range []struct {
		name         string
		hashConflict bool
	}{
		{name: "same-hash", hashConflict: true},
		{name: "same-signer-chain-nonce", hashConflict: false},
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
			for _, id := range []string{"current-762", "historical-762"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.PrepareSignedTransaction(ctx, "current-762", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
				t.Fatal(err)
			}
			hash := signed.Hash().Hex()
			if !tc.hashConflict {
				hash = "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, "historical-762", hash, payload, signed.Nonce(), from.Hex()); err != nil {
				if !tc.hashConflict || !strings.Contains(err.Error(), "UNIQUE") {
					t.Fatal(err)
				}
				// Database uniqueness itself rejects duplicate transaction hashes.
				var n int
				if e := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='current-762' AND resolved_at IS NULL`).Scan(&n); e != nil || n != 1 {
					t.Fatalf("original journal changed: %d %v", n, e)
				}
				return
			}
			evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
			if err := s.ResolveConfirmedSignedAttempt(ctx, "current-762", evidence); err == nil || !strings.Contains(err.Error(), "conflicting resolved") {
				t.Fatalf("expected resolved journal collision, got %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='current-762'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("request changed: %q %v", status, err)
			}
			var unresolved, txs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='current-762' AND resolved_at IS NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
				t.Fatalf("journal changed: %d %v", unresolved, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='current-762'`).Scan(&txs); err != nil || txs != 0 {
				t.Fatalf("payout changed: %d %v", txs, err)
			}
		})
	}
}
