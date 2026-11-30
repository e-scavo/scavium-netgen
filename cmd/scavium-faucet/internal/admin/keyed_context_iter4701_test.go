package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestKeyed4701RejectsNilAndCanceledContext(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name     string
		ctx      context.Context
		canceled bool
	}{
		{"nil", nil, false}, {"canceled", canceled, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := []struct {
				name string
				run  func() error
			}{
				{"update_campaign", func() error {
					_, err := s.UpdateCampaignKey4402(tc.ctx, "c", CampaignRequest{}, "actor", "key")
					return err
				}},
				{"disable_campaign", func() error { return s.DisableCampaignKey4399(tc.ctx, "c", "actor", "key") }},
				{"allowlist", func() error { return s.AddAllowlistEntryWithKey(tc.ctx, AllowlistAddRequest{}, "actor", "key") }},
				{"disable_owner", func() error {
					return s.DisableOwnerCampaignKey(tc.ctx, common.HexToAddress("0x1234"), "c", "actor", "key")
				}},
			}
			for _, call := range calls {
				t.Run(call.name, func(t *testing.T) {
					err := call.run()
					if err == nil {
						t.Fatal("invalid context accepted")
					}
					if tc.canceled && !errors.Is(err, context.Canceled) {
						t.Fatalf("expected cancellation, got %v", err)
					}
				})
			}
		})
	}
}

func TestKeyed4702RejectsInvalidRequestKeys(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	for _, key := range []string{"", "   ", string(make([]byte, 129))} {
		ctx := context.Background()
		calls := []func() error{
			func() error { _, err := s.UpdateCampaignKey4402(ctx, "c", CampaignRequest{}, "actor", key); return err },
			func() error { return s.DisableCampaignKey4399(ctx, "c", "actor", key) },
			func() error { return s.AddAllowlistEntryWithKey(ctx, AllowlistAddRequest{}, "actor", key) },
		}
		for i, call := range calls {
			if err := call(); !errors.Is(err, ErrAtomicAuditRequired) {
				t.Fatalf("key %q operation %d: %v", key, i, err)
			}
		}
	}
}
