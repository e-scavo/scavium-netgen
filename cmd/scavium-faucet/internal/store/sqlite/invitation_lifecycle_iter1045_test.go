package sqlite

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestInvitationLifecycle1045RollbackDoesNotEraseUsedCode(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1045", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	code := domain.InvitationCode{Code: "invite-1045", CampaignID: "campaign-1045", MaxUses: 2, Enabled: true}
	if _, err = s.CreateInvitationCodeWithAudit(ctx, code, "operator"); err != nil {
		t.Fatal(err)
	}
	if err = s.ConsumeInvitationCode(ctx, code.Code); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteInvitationCode(ctx, code.Code); !errors.Is(err, ErrNotFound) {
		t.Fatalf("consumed invitation deleted: %v", err)
	}
	got, err := s.GetInvitationCode(ctx, code.Code)
	if err != nil || got.Uses != 1 {
		t.Fatalf("consumed invitation lost: %+v %v", got, err)
	}
}
func TestInvitationLifecycle1045RejectsInvalidContextAndStore(t *testing.T) {
	var s *Store
	if _, err := s.GetInvitationCode(context.Background(), "x"); err == nil {
		t.Fatal("nil store accepted")
	}
	if err := s.ConsumeInvitationCode(context.Background(), "x"); err == nil {
		t.Fatal("nil store accepted")
	}
	st := openTempStore(t)
	defer st.Close()
	if _, err := st.GetInvitationCode(nil, "x"); err == nil {
		t.Fatal("nil context accepted")
	}
	if err := st.AddCampaignAllowlistEntry(nil, domain.CampaignAllowlistEntry{}); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := st.IsAddressAllowlisted(nil, "x", common.Address{}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := st.RemoveCampaignAllowlistEntry(ctx, "x", common.Address{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
}
