package httpapi

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5701WalletInvalidERC20MetadataNotAdvertised(t *testing.T) {
	addr := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 0
	cfg.DefaultTokenID = "erc-256"
	cfg.DailyBudgetWei = nil
	cfg.Tokens = []config.TokenConfig{{ID: "erc-256", Symbol: "TST", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 256, AmountWei: big.NewInt(8)}}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			var svc faucet.ReadService
			if persistent {
				db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "bad-token-5701.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				svc = faucet.NewPersistentReadService(cfg, db, db, nil)
			} else {
				svc = faucet.NewInMemoryReadService(cfg)
			}
			h := NewHandler(Dependencies{ReadService: svc})
			for _, path := range []string{"/api/v1/address/" + addr.Hex() + "/status", "/api/v1/faucet/address/" + addr.Hex() + "/eligibility"} {
				t.Run(path, func(t *testing.T) {
					resp := httptest.NewRecorder()
					h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
					if resp.Code != http.StatusOK {
						t.Fatalf("HTTP %d: %s", resp.Code, resp.Body.String())
					}
					var status faucet.AddressStatusResponse
					if err := json.Unmarshal(resp.Body.Bytes(), &status); err != nil {
						t.Fatal(err)
					}
					if status.Eligible || status.Reason != "invalid_token" || len(status.Tokens) != 1 || status.Tokens[0].Eligible || status.Tokens[0].Reason != "invalid_token" {
						t.Fatalf("bad ERC20 advertised: %+v", status)
					}
				})
			}
		})
	}
}
