package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

// Iter2348-2350: bounded reads must not confuse one unresolved row with a
// bounded historical integrity scan. Benchmarks are opt-in and use offline DBs.
func seedResolvedSnapshotScale2348(tb testing.TB, s *Store, count int) {
	tb.Helper()
	ctx := context.Background()
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("scale-history-%06d", i)
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sent','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, "0x0000000000000000000000000000000000001234"); err != nil {
			tb.Fatal(err)
		}
		hash, signed, signer := signedFixtureTB2348(tb, uint64(i+50000))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, id, hash.Hex(), signed, int64(i+50000), signer.Hex(), 31337, "2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"); err != nil {
			tb.Fatal(err)
		}
	}
}

func TestRecovery2348ResolvedHistoryBoundedSnapshot(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedResolvedSnapshotScale2348(t, s, 32)
	got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), 1)
	if err != nil || len(got) != 0 {
		t.Fatalf("resolved history snapshot: %d %v", len(got), err)
	}
}
func TestRecovery2349ResolvedHistoryCorruptionOutsidePage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedResolvedSnapshotScale2348(t, s, 32)
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2025-01-01T00:00:00Z' WHERE claim_id='scale-history-000031'`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), 1); err == nil {
		t.Fatalf("corrupt historical tail ignored: %d", len(got))
	}
}
func TestRecovery2350SnapshotCancellationAfterHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedResolvedSnapshotScale2348(t, s, 32)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 1); err == nil || len(got) != 0 {
		t.Fatalf("canceled scan: %d %v", len(got), err)
	}
}
func BenchmarkRecovery2350HistoricalSnapshot(b *testing.B) {
	for _, count := range []int{0, 32, 128} {
		b.Run(fmt.Sprintf("history_%d", count), func(b *testing.B) {
			s := openTempStoreBenchmark205(b)
			defer s.Close()
			seedResolvedSnapshotScale2348(b, s, count)
			ctx := context.Background()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func signedFixtureTB2348(tb testing.TB, nonce uint64) (common.Hash, []byte, common.Address) {
	tb.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		tb.Fatal(err)
	}
	chain := big.NewInt(31337)
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, GasPrice: big.NewInt(1), Gas: 21000, To: &common.Address{}, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(chain), key)
	if err != nil {
		tb.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		tb.Fatal(err)
	}
	return signed.Hash(), raw, crypto.PubkeyToAddress(key.PublicKey)
}

func TestRecovery2351LargeHistoryTailCorruptionFailClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedResolvedSnapshotScale2348(t, s, 128)
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2025-01-01T00:00:00Z' WHERE claim_id='scale-history-000127'`); err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{0, 1, 2} {
		got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), limit)
		if err == nil || len(got) != 0 {
			t.Fatalf("limit=%d accepted corrupt history tail: count=%d err=%v", limit, len(got), err)
		}
	}
}

func TestRecovery2352RepeatedHistoricalSnapshotsAreReadOnly(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedResolvedSnapshotScale2348(t, s, 64)
	var before int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NOT NULL`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), 1)
		if err != nil || len(got) != 0 {
			t.Fatalf("pass=%d count=%d err=%v", i, len(got), err)
		}
	}
	var after int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NOT NULL`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != 64 || after != before {
		t.Fatalf("historical journal mutated: before=%d after=%d", before, after)
	}
}
