package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter1033RegistrationReviewCannotBypassAuditOrPromoteCorruptRow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "review-1033", TokenID: "review-token-1033", Name: "Review Token", Symbol: "RVT", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetTokenRegistrationStatus(ctx, reg.ID, domain.TokenRegistrationApproved, "bypass"); err == nil {
		t.Fatal("unaudited approval accepted")
	}
	if _, err := s.SetTokenRegistrationStatus(ctx, reg.ID, domain.TokenRegistrationRejected, "bypass"); err == nil {
		t.Fatal("unaudited rejection accepted")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE token_registrations SET amount_wei = 'broken' WHERE id = ?`, reg.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "", "operator", now); err == nil {
		t.Fatal("malformed amount approved")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM token_registrations WHERE id = ?`, reg.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TokenRegistrationPending) {
		t.Fatalf("status mutated: %s", status)
	}
	var tokens int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM faucet_tokens WHERE id = ?`, reg.TokenID).Scan(&tokens); err != nil {
		t.Fatal(err)
	}
	if tokens != 0 {
		t.Fatal("token created despite invalid registration")
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "corrupt", "operator", now); err != nil {
		t.Fatalf("operator cleanup rejected: %v", err)
	}
}
