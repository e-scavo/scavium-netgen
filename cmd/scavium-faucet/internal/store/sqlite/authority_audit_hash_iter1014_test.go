package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A canonical block hash must survive the atomic verified registration and
// audit transaction so an operator can distinguish a later same-height reorg.
func TestAuthority1014VerifiedRegistrationAuditsCanonicalHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	hash := common.HexToHash("0xabc123")
	reg := domain.FaucetTokenRegistration{ID: "reg-hash-1014", TokenID: "token-hash-1014", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: hash, Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err := s.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	var detail string
	if err := s.db.QueryRowContext(ctx, "SELECT detail FROM admin_audit_logs WHERE action='token_registration_auto_approved' AND target=?", reg.ID).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "block_hash="+hash.Hex()) {
		t.Fatalf("canonical hash missing in audit: %s", detail)
	}
}
