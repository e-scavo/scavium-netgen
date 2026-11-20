package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/ethereum/go-ethereum/crypto"
)

// A claim cannot be confirmed while its own durable journal has a prior
// resolved entry, even when exactly one unresolved entry remains.
func TestResolution927SameClaimResolvedHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('claim927',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "claim927", signed.Hash(), raw, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	// The BLOB alias intentionally violates the TEXT foreign-key identity.
	// Disable FK enforcement on the single test connection only while
	// constructing the corrupted legacy row; production keeps FKs enabled.
	s.db.SetMaxOpenConns(1)
	if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',?,99,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, []byte("claim927"), raw, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "claim927", evidence); err == nil {
		t.Fatal("accepted second journal entry for same claim")
	}
	assertResolution927Unchanged(t, s, "claim927")
}

// A BLOB request_id in an already-persisted payout is still the same claim.
func TestResolution927BlobHistoricalPayout(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('claim927',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "claim927", signed.Hash(), raw, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,'0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',?,?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, []byte("claim927"), from.Hex(), from.Hex()); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "claim927", evidence); err == nil {
		t.Fatal("accepted BLOB historical payout identity")
	}
	assertResolution927Unchanged(t, s, "claim927")
}

func assertResolution927Unchanged(t *testing.T, s *Store, id string) {
	t.Helper()
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %q: %v", status, err)
	}
	var unresolved int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("journal mutated: %d: %v", unresolved, err)
	}
}
