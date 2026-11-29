package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4143CASPreflightInvalidStoreContext(t *testing.T) {
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	c := domain.Campaign{ID: "missing", TokenID: "missing", Name: "missing", Scope: domain.CampaignScopePublic}
	var missing *Store
	if _, err := missing.UpdateOwnerCampaignWithAuditCAS(context.Background(), owner, c, "actor", "2026-11-28T00:00:00Z"); err == nil {
		t.Fatal("nil store accepted")
	}
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.UpdateOwnerCampaignWithAuditCAS(nil, owner, c, "actor", "2026-11-28T00:00:00Z"); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.UpdateOwnerCampaignWithAuditCAS(canceled, owner, c, "actor", "not-a-date"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled call: %v", err)
	}
	var audits int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&audits); err != nil || audits != 0 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
}
