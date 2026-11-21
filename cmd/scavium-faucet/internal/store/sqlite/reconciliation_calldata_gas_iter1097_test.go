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

func TestResolution1097RejectsSubIntrinsicCalldataGas(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	to := common.HexToAddress("0x1234")
	tx := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 50000, To: &to, Value: big.NewInt(1), Data: []byte{0, 1, 2}})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('calldata1097',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "calldata1097", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: signed.Hash(), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, Confirmations: 3, GasUsed: 21035}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "calldata1097", proof); err == nil {
		t.Fatal("accepted receipt below calldata intrinsic gas")
	}
	assertPendingWithoutProof320(t, s, "calldata1097")
	proof.GasUsed = 21036
	if err = s.ResolveConfirmedSignedAttempt(ctx, "calldata1097", proof); err != nil {
		t.Fatalf("valid calldata receipt: %v", err)
	}
}
