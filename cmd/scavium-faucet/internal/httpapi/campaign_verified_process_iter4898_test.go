package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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

// Iter4898: verified authority is reconstructed in a fresh operating-system
// process for every request. Neither the service nor the authority verifier
// shares state with the process that committed the preceding operation.
func TestCampaign4898VerifiedProcessWorker(t *testing.T) {
	mode := os.Getenv("SCAVIUM_4898_MODE")
	if mode == "" {
		return
	}
	db, err := sqlite.Open(os.Getenv("SCAVIUM_4898_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	svc := admin.NewSQLiteReadAdminService(db)
	if mode == "wrong-owner" {
		owner = common.HexToAddress("0x3333333333333333333333333333333333333333")
	}
	svc.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	deps := testAdminDeps()
	deps.AdminService = svc
	path := "/api/v1/admin/campaigns/process4898/enable-verified"
	key := "process4898-activation"
	want, code := http.StatusOK, ""
	switch mode {
	case "token":
		path = "/api/v1/admin/tokens/process4898-token/enable-verified"
		key = "process4898-token"
	case "activate", "replay":
	case "wrong-owner":
		key = "process4898-wrong-owner"
		want = http.StatusServiceUnavailable
		code = "verified_activation_retry_required"
	case "disable":
		path = "/api/v1/admin/campaigns/process4898/disable"
		key = "process4898-disable"
	case "stale":
		want = http.StatusConflict
		code = "verified_activation_superseded"
	default:
		t.Fatalf("unknown mode %q", mode)
	}
	req := adminRequest(http.MethodPost, path, nil)
	req.Header.Set("Idempotency-Key", key)
	rec := httptest.NewRecorder()
	NewHandler(deps).ServeHTTP(rec, req)
	if rec.Code != want || (code != "" && !strings.Contains(rec.Body.String(), code)) {
		t.Fatalf("%s got %d %s", mode, rec.Code, rec.Body.String())
	}
}

func TestCampaign4898VerifiedActivationIndependentProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "verified-process.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "process4898-reg", TokenID: "process4898-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err := db.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateCampaign(ctx, domain.Campaign{ID: "process4898", Name: "Process", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"token", "wrong-owner", "activate", "replay", "disable", "stale"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4898VerifiedProcessWorker$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_4898_MODE="+mode, "SCAVIUM_4898_DB="+path)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", mode, err, out)
		}
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := db.GetCampaign(ctx, "process4898")
	if err != nil || got.Enabled {
		t.Fatalf("stale replay changed campaign: %+v %v", got, err)
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range audits {
		counts[a.Action]++
	}
	if counts["campaign_enable_authority_revalidated"] != 1 || counts["campaign_disable"] != 1 || counts["token_enable_authority_revalidated"] != 1 {
		t.Fatalf("unexpected audits: %+v", counts)
	}
}
