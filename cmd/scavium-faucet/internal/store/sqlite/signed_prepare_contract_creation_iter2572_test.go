package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2572: reject a correctly signed, chain-matched deployment before any
// durable journal mutation. A contract creation is not a faucet payout.
func TestPrepare2572RejectsSignedContractCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "deployment-2572", sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	unsigned := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: nil, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	err = s.PrepareSignedTransaction(ctx, "deployment-2572", signed.Hash(), raw, 7, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "deploy") {
		t.Fatalf("contract deployment accepted: %v", err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("deployment journal persisted: count=%d err=%v", count, err)
	}
	// Valid native transfer remains supported after the rejected preparation.
	recipient := sender
	validUnsigned := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &recipient, Value: big.NewInt(1)})
	valid, err := types.SignTx(validUnsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	validRaw, err := valid.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "deployment-2572", valid.Hash(), validRaw, 7, sender, 31337); err != nil {
		t.Fatalf("valid payout rejected after deployment attempt: %v", err)
	}
}

// Iter2573: a valid signature over a zero-gas payload must not become
// authoritative journal evidence, and must not consume the claim.
func TestPrepare2573RejectsZeroGasSignedPayout(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "zero-gas-2573", sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	recipient := sender
	invalid := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 0, To: &recipient, Value: big.NewInt(1)})
	signed, err := types.SignTx(invalid, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	err = s.PrepareSignedTransaction(ctx, "zero-gas-2573", signed.Hash(), raw, 7, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "zero gas") {
		t.Fatalf("zero gas accepted: %v", err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("invalid journal persisted: %d %v", count, err)
	}
	valid := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &recipient, Value: big.NewInt(1)})
	good, err := types.SignTx(valid, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	goodRaw, err := good.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "zero-gas-2573", good.Hash(), goodRaw, 7, sender, 31337); err != nil {
		t.Fatalf("valid payout rejected: %v", err)
	}
}
