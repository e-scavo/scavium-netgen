package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A previously resolved payout remains part of the durable safety inventory.
// An operator must not obtain a clean preflight while historical nonce evidence
// contradicts itself, even when no unresolved journal rows remain.
func TestRecoveryPreflight887RejectsResolvedNonceCollision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, sender := signedFixture93(t, 71)
	for i, id := range []string{"history887a", "history887b"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
		txHash := hash.Hex()
		if i == 1 {
			txHash = common.HexToHash("0x887").Hex()
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, txHash, signed, 71, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	count := 777
	if _, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count); err == nil || !strings.Contains(err.Error(), "duplicate sender/chain nonce") {
		t.Fatalf("accepted contradictory resolved history: %v", err)
	}
	if count != 777 {
		t.Fatalf("failed inspection published count: %d", count)
	}
	if err := s.inspectRecoveryPreflightInventory424(ctx); err == nil {
		t.Fatal("preflight accepted contradictory resolved history")
	}
}

func TestRecoveryPreflight887RejectsMalformedResolvedSender(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, _ := signedFixture93(t, 72)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('history887c',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('history887c',?,?,72,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, (common.Address{}).Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectSendingRecoveryEvidence(ctx); err == nil || !strings.Contains(err.Error(), "malformed historical identity") {
		t.Fatalf("accepted malformed resolved sender: %v", err)
	}
	if err := s.inspectRecoveryPreflightInventory424(ctx); err == nil {
		t.Fatal("preflight accepted malformed resolved sender")
	}
}
