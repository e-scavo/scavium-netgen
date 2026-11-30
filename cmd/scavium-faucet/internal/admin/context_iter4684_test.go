package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestAdmin4684PreflightPersistentAndFallback(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		var svc *SQLiteReadAdminService
		if persistent {
			svc = NewSQLiteReadAdminService(readsOnly4668{})
		} else {
			svc = NewSQLiteReadAdminService(nil)
		}
		contexts := []struct {
			name     string
			ctx      context.Context
			canceled bool
		}{{"nil", nil, false}}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		contexts = append(contexts, struct {
			name     string
			ctx      context.Context
			canceled bool
		}{"canceled", ctx, true})
		for _, tc := range contexts {
			t.Run(tc.name, func(t *testing.T) {
				check := func(err error) {
					t.Helper()
					if err == nil {
						t.Fatal("accepted invalid context")
					}
					if tc.canceled && !errors.Is(err, context.Canceled) {
						t.Fatalf("want canceled, got %v", err)
					}
				}
				check(svc.RetryClaim(tc.ctx, "x", "operator"))
				check(svc.CancelClaim(tc.ctx, "x", "operator"))
				_, err := svc.BlocklistList(tc.ctx)
				check(err)
				check(svc.BlocklistWithAuditKey(tc.ctx, true, abuse.KeyType("ip"), "x", "reason", "operator", "key"))
				check(svc.BlocklistAdd(tc.ctx, abuse.KeyType("ip"), "x", "reason", "operator"))
				check(svc.BlocklistRemove(tc.ctx, abuse.KeyType("ip"), "x", "operator"))
				_, err = svc.SetRuntimePolicy(tc.ctx, SetRuntimePolicyRequest{}, "operator")
				check(err)
				check(svc.ClearRuntimePolicy(tc.ctx, "operator"))
				_, err = svc.CreateOwnerCampaign(tc.ctx, common.Address{}, CampaignRequest{}, "operator")
				check(err)
			})
		}
	}
}

func TestAdmin4685AuthorityAndModePreflight(t *testing.T) {
	for _, persistent := range []bool{false, true} {
		var svc *SQLiteReadAdminService
		if persistent {
			svc = NewSQLiteReadAdminService(readsOnly4668{})
		} else {
			svc = NewSQLiteReadAdminService(nil)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		for _, c := range []context.Context{nil, ctx} {
			check := func(err error) {
				t.Helper()
				if err == nil {
					t.Fatal("accepted invalid context")
				}
				if c != nil && !errors.Is(err, context.Canceled) {
					t.Fatalf("want canceled: %v", err)
				}
			}
			check(svc.EnableVerifiedToken(c, "token", "operator"))
			check(svc.EnableVerifiedCampaign(c, "campaign", "operator"))
			check(svc.EnableVerifiedTokenKey4331(c, "token", "operator", "key"))
			check(svc.EnableVerifiedCampaignKey4331(c, "campaign", "operator", "key"))
			check(svc.SetMode(c, "running", "operator"))
			check(svc.SetModeWithAuditKey(c, "running", "operator", "key"))
		}
	}
}
