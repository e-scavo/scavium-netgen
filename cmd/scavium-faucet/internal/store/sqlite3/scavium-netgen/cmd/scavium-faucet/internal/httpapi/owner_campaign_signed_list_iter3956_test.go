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
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A real signed GET must return only the owner's persisted campaigns, obey
// pagination and consume its challenge exactly once, including read requests.
func TestOwnerCampaign3956SignedListPaginationAndReplay(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "signed-list.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3956", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000056"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	sign := func() (string, string) {
		t.Helper()
		challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return challenge.ID, "0x" + common.Bytes2Hex(sig)
	}
	for _, id := range []string{"campaign3956a", "campaign3956b"} {
		challenge, sig := sign()
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge + `","wallet_signature":"` + sig + `","id":"` + id + `","name":"signed","token_id":"token3956","scope":"public","budget_wei":"100","enabled":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: %d %s", id, rec.Code, rec.Body.String())
		}
	}
	seen := map[string]bool{}
	for offset := 0; offset < 2; offset++ {
		challenge, sig := sign()
		q := url.Values{"owner_address": {owner.Hex()}, "wallet_challenge_id": {challenge}, "wallet_signature": {sig}, "limit": {"1"}}
		if offset == 0 {
			q.Set("offset", "0")
		} else {
			q.Set("offset", "1")
		}
		// Iter3957: malformed pagination must not consume a valid one-use proof.
		if offset == 0 {
			invalid := url.Values{}
			for k, v := range q {
				invalid[k] = append([]string(nil), v...)
			}
			invalid.Set("limit", "0")
			bad := httptest.NewRecorder()
			handleWalletOwnerCampaigns(proof, svc, "", nil)(bad, httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns?"+invalid.Encode(), nil))
			if bad.Code != http.StatusBadRequest {
				t.Fatalf("invalid pagination: %d %s", bad.Code, bad.Body.String())
			}
		}
		path := "/api/v1/wallet/campaigns?" + q.Encode()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("list offset=%d: %d %s", offset, rec.Code, rec.Body.String())
		}
		var result struct {
			Campaigns []struct {
				ID string `json:"id"`
			} `json:"campaigns"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if len(result.Campaigns) != 1 {
			t.Fatalf("offset=%d: expected one campaign, got %+v", offset, result)
		}
		id := result.Campaigns[0].ID
		if seen[id] || (id != "campaign3956a" && id != "campaign3956b") {
			t.Fatalf("unexpected/duplicate campaign %q", id)
		}
		seen[id] = true
		replay := httptest.NewRecorder()
		handleWalletOwnerCampaigns(proof, svc, "", nil)(replay, httptest.NewRequest(http.MethodGet, path, nil))
		if replay.Code != http.StatusUnauthorized {
			t.Fatalf("GET proof replay: %d %s", replay.Code, replay.Body.String())
		}
	}
	if len(seen) != 2 {
		t.Fatalf("missing campaigns: %+v", seen)
	}
	// Iter3958: a different wallet with a valid independent signature must
	// not list campaigns owned by the first wallet.
	otherKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	otherOwner := crypto.PubkeyToAddress(otherKey.PublicKey)
	otherChallenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: otherOwner})
	if err != nil {
		t.Fatal(err)
	}
	otherSignature, err := crypto.Sign(accounts.TextHash([]byte(otherChallenge.Message)), otherKey)
	if err != nil {
		t.Fatal(err)
	}
	otherQuery := url.Values{"owner_address": {otherOwner.Hex()}, "wallet_challenge_id": {otherChallenge.ID}, "wallet_signature": {"0x" + common.Bytes2Hex(otherSignature)}, "limit": {"10"}}
	otherRec := httptest.NewRecorder()
	handleWalletOwnerCampaigns(proof, svc, "", nil)(otherRec, httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns?"+otherQuery.Encode(), nil))
	if otherRec.Code != http.StatusOK {
		t.Fatalf("other owner list: %d %s", otherRec.Code, otherRec.Body.String())
	}
	var otherResult struct {
		Campaigns []struct {
			ID string `json:"id"`
		} `json:"campaigns"`
	}
	if err := json.Unmarshal(otherRec.Body.Bytes(), &otherResult); err != nil {
		t.Fatal(err)
	}
	if len(otherResult.Campaigns) != 0 {
		t.Fatalf("owner isolation breached: %+v", otherResult.Campaigns)
	}
}
