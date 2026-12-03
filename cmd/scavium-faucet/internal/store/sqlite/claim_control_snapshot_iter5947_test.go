package sqlite

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Claim-control replay must bind the original claim economic and routing state.
// A legacy SQL writer can change those fields without advancing updated_at.
func TestClaimControl5947ReplayRejectsSilentClaimDrift(t *testing.T) {
	for _, retry := range []bool{false, true} {
		for _, drift := range []string{"address", "amount", "token", "campaign", "retry_count", "idempotency"} {
			t.Run(fmt.Sprintf("retry=%v/%s", retry, drift), func(t *testing.T) {
				s := openTempStore(t)
				ctx := context.Background()
				claim := testClaim("claim5947")
				if retry {
					claim.Status = domain.ClaimStatusFailed
				} else {
					claim.Status = domain.ClaimStatusQueued
				}
				if _, err := s.CreateClaim(ctx, claim); err != nil {
					t.Fatal(err)
				}
				call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5947") }
				if err := call(); err != nil {
					t.Fatal(err)
				}
				if err := call(); err != nil {
					t.Fatalf("valid replay: %v", err)
				}
				var column, value string
				switch drift {
				case "address":
					column, value = "address", "0x0000000000000000000000000000000000000001"
				case "amount":
					column, value = "amount_wei", "9000000000000000"
				case "token":
					column, value = "token_id", "another-token"
				case "campaign":
					column, value = "campaign_id", "another-campaign"
				case "retry_count":
					column, value = "retry_count", "42"
				case "idempotency":
					column, value = "idempotency_key", "another-idempotency-key"
				}
				if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+column+"=? WHERE id=?", value, claim.ID); err != nil {
					t.Fatal(err)
				}
				if err := call(); !errors.Is(err, ErrClaimControlReplayStateConflict) {
					t.Fatalf("unsafe replay after %s drift: %v", drift, err)
				}
			})
		}
	}
}
