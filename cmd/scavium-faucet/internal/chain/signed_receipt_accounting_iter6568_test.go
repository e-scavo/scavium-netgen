package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

func TestIter6568SignedInspectionOwnsReceiptFees(t *testing.T) {
	c, raw, hash := recoveryClient699(t)
	c.receipt.EffectiveGasPrice = big.NewInt(1000)
	e, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err != nil {
		t.Fatal(err)
	}
	c.receipt.EffectiveGasPrice.SetInt64(999)
	r, err := e.VerifiedReceipt6568()
	if err != nil || r.EffectiveGasPrice.String() != "1000" || e.EffectiveGasPrice.String() != "1000" {
		t.Fatalf("provider mutated owned evidence: %+v %v", r, err)
	}
	r.EffectiveGasPrice.SetInt64(998)
	r.BlockNumber.SetInt64(99)
	again, err := e.VerifiedReceipt6568()
	if err != nil || again.EffectiveGasPrice.String() != "1000" || again.BlockNumber.Uint64() != 100 {
		t.Fatal("getter leaked owned receipt", err)
	}
	e.EffectiveGasPrice.SetInt64(997)
	if _, err = e.VerifiedReceipt6568(); err == nil {
		t.Fatal("detached fee metadata accepted")
	}
}

func TestIter6568SignedInspectionRejectsFeeDrift(t *testing.T) {
	c, raw, hash := recoveryClient699(t)
	c.receipt.EffectiveGasPrice = big.NewInt(1000)
	c.mutateSecond = func(r *types.Receipt) { r.EffectiveGasPrice.SetInt64(1001) }
	if e, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2); err == nil || e.Confirmed {
		t.Fatal("changed canonical fee accepted", err)
	}
	if _, err := (SignedAttemptInspection{}).VerifiedReceipt6568(); err == nil {
		t.Fatal("missing canonical receipt accepted")
	}
}
