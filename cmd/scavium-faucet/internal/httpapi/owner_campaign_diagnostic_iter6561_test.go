package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

type codedOwnerErr6561 struct {
	code   int
	secret string
}

func (e codedOwnerErr6561) Error() string { return e.secret }
func (e codedOwnerErr6561) Code() int     { return e.code }

type stagedOwnerErr6561 struct {
	stage string
	err   error
}

func (e stagedOwnerErr6561) Error() string                  { return "secret error wrapper" }
func (e stagedOwnerErr6561) Unwrap() error                  { return e.err }
func (e stagedOwnerErr6561) OwnerCampaignStage6561() string { return e.stage }

func TestIter6561OwnerStorageDiagnosticRedactionAndCodes(t *testing.T) {
	for _, tc := range []struct {
		name              string
		err               error
		stage, class      string
		primary, extended int
	}{
		{"busy-snapshot", stagedOwnerErr6561{"challenge.reserve", codedOwnerErr6561{517, "wallet_signature=0xPRIVATE db=/SECRET"}}, "challenge.reserve", "sqlite_busy", 5, 517},
		{"writer-constraint", stagedOwnerErr6561{"campaign.write", codedOwnerErr6561{2067, "challenge_id=PRIVATE /SECRET"}}, "campaign.write", "sqlite_constraint", 19, 2067},
		{"writer-locked", stagedOwnerErr6561{"campaign.write", codedOwnerErr6561{262, "PRIVATE"}}, "campaign.write", "sqlite_locked", 6, 262},
		{"unavailable", admin.ErrAtomicAuditRequired, "create.mutation", "adapter_unavailable", 0, 0},
		{"cancel", context.Canceled, "create.mutation", "context_canceled", 0, 0},
		{"stage-injection", stagedOwnerErr6561{"wallet_signature=PRIVATE", errors.New("PRIVATE")}, "create.mutation", "other", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns?wallet_signature=0xPRIVATE", strings.NewReader("PRIVATE"))
			rec := httptest.NewRecorder()
			RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ownerCampaignDiagnostic6561([]*observability.Logger{observability.NewLogger(&logs)}, r, "create.mutation", tc.err, 3800*time.Microsecond)
			})).ServeHTTP(rec, req)
			out := logs.String()
			for _, secret := range []string{"PRIVATE", "SECRET", "wallet_signature", "challenge_id", "/SECRET"} {
				if strings.Contains(out, secret) {
					t.Fatalf("leaked %q in %s", secret, out)
				}
			}
			var entry map[string]interface{}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry["operation"] != tc.stage || entry["error_class"] != tc.class || int(entry["sqlite_primary"].(float64)) != tc.primary || int(entry["sqlite_extended"].(float64)) != tc.extended || entry["elapsed_ms"] != float64(3) {
				t.Fatalf("bad diagnostic %+v", entry)
			}
		})
	}
}

// Real HTTP POST (not a mock adapter): the Wallet's signed payload creates a
// disabled pilot, while GET with a fresh proof confirms owner-scoped persistence.
func TestIter6561RealOwnerHTTPPilotDisabledAndGET(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "owner-http6561.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9"), Decimals: 18,
		AmountWei: big.NewInt(1_000_000_000_000_000_000), DailyBudgetWei: big.NewInt(2_000_000_000_000_000_000),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadService(config.Config{}, db, db, db)
	writer := admin.NewSQLiteReadAdminService(db)
	sign := func() (string, string) {
		t.Helper()
		ch, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return ch.ID, "0x" + common.Bytes2Hex(sig)
	}
	id, sig := sign()
	payload, err := json.Marshal(map[string]any{
		"owner_address": owner.Hex(), "wallet_challenge_id": id, "wallet_signature": sig,
		"id": "sctest1-pilot-01", "name": "SCTEST1 - Campaña piloto 01", "token_id": "sctest1",
		"scope": "public", "budget_wei": "2000000000000000000", "enabled": false,
		"starts_at": "", "ends_at": "",
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handleWalletOwnerCampaigns(proof, writer, "", nil)(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("post=%d %s", rec.Code, rec.Body.String())
	}
	persisted, err := db.GetCampaign(ctx, "sctest1-pilot-01")
	if err != nil || persisted.Enabled || persisted.TokenID != "sctest1" || persisted.BudgetWei.Cmp(big.NewInt(2_000_000_000_000_000_000)) != 0 {
		t.Fatalf("wrong campaign %+v %v", persisted, err)
	}
	if _, err := db.GetWalletChallenge(ctx, id, owner, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("post did not consume proof: %v", err)
	}
	id2, sig2 := sign()
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns?owner_address="+owner.Hex()+"&wallet_challenge_id="+id2+"&wallet_signature="+sig2, nil)
	getRec := httptest.NewRecorder()
	handleWalletOwnerCampaigns(proof, writer, "", nil)(getRec, getReq)
	if getRec.Code != http.StatusOK || !strings.Contains(getRec.Body.String(), "sctest1-pilot-01") {
		t.Fatalf("GET=%d %s", getRec.Code, getRec.Body.String())
	}
}
