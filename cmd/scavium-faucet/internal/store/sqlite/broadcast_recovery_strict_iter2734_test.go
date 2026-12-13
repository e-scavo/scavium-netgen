package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2734: a SQLite BLOB that scans as Go string must never become trusted
// recovery evidence. The same marker is validated again before deletion.
func TestBroadcast2734InspectRejectsCoercedMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "strict.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s.broadcastLock != nil {
			s.releaseBroadcastProcessLock()
		}
		_ = s.Close()
	}()
	hash, raw, sender := signedFixture93(t, 74)
	id := "strict-2734"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 74, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"claim_id", "tx_hash"} {
		if _, err = s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET `+column+`=CAST(`+column+` AS BLOB) WHERE id=1`); err != nil {
			t.Fatal(err)
		}
		if _, err = s.InspectBroadcastRecovery(ctx); err == nil || !strings.Contains(err.Error(), "corrupt durable RPC barrier") {
			t.Fatalf("%s: %v", column, err)
		}
		if _, err = s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET `+column+`=? WHERE id=1`, map[string]string{"claim_id": id, "tx_hash": hash.Hex()}[column]); err != nil {
			t.Fatal(err)
		}
	}
	if ev, err := s.InspectBroadcastRecovery(ctx); err != nil || !ev.JournalVerified {
		t.Fatalf("repaired marker: %+v %v", ev, err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}

// Iter2735: no successful mined transaction may claim block zero, even if
// a mocked RPC returns matching canonical headers and a huge chain height.
func TestBroadcast2735RejectsGenesisReceipt(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "genesis.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s.broadcastLock != nil {
			s.releaseBroadcastProcessLock()
		}
		_ = s.Close()
	}()
	hash, raw, sender := signedFixture93(t, 75)
	id := "genesis-2735"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 75, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(0)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(0), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	if _, err = s.InspectBroadcastChainEvidence2703(ctx, chainReader2703{receipt: receipt, header: header, head: ^uint64(0)}, 1); err == nil {
		t.Fatal("genesis receipt accepted as confirmed payout")
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
