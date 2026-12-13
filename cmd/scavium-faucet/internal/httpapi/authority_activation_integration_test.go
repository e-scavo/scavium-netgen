package httpapi

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type httpAuthorityRPC struct {
	owner   common.Address
	chainID int64
	fail    bool
}

func (r httpAuthorityRPC) ChainID(context.Context) (*big.Int, error) {
	if r.fail {
		return nil, context.DeadlineExceeded
	}
	if r.chainID != 0 {
		return big.NewInt(r.chainID), nil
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
	if len(msg.Data) < 4 {
		return nil, errors.New("missing method selector")
	}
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
		return out, nil
	}
	if bytes.Equal(selector, crypto.Keccak256([]byte("owner()"))[:4]) {
		copy(out[12:], r.owner.Bytes())
		return out, nil
	}
	if bytes.Equal(selector, crypto.Keccak256([]byte("totalSupply()"))[:4]) || bytes.Equal(selector, crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		return out, nil
	}
	return nil, errors.New("unexpected RPC method")
}

func TestVerifiedActivationHTTPWithSQLiteAndRPC(t *testing.T) {
	ctx := context.Background()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "activation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	reg := domain.FaucetTokenRegistration{ID: "http-reg", TokenID: "http-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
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
	// Both endpoints must fail closed on a chain mismatch, without writing
	// success audit rows or changing persisted enabled flags.
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner, chainID: 1}, 31337, 2, common.Hash{})
	request(tokenPath, http.StatusConflict)
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: common.HexToAddress("0x3333333333333333333333333333333333333333")}, 31337, 2, common.Hash{})
	request(tokenPath, http.StatusConflict)
	auditCount := func(action string) int {
		t.Helper()
		entries, err := store.ListAdminAudit(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, entry := range entries {
			if entry.Action == action {
				n++
			}
		}
		return n
	}
	if n := auditCount("token_enable_authority_revalidated"); n != 0 {
		t.Fatalf("rejected activation wrote %d success audits", n)
	}
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
	request(campaignPath, http.StatusConflict)
	request(tokenPath, http.StatusOK)
	// The campaign activation must not reuse the successful token check.
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner, chainID: 1}, 31337, 2, common.Hash{})
	request(campaignPath, http.StatusConflict)
	// A campaign requires its own fresh authority check even after the
	// catalog token has been enabled successfully.
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: common.HexToAddress("0x3333333333333333333333333333333333333333")}, 31337, 2, common.Hash{})
	request(campaignPath, http.StatusConflict)
	if n := auditCount("campaign_enable_authority_revalidated"); n != 0 {
		t.Fatalf("rejected campaign wrote %d success audits", n)
	}
	service.ConfigureAuthorityActivation(httpAuthorityRPC{owner: owner}, 31337, 2, common.Hash{})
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
	if n := auditCount("token_enable_authority_revalidated"); n != 1 {
		t.Fatalf("token success audit count=%d", n)
	}
	if n := auditCount("campaign_enable_authority_revalidated"); n != 1 {
		t.Fatalf("campaign success audit count=%d", n)
	}
}

func (m httpAuthorityRPC) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}
