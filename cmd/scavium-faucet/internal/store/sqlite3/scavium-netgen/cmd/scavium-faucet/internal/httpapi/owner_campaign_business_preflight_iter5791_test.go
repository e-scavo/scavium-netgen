package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// A controlled non-consuming signature check models a valid signed proof
// while counting real consuming verifier calls independently.
type proofChecked5791 struct{ *proofFault5500 }

func (*proofChecked5791) CheckWalletProof(context.Context, common.Address, string, string) error {
	return nil
}

// A proof adapter for SQLite tests must expose the same durable store as the
// campaign writer. Without this contract, production intentionally returns 503
// before any business preflight: falling back to proof-first is unsafe.
type proofSQLite5792 struct {
	*proofChecked5791
	store *sqlite.Store
}

func (p *proofSQLite5792) WalletChallengeAtomicStore5801() any { return p.store }

// A deterministic ownership or duplicate rejection must not burn a Wallet
// challenge; the final admin writer still checks authority atomically.
func TestIter5791OwnerBusinessPreflightDoesNotBurnWalletProof(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress(owner5500)
	mem := admin.NewInMemoryAdminService()
	proof := &proofChecked5791{proofFault5500: &proofFault5500{}}
	cases := []struct{ name, method, path, body string }{
		{"create-without-token", http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500},
		{"update-missing", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", ownerPayload5500},
		{"disable-missing", http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable", ownerPayload5500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := sendOwner5500(t, proof, mem, tc.method, tc.path, tc.body, nil)
			if rec.Code != http.StatusBadRequest || proof.calls != 0 {
				t.Fatalf("status=%d proof.calls=%d body=%s", rec.Code, proof.calls, rec.Body.String())
			}
		})
	}
	_, err := mem.CreateToken(ctx, admin.TokenRequest{ID: "token5500", Symbol: "T", Name: "Owner", Type: "erc20", Address: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "1", Enabled: true, OwnerAddress: owner.Hex()}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	_, err = mem.CreateOwnerCampaign(ctx, owner, admin.CampaignRequest{ID: "campaign5500", Name: "Stored", TokenID: "token5500", Scope: "public", Enabled: true}, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	rec := sendOwner5500(t, proof, mem, http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500, nil)
	if rec.Code != http.StatusBadRequest || proof.calls != 0 {
		t.Fatalf("duplicate status=%d proof=%d body=%s", rec.Code, proof.calls, rec.Body.String())
	}
}

func TestIter5792SQLiteOwnerBusinessPreflightRejectsMissingTokenAndDuplicateBeforeProof(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-preflight.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner := common.HexToAddress(owner5500)
	svc := admin.NewSQLiteReadAdminService(db)
	proof := &proofSQLite5792{proofChecked5791: &proofChecked5791{proofFault5500: &proofFault5500{}}, store: db}
	rec := sendOwner5500(t, proof, svc, http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500, nil)
	if rec.Code != http.StatusBadRequest || proof.calls != 0 {
		t.Fatalf("missing token status=%d proof=%d body=%s", rec.Code, proof.calls, rec.Body.String())
	}
	_, err = db.CreateFaucetToken(context.Background(), domain.FaucetTokenCatalogEntry{ID: "token5500", Symbol: "OW", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	req := admin.CampaignRequest{ID: "campaign5500", Name: "Existing", TokenID: "token5500", Scope: "public", Enabled: true}
	if _, err := svc.CreateOwnerCampaign(context.Background(), owner, req, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	rec = sendOwner5500(t, proof, svc, http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500, nil)
	if rec.Code != http.StatusBadRequest || proof.calls != 0 {
		t.Fatalf("duplicate status=%d proof=%d body=%s", rec.Code, proof.calls, rec.Body.String())
	}
	rec = sendOwner5500(t, proof, svc, http.MethodPost, "/api/v1/wallet/campaigns/missing/disable", ownerPayload5500, nil)
	if rec.Code != http.StatusBadRequest || proof.calls != 0 {
		t.Fatalf("missing disable status=%d proof=%d body=%s", rec.Code, proof.calls, rec.Body.String())
	}
}
