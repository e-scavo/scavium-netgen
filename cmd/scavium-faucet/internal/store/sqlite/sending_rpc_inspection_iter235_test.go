package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type recoveryRPC235 struct {
	chain.ChainClient
	receipt    *types.Receipt
	receiptErr error
	height     uint64
}

func (*recoveryRPC235) ChainID(context.Context) (*big.Int, error) { return big.NewInt(31337), nil }
func (r *recoveryRPC235) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return r.receipt, r.receiptErr
}
func (r *recoveryRPC235) BlockNumber(context.Context) (uint64, error) { return r.height, nil }
func (*recoveryRPC235) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return nil, nil
}

func setupSendingRPC235(t *testing.T) (*Store, string) {
	t.Helper()
	ctx := context.Background()
	s := openTempStore(t)
	claim := testClaim("rpc-inspection-235")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 9, To: &to, Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, claim.ID, signed.Hash().Hex(), raw, 9, crypto.PubkeyToAddress(key.PublicKey).Hex(), 31337, "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	return s, claim.ID
}
func TestInspectUnresolvedSendingOnChain235(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	out, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2)
	if err != nil || out == nil || out.Chain.ReceiptFound || out.Chain.Confirmed || out.Chain.Reverted {
		t.Fatalf("unexpected result: %+v %v", out, err)
	}
}
func TestInspectUnresolvedSendingOnChainRejectsTamperedPayload236(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET signed_tx=x'010203'`); err == nil {
		t.Fatal("signed payload mutation accepted")
	}
	if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2); err != nil {
		t.Fatalf("immutable journal damaged by rejected mutation: %v", err)
	}
}
func TestInspectUnresolvedSendingOnChainRejectsUnsafeState237(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"missing-journal", "DELETE FROM signed_transaction_attempts"},
		{"resolved", "UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z'"},
		{"non-sending", "UPDATE requests SET status='queued'"},
		{"hash-mismatch", "UPDATE signed_transaction_attempts SET tx_hash='0x0000000000000000000000000000000000000000000000000000000000000001'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			if _, err := s.db.Exec(tc.query); err != nil {
				// Immutable versioned journals reject deletion and identity edits.
				if tc.name != "missing-journal" && tc.name != "hash-mismatch" {
					t.Fatal(err)
				}
				if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2); err != nil {
					t.Fatalf("rejected mutation damaged journal: %v", err)
				}
				return
			}
			if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2); err == nil {
				t.Fatal("unsafe state accepted")
			}
		})
	}
}
func TestInspectUnresolvedSendingOnChainRequiresCanonicalRPC238(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), nil, id, 2); err == nil {
		t.Fatal("nil RPC accepted")
	}
	if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 0); err == nil {
		t.Fatal("zero confirmations accepted")
	}
}

type nonCanonicalRPC238 struct{ chain.ChainClient }

func TestInspectUnresolvedSendingOnChainRejectsNonCanonicalClient238(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := nonCanonicalRPC238{ChainClient: &recoveryRPC235{receiptErr: ethereum.NotFound}}
	if _, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2); err == nil {
		t.Fatal("accepted RPC without canonical header support")
	}
}

// mutationRPC239 simulates a concurrent writer between the SQLite preflight
// and the RPC response. An observation of the old journal must be discarded.
type mutationRPC239 struct {
	*recoveryRPC235
	mutate func() error
}

func (r *mutationRPC239) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if r.mutate != nil {
		if err := r.mutate(); err != nil {
			return nil, err
		}
	}
	return r.recoveryRPC235.TransactionReceipt(ctx, hash)
}
func TestInspectUnresolvedSendingOnChainRejectsConcurrentJournalMutation239(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"payload", "UPDATE signed_transaction_attempts SET signed_tx=x'010203'"},
		{"resolved", "UPDATE signed_transaction_attempts SET resolved_at='2026-01-03T00:00:00Z'"},
		{"claim-status", "UPDATE requests SET status='queued'"},
		{"claim-timestamp", "UPDATE requests SET updated_at='2026-01-04T00:00:00Z'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			rpc := &mutationRPC239{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}, mutate: func() error { _, err := s.db.Exec(tc.sql); return err }}
			if out, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2); err == nil || out != nil {
				t.Fatalf("accepted concurrent mutation: %+v %v", out, err)
			}
		})
	}
}
func TestInspectUnresolvedSendingOnChainStableAfterRPC240(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &mutationRPC239{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}, mutate: func() error { return nil }}
	out, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2)
	if err != nil || out == nil || out.Chain.ReceiptFound {
		t.Fatalf("stable inspection rejected: %+v %v", out, err)
	}
}

// Iter252-254: refuse an RPC provider that switches networks while inspecting.
type switchingChainRPC254 struct {
	*recoveryRPC235
	reads       int
	switchAfter int
}

func (r *switchingChainRPC254) ChainID(context.Context) (*big.Int, error) {
	r.reads++
	if r.switchAfter > 0 && r.reads >= r.switchAfter {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func TestInspectSendingRejectsRPCNetworkSwitch254(t *testing.T) {
	for _, switchAfter := range []int{1, 2, 3} {
		s, id := setupSendingRPC235(t)
		rpc := &switchingChainRPC254{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}, switchAfter: switchAfter}
		if out, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2); err == nil || out != nil {
			t.Fatalf("network switch at read %d accepted: %+v %v", switchAfter, out, err)
		}
		s.Close()
	}
}
