package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2681: independent live senders must not sign/broadcast the same reserved
// claim twice even when they race from separate SQLite connections. This
// complements iter2679, which races different claims.
func TestSender2681SameClaimConcurrentBroadcast(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "same-claim.db")
	admin, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	id := "same-claim-2681"
	claim := testClaim(id)
	claim.TokenType = domain.TokenTypeNative
	claim.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = admin.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err = admin.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	var results [2]error
	var broadcasts [2]int
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			db, e := Open(path)
			if e != nil {
				results[i] = e
				return
			}
			defer db.Close()
			rpc := &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: db, claim: id}, nextNonce: 47}
			sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
			sender.SetJournal(db)
			sender.RequireDurableLiveSafety()
			<-start
			_, results[i] = sender.Send(ctx, claim)
			broadcasts[i] = rpc.broadcasts
		}(i)
	}
	close(start)
	wg.Wait()
	if broadcasts[0]+broadcasts[1] != 1 {
		t.Fatalf("expected one broadcast, got %v, errors=%v", broadcasts, results)
	}
	for i := 0; i < 2; i++ {
		if broadcasts[i] == 0 && (!errors.Is(results[i], ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(results[i])) {
			t.Fatalf("loser %d not safely blocked: %v", i, results[i])
		}
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var count, transfers int
	if err = reopened.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL", id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one durable attempt, got %d", count)
	}
	if err = reopened.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id=?", id).Scan(&transfers); err != nil {
		t.Fatal(err)
	}
	if transfers != 0 {
		t.Fatalf("RPC submission must not imply ACK, got %d", transfers)
	}
}
