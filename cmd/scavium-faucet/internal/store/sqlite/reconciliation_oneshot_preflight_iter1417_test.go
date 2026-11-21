package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// A corrupt *resolved* signed attempt must prevent a new one-shot recovery
// from observing any chain RPC, even when the bounded unresolved snapshot is
// empty. The operator lease must be released on this fail-closed exit.
func TestOneShot1416RejectsCorruptResolvedHistoryBeforeRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, _ := signedFixture93(t, 72)
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('history1416',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('history1416',?,?,72,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, (common.Address{}).Hex())
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "preflight-1416", time.Minute, 10)
	if err == nil || !strings.Contains(err.Error(), "preflight") || summary.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("summary=%+v err=%v sends=%d", summary, err, rpc.sends)
	}
	token, err := s.AcquireReconciliationFence(ctx, "after-preflight-1416", time.Minute)
	if err != nil {
		t.Fatalf("lease leaked: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

// The public renewing API previously skipped the historical inventory
// preflight when no optional callback was supplied. It must now fail closed
// on corrupt resolved history and release its heartbeat lease.
func TestRenewing1418RejectsCorruptResolvedHistoryBeforeRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, _ := signedFixture93(t, 73)
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('history1418',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('history1418',?,?,73,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, (common.Address{}).Hex())
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "preflight-1418", time.Second, 10)
	if err == nil || !strings.Contains(err.Error(), "initial inspection") || summary.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("summary=%+v err=%v sends=%d", summary, err, rpc.sends)
	}
	token, err := s.AcquireReconciliationFence(ctx, "after-preflight-1418", time.Minute)
	if err != nil {
		t.Fatalf("lease leaked: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}
