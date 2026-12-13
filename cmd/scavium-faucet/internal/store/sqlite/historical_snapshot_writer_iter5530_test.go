package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Exercise the real budgeted approval writer, its immutable approval snapshot,
// and an independent reader. This is focal SQLite integration, not E2E chain
// certification or a substitute for the original production snapshots.
func TestHistorical5530RealERC20ApprovalSnapshotAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "erc20-approval.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("erc20-approval-5530")
	claim.TokenID = "erc20-token-5530"
	claim.TokenType = domain.TokenTypeERC20
	claim.TokenAddress = common.HexToAddress("0x1111111111111111111111111111111111111111")
	claim.TokenDecimals = 6
	claim.AmountWei = big.NewInt(123456)
	now := time.Now().UTC()
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10000000), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("approval writer failed: reason=%q error=%v", reason, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !ev.PolicyProvenanceAvailable || ev.TokenType != "erc20" || ev.TokenAddress != claim.TokenAddress.Hex() || ev.AmountWei != "123456" {
		t.Fatalf("durable ERC20 approval evidence: %+v error=%v", ev, err)
	}
	// Verify the durable unit separately; the historical evidence API does
	// not assert that a migrated default is original request-time provenance.
	var persistedDecimals int
	if err := s.db.QueryRowContext(ctx, `SELECT token_decimals FROM requests WHERE id=?`, claim.ID).Scan(&persistedDecimals); err != nil || persistedDecimals != 6 {
		t.Fatalf("persisted ERC20 decimals=%d error=%v", persistedDecimals, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_decimals=256 WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	if bad, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID); err == nil {
		t.Fatalf("corrupt approved ERC20 decimals accepted: %+v", bad)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_decimals=6 WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	repaired, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !repaired.PolicyProvenanceAvailable {
		t.Fatalf("restored approval evidence: %+v error=%v", repaired, err)
	}
}
