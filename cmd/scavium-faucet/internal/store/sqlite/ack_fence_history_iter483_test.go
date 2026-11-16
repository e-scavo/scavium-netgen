package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter483: an active operator lease must block acknowledgements, preserving
// the sending reservation and its signed evidence until reconciliation ends.
func TestAck483ReconciliationFenceBlocksMutation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('ack-fence-483',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	lease, err := s.AcquireReconciliationFence(ctx, "operator-483", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, "ack-fence-483", domain.Transaction{}); !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("ack during lease: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack-fence-483'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%s err=%v", status, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, "ack-fence-483", domain.Transaction{}); err != nil {
		t.Fatalf("ack after release: %v", err)
	}
}

func TestAck483RejectsResolvedHistoryMismatch(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-resolved-483"
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	hash, signed, addr := signedFixture93(t, 91)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 91, addr, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: common.HexToHash("0xdead")}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("mismatched resolved history: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%s err=%v", status, err)
	}
}

func TestAck483InvalidInputsFailClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var nilStore *Store
	if err := nilStore.Ack(context.Background(), "x", domain.Transaction{}); err == nil {
		t.Fatal("nil store accepted")
	}
	if err := s.Ack(nil, "x", domain.Transaction{}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Ack(ctx, "x", domain.Transaction{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
	if err := s.Ack(context.Background(), "missing", domain.Transaction{}); err == nil {
		t.Fatal("missing claim acknowledged")
	}
}
