package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2801-2803: exercise the historical v0 contract at the observation/commit
// boundary, not merely at the one-shot reconciler. The old economic reservation
// must survive a reorg, a reverted receipt and a database restart without a
// second broadcast, then resolve only against fresh canonical evidence.
func TestLegacy2801ReorgBetweenObservationAndCommitAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-reorg-boundary.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234567890123456789012345678901234567890")
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2801, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(7)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "legacy-reorg-boundary-2801"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 2801, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "legacy-2801", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	original := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("legacy-2802-reorg")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: original, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: original.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	if !observed.Chain.Confirmed {
		t.Fatal("expected initial confirmation")
	}
	// Iter2801: the canonical header changes after durable observation.
	rpc.header = replacement
	if err = s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, observed, oid); err == nil {
		t.Fatal("accepted stale observation after reorg")
	}
	assertPendingWithoutProof320(t, s, claim)
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fence, err = s.AcquireReconciliationFence(ctx, "legacy-2802", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// Iter2802: a deeply finalized but reverted canonical receipt cannot pay.
	rpc.receipt = &types.Receipt{TxHash: signed.Hash(), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed, GasUsed: 21000}
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
		t.Fatal("accepted reverted receipt")
	}
	assertPendingWithoutProof320(t, s, claim)
	// Iter2803: a fresh successful canonical receipt resolves exactly once.
	rpc.receipt.Status = types.ReceiptStatusSuccessful
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatal(err)
	}
	var status string
	var version, proofs int
	if err = s.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || version != 0 || proofs != 1 || rpc.sends != 0 {
		t.Fatalf("status=%s version=%d proofs=%d sends=%d", status, version, proofs, rpc.sends)
	}
}
