package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2574: a signed transaction with nonzero but insufficient intrinsic gas
// must not poison the durable journal and prevent the next valid preparation.
func TestPrepareSigned2574RejectsBelowIntrinsicGasWithoutJournal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	recipient := common.HexToAddress("0x1234")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('intrinsic-2574',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	sign := func(gas uint64) (common.Hash, []byte) {
		unsigned := types.NewTx(&types.LegacyTx{Nonce: 91, GasPrice: big.NewInt(1), Gas: gas, To: &recipient, Value: big.NewInt(1)})
		signed, e := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := signed.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		return signed.Hash(), raw
	}
	for _, gas := range []uint64{1, 20999} {
		hash, raw := sign(gas)
		if err := s.PrepareSignedTransaction(ctx, "intrinsic-2574", hash, raw, 91, sender, 31337); err == nil || !strings.Contains(err.Error(), "intrinsic") {
			t.Fatalf("gas %d: expected intrinsic rejection, got %v", gas, err)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='intrinsic-2574'`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("gas %d: journal rows=%d err=%v", gas, n, err)
		}
	}
	hash, raw := sign(21000)
	if err := s.PrepareSignedTransaction(ctx, "intrinsic-2574", hash, raw, 91, sender, 31337); err != nil {
		t.Fatalf("valid boundary preparation: %v", err)
	}
}

// Iter2575: an ERC-20-style payload cannot fit into the bare transfer gas
// budget. Check the exact EIP-2028 zero/nonzero byte charges and the access
// list charges, without recording an unresolved journal for rejected bytes.
func TestPrepareSigned2575RejectsInsufficientCalldataAndAccessListGas(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	recipient := common.HexToAddress("0x1234")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('intrinsic-2575',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	sign := func(gas uint64, access bool) (common.Hash, []byte) {
		al := types.AccessList(nil)
		if access {
			al = types.AccessList{{Address: recipient, StorageKeys: []common.Hash{{1}}}}
		}
		unsigned := types.NewTx(&types.AccessListTx{ChainID: big.NewInt(31337), Nonce: 92, GasPrice: big.NewInt(1), Gas: gas, To: &recipient, Value: big.NewInt(0), Data: []byte{0, 1}, AccessList: al})
		signed, e := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := signed.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		return signed.Hash(), raw
	}
	for _, tc := range []struct {
		gas    uint64
		access bool
	}{{21019, false}, {21020, true}, {25319, true}} {
		hash, raw := sign(tc.gas, tc.access)
		if err := s.PrepareSignedTransaction(ctx, "intrinsic-2575", hash, raw, 92, sender, 31337); err == nil || !strings.Contains(err.Error(), "intrinsic") {
			t.Fatalf("gas=%d access=%t: %v", tc.gas, tc.access, err)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='intrinsic-2575'`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("journal rows=%d err=%v", n, err)
		}
	}
	hash, raw := sign(25320, true)
	if err := s.PrepareSignedTransaction(ctx, "intrinsic-2575", hash, raw, 92, sender, 31337); err != nil {
		t.Fatalf("valid boundary: %v", err)
	}
}
