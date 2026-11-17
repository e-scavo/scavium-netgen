package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimRecipientIntegrity868FailsClosedBeforeReservation(t *testing.T) {
	for _, address := range []string{"not-an-address", "0x1234", "", "0xZZ908400098527886E0F7030069857D2E4169EE7"} {
		t.Run(address, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-ready-868", "z-corrupt-868"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='z-corrupt-868'`, address); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueBatch(ctx, 1)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "invalid stored claim recipient") {
				t.Fatalf("dequeue claims=%v err=%v", got, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='a-ready-868'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusQueued) {
				t.Fatalf("ready claim unexpectedly transitioned: %s", status)
			}
		})
	}
}
