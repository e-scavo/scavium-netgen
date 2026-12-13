package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// TestAdmin4442 exercises disable -> independently verified reactivation ->
// stale disable replay using the real HTTP/admin/SQLite paths and a deterministic
// authority RPC stub. It does not claim a live blockchain acceptance test.
func TestAdmin4442TokenDisableVerifiedReactivationStaleReplay(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lifecycle.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "lifecycle-reg-4442", TokenID: "lifecycle-token-4442", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "lifecycle-campaign-4442", Name: "Lifecycle", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = db.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	newHandler := func(rpcOwner common.Address) http.Handler {
		svc := admin.NewSQLiteReadAdminService(db)
		svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: rpcOwner}, 31337, 2, common.Hash{})
		deps := testAdminDeps()
		deps.AdminService = svc
		return NewHandler(deps)
	}
	h := newHandler(owner)
	call := func(endpoint, key string, want int, code string) {
		t.Helper()
		req := adminRequest(http.MethodPost, endpoint, nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want || (code != "" && !strings.Contains(rec.Body.String(), code)) {
			t.Fatalf("%s key=%s got=%d %s want=%d %s", endpoint, key, rec.Code, rec.Body.String(), want, code)
		}
	}
	token := "/api/v1/admin/tokens/" + reg.TokenID + "/enable-verified"
	disableToken := "/api/v1/admin/tokens/" + reg.TokenID + "/disable"
	call(token, "token4442-first", http.StatusOK, "")
	// Iter5066: verified on-chain authority cannot be revoked by the ordinary
	// administrative disable endpoint. The old lifecycle assumed a successful
	// disable and consequently tested a stale replay of a mutation that must
	// never be allowed. Keep the historical test identity, but certify the
	// actual cross-layer authority contract across a SQLite reopen instead.
	call(disableToken, "disable-token4442", http.StatusConflict, "token_disable_state_conflict")
	call(disableToken, "disable-token4442", http.StatusConflict, "token_disable_state_conflict")
	// The unkeyed route must enforce the same authority fence.
	unkeyed := adminRequest(http.MethodPost, disableToken, nil)
	unkeyedRec := httptest.NewRecorder()
	h.ServeHTTP(unkeyedRec, unkeyed)
	if unkeyedRec.Code != http.StatusConflict || !strings.Contains(unkeyedRec.Body.String(), "token_disable_state_conflict") {
		t.Fatalf("unkeyed verified disable: %d %s", unkeyedRec.Code, unkeyedRec.Body.String())
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = newHandler(common.HexToAddress("0x3333333333333333333333333333333333333333"))
	call(disableToken, "disable-token4442", http.StatusConflict, "token_disable_state_conflict")
	// Iter5255: changing the idempotency key cannot bypass verified authority.
	call(disableToken, "disable-token5255-distinct", http.StatusConflict, "token_disable_state_conflict")
	// Iter5256: an RPC signer/owner mismatch after reopen must not grant
	// a new activation or weaken the existing verified registration.
	call(token, "token5256-wrong-owner", http.StatusServiceUnavailable, "verified_activation_retry_required")
	// Iter5257: retrying the same failed activation key remains fail-closed.
	call(token, "token5256-wrong-owner", http.StatusServiceUnavailable, "verified_activation_retry_required")
	// Iter5259: the unkeyed route must reject a mismatched live authority
	// independently of the durable idempotency adapter.
	unkeyedActivate := adminRequest(http.MethodPost, token, nil)
	unkeyedActivate.Header.Del("Idempotency-Key")
	unkeyedActivateRec := httptest.NewRecorder()
	h.ServeHTTP(unkeyedActivateRec, unkeyedActivate)
	if unkeyedActivateRec.Code != http.StatusConflict || !strings.Contains(unkeyedActivateRec.Body.String(), "authority_revalidation_failed") {
		t.Fatalf("unkeyed activation wrong authority: %d %s", unkeyedActivateRec.Code, unkeyedActivateRec.Body.String())
	}
	// Iter5260: malformed and unsupported requests cannot bypass the
	// verified-disable authority guard or publish mutation audits.
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		req := adminRequest(method, disableToken, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("verified disable method %s: %d %s", method, rec.Code, rec.Body.String())
		}
	}
	got, err := db.GetFaucetToken(ctx, reg.TokenID)
	if err != nil || !got.Enabled {
		t.Fatalf("protected verified token changed state: %+v %v", got, err)
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range audits {
		counts[a.Action]++
	}
	if counts["token_disable"] != 0 || counts["token_enable_authority_revalidated"] != 1 {
		t.Fatalf("protected disable published unexpected audit: %+v", counts)
	}

}
