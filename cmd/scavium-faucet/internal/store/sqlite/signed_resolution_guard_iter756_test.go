package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolution756RejectsInvalidOperatorBoundaries(t *testing.T) {
	var nilStore *Store
	if err := nilStore.ResolveConfirmedSignedAttempt(context.Background(), "x", chain.SignedAttemptInspection{}); err == nil {
		t.Fatal("nil store accepted")
	}
	s := openTempStore(t)
	defer s.Close()
	if err := s.ResolveConfirmedSignedAttempt(nil, "x", chain.SignedAttemptInspection{}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ResolveConfirmedSignedAttempt(ctx, "x", chain.SignedAttemptInspection{}); err != context.Canceled {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestResolution756RejectsPreexistingTransactionAtomically(t *testing.T) {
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
	claimID := "guard-756"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claimID, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claimID, signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,'sent','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claimID, signed.Hash().Hex(), from.Hex(), from.Hex(), "1"); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err := s.ResolveConfirmedSignedAttempt(ctx, claimID, evidence); err == nil || !strings.Contains(err.Error(), "already has") {
		t.Fatalf("preexisting transaction not rejected: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("request mutated: %q %v", status, err)
	}
	var unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("journal mutated: %d %v", unresolved, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("transaction rows changed: %d %v", count, err)
	}
}
