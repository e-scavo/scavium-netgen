package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReview6018ReceiptRejectsLostAuditOrDecisionDrift(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"audit_removed", `DELETE FROM admin_audit_logs WHERE action='token_registration_review' AND target='registration6018'`},
		{"audit_duplicated", `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='token_registration_review' AND target='registration6018'`},
		{"reason_changed", `UPDATE token_registrations SET reason='forged' WHERE id='registration6018'`},
		{"version_shifted", `UPDATE token_registrations SET updated_at='2099-01-01T00:00:00Z' WHERE id='registration6018'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			initial := time.Now().UTC().Add(-time.Hour)
			reg := domain.FaucetTokenRegistration{ID: "registration6018", TokenID: "token6018", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: initial, UpdatedAt: initial}
			if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
				t.Fatal(err)
			}
			replay := func() (domain.FaucetTokenRegistration, error) {
				return s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "key6018")
			}
			if _, err := replay(); err != nil {
				t.Fatal(err)
			}
			if _, err := replay(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if _, err := replay(); !errors.Is(err, ErrRegistrationReviewReplayStale6018) {
				t.Fatalf("%s accepted: %v", tc.name, err)
			}
		})
	}
}
