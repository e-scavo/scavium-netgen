package funding

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestIter6565DepositDiagnosticPreservesCausesAndRejectsUnsafeLabels(t *testing.T) {
	for _, cause := range []error{ErrInvalidDeposit, ErrNotConfirmed, ErrAlreadyCredited, ErrPolicyStale, ErrNotOwner, context.Canceled, context.DeadlineExceeded} {
		err := depositFailure("canonical.read", "canonical_hash_mismatch", cause)
		if !errors.Is(err, cause) {
			t.Fatalf("lost public error identity: %v", cause)
		}
		stage, reason := DepositDiagnostic6565(err)
		if stage != "canonical.read" || reason != "canonical_hash_mismatch" {
			t.Fatalf("safe labels lost: %s %s", stage, reason)
		}
	}
	secret := "secret-signature-and-provider-URL"
	err := depositFailure(secret, secret, errors.New(secret))
	stage, reason := DepositDiagnostic6565(err)
	if stage != "deposit.register" || reason != "unavailable" || strings.Contains(err.Error(), secret) {
		t.Fatal("unsafe diagnostic labels or cause disclosed")
	}
}
