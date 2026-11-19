package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Activation must not accept legacy timestamp-only evidence, even when fresh.
func TestActivation1015RejectsMissingCanonicalIdentity(t *testing.T) {
	base := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1234"), VerifiedAt: time.Now().UTC()}
	if err := validateActivationEvidence(context.Background(), base); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*chain.AuthorityEvidence){
		func(e *chain.AuthorityEvidence) { e.BlockHash = common.Hash{} },
		func(e *chain.AuthorityEvidence) { e.Block = 0 },
		func(e *chain.AuthorityEvidence) { e.ChainID = 0 },
	} {
		ev := base
		mutate(&ev)
		if err := validateActivationEvidence(context.Background(), ev); err == nil {
			t.Fatalf("incomplete canonical identity accepted: %+v", ev)
		}
	}
}

func TestActivation1015TokenAuditIncludesCanonicalHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	if err := s.RevalidateAndEnableToken(context.Background(), id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	var detail string
	if err := s.db.QueryRowContext(context.Background(), `SELECT detail FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail, "block_hash=") || strings.Contains(detail, "block_hash="+common.Hash{}.Hex()) {
		t.Fatalf("missing canonical block hash in token activation audit: %s", detail)
	}
}
