package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type legacyCampaignNoAudit4663 struct {
	ReadStore
	CampaignStore
}

func TestAdmin4663InvitationAndAllowlistRequireAtomicAudit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	_, err = db.CreateCampaign(ctx, domain.Campaign{ID: "camp4663", Name: "Campaign", Scope: domain.CampaignScopePublic})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewSQLiteReadAdminService(legacyCampaignNoAudit4663{ReadStore: db, CampaignStore: db})
	inv := InvitationCodeRequest{Code: "invite4663", CampaignID: "camp4663"}
	if _, err = svc.CreateInvitationCode(ctx, inv, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("invitation: %v", err)
	}
	if _, err = db.GetInvitationCode(ctx, "invite4663"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("invitation persisted: %v", err)
	}
	address := "0x1111111111111111111111111111111111111111"
	if err = svc.AddAllowlistEntry(ctx, AllowlistAddRequest{CampaignID: "camp4663", Address: address}, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("allowlist: %v", err)
	}
	allowed, err := db.IsAddressAllowlisted(ctx, "camp4663", common.HexToAddress(address))
	if err != nil || allowed {
		t.Fatalf("allowlist persisted: %v %v", allowed, err)
	}

}
