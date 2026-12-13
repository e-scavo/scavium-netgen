package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

func TestIter6563ForeignOwnerCannotReadFundingNoMutation(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-isolation.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	other := crypto.PubkeyToAddress(otherKey.PublicKey)
	amount := big.NewInt(1000000000000000000)
	token := domain.FaucetTokenCatalogEntry{
		ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9"),
		Decimals: 18, AmountWei: amount, DailyBudgetWei: new(big.Int).Mul(amount, big.NewInt(10)),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	}
	if _, err := db.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	// The campaign is created with the owner's valid, one-use signed proof.
	ownerChallenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	ownerSig, err := crypto.Sign(accounts.TextHash([]byte(ownerChallenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "sctest1-pilot-1", Name: "Pilot", TokenID: "sctest1", Scope: "public", BudgetWei: new(big.Int).Mul(amount, big.NewInt(2)), Enabled: false}
	if err := db.RunOwnerCampaignWalletMutation(ctx, owner, ownerChallenge.ID, "0x"+common.Bytes2Hex(ownerSig), func(c context.Context) error {
		_, e := db.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}

	processor := funding.NewProcessor(db, &fundingRPCFake6562{}, &fundingRPCFake6562{},
		common.HexToAddress("0x5555555555555555555555555555555555555555"), 1987374788, 10, nil)
	endpoint := "/api/v1/wallet/campaigns/sctest1-pilot-1/funding"
	foreignChallenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: other})
	if err != nil {
		t.Fatal(err)
	}
	foreignSig, err := crypto.Sign(accounts.TextHash([]byte(foreignChallenge.Message)), otherKey)
	if err != nil {
		t.Fatal(err)
	}
	query := url.Values{"owner_address": {other.Hex()}, "wallet_challenge_id": {foreignChallenge.ID}, "wallet_signature": {"0x" + common.Bytes2Hex(foreignSig)}}
	route := routeWalletFunding6562(read, admin.NewSQLiteReadAdminService(db), "", nil,
		"/api/v1/wallet/campaigns/", processor)
	resp := httptest.NewRecorder()
	route(resp, httptest.NewRequest(http.MethodGet, endpoint+"?"+query.Encode(), nil))
	if resp.Code != http.StatusNotFound {
		t.Fatalf("foreign signed funding GET=%d: %s", resp.Code, resp.Body.String())
	}
	// Foreign reads never mutate funding credits or campaign status. The
	// owner can still read their original disabled campaign afterward.
	ownerChallenge, err = read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	ownerSig, err = crypto.Sign(accounts.TextHash([]byte(ownerChallenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	query = url.Values{"owner_address": {owner.Hex()}, "wallet_challenge_id": {ownerChallenge.ID}, "wallet_signature": {"0x" + common.Bytes2Hex(ownerSig)}}
	resp = httptest.NewRecorder()
	route(resp, httptest.NewRequest(http.MethodGet, endpoint+"?"+query.Encode(), nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("owner signed funding GET=%d: %s", resp.Code, resp.Body.String())
	}
	var snapshot funding.Snapshot
	if err := json.Unmarshal(resp.Body.Bytes(), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Enabled || snapshot.TokenCreditedWei != "0" || snapshot.GasCreditedWei != "0" || snapshot.BudgetWei != "2000000000000000000" {
		t.Fatalf("owner campaign changed: %+v", snapshot)
	}
}
