package sqlite

import (
	"context"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2674: a fresh sender process must not broadcast a different claim
// while a prior process has a signed attempt awaiting canonical recovery.
type guardedRPC2674 struct {
	*sqliteCrashRPC944
	broadcasts int
	nextNonce  uint64
}

func (r *guardedRPC2674) PendingNonceAt(context.Context, common.Address) (uint64, error) {
	return r.nextNonce, nil
}
func (r *guardedRPC2674) NonceAt(context.Context, common.Address, *big.Int) (uint64, error) {
	return r.nextNonce, nil
}

func (r *guardedRPC2674) SendTransaction(context.Context, *types.Transaction) error {
	r.broadcasts++
	return nil
}

// Iter2672: model remote RPC acceptance followed by loss of the caller process
// before Send returns and before worker ACK. The durable journal, not the
// caller's volatile acknowledgement, must control recovery after restart.
type acceptedThenKilled2672 struct {
	*sqliteCrashRPC944
	marker string
}

func (r *acceptedThenKilled2672) SendTransaction(_ context.Context, tx *types.Transaction) error {
	if err := os.WriteFile(r.marker, []byte(tx.Hash().Hex()), 0600); err != nil {
		return err
	}
	select {} // parent SIGKILLs the caller after the simulated RPC acceptance
}
func TestSender2672AcceptedChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2672_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2672_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &acceptedThenKilled2672{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: "accepted-2672"}, marker: os.Getenv("SCAVIUM_2672_MARKER")}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c := testClaim("accepted-2672")
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = sender.Send(context.Background(), c)
	t.Fatalf("unexpected return after RPC acceptance: %v", err)
}
func TestSender2672SIGKILLAfterSimulatedRPCAcceptance(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires SIGKILL")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "state.db")
	marker := filepath.Join(dir, "accepted")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	c := testClaim("accepted-2672")
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSender2672AcceptedChild$")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "SCAVIUM_2672_CHILD=yes", "SCAVIUM_2672_DB="+path, "SCAVIUM_2672_MARKER="+marker)
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var hash string
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if raw, e := os.ReadFile(marker); e == nil {
			hash = string(raw)
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if hash == "" {
		t.Fatal("simulated acceptance checkpoint not reached")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var durable string
	if err = s.db.QueryRowContext(ctx, "SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL", c.ID).Scan(&durable); err != nil {
		t.Fatal(err)
	}
	if durable != hash {
		t.Fatalf("RPC accepted hash %s differs from journal %s", hash, durable)
	}
	recovery913Counts(t, s, c.ID, 0, 1)
	// Iter2674: simulate a newly started production sender against the same
	// durable SQLite journal, before any RPC confirmation or ACK is available.
	second := testClaim("second-2674")
	second.TokenType = domain.TokenTypeNative
	second.Address = common.HexToAddress("0x2234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", second.ID); err != nil {
		t.Fatal(err)
	}
	signer2674, signErr := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if signErr != nil {
		t.Fatal(signErr)
	}
	rpc2674 := &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: second.ID}, nextNonce: 47}
	fresh := chain.NewEthSender(rpc2674, signer2674, 31337, chain.GasPolicy{})
	fresh.SetJournal(s)
	fresh.RequireDurableLiveSafety()
	if _, sendErr := fresh.Send(ctx, second); !errors.Is(sendErr, ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(sendErr) {
		t.Fatalf("second process must fail closed on unresolved attempt: %v", sendErr)
	}
	if rpc2674.broadcasts != 0 {
		t.Fatalf("second process broadcast %d transactions", rpc2674.broadcasts)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE requests SET status='queued' WHERE id=?", second.ID); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, c.ID, 0, 1)
	// The crashed sender left a durable broadcast barrier. The current
	// recovery contract requires canonical on-chain proof before acquiring
	// the reconciliation lease; SIGKILL alone never authorizes takeover.
	proofHeader := &types.Header{Number: big.NewInt(10)}
	proofReceipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockNumber: big.NewInt(10), BlockHash: proofHeader.Hash(), Status: types.ReceiptStatusSuccessful}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: proofReceipt, header: proofHeader, head: 12}, 3); err != nil {
		t.Fatalf("canonical barrier recovery: %v", err)
	}
	// Reconciliation must fail closed if the provider cannot supply canonical proof.
	unavailable := recovery913Canonical(hash)
	unavailable.receipt = nil
	unavailable.receiptErr = context.DeadlineExceeded
	if err = recovery914RunWithStableLease(s, unavailable, "accepted2672-unavailable"); err == nil {
		t.Fatal("unavailable RPC must not ACK")
	}
	recovery913Counts(t, s, c.ID, 0, 1)
	canonical := recovery913Canonical(hash)
	if err = recovery914RunWithStableLease(s, canonical, "accepted2672-canonical"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, c.ID, 1, 0)
	if canonical.sends != 0 {
		t.Fatal("canonical recovery retransmitted accepted payment")
	}
	// Iter2675: after the canonical ACK has durably resolved the old attempt,
	// a new sender can prepare and submit a distinct claim; the journal is not
	// permanently wedged by the earlier process death.
	rpc2674.nextNonce = 48 // canonical first payment consumed nonce 47
	freshAfter := chain.NewEthSender(rpc2674, signer2674, 31337, chain.GasPolicy{})
	freshAfter.SetJournal(s)
	freshAfter.RequireDurableLiveSafety()
	if _, err = s.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", second.ID); err != nil {
		t.Fatal(err)
	}
	if _, sendErr := freshAfter.Send(ctx, second); sendErr != nil {
		t.Fatalf("new payment after canonical ACK: %v", sendErr)
	}
	if rpc2674.broadcasts != 1 {
		t.Fatalf("expected one post-ACK broadcast, got %d", rpc2674.broadcasts)
	}
	// Iter2677: the second broadcast is not an implicit ACK. A third sender
	// must remain blocked until canonical reconciliation of this new hash.
	third := testClaim("third-2677")
	third.TokenType = domain.TokenTypeNative
	third.Address = common.HexToAddress("0x3234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, third); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", third.ID); err != nil {
		t.Fatal(err)
	}
	rpc2674.nextNonce = 49
	// Iter2678: use a separate SQLite connection, as a restarted worker
	// would, instead of relying on state cached in the original Store.
	reopened2678, reopenErr := Open(path)
	if reopenErr != nil {
		t.Fatal(reopenErr)
	}
	defer reopened2678.Close()
	thirdSender := chain.NewEthSender(rpc2674, signer2674, 31337, chain.GasPolicy{})
	thirdSender.SetJournal(reopened2678)
	thirdSender.RequireDurableLiveSafety()
	if _, sendErr := thirdSender.Send(ctx, third); !errors.Is(sendErr, ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(sendErr) {
		t.Fatalf("third payment must wait for second durable ACK: %v", sendErr)
	}
	if rpc2674.broadcasts != 1 {
		t.Fatalf("unresolved second payout permitted duplicate broadcast: %d", rpc2674.broadcasts)
	}

}
