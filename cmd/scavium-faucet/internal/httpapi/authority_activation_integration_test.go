package httpapi

import (
	"bytes"
	"context"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type httpAuthorityRPC struct {
	owner common.Address
	fail  bool
}

func (r httpAuthorityRPC) ChainID(context.Context) (*big.Int, error) {
	if r.fail {
		return nil, context.DeadlineExceeded
	}
	return big.NewInt(31337), nil
}
func (r httpAuthorityRPC) BlockNumber(context.Context) (uint64, error) { return 100, nil }
func (r httpAuthorityRPC) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return []byte{0x60, 0x00}, nil
}
func (r httpAuthorityRPC) StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error) {
	return make([]byte, 32), nil
}
func (r httpAuthorityRPC) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	selector := msg.Data[:4]
	for _, v := range []struct{ signature, value string }{{"name()", "Example"}, {"symbol()", "EXM"}} {
		if bytes.Equal(selector, crypto.Keccak256([]byte(v.signature))[:4]) {
			out := make([]byte, 96)
			out[31] = 32
			out[63] = byte(len(v.value))
			copy(out[64:], v.value)
			return out, nil
		}
	}
	out := make([]byte, 32)
	if bytes.Equal(selector, crypto.Keccak256([]byte("decimals()"))[:4]) {
		out[31] = 18
	}
	if bytes.Equal(selector, crypto.Keccak256([]byte("owner()"))[:4]) {
		copy(out[12:], r.owner.Bytes())
	}
	return out, nil
}

func TestVerifiedActivationHTTPWithSQLiteAndRPC(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "activation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "http-reg", TokenID: "http-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err = store.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "http-campaign", Name: "HTTP integration", TokenID: reg.TokenID, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err = store.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	service := admin.NewSQLiteReadAdminService(store)
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner, fail: true}, 31337, 2, common.Hash{})
	deps := testAdminDeps()
	deps.AdminService = service
	handler := NewHandler(deps)
	request := func(path string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, adminRequest(http.MethodPost, path, nil))
		if rec.Code != want {
			t.Fatalf("%s: got %d want %d: %s", path, rec.Code, want, rec.Body.String())
		}
	}
	tokenPath := "/api/v1/admin/tokens/http-token/enable-verified"
	campaignPath := "/api/v1/admin/campaigns/http-campaign/enable-verified"
	request(tokenPath, http.StatusConflict)
	token, err := store.GetFaucetToken(ctx, reg.TokenID)
	if err != nil || token.Enabled {
		t.Fatalf("failed RPC enabled token: %+v %v", token, err)
	}
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	request(campaignPath, http.StatusConflict)
	request(tokenPath, http.StatusOK)
	request(campaignPath, http.StatusOK)
	token, err = store.GetFaucetToken(ctx, reg.TokenID)
	if err != nil || !token.Enabled {
		t.Fatalf("token not enabled: %+v %v", token, err)
	}
	active, err := store.GetCampaign(ctx, campaign.ID)
	if err != nil || !active.Enabled {
		t.Fatalf("campaign not enabled: %+v %v", active, err)
	}
	request(tokenPath, http.StatusConflict)
	request(campaignPath, http.StatusConflict)
}
