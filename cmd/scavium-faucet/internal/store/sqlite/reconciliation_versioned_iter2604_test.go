package sqlite

import (
	"context"
	"math/big"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2604: exercise canonical RPC reconciliation against a version-1 signed
// reservation, rather than relying on historical unversioned fixtures.
func TestRecovery2604VersionedCanonicalRestartExactlyOnce(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 19, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "versioned-recovery-2604"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 19, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	token, err := successor.AcquireReconciliationFence(ctx, "recovery-2604", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(signed.Hash().Hex())
	if err := successor.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery unexpectedly broadcast a payout")
	}
	var proofs, pending, version int
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 || version != 1 {
		t.Fatalf("proofs=%d pending=%d version=%d", proofs, pending, version)
	}
	if err := successor.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("replay accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("replay broadcast a payout")
	}
}

// Iter2605: a lost process acknowledgement after the reconciliation commit
// must not authorize a second confirmation of the versioned payout.
func TestRecovery2605VersionedCommittedLostResponse(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 20, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	const claim = "versioned-recovery-2605"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, claim, to.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 20, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "lost-response-2605", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery815CommitAckLostChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_815_CHILD=1", "SCAVIUM_RECOVERY_815_DB="+path, "SCAVIUM_RECOVERY_815_CLAIM="+claim, "SCAVIUM_RECOVERY_815_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_815_OWNER="+token.Owner, "SCAVIUM_RECOVERY_815_EXP="+token.ExpiresAt.Format(time.RFC3339Nano))
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "RECOVERY815_COMMITTED_ACK_LOST") {
		t.Fatalf("expected process exit after commit: %v %s", err, output)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var proofs, pending, version int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if proofs != 1 || pending != 0 || version != 1 {
		t.Fatalf("proofs=%d pending=%d version=%d", proofs, pending, version)
	}
	rpc := recovery913Canonical(signed.Hash().Hex())
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("replay after lost response accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("replay broadcast payout")
	}
}
