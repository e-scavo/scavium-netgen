package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter1149: the durable journal deliberately permits only one unresolved
// signed attempt globally. Do not weaken that invariant to manufacture a
// multi-claim recovery fixture: competing processes must preserve it.
func TestFence1149GlobalUnresolvedSingletonSurvivesProcessRecovery(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim("multi-1149-b")); err != nil {
		t.Fatal(err)
	}

	// A second valid signed attempt must be rejected before any process starts.
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	tx := types.NewTx(&types.LegacyTx{Nonce: 21, To: &to, Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	insert := func() error {
		_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, "multi-1149-b", signed.Hash().Hex(), raw, 21, crypto.PubkeyToAddress(key.PublicKey).Hex(), 31337, "2026-01-01T00:00:00Z")
		return err
	}
	if err := insert(); err == nil {
		t.Fatal("second unresolved signed attempt accepted")
	}
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	child := startBlockedProcess1144(t, path)
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	if err := insert(); err == nil {
		t.Fatal("second attempt inserted while another process owns reconciliation")
	}
	assertPendingWithoutProof320(t, s, id)
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("expected killed operator")
	}
	time.Sleep(1400 * time.Millisecond)
	if err := insert(); err == nil {
		t.Fatal("SIGKILL alone must not permit another unresolved signed attempt")
	}
	token, err := s.AcquireReconciliationFence(ctx, "singleton-successor-1149", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	resolveAfterKill1085(t, s, id, *token)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id='multi-1149-b'`); err != nil {
		t.Fatal(err)
	}
	if err := insert(); err != nil {
		t.Fatalf("next signed attempt rejected after first resolution: %v", err)
	}
	assertPendingWithoutProof320(t, s, "multi-1149-b")
	// Iter1150: the next signed attempt is recoverable under the successor
	// generation, without a second broadcast or duplicate confirmation.
	resolveAfterKill1085(t, s, "multi-1149-b", *token)
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}
