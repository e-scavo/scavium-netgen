package admin

import (
	"context"
	"sync"
	"testing"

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
