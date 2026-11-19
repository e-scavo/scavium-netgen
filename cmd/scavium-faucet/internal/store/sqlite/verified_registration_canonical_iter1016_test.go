package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestVerifiedRegistration1016RejectsMissingCanonicalBlockWithoutSideEffects(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*chain.AuthorityEvidence)
	}{
		{"missing-height", func(e *chain.AuthorityEvidence) { e.Block = 0 }},
		{"missing-hash", func(e *chain.AuthorityEvidence) { e.BlockHash = common.Hash{} }},
		{"missing-both", func(e *chain.AuthorityEvidence) { e.Block = 0; e.BlockHash = common.Hash{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
			contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
			reg := domain.FaucetTokenRegistration{ID: "canonical-reg-1016", TokenID: "canonical-token-1016", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
			ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
			tc.mutate(&ev)
			if _, err := s.CreateVerifiedTokenRegistration(ctx, reg, ev); err == nil {
				t.Fatal("invalid canonical evidence accepted")
			}
			for _, query := range []string{"SELECT COUNT(*) FROM token_registrations", "SELECT COUNT(*) FROM faucet_tokens", "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_auto_approved'"} {
				var n int
				if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil {
					t.Fatal(err)
				}
				if n != 0 {
					t.Fatalf("side effects for %s: %d", query, n)
				}
			}
		})
	}
}
