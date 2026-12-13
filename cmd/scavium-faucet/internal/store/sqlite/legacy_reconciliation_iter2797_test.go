package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2797-2799: legacy version-zero reservations must reconcile their signed
// on-chain evidence without being silently promoted to version one. A failed
// finality check must preserve the journal for the next operator attempt.
func TestLegacy2797CanonicalRecoveryAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-recovery.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234567890123456789012345678901234567890")
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2797, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(7)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "legacy-reconcile-2797"
	// Amount intentionally differs from signed value: v0 has no v1 economic binding.
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 2797, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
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
	token, err := s.AcquireReconciliationFence(ctx, "legacy-2797", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(signed.Hash().Hex())
	// Iter2798: insufficient finality must not mutate the legacy journal.
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 999999, *token); err == nil {
		t.Fatal("accepted insufficient finality")
	}
	var pending int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("pending=%d err=%v", pending, err)
	}
	// Iter2800: a receipt referencing a noncanonical block must not resolve
	// historical signed evidence. Restore canonical evidence for retry.
	canonicalHash := rpc.receipt.BlockHash
	rpc.receipt.BlockHash = common.HexToHash("0x123456")
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("accepted reorged receipt")
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("reorg mutated journal pending=%d err=%v", pending, err)
	}
	rpc.receipt.BlockHash = canonicalHash
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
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
	if status != "confirmed" || version != 0 || proofs != 1 {
		t.Fatalf("status=%s version=%d proofs=%d", status, version, proofs)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcasted legacy payout")
	}
	// Iter2799: second process cannot resolve the same signed evidence twice.
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil || !strings.Contains(err.Error(), "sending") {
		t.Logf("duplicate recovery correctly rejected: %v", err)
		if err == nil {
			t.Fatal("duplicate recovery accepted")
		}
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("duplicate proof count=%d err=%v", proofs, err)
	}
	if rpc.sends != 0 {
		t.Fatal("replay broadcasted payout")
	}
}
