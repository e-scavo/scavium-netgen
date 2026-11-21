package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolution1098FencedCalldataIntrinsicRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	to := common.HexToAddress("0x1234")
	raw := types.NewTx(&types.LegacyTx{Nonce: 9, GasPrice: big.NewInt(1), Gas: 50000, To: &to, Value: big.NewInt(1), Data: []byte{0, 1, 2}})
	signed, err := types.SignTx(raw, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	id := "calldata1098"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "calldata-owner-1098", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: signed.Hash(), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, Confirmations: 3, GasUsed: 21035}
	result, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, proof.Hash.Hex(), fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	obs, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ResolveConfirmedSignedAttemptFenced(ctx, id, obs, *fence, proof); err == nil {
		t.Fatal("fenced accepted sub-intrinsic calldata receipt")
	}
	assertPendingWithoutProof320(t, s, id)
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial confirmation %d: %v", n, err)
	}
	proof.GasUsed = 21036
	if err = s.ResolveConfirmedSignedAttemptFenced(ctx, id, obs, *fence, proof); err != nil {
		t.Fatalf("valid receipt after rollback: %v", err)
	}
}
