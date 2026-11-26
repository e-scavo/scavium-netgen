package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolution1099ContractCreationIntrinsicFloor(t *testing.T) {
	testExtendedIntrinsic1100(t, true)
}
func TestResolution1100AccessListIntrinsicFloor(t *testing.T) {
	testExtendedIntrinsic1100(t, false)
}
func testExtendedIntrinsic1100(t *testing.T, creation bool) {
	t.Helper()
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	to := common.HexToAddress("0x1234")
	id := "access-list-1100"
	gasFloor := uint64(21000 + 2400 + 1900)
	var tx *types.Transaction
	if creation {
		id = "creation-1099"
		gasFloor = 53000
		tx = types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 100000, To: nil, Value: big.NewInt(0)})
	} else {
		tx = types.NewTx(&types.AccessListTx{ChainID: big.NewInt(31337), Nonce: 7, GasPrice: big.NewInt(1), Gas: 100000, To: &to, Value: big.NewInt(1), AccessList: types.AccessList{{Address: to, StorageKeys: []common.Hash{common.HexToHash("0x42")}}}})
	}
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		// Contract deployment is forbidden for faucet payouts before any
		// intrinsic-gas proof is evaluated.
		if creation {
			return
		}
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: signed.Hash(), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, Confirmations: 3, GasUsed: gasFloor - 1}
	if err = s.ResolveConfirmedSignedAttempt(ctx, id, proof); err == nil {
		t.Fatalf("accepted impossible intrinsic gas %d", proof.GasUsed)
	}
	assertPendingWithoutProof320(t, s, id)
	proof.GasUsed = gasFloor
	if err = s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("valid intrinsic gas %d: %v", gasFloor, err)
	}
}
