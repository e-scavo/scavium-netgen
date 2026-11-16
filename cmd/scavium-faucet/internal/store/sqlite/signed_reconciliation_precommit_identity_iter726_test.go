package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Reinspection must detect a conflict elsewhere in the fresh journal before
// consulting RPC or allowing a terminal write for the selected claim.
func TestReinspect726RejectsUnrelatedCorruptJournalIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	first := signedReconciliationTestTx(t, key)
	otherTo := common.HexToAddress("0x5678")
	otherRaw := types.NewTx(&types.LegacyTx{Nonce: first.Nonce() + 1, GasPrice: big.NewInt(1), Gas: 21000, To: &otherTo, Value: big.NewInt(2)})
	second, err := types.SignTx(otherRaw, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	// Deliberately model a corrupted pre-migration journal with two unresolved
	// attempts. The current uniqueness fence correctly prevents this state in
	// normal operation, so this adversarial fixture must bypass that index.
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	for i, tx := range []*types.Transaction{first, second} {
		claim := []string{"precommit-a", "precommit-b"}[i]
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
			t.Fatal(err)
		}
		signed, err := tx.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,31337,?)`, claim, tx.Hash().Hex(), signed, tx.Nonce(), sender.Hex(), "2026-01-01T00:00:00Z")
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash = ? WHERE claim_id = ?`, common.Hash{}.Hex(), "precommit-b")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.reinspectSignedAttempt(ctx, nil, "precommit-a", 2)
	if err == nil || !strings.Contains(err.Error(), "invalid journal snapshot identity") {
		t.Fatalf("unrelated corrupt identity not rejected: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='precommit-a'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %q: %v", status, err)
	}
}
