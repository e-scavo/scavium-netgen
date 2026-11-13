package admin

import (
	"context"
	"testing"
)

func TestAuthorityActivationFailsClosedWithoutTrustedRPC(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	if err := svc.EnableVerifiedToken(context.Background(), "token", "operator"); err == nil {
		t.Fatal("token activation must fail without trusted RPC")
	}
	if err := svc.EnableVerifiedCampaign(context.Background(), "campaign", "operator"); err == nil {
		t.Fatal("campaign activation must fail without trusted RPC")
	}
}
