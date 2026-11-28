package worker

import (
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A malformed queue adapter must not panic during post-send evidence validation.
// A potentially broadcast transaction must remain in sending for reconciliation.
func TestWorker3834NilReservedAmountFailsClosed(t *testing.T) {
	claim := fakeClaim("nil-reserved-amount-3834")
	claim.AmountWei = nil
	tx := domain.Transaction{ValueWei: big.NewInt(1)}
	err := validateSenderPayoutEvidence2557(claim, tx)
	if err == nil || !strings.Contains(err.Error(), "amount differs") {
		t.Fatalf("nil reserved amount should reject evidence without panic: %v", err)
	}
}
