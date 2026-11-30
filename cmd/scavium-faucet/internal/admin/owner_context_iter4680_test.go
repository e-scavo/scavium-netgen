package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestAdmin4680OwnerReadWriteRejectNilContext(t *testing.T) {
	svc := NewSQLiteReadAdminService(readsOnly4668{})
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	if _, err := svc.ListOwnerCampaigns(nil, owner, 10, 0); err == nil {
		t.Fatal("nil read context accepted")
	}
	if _, err := svc.UpdateOwnerCampaign(nil, owner, "x", CampaignRequest{}, "operator"); err == nil {
		t.Fatal("nil update context accepted")
	}
	if err := svc.DisableOwnerCampaign(nil, owner, "x", "operator"); err == nil {
		t.Fatal("nil disable context accepted")
	}
}

func TestAdmin4681OwnerReadWriteRejectCanceledContext(t *testing.T) {
	svc := NewSQLiteReadAdminService(readsOnly4668{})
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.ListOwnerCampaigns(ctx, owner, 10, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("read: %v", err)
	}
	if _, err := svc.UpdateOwnerCampaign(ctx, owner, "x", CampaignRequest{}, "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("update: %v", err)
	}
	if err := svc.DisableOwnerCampaign(ctx, owner, "x", "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("disable: %v", err)
	}
}

func TestAdmin4682RegistrationReviewRejectsInvalidContext(t *testing.T) {
	svc := NewSQLiteReadAdminService(readsOnly4668{})
	if _, err := svc.ReviewTokenRegistration(nil, "registration", RegistrationReviewRequest{}, "operator"); err == nil {
		t.Fatal("nil review context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.ReviewTokenRegistration(ctx, "registration", RegistrationReviewRequest{}, "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("review: %v", err)
	}
}
