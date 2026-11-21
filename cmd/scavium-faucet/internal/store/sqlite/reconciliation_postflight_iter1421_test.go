package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// A canonical RPC callback may overlap a separate SQLite writer. The initial
// inventory inspection cannot certify historical evidence modified afterwards.
type postflightMutationRPC1421 struct {
	*reconciliationRPC86
	mutate func() error
	called bool
}

func (r *postflightMutationRPC1421) ChainID(ctx context.Context) (*big.Int, error) {
	if !r.called {
		r.called = true
		if err := r.mutate(); err != nil {
			return nil, err
		}
	}
	return r.reconciliationRPC86.ChainID(ctx)
}

func TestRecoveryPostflight1421RejectsHistoryCorruptedDuringRPC(t *testing.T) {
	for _, renewing := range []bool{false, true} {
		name := "once"
		if renewing {
			name = "renewing"
		}
		t.Run(name, func(t *testing.T) {
			s, _ := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 1421)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('historical1421',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('historical1421',?,?,1421,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.inspectRecoveryPreflightInventory424(ctx); err != nil {
				t.Fatalf("fixture preflight: %v", err)
			}
			rpc := &postflightMutationRPC1421{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, mutate: func() error {
				_, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=? WHERE claim_id='historical1421'`, (common.Address{}).Hex())
				return err
			}}
			var err error
			if renewing {
				_, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "postflight-renew-1421", time.Second, 1)
			} else {
				_, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "postflight-once-1421", time.Minute, 1)
			}
			if !rpc.called {
				t.Fatal("RPC mutation hook was not reached")
			}
			if err == nil || !(strings.Contains(err.Error(), "postflight") || strings.Contains(err.Error(), "recheck sending inventory")) {
				t.Fatalf("expected postflight rejection, got %v", err)
			}
			if rpc.sends != 0 {
				t.Fatal("unexpected broadcast")
			}
			token, acquireErr := s.AcquireReconciliationFence(ctx, "after-postflight-1421", time.Second)
			if acquireErr != nil {
				t.Fatalf("lease not released: %v", acquireErr)
			}
			if releaseErr := s.ReleaseReconciliationFence(ctx, *token); releaseErr != nil {
				t.Fatal(releaseErr)
			}
		})
	}
}
