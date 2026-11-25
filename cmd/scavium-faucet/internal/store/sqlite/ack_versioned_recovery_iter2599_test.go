package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
)

// Iter2599: ACK must preserve the signed reservation version and exactly one
// payout across independent SQLite handles after a committed journal.
func TestAck2599VersionedJournalRestartAndReplay(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 11, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signedTx, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signedTx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	hash, sender := signedTx.Hash(), crypto.PubkeyToAddress(key.PublicKey)
	var signed types.Transaction
	if err := signed.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('versioned-2599',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, signed.To().Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "versioned-2599", hash, raw, 11, sender, 31337); err != nil {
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
	evidence := domain.Transaction{Hash: common.HexToHash(hash.Hex())}
	if err := successor.Ack(ctx, "versioned-2599", evidence); err != nil {
		t.Fatal(err)
	}
	another, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer another.Close()
	_ = another.Ack(ctx, "versioned-2599", evidence)
	var count, unresolved, version int
	if err := another.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='versioned-2599'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := another.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='versioned-2599' AND resolved_at IS NULL`).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err := another.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id='versioned-2599'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if count != 1 || unresolved != 0 || version != 1 {
		t.Fatalf("count=%d unresolved=%d version=%d", count, unresolved, version)
	}
}

// Iter2600: two independent handles race to ACK the same committed versioned
// signed attempt; exactly one transition may succeed, and restart must show
// a single durable payout with no unresolved journal.
func TestAck2600VersionedConcurrentIndependentHandles(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 12, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('versioned-2600',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "versioned-2600", signed.Hash(), raw, 12, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	const contenders = 4
	start := make(chan struct{})
	results := make(chan error, contenders)
	var wg sync.WaitGroup
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h, e := Open(path)
			if e != nil {
				results <- e
				return
			}
			defer h.Close()
			<-start
			results <- h.Ack(ctx, "versioned-2600", domain.Transaction{Hash: signed.Hash()})
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("ACK successes=%d, want one", success)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var count, unresolved int
	if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='versioned-2600'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='versioned-2600' AND resolved_at IS NULL`).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if count != 1 || unresolved != 0 {
		t.Fatalf("durable count=%d unresolved=%d", count, unresolved)
	}
	// Iter2601: a successor cannot reattribute a committed payout to a
	// different hash, even when its caller has lost the original ACK reply.
	wrong := common.HexToHash("0x2601")
	if err := reopened.Ack(ctx, "versioned-2600", domain.Transaction{Hash: wrong}); err == nil {
		t.Fatal("post-restart ACK accepted a different transaction hash")
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='versioned-2600'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("wrong-hash replay changed payout count=%d: %v", count, err)
	}
}
