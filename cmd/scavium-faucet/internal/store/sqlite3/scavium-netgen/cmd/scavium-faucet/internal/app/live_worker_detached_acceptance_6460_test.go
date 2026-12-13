package app

import (
	"context"
	"database/sql"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A production startup RPC substitute has NO SendTransaction implementation.
// Calling a broadcast method during recovery panics, exposing duplicates.
type detachedWorkerRPC6460 struct {
	chain.ChainClient
	chainID int64
	head    uint64
	header  *types.Header
	receipt *types.Receipt
}

func (r *detachedWorkerRPC6460) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(r.chainID), nil
}
func (r *detachedWorkerRPC6460) BlockNumber(context.Context) (uint64, error) { return r.head, nil }
func (r *detachedWorkerRPC6460) HeaderByNumber(context.Context, *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	return r.header, nil
}
func (r *detachedWorkerRPC6460) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	if r.receipt == nil {
		return nil, ethereum.NotFound
	}
	return r.receipt, nil
}

// 6460 proves the ACTUAL enabled worker startup recovery path, not only the
// Store operator API: absent/forked receipts do not permit startup; later
// canonical finality ACKs the durable detached attempt once and only once.
func TestLiveStartup6460DetachedJournalCanonicalRecovery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "detached-worker.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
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
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const claimID = "detached-worker-6460"
	if _, err := db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claimID, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, claimID, signed.Hash(), raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	header := &types.Header{Number: big.NewInt(10), Extra: []byte("6460-canonical")}
	rpc := &detachedWorkerRPC6460{chainID: 31337, head: 25, header: header}
	assertPending := func(stage string, wantStatus string, wantPending int) {
		t.Helper()
		var status string
		var pending, proofs, txCount int
		if err := db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claimID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claimID).Scan(&proofs); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&txCount); err != nil {
			t.Fatal(err)
		}
		if status != wantStatus || pending != wantPending || proofs != 1-wantPending || txCount != proofs {
			t.Fatalf("%s status=%q pending=%d proofs=%d tx=%d", stage, status, pending, proofs, txCount)
		}
	}
	if err := liveStartupRecovery475(ctx, cfg, s, rpc); err == nil {
		t.Fatal("missing receipt enabled worker")
	}
	assertPending("missing receipt", "sending", 1)
	rpc.receipt = &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusFailed, GasUsed: 21000}
	if err := liveStartupRecovery475(ctx, cfg, s, rpc); err == nil {
		t.Fatal("reverted receipt enabled worker")
	}
	assertPending("reverted", "sending", 1)
	rpc.receipt.Status = types.ReceiptStatusSuccessful
	rpc.header = &types.Header{Number: big.NewInt(10), Extra: []byte("6460-fork")}
	if err := liveStartupRecovery475(ctx, cfg, s, rpc); err == nil {
		t.Fatal("noncanonical receipt enabled worker")
	}
	assertPending("fork", "sending", 1)
	rpc.header = header
	if err := liveStartupRecovery475(ctx, cfg, s, rpc); err != nil {
		t.Fatalf("canonical detached startup: %v", err)
	}
	assertPending("confirmed", "confirmed", 0)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := liveStartupRecovery475(ctx, cfg, reopened, rpc); err != nil {
		t.Fatalf("restart: %v", err)
	}
	assertPending("restart", "confirmed", 0)
	if err := verifyLiveRecoveryInventory592(ctx, reopened); err != nil {
		t.Fatalf("post-recovery inventory: %v", err)
	}
	if strings.TrimSpace(signed.Hash().Hex()) == "" {
		t.Fatal("missing fixture hash")
	}
}
