package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ownerKeySink5513 struct {
	ReadStore
	create, update, disable int
	lastKey                 string
}

func (s *ownerKeySink5513) CreateOwnerCampaignWithAuditKey(_ context.Context, _ common.Address, c domain.Campaign, _, key string) (domain.Campaign, error) {
	s.create++
	s.lastKey = key
	return c, nil
}
func (s *ownerKeySink5513) UpdateOwnerCampaignWithAuditCASKey(_ context.Context, _ common.Address, c domain.Campaign, _, _, key string) (domain.Campaign, error) {
	s.update++
	s.lastKey = key
	return c, nil
}
func (s *ownerKeySink5513) DisableOwnerCampaignWithAuditKey(_ context.Context, _ common.Address, _, _, key string) error {
	s.disable++
	s.lastKey = key
	return nil
}

func TestOwnerCampaign5513DirectServiceKeyParity(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	sink := &ownerKeySink5513{}
	svc := NewSQLiteReadAdminService(sink)
	req := CampaignRequest{ID: "campaign5513", Name: "owner", TokenID: "token5513", Scope: "public", BudgetWei: "100", Enabled: true}
	for _, key := range []string{"bad,key", " bad", "bad ", "unico-\u00e9", "bad\nkey", strings.Repeat("a", 129)} {
		req.RequestKey = key
		if _, err := svc.CreateOwnerCampaign(ctx, owner, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("create key %q: %v", key, err)
		}
		req.ExpectedUpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := svc.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("update key %q: %v", key, err)
		}
		if err := svc.DisableOwnerCampaignKey(ctx, owner, req.ID, "actor", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("disable key %q: %v", key, err)
		}
	}
	if sink.create != 0 || sink.update != 0 || sink.disable != 0 {
		t.Fatalf("invalid keys reached store: %+v", sink)
	}
	req.RequestKey = "Valid.Key-1_~!"
	req.ExpectedUpdatedAt = ""
	if _, err := svc.CreateOwnerCampaign(ctx, owner, req, "actor"); err != nil || sink.create != 1 || sink.lastKey != req.RequestKey {
		t.Fatalf("valid create err=%v sink=%+v", err, sink)
	}
	req.ExpectedUpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := svc.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); err != nil || sink.update != 1 || sink.lastKey != req.RequestKey {
		t.Fatalf("valid update err=%v sink=%+v", err, sink)
	}
	if err := svc.DisableOwnerCampaignKey(ctx, owner, req.ID, "actor", req.RequestKey); err != nil || sink.disable != 1 || sink.lastKey != req.RequestKey {
		t.Fatalf("valid disable err=%v sink=%+v", err, sink)
	}
}
