package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestPrepareSigned871RespectsReconciliationFence(t *testing.T) {
	for _, tc := range []struct {
		name, owner, expiry string
		wantActive          bool
	}{
		{"active", "operator", time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano), true},
		{"invalid-expiry", "operator", "not-a-date", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('fence871', ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=1, owner=?, expires_at=? WHERE id=1`, tc.owner, tc.expiry); err != nil {
				t.Fatal(err)
			}
			hash, payload, sender := signedFixture93(t, 7)
			err := s.PrepareSignedTransaction(ctx, "fence871", hash, payload, 7, sender, 31337)
			if err == nil {
				t.Fatal("signed journal prepared under reconciliation fence")
			}
			if tc.wantActive && !errors.Is(err, domain.ErrReconciliationFenceActive) {
				t.Fatalf("missing active fence sentinel: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fence871'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("journal changed: %d %v", count, err)
			}
		})
	}
}
