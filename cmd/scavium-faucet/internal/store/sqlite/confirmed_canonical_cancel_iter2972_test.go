package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type cancelCanonicalRPC2972 struct {
	cancel   context.CancelFunc
	receipt  *types.Receipt
	header   *types.Header
	cancelAt string
}

func (r cancelCanonicalRPC2972) TransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	if r.cancelAt == "receipt" {
		r.cancel()
	}
	if r.cancelAt == "notfound" {
		r.cancel()
		return nil, ethereum.NotFound
	}
	return r.receipt, nil
}
func (r cancelCanonicalRPC2972) HeaderByNumber(_ context.Context, _ *big.Int) (*types.Header, error) {
	if r.cancelAt == "header" {
		r.cancel()
	}
	return r.header, nil
}
func TestCanonicalAudit2972CancellationAfterRPC(t *testing.T) {
	for _, at := range []string{"receipt", "notfound", "header"} {
		t.Run(at, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			var hash, block string
			if err := s.db.QueryRow(`SELECT tx_hash,block_hash FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash, &block); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: common.HexToHash(block), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}
			_, err := s.RunCanonicalAuditCycle2942(ctx, cancelCanonicalRPC2972{cancel: cancel, receipt: receipt, header: &types.Header{Number: big.NewInt(100)}, cancelAt: at}, 1)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancel at %s: %v", at, err)
			}
			var n int
			if err := s.db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='canonical_confirmation_alerts_2940'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Fatal("canceled RPC persisted alert schema")
			}
		})
	}
}

// Iter2973: a canceled recheck must not resolve an existing warning or
// increment its observation count, even if the RPC returned NotFound.
func TestCanonicalAudit2973CanceledRecheckPreservesAlert(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if n, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("initial alert: %d %v", n, err)
	}
	if n, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 0 {
		t.Fatalf("cursor rewind: %d %v", n, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	_, err := s.RunCanonicalAuditCycle2942(canceled, cancelCanonicalRPC2972{cancel: cancel, cancelAt: "notfound"}, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	alerts, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || len(alerts) != 1 || alerts[0].ClaimID != id || alerts[0].Observations != 1 || alerts[0].Status != "missing_receipt" {
		t.Fatalf("canceled recheck changed alert: %+v %v", alerts, err)
	}
	var cursor string
	if err := s.db.QueryRow(`SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err != nil || cursor != "" {
		t.Fatalf("canceled recheck moved cursor: %q %v", cursor, err)
	}
}
