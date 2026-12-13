package httpapi

import (
	"context"
	"database/sql"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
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

// Independently signed, persisted challenges compete to disable one campaign.
// Exactly one transaction may change state and emit an audit record.
func TestOwnerCampaign3950ConcurrentSignedDisable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3950", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000050"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	sign := func(fields string) string {
		t.Helper()
		challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
	}
	create := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(sign(`"id":"campaign3950","name":"before","token_id":"token3950","scope":"public","budget_wei":"100","enabled":true`)))
	create.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	handleWalletOwnerCampaigns(proof, svc, "", nil)(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create %d %s", created.Code, created.Body.String())
	}
	const n = 6
	bodies := make([]string, n)
	for i := range bodies {
		bodies[i] = sign(`"id":"campaign3950"`)
	}
	codes := make([]int, n)
	details := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range bodies {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns/campaign3950/disable", strings.NewReader(bodies[i]))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
			codes[i] = rec.Code
			details[i] = rec.Body.String()
		}(i)
	}
	close(start)
	wg.Wait()
	successes := 0
	for _, code := range codes {
		if code == http.StatusOK {
			successes++
		}
	}
	if successes > 1 {
		t.Fatalf("multiple concurrent disables succeeded: codes=%v bodies=%v", codes, details)
	}
	// A competing request can commit while its response is unsuccessful due
	// to contention. Verify durable invariants independently of status codes.
	campaign, err := db.GetCampaign(ctx, "campaign3950")
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Enabled {
		t.Fatalf("no disable committed; codes=%v bodies=%v", codes, details)
	}
	var count int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target='campaign3950'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one durable disable audit, got %d", count)
	}
	// Iter3953: the same service must remain operational after simultaneous
	// signed writes, even when some requests were rejected by SQLite contention.
	// Use a fresh challenge and a different campaign to verify recovery.
	followup := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(sign(`"id":"campaign3953","name":"after-contention","token_id":"token3950","scope":"public","budget_wei":"50","enabled":true`)))
	followup.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	handleWalletOwnerCampaigns(proof, svc, "", nil)(result, followup)
	if result.Code != http.StatusCreated {
		t.Fatalf("post-contention create %d %s; prior codes=%v", result.Code, result.Body.String(), codes)
	}
	persisted, err := db.GetCampaign(ctx, "campaign3953")
	if err != nil || !persisted.Enabled {
		t.Fatalf("post-contention campaign not persisted: %+v %v", persisted, err)
	}
}
