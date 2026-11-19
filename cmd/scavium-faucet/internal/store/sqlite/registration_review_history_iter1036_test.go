package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReviewRegistration1036RejectsCorruptPersistedIdentityAndHistory(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"invalid owner", "owner_address", "not-an-address"},
		{"invalid token address", "token_address", "0x1234"},
		{"invalid creation time", "created_at", "invalid"},
		{"future creation time", "created_at", formatTime(time.Now().Add(24 * time.Hour))},
		{"inverted history", "updated_at", formatTime(time.Now().Add(-24 * time.Hour))},
		{"token id with whitespace", "token_id", " token-1036 "},
		{"symbol with whitespace", "symbol", " TOK "},
		{"name with whitespace", "name", " Token "},
		{"noncanonical amount", "amount_wei", "+100"},
		{"noncanonical budget", "daily_budget_wei", "000100"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			reg := domain.FaucetTokenRegistration{ID: "review-1036", TokenID: "token-1036", Name: "Token", Symbol: "TOK", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now.Add(-time.Minute), UpdatedAt: now.Add(-time.Minute)}
			if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
				t.Fatal(err)
			}
			// The column names are static test literals, never external input.
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET "+tc.column+" = ? WHERE id = ?", tc.value, reg.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "", "operator", now); err == nil {
				t.Fatal("corrupt registration approved")
			}
			var tokens, audits int
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM faucet_tokens WHERE id = ?", reg.TokenID).Scan(&tokens); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE target = ?", reg.ID).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if tokens != 0 || audits != 0 {
				t.Fatalf("partial approval tokens=%d audits=%d", tokens, audits)
			}
			if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "corrupt", "operator", now); err != nil {
				t.Fatalf("cleanup rejected: %v", err)
			}
		})
	}
}
