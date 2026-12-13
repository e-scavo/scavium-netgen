package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"
	"path/filepath"
	"strconv"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestRecoveryInspection6414ValidSignedBarrierIsStillManualOnly(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "signed.db")
	writer, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	to := common.HexToAddress("0x3333333333333333333333333333333333333333")
	tx := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	hash := signed.Hash()
	id := "signed-6414"
	// Install a valid signed journal using the same API as the production sender.
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if err = writer.PrepareSignedTransaction(ctx, id, hash, raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = writer.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		chain    int64
		want     string
		verified bool
	}{
		{31337, "verified_pending_barrier", true}, {1, "contradictory_pending_barrier", true},
	} {
		var out bytes.Buffer
		err := run6410(ctx, []string{"--database", path, "--chain-id", strconv.FormatInt(tc.chain, 10)}, &out)
		if !errors.Is(err, ErrManualReview6410) {
			t.Fatalf("chain %d authorized payout: %v", tc.chain, err)
		}
		var rep Report6410
		if err = json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatal(err)
		}
		if rep.Status != tc.want || !rep.JournalVerified || rep.JournalChainID != 31337 || rep.TxHash != hash.Hex() {
			t.Fatalf("chain %d report: %+v", tc.chain, rep)
		}
	}
	// The read-only observer must not remove a durable marker while the writer
	// still owns the original broadcast lock and pending transaction.
	if err = writer.Close(); err == nil {
		t.Fatal("observer unexpectedly cleared active broadcast lock")
	}
}
