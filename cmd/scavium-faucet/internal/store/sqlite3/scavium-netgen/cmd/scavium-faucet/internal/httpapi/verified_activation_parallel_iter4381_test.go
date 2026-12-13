package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Concurrent independent HTTP handlers must not create duplicate receipts or
// audit entries when clients retry the same verified activation key.
func TestAdmin4381ParallelHTTPActivationSingleReceipt(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "parallel.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "parallel-reg", TokenID: "parallel-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "parallel-campaign", Name: "Parallel", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	makeHandler := func() http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	handlers := []http.Handler{makeHandler(), makeHandler(), makeHandler(), makeHandler()}
	for _, tc := range []struct{ path, key, action string }{{"/api/v1/admin/tokens/parallel-token/enable-verified", "parallel-token-key", "token_enable_authority_revalidated"}, {"/api/v1/admin/campaigns/parallel-campaign/enable-verified", "parallel-campaign-key", "campaign_enable_authority_revalidated"}} {
		var wg sync.WaitGroup
		start := make(chan struct{})
		statuses := make([]int, len(handlers))
		for i, h := range handlers {
			wg.Add(1)
			go func(i int, h http.Handler) {
				defer wg.Done()
				<-start
				req := adminRequest(http.MethodPost, tc.path, nil)
				req.Header.Set("Idempotency-Key", tc.key)
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				statuses[i] = rec.Code
			}(i, h)
		}
		close(start)
		wg.Wait()
		ok := 0
		for _, status := range statuses {
			if status == http.StatusOK {
				ok++
			} else if status != http.StatusServiceUnavailable {
				t.Fatalf("%s statuses=%v", tc.action, statuses)
			}
		}
		if ok == 0 {
			t.Fatalf("no successful activation %s statuses=%v", tc.action, statuses)
		}
		// Every uncertain request can safely retry after the first commit.
		for _, h := range handlers {
			req := adminRequest(http.MethodPost, tc.path, nil)
			req.Header.Set("Idempotency-Key", tc.key)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("retry %s status=%d body=%s", tc.action, rec.Code, rec.Body.String())
			}
		}
		audits, err := db.ListAdminAudit(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, a := range audits {
			if a.Action == tc.action {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("%s audit count=%d, want 1", tc.action, count)
		}
	}
}
