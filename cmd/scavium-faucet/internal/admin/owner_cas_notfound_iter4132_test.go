package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ownerCASMissing4132 struct {
	ReadStore
	calls   int
	failure error
}

func (s *ownerCASMissing4132) UpdateOwnerCampaignWithAuditCAS(_ context.Context, _ common.Address, _ domain.Campaign, _, _ string) (domain.Campaign, error) {
	s.calls++
	return domain.Campaign{}, s.failure
}

func TestOwnerCAS4132MissingCampaignDomainError(t *testing.T) {
	owner := common.HexToAddress("0x123")
	req := CampaignRequest{ID: "missing4132", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true, ExpectedUpdatedAt: "2026-11-28T12:00:00Z"}
	for _, tc := range []struct {
		name    string
		failure error
		want    error
	}{
		{"direct", domain.ErrNotFound, ErrNotFound},
		{"wrapped", errors.Join(errors.New("database"), domain.ErrNotFound), ErrNotFound},
		{"unrelated", errors.New("database unavailable"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &ownerCASMissing4132{failure: tc.failure}
			_, err := NewSQLiteReadAdminService(store).UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner")
			if store.calls != 1 {
				t.Fatalf("calls=%d", store.calls)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
			if tc.want == nil && (err == nil || errors.Is(err, ErrNotFound)) {
				t.Fatalf("unexpected error translation: %v", err)
			}
		})
	}
}
