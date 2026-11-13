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

// An operator policy revocation must not complete while a verified activation
// is still using the old policy. This tests both activation paths without RPC.
type blockingAuthorityActivationStore struct {
	ReadStore
	started chan struct{}
	release chan struct{}
}

func (s *blockingAuthorityActivationStore) GetCampaign(context.Context, string) (domain.Campaign, error) {
	return domain.Campaign{ID: "campaign", TokenID: "dynamic"}, nil
}
func (s *blockingAuthorityActivationStore) RevalidateAndEnableToken(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error {
	close(s.started)
	<-s.release
	return nil
}
func (s *blockingAuthorityActivationStore) RevalidateAndEnableCampaign(context.Context, string, string, chain.AuthorityReader, int64, uint64, common.Hash) error {
	close(s.started)
	<-s.release
	return nil
}

func TestAuthorityPolicyReplacementWaitsForActivation(t *testing.T) {
	for _, campaign := range []bool{false, true} {
		t.Run(map[bool]string{false: "token", true: "campaign"}[campaign], func(t *testing.T) {
			store := &blockingAuthorityActivationStore{started: make(chan struct{}), release: make(chan struct{})}
			svc := NewSQLiteReadAdminService(store)
			svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, common.Hash{})
			activationDone := make(chan error, 1)
			go func() {
				if campaign {
					activationDone <- svc.EnableVerifiedCampaign(context.Background(), "campaign", "operator")
				} else {
					activationDone <- svc.EnableVerifiedToken(context.Background(), "dynamic", "operator")
				}
			}()
			<-store.started
			// The exclusive policy lock must not be obtainable while the
			// activation is in progress. TryLock avoids timing-based assertions.
			if svc.authorityMu.TryLock() {
				svc.authorityMu.Unlock()
				close(store.release)
				<-activationDone
				t.Fatal("policy can be replaced before verified activation completes")
			}
			close(store.release)
			if err := <-activationDone; err != nil {
				t.Fatal(err)
			}
			if !svc.authorityMu.TryLock() {
				t.Fatal("activation retained authority policy lock")
			}
			svc.authorityMu.Unlock()
			svc.ConfigureAuthorityActivation(nil, 0, 0, common.Hash{})
		})
	}
}

// A reserved-token configuration refresh must not complete while either
// verified activation path is still running against the previous policy.
func TestReservedPolicyRefreshWaitsForVerifiedActivation(t *testing.T) {
	for _, campaign := range []bool{false, true} {
		t.Run(map[bool]string{false: "token", true: "campaign"}[campaign], func(t *testing.T) {
			store := &blockingAuthorityActivationStore{started: make(chan struct{}), release: make(chan struct{})}
			svc := NewSQLiteReadAdminService(store)
			svc.ConfigureAuthorityActivation(unusedAuthorityReader{}, 31337, 2, common.Hash{})
			svc.SetReservedTokenIDs([]string{"native"})
			done := make(chan error, 1)
			go func() {
				if campaign {
					done <- svc.EnableVerifiedCampaign(context.Background(), "campaign", "operator")
				} else {
					done <- svc.EnableVerifiedToken(context.Background(), "dynamic", "operator")
				}
			}()
			<-store.started
			if svc.reservedMu.TryLock() {
				svc.reservedMu.Unlock()
				close(store.release)
				<-done
				t.Fatal("reserved-token policy can change during verified activation")
			}
			close(store.release)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if !svc.reservedMu.TryLock() {
				t.Fatal("activation retained reserved-token policy lock")
			}
			svc.reservedMu.Unlock()
			svc.SetReservedTokenIDs([]string{"native", "dynamic"})
			if err := svc.EnableVerifiedToken(context.Background(), "dynamic", "operator"); err == nil {
				t.Fatal("new reserved-token policy was not enforced")
			}
		})
	}
}
