package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestWalletNetworkPublicContract6467(t *testing.T) {
	for _, withPublic := range []bool{false, true} {
		cfg := config.Defaults()
		cfg.RPCURL = "https://hidden-internal-rpc.example/sender?key=DO-NOT-EXPOSE"
		if withPublic {
			cfg.WalletPublicRPCURL = "https://public-wallet-rpc.example/"
		}
		h := NewHandler(Dependencies{ReadService: faucet.NewInMemoryReadService(cfg)})
		for _, endpoint := range []string{"/api/v1/config", "/api/v1/faucet/config"} {
			req := httptest.NewRequest(http.MethodGet, endpoint, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("unexpected public config status: %d %s", rec.Code, rec.Body.String())
			}
			body := rec.Body.String()
			if strings.Contains(body, "DO-NOT-EXPOSE") || strings.Contains(body, "hidden-internal-rpc") {
				t.Fatal("sender RPC leaked through public config")
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(body), &data); err != nil {
				t.Fatal(err)
			}
			public, exists := data["wallet_public_rpc_url"]
			if withPublic && (!exists || public != cfg.WalletPublicRPCURL) {
				t.Fatalf("wallet public RPC not advertised: %v", data)
			}
			if !withPublic && exists {
				t.Fatalf("optional network onboarding improperly enabled: %v", data)
			}
		}
	}
}
