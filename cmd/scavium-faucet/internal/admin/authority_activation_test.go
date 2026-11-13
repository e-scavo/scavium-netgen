package admin

import (
	"context"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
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

// The operator can replace the trusted policy while requests are in flight.
// Each request must observe one complete policy, never a mix of two revisions.
func TestAuthorityActivationPolicySnapshotConcurrent(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	roleA := common.HexToHash("0x01")
	roleB := common.HexToHash("0x02")
	svc.ConfigureAuthorityActivation(nil, 111, 2, roleA)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			svc.ConfigureAuthorityActivation(nil, 111, 2, roleA)
			svc.ConfigureAuthorityActivation(nil, 222, 5, roleB)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_, chainID, confirmations, role := svc.authoritySnapshot()
			if !((chainID == 111 && confirmations == 2 && role == roleA) ||
				(chainID == 222 && confirmations == 5 && role == roleB)) {
				t.Errorf("torn authority policy: chain=%d confirmations=%d role=%s", chainID, confirmations, role.Hex())
				return
			}
		}
	}()
	wg.Wait()
}

// A runtime policy refresh must never race with the reserved-ID guard used
// by privileged token activation and registration paths.
func TestSQLiteReservedTokenIDsConcurrentRefresh(t *testing.T) {
	svc := NewSQLiteReadAdminService(nil)
	svc.SetReservedTokenIDs([]string{"native"})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			svc.SetReservedTokenIDs([]string{"native", "other"})
			svc.SetReservedTokenIDs([]string{"native"})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			if !svc.isReservedTokenID("native") {
				t.Error("immutable token ID became unreserved during refresh")
				return
			}
		}
	}()
	wg.Wait()
}

// The reserved-ID check must apply to campaign activation as well as tokens.
// A config-backed token must never be shadowed by a dynamic catalog row.
type reservedCampaignActivationStore struct {
	ReadStore
	campaign domain.Campaign
	invoked  bool
}

func (s *reservedCampaignActivationStore) GetCampaign(context.Context, string) (domain.Campaign, error) {
	return s.campaign, nil
}
func (s *reservedCampaignActivationStore) RevalidateAndEnableToken(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error {
	s.invoked = true
	return nil
}
func (s *reservedCampaignActivationStore) RevalidateAndEnableCampaign(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error {
	s.invoked = true
	return nil
}

type unusedAuthorityReader struct{ chain.AuthorityReader }

func TestVerifiedCampaignRejectsReservedTokenBeforeStoreActivation(t *testing.T) {
	store := &reservedCampaignActivationStore{campaign: domain.Campaign{ID: "campaign", TokenID: "native"}}
	svc := NewSQLiteReadAdminService(store)
	svc.SetReservedTokenIDs([]string{"native"})
	svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, common.Hash{})
	if err := svc.EnableVerifiedCampaign(context.Background(), "campaign", "operator"); err == nil {
		t.Fatal("reserved token campaign activated")
	}
	if store.invoked {
		t.Fatal("persistent activation invoked for reserved token")
	}
}
