package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2471-2472: a provider may complete the network submission while the
// worker's request context expires. The signed journal must remain durable;
// the cancelled worker cannot ACK, and offline canonical reconciliation must
// finish without a second broadcast. Exercise both an acknowledged RPC return
// and an ambiguous transport error after the remote endpoint accepted bytes.
type cancelAtBroadcast2471 struct {
	*sqliteCrashRPC944
	cancel    context.CancelFunc
	ambiguous bool
	calls     int
	hash      common.Hash
}

func (r *cancelAtBroadcast2471) SendTransaction(_ context.Context, tx *types.Transaction) error {
	r.calls++
	r.hash = tx.Hash()
	r.cancel()
	if r.ambiguous {
		return errors.New("transport closed after accepting signed payload")
	}
	return nil
}
func TestSender2471CancelledWorkerACKRecoveredFromDurableJournal(t *testing.T) {
	for _, tc := range []struct {
		name      string
		ambiguous bool
	}{{"accepted", false}, {"ambiguous", true}} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cancelled-worker.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			bg := context.Background()
			claim := "cancelled-worker-" + tc.name
			c := testClaim(claim)
			c.TokenType = domain.TokenTypeNative
			c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
			if _, err = s.CreateClaim(bg, c); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(bg, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
				t.Fatal(err)
			}
			signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(bg)
			rpc := &cancelAtBroadcast2471{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}, cancel: cancel, ambiguous: tc.ambiguous}
			sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
			sender.SetJournal(s)
			sender.RequireDurableLiveSafety()
			c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
			// Iter2482: a nil RPC result after cancellation is also ambiguous.
			// The sender now fails closed instead of reporting success to a
			// cancelled worker. Both provider outcomes must preserve the journal.
			_, sendErr := sender.Send(ctx, c)
			if !chain.IsBroadcastUncertain(sendErr) {
				t.Fatalf("accepted but cancelled RPC must be uncertain: %v", sendErr)
			}
			if !tc.ambiguous && !errors.Is(sendErr, context.Canceled) {
				t.Fatalf("lost acknowledgement must preserve cancellation: %v", sendErr)
			}
			if rpc.calls != 1 || rpc.hash == (common.Hash{}) || !errors.Is(ctx.Err(), context.Canceled) {
				t.Fatalf("missing cancellation at RPC boundary: calls=%d hash=%s ctx=%v", rpc.calls, rpc.hash, ctx.Err())
			}
			// The worker must not ACK because Send returned uncertainty.
			// The journal remains pending for canonical reconciliation.
			recovery913Counts(t, s, claim, 0, 1)
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			var hash string
			if err = s.db.QueryRowContext(bg, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if hash != rpc.hash.Hex() {
				t.Fatalf("journal identity changed: %s != %s", hash, rpc.hash)
			}
			// Iter2473: multiple independent restarted senders must respect the
			// cancelled worker's durable journal, even though the original RPC call
			// returned success or a transport error after remote acceptance.
			var wg sync.WaitGroup
			errs := make(chan error, 8)
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					successorStore, openErr := Open(path)
					if openErr != nil {
						errs <- openErr
						return
					}
					defer successorStore.Close()
					successorRPC := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: successorStore, claim: claim}}
					successor := chain.NewEthSender(successorRPC, signer, 31337, chain.GasPolicy{})
					successor.SetJournal(successorStore)
					successor.RequireDurableLiveSafety()
					_, attemptErr := successor.Send(bg, c)
					if attemptErr == nil || successorRPC.calls != 0 {
						errs <- errors.New("restarted sender escaped durable journal fence")
					}
				}()
			}
			wg.Wait()
			close(errs)
			for successorErr := range errs {
				t.Fatal(successorErr)
			}
			recovery913Counts(t, s, claim, 0, 1)
			// Iter2474: canonical resolution after concurrent rejected successors must
			// remain exactly-once and not alter the signed hash persisted before ACK.
			canonical := recovery913Canonical(hash)
			if err = recovery914RunWithStableLease(s, canonical, "cancelled-worker-"+tc.name); err != nil {
				t.Fatal(err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if err = recovery914RunWithStableLease(s, canonical, "cancelled-worker-repeat-"+tc.name); err != nil {
				t.Fatal(err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if canonical.sends != 0 || rpc.calls != 1 {
				t.Fatalf("recovery transmitted again: rpc=%d canonical=%d", rpc.calls, canonical.sends)
			}
		})
	}
}
