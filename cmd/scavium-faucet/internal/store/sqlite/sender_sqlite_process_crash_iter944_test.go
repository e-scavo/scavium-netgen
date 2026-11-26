package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The real sender writes through the production SQLite Store before entering
// the broadcast method. The RPC is deliberately local: no network is contacted.
type sqliteCrashRPC944 struct {
	chain.ChainClient
	store *Store
	claim string
}

func (*sqliteCrashRPC944) ChainID(context.Context) (*big.Int, error) { return big.NewInt(31337), nil }
func (*sqliteCrashRPC944) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1_000_000_000), nil
}
func (*sqliteCrashRPC944) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil), nil
}
func (*sqliteCrashRPC944) NonceAt(context.Context, common.Address, *big.Int) (uint64, error) {
	return 47, nil
}
func (*sqliteCrashRPC944) PendingNonceAt(context.Context, common.Address) (uint64, error) {
	return 47, nil
}
func (r *sqliteCrashRPC944) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	var raw []byte
	var hash string
	var nonce uint64
	err := r.store.db.QueryRowContext(ctx, `SELECT signed_tx,tx_hash,nonce FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, r.claim).Scan(&raw, &hash, &nonce)
	if err != nil || hash != tx.Hash().Hex() || nonce != tx.Nonce() {
		os.Exit(81)
	}
	persisted := new(types.Transaction)
	if persisted.UnmarshalBinary(raw) != nil || persisted.Hash() != tx.Hash() {
		os.Exit(82)
	}
	if err := r.store.db.Close(); err != nil {
		os.Exit(83)
	}
	os.Exit(79) // hard exit inside production SendTransaction
	return errors.New("unreachable")
}
func TestSender944ChildSQLiteCrash(t *testing.T) {
	if os.Getenv("SCAVIUM_944_CHILD") != "yes" {
		return
	}
	path := os.Getenv("SCAVIUM_944_DB")
	claim := os.Getenv("SCAVIUM_944_CLAIM")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &sqliteCrashRPC944{store: s, claim: claim}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c := testClaim(claim)
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = sender.Send(context.Background(), c)
	fmt.Fprintf(os.Stderr, "unexpected sender return: %v\n", err)
	os.Exit(84)
}
func TestSender944ProductionSQLiteJournalCrashAndRecovery(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	claim := "sender-crash-944"
	c := testClaim(claim)
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestSender944ChildSQLiteCrash$")
	child.Env = append(os.Environ(), "SCAVIUM_944_CHILD=yes", "SCAVIUM_944_DB="+path, "SCAVIUM_944_CLAIM="+claim)
	output, err := child.CombinedOutput()
	if err == nil || !strings.Contains(err.Error(), "exit status 79") {
		t.Fatalf("expected RPC boundary exit 79: %v %s", err, output)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var hash string
	var raw []byte
	var nonce int64
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,signed_tx,nonce FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&hash, &raw, &nonce); err != nil {
		t.Fatal(err)
	}
	signed := new(types.Transaction)
	if err := signed.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	if hash != signed.Hash().Hex() || nonce != 47 {
		t.Fatalf("signed journal mismatch hash=%s nonce=%d", hash, nonce)
	}
	recovery913Counts(t, s, claim, 0, 1)
	unknown := recovery913Canonical(hash)
	unknown.receipt = nil
	unknown.receiptErr = errors.New("RPC temporarily unavailable")
	if err := recovery914RunWithStableLease(s, unknown, "uncertain-944"); err == nil {
		t.Fatal("ambiguous RPC unexpectedly confirmed payout")
	}
	recovery913Counts(t, s, claim, 0, 1)
	canonical := recovery913Canonical(hash)
	// A crashed RPC sender leaves a durable broadcast barrier. The current
	// recovery contract requires canonical chain evidence before acquiring
	// reconciliation ownership; merely observing a receipt in the reconciler
	// must never silently clear that barrier.
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err != nil {
		t.Fatalf("verified crash barrier release: %v", err)
	}
	if err := recovery914RunWithStableLease(s, canonical, "canonical-944"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if err := recovery914RunWithStableLease(s, canonical, "repeat-944"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if canonical.sends != 0 || unknown.sends != 0 {
		t.Fatal("recovery broadcasted a transaction")
	}
}
