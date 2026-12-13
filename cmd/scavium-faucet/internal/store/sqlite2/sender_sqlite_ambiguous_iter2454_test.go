package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2454: a provider may accept the exact signed payload and then lose its
// response. Exercise the production sender, durable SQLite journal and offline
// reconciliation together, rather than substituting an in-memory journal.
type ambiguousSQLiteRPC2454 struct {
	*sqliteCrashRPC944
	calls    int
	accepted common.Hash
}

func (r *ambiguousSQLiteRPC2454) SendTransaction(_ context.Context, tx *types.Transaction) error {
	r.calls++
	r.accepted = tx.Hash()
	return errors.New("RPC connection lost after accepting signed transaction")
}
func TestSender2454SQLiteAmbiguousRPCRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ambiguous.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	claim := "ambiguous-2454"
	c := testClaim(claim)
	c.TokenType = "native"
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = sender.Send(ctx, c)
	if !chain.IsBroadcastUncertain(err) || rpc.calls != 1 || rpc.accepted == (common.Hash{}) {
		t.Fatalf("ambiguous send: err=%v calls=%d hash=%s", err, rpc.calls, rpc.accepted)
	}
	if _, err = sender.Send(ctx, c); !chain.IsSenderBlocked(err) && !chain.IsBroadcastUncertain(err) {
		t.Fatalf("replay not blocked: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("duplicate broadcast: %d", rpc.calls)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var raw []byte
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT signed_tx,tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&raw, &hash); err != nil {
		t.Fatal(err)
	}
	signed := new(types.Transaction)
	if err = signed.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	if hash != rpc.accepted.Hex() || signed.Hash() != rpc.accepted {
		t.Fatalf("signed journal identity lost: %s vs %s", hash, rpc.accepted)
	}
	recovery913Counts(t, s, claim, 0, 1)
	// Iter2455: a freshly constructed sender after process restart must not
	// sign or broadcast a second payout while the previous signed attempt is
	// unresolved. The durable SQLite journal is the cross-process authority.
	restartedRPC := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}}
	restarted := chain.NewEthSender(restartedRPC, signer, 31337, chain.GasPolicy{})
	restarted.SetJournal(s)
	restarted.RequireDurableLiveSafety()
	_, restartErr := restarted.Send(ctx, c)
	if restartErr == nil || restartedRPC.calls != 0 {
		t.Fatalf("restart bypassed unresolved durable journal: err=%v broadcasts=%d", restartErr, restartedRPC.calls)
	}
	recovery913Counts(t, s, claim, 0, 1)
	unavailable := recovery913Canonical(hash)
	unavailable.receipt = nil
	unavailable.receiptErr = errors.New("offline provider unavailable")
	if err = recovery914RunWithStableLease(s, unavailable, "ambiguous-2454-unavailable"); err == nil {
		t.Fatal("unavailable RPC confirmed transfer")
	}
	recovery913Counts(t, s, claim, 0, 1)
	canonical := recovery913Canonical(hash)
	if err = recovery914RunWithStableLease(s, canonical, "ambiguous-2454-confirmed"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if err = recovery914RunWithStableLease(s, canonical, "ambiguous-2454-repeat"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if unavailable.sends != 0 || canonical.sends != 0 {
		t.Fatal("recovery rebroadcasted")
	}
}
