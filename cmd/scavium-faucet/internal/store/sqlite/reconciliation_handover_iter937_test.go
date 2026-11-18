package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The callback executes during the second RPC receipt inspection, after the
// first observation has been durably recorded. This models a different process
// taking over the reconciliation fence before the final SQLite commit.
type handoverRPC937 struct {
	*reconciliationRPC86
	receiptReads int
	onSecond     func() error
	secondErr    error
}

func (r *handoverRPC937) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.receiptReads++
	if r.receiptReads == 2 {
		if r.onSecond != nil {
			if err := r.onSecond(); err != nil {
				return nil, err
			}
		}
		if r.secondErr != nil {
			return nil, r.secondErr
		}
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func TestRecovery937FenceHandoverAndSecondRPCFailureFailClosed(t *testing.T) {
	for _, scenario := range []string{"fence-handover", "second-rpc-uncertain"} {
		t.Run(scenario, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			var hash string
			if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &handoverRPC937{reconciliationRPC86: &reconciliationRPC86{
				chainID: 31337, height: 105, header: header,
				receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000},
			}}
			token, err := s.AcquireReconciliationFence(ctx, "worker-937", time.Minute)
			var successor *ReconciliationFence
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "fence-handover" {
				rpc.onSecond = func() error {
					if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
						return err
					}
					next, err := s.AcquireReconciliationFence(ctx, "successor-937", time.Minute)
					if err != nil {
						return err
					}
					successor = next
					if next.Generation <= token.Generation {
						return errors.New("successor did not advance fence generation")
					}
					return nil
				}
			} else {
				rpc.secondErr = errors.New("ambiguous second receipt read")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
				t.Fatal("recovery confirmed after fence handover or uncertain second RPC read")
			}
			if rpc.receiptReads < 2 {
				t.Fatalf("expected two receipt reads, got %d", rpc.receiptReads)
			}
			if rpc.sends != 0 {
				t.Fatalf("recovery broadcast %d times", rpc.sends)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var resolved int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&resolved); err != nil || resolved != 0 {
				t.Fatalf("resolved attempts=%d err=%v", resolved, err)
			}
			var proofs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 0 {
				t.Fatalf("confirmations=%d err=%v", proofs, err)
			}
			// Force a physical SQLite reopen to model process restart. The
			// observation and unresolved journal must survive this boundary.
			var dbPath string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&dbPath); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			s = reopened
			defer reopened.Close()
			// Once a new owner has a valid token (or the RPC is healthy again),
			// the durable attempt must be recoverable exactly once without a send.
			recoveryToken := token
			if successor != nil {
				recoveryToken = successor
			}
			cleanRPC := &reconciliationRPC86{chainID: 31337, height: 105, header: header,
				receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, cleanRPC, claim, 3, *recoveryToken); err != nil {
				t.Fatalf("canonical recovery after interruption: %v", err)
			}
			if cleanRPC.sends != 0 {
				t.Fatal("canonical recovery rebroadcast payout")
			}
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
				t.Fatalf("recovered status=%q err=%v", status, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("recovered proofs=%d err=%v", proofs, err)
			}
			// Repeated or stale recovery must not create a second proof.
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, cleanRPC, claim, 3, *token); err == nil {
				t.Fatal("accepted duplicate or stale recovery")
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("duplicate confirmation proofs=%d err=%v", proofs, err)
			}

		})
	}
}
