package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A CAS-only adapter is valid for versioned requests, but never for legacy
// unversioned writes. No hidden fallback or audit-free write is allowed.
type ownerCASOnly4121 struct {
	ReadStore
	calls    int
	expected string
}

func (s *ownerCASOnly4121) UpdateOwnerCampaignWithAuditCAS(_ context.Context, _ common.Address, c domain.Campaign, _, expected string) (domain.Campaign, error) {
	s.calls++
	s.expected = expected
	return c, nil
}

type ownerLegacyOnly4121 struct {
	ReadStore
	calls int
}

func (s *ownerLegacyOnly4121) UpdateOwnerCampaignWithAudit(_ context.Context, _ common.Address, c domain.Campaign, _ string) (domain.Campaign, error) {
	s.calls++
	return c, nil
}

func TestOwnerCAS4121CapabilityNegotiation(t *testing.T) {
	owner := common.HexToAddress("0x123")
	req := CampaignRequest{ID: "campaign4121", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true, ExpectedUpdatedAt: "2026-11-28T12:00:00Z"}
	cas := &ownerCASOnly4121{}
	svc := NewSQLiteReadAdminService(cas)
	if _, err := svc.UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); err != nil {
		t.Fatalf("CAS-only adapter rejected: %v", err)
	}
	if cas.calls != 1 || cas.expected != req.ExpectedUpdatedAt {
		t.Fatalf("CAS calls=%d expected=%q", cas.calls, cas.expected)
	}
	req.ExpectedUpdatedAt = ""
	if _, err := svc.UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("legacy fallback: %v", err)
	}
	if cas.calls != 1 {
		t.Fatal("unexpected CAS call")
	}
	legacy := &ownerLegacyOnly4121{}
	svc = NewSQLiteReadAdminService(legacy)
	req.ExpectedUpdatedAt = "2026-11-28T12:00:00Z"
	if _, err := svc.UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("version silently ignored: %v", err)
	}
	if legacy.calls != 0 {
		t.Fatal("legacy write invoked despite version precondition")
	}
	req.ExpectedUpdatedAt = ""
	if _, err := svc.UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); err != nil {
		t.Fatalf("legacy write rejected: %v", err)
	}
	if legacy.calls != 1 {
		t.Fatal("legacy write not invoked")
	}
}

// A canceled request must not reach either transactional capability, even
// when the adapter itself does not honor context cancellation.
func TestOwnerCAS4122CanceledBeforeWrite(t *testing.T) {
	owner := common.HexToAddress("0x123")
	req := CampaignRequest{ID: "campaign4122", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true, ExpectedUpdatedAt: "2026-11-28T12:00:00Z"}
	cas := &ownerCASOnly4121{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewSQLiteReadAdminService(cas).UpdateOwnerCampaign(ctx, owner, req.ID, req, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("CAS cancel: %v", err)
	}
	if cas.calls != 0 {
		t.Fatal("CAS invoked after cancellation")
	}
	req.ExpectedUpdatedAt = ""
	legacy := &ownerLegacyOnly4121{}
	if _, err := NewSQLiteReadAdminService(legacy).UpdateOwnerCampaign(ctx, owner, req.ID, req, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("legacy cancel: %v", err)
	}
	if legacy.calls != 0 {
		t.Fatal("legacy write invoked after cancellation")
	}
}

// Iter4138: direct service callers must not bypass HTTP preflight validation
// and must never reach either persistence adapter on malformed CAS input.
func TestOwnerCAS4138DirectInvalidVersionDoesNotWrite(t *testing.T) {
	owner := common.HexToAddress("0x123")
	req := CampaignRequest{ID: "campaign4138", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true}
	cas := &ownerCASOnly4121{}
	legacy := &ownerLegacyOnly4121{}
	for _, version := range []string{" ", "\t", "not-a-date", "2026-99-28T12:00:00Z"} {
		req.ExpectedUpdatedAt = version
		if _, err := NewSQLiteReadAdminService(cas).UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("CAS version %q: %v", version, err)
		}
		if _, err := NewSQLiteReadAdminService(legacy).UpdateOwnerCampaign(context.Background(), owner, req.ID, req, "owner"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("legacy version %q: %v", version, err)
		}
	}
	if cas.calls != 0 || legacy.calls != 0 {
		t.Fatalf("writes CAS=%d legacy=%d", cas.calls, legacy.calls)
	}
}
