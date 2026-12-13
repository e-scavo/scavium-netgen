package httpapi

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// A deterministic RPC barrier tests policy replacement during the verification
// window without relying on sleeps or the Go scheduler to produce a race.
type policyBarrierRPC4375 struct {
	httpAuthorityRPC
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (r *policyBarrierRPC4375) CallContract(ctx context.Context, msg ethereum.CallMsg, block *big.Int) ([]byte, error) {
	r.once.Do(func() { close(r.entered) })
	select {
	case <-r.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return r.httpAuthorityRPC.CallContract(ctx, msg, block)
}

func TestAdmin4375AuthorityPolicyReplacementWaitsForKeyedActivation(t *testing.T) {
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "policy.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			now := time.Now().UTC()
			owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
			contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
			reg := domain.FaucetTokenRegistration{ID: "policy-reg", TokenID: "policy-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
			ev := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
			if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, ev); err != nil {
				t.Fatal(err)
			}
			if kind == "campaign" {
				if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "policy-campaign", Name: "Policy", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
				// Campaign requires an already enabled token.
				svc := admin.NewSQLiteReadAdminService(db)
				svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
				if err = svc.EnableVerifiedTokenKey4331(ctx, reg.TokenID, "admin", "setup-token-4375"); err != nil {
					t.Fatal(err)
				}
			}
			rpc := &policyBarrierRPC4375{httpAuthorityRPC: httpAuthorityRPC{owner: owner}, entered: make(chan struct{}), release: make(chan struct{})}
			svc := admin.NewSQLiteReadAdminService(db)
			svc.ConfigureAuthorityActivation(rpc, 31337, 2, common.Hash{})
			activated := make(chan error, 1)
			go func() {
				if kind == "token" {
					activated <- svc.EnableVerifiedTokenKey4331(ctx, reg.TokenID, "admin", "race-token-4375")
				} else {
					activated <- svc.EnableVerifiedCampaignKey4331(ctx, "policy-campaign", "admin", "race-campaign-4375")
				}
			}()
			select {
			case <-rpc.entered:
			case <-time.After(5 * time.Second):
				t.Fatal("RPC verification never started")
			}
			replaced := make(chan struct{})
			go func() { svc.ConfigureAuthorityActivation(nil, 0, 0, common.Hash{}); close(replaced) }()
			select {
			case <-replaced:
				t.Fatal("policy replacement overtook in-flight verification")
			case <-time.After(40 * time.Millisecond):
			}
			close(rpc.release)
			select {
			case err = <-activated:
				if err != nil {
					t.Fatalf("activation: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("activation did not complete")
			}
			select {
			case <-replaced:
			case <-time.After(5 * time.Second):
				t.Fatal("policy replacement did not complete")
			}
			if kind == "token" {
				err = svc.EnableVerifiedTokenKey4331(ctx, reg.TokenID, "admin", "race-token-4375")
			} else {
				err = svc.EnableVerifiedCampaignKey4331(ctx, "policy-campaign", "admin", "race-campaign-4375")
			}
			if err == nil {
				t.Fatal("activation replay succeeded after policy revoked")
			}
		})
	}
}

// Cancellation while an RPC verification is blocked must not commit an
// activation receipt. The same key remains usable after RPC recovery.
func TestAdmin4376CancelledRPCDoesNotConsumeActivationKey(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "cancel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "cancel-reg", TokenID: "cancel-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, ev); err != nil {
		t.Fatal(err)
	}
	rpc := &policyBarrierRPC4375{httpAuthorityRPC: httpAuthorityRPC{owner: owner}, entered: make(chan struct{}), release: make(chan struct{})}
	svc := admin.NewSQLiteReadAdminService(db)
	svc.ConfigureAuthorityActivation(rpc, 31337, 2, common.Hash{})
	cancelledCtx, cancel := context.WithCancel(ctx)
	finished := make(chan error, 1)
	go func() {
		finished <- svc.EnableVerifiedTokenKey4331(cancelledCtx, reg.TokenID, "admin", "cancel-key-4376")
	}()
	select {
	case <-rpc.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("RPC verification never started")
	}
	cancel()
	select {
	case err = <-finished:
		if err == nil {
			t.Fatal("cancelled verification activated token")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled RPC did not return")
	}
	svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	if err = svc.EnableVerifiedTokenKey4331(ctx, reg.TokenID, "admin", "cancel-key-4376"); err != nil {
		t.Fatalf("retry after cancellation: %v", err)
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "token_enable_authority_revalidated" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("successful activation audits=%d want 1", count)
	}
}
