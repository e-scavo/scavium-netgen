package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestClaimStatusTransactionHistory1796RejectsUnsafeRejection(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusReceived, domain.ClaimStatusQueued} {
		t.Run(string(status), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "claim-status-history-1796-" + string(status)
			claim := testClaim(id)
			claim.Status = status
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, id, "0x"+id, "0xsender", "0xrecipient", "1", "pending", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UpdateClaimStatus(ctx, id, domain.ClaimStatusRejected, "manual"); err == nil {
				t.Fatal("historical transaction allowed rejection")
			}
			got, err := s.GetClaim(ctx, id)
			if err != nil || got.Status != status {
				t.Fatalf("claim changed: %+v %v", got, err)
			}
		})
	}
}
