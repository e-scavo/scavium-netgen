package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rpc"
)

// Exercises the actual operator entrypoint with an unresolved, signed and
// persisted payout, not the empty journal used in the original CLI tests.
type populatedRPC5274 struct {
	receipt *types.Receipt
	header  *types.Header
	height  string
	missing bool
	outage  bool
	reorg   bool
}

func (*populatedRPC5274) ChainId(context.Context) (string, error)       { return "0x7a69", nil }
func (p *populatedRPC5274) BlockNumber(context.Context) (string, error) { return p.height, nil }
func (p *populatedRPC5274) GetTransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	if p.outage {
		return nil, fmt.Errorf("simulated receipt outage")
	}
	if p.missing {
		return nil, nil
	}
	return p.receipt, nil
}
func (p *populatedRPC5274) GetBlockByNumber(_ context.Context, number string, _ bool) (*types.Header, error) {
	if number == "0x0" || number == "earliest" {
		return genesis5272, nil
	}
	if p.reorg {
		return &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), GasLimit: 30000000}, nil
	}
	return p.header, nil
}

func populatedFixture5274(t *testing.T) (string, string, *populatedRPC5274, string) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "populated.sqlite")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	claimID := "recovery-populated-5274"
	now := time.Now().UTC()
	claim := domain.Claim{ID: claimID, Address: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"), AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now}
	if _, err := store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE requests SET status='sending' WHERE id=?`, claimID); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	tx := types.NewTx(&types.LegacyTx{Nonce: 9, To: &to, Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, claimID, signed.Hash().Hex(), raw, 9, crypto.PubkeyToAddress(key.PublicKey).Hex(), 31337, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	wire := &populatedRPC5274{header: header, height: "0x65", receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", wire); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	return path, claimID, wire, httpServer.URL
}
func assertPopulated5274(t *testing.T, path, id, wantStatus string, wantUnresolved int) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	if err := db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != wantStatus {
		t.Fatalf("status=%s want=%s", status, wantStatus)
	}
	var pending int
	if err := db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != wantUnresolved {
		t.Fatalf("unresolved=%d want=%d", pending, wantUnresolved)
	}
}
func TestRecovery5274PopulatedOperatorCanonicalFinality(t *testing.T) {
	path, id, wire, url := populatedFixture5274(t)
	args := validArgs5269(path, url)
	wire.height = "0x64" // one confirmation: must not finalize
	var out bytes.Buffer
	if err := runRecovery5268(context.Background(), args, &out); err != nil {
		t.Fatalf("immature: %v", err)
	}
	assertPopulated5274(t, path, id, "sending", 1)
	out.Reset()
	wire.height = "0x65"
	if err := runRecovery5268(context.Background(), args, &out); err != nil {
		t.Fatalf("mature: %v", err)
	}
	if !strings.Contains(out.String(), "resolved=1") {
		t.Fatalf("unexpected summary %q", out.String())
	}
	assertPopulated5274(t, path, id, "confirmed", 0)
	out.Reset()
	if err := runRecovery5268(context.Background(), args, &out); err != nil {
		t.Fatalf("idempotent repeat: %v", err)
	}
	assertPopulated5274(t, path, id, "confirmed", 0)
}
func TestRecovery5275PopulatedOperatorRefusesUnsafeRPC(t *testing.T) {
	for _, scenario := range []string{"reorg", "missing", "outage", "chain", "genesis"} {
		t.Run(scenario, func(t *testing.T) {
			path, id, wire, url := populatedFixture5274(t)
			args := validArgs5269(path, url)
			switch scenario {
			case "reorg":
				wire.reorg = true
			case "missing":
				wire.missing = true
			case "outage":
				wire.outage = true
			case "chain":
				args = recoveryTestReplaceFlag5328(t, args, "--chain-id", "1")
			case "genesis":
				args = recoveryTestReplaceFlag5328(t, args, "--genesis-hash", "0x"+strings.Repeat("a", 64))
			}
			var out bytes.Buffer
			err := runRecovery5268(context.Background(), args, &out)
			if scenario != "missing" && err == nil {
				t.Fatalf("unsafe %s accepted", scenario)
			}
			if out.Len() != 0 && !strings.Contains(out.String(), "resolved=0") {
				t.Fatalf("unexpected success %q", out.String())
			}
			assertPopulated5274(t, path, id, "sending", 1)
			wire.reorg = false
			wire.missing = false
			wire.outage = false
			if scenario == "chain" || scenario == "genesis" {
				args = validArgs5269(path, url)
			}
			out.Reset()
			if err := runRecovery5268(context.Background(), args, &out); err != nil {
				t.Fatalf("recovery after %s: %v", scenario, err)
			}
			assertPopulated5274(t, path, id, "confirmed", 0)
		})
	}
}
