package admin

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestInvitationAllowlist4786RequireActor(t *testing.T) {
	ctx := context.Background()
	fallback := NewInMemoryAdminService()
	facade := NewSQLiteReadAdminService(nil)
	invitation := InvitationCodeRequest{Code: "A4786", CampaignID: "missing", MaxUses: 1, Enabled: true}
	allow := AllowlistAddRequest{CampaignID: "missing", Address: "0x1111111111111111111111111111111111111111"}
	for _, actor := range []string{"", " \t "} {
		for _, svc := range []interface {
			CreateInvitationCode(context.Context, InvitationCodeRequest, string) (domain.InvitationCode, error)
			AddAllowlistEntry(context.Context, AllowlistAddRequest, string) error
		}{fallback, facade} {
			if _, err := svc.CreateInvitationCode(ctx, invitation, actor); !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("invitation actor %q: %v", actor, err)
			}
			if err := svc.AddAllowlistEntry(ctx, allow, actor); !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("allowlist actor %q: %v", actor, err)
			}
		}
		if _, err := facade.CreateInvitationCodeWithKey(ctx, invitation, actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed invitation: %v", err)
		}
		if err := facade.AddAllowlistEntryWithKey(ctx, allow, actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed allowlist: %v", err)
		}
	}
}

func TestInvitation4787KeyPreflight(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	req := InvitationCodeRequest{Code: "A4787", CampaignID: "missing", MaxUses: 1, Enabled: true}
	for _, key := range []string{"", "  ", strings.Repeat("a", 129)} {
		if _, err := svc.CreateInvitationCodeWithKey(context.Background(), req, "operator", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("key length %d: %v", len(key), err)
		}
	}
}

func TestInvitationAllowlist4788CanceledFacade(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	req := InvitationCodeRequest{Code: "A4788", CampaignID: "missing", MaxUses: 1, Enabled: true}
	allow := AllowlistAddRequest{CampaignID: "missing", Address: "0x1111111111111111111111111111111111111111"}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{nil, canceled} {
		if _, err := svc.CreateInvitationCode(ctx, req, "operator"); err == nil {
			t.Fatalf("invitation accepted invalid context")
		}
		if err := svc.AddAllowlistEntry(ctx, allow, "operator"); err == nil {
			t.Fatalf("allowlist accepted invalid context")
		}
	}
}
