package httpapi

import (
	"context"
	"database/sql"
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

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// A historical import may store the same EVM address without EIP-55 casing.
// Restarts must not make it appear eligible or hide its claim history.
func TestIter5697WalletHistoryAndCooldownLegacyAddressCaseAfterReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-address-case.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0xabcdefabcdefabcdefabcdefabcdefabcdefabcd")
	if strings.ToLower(addr.Hex()) == addr.Hex() {
		t.Fatal("checksum fixture not mixed case")
	}
	now := time.Now().UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	claim := domain.Claim{ID: "legacy-address-5697", Address: addr, TokenID: "native", TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative, TokenDecimals: 18, AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued, CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-48 * time.Hour)}
	if _, _, reason, err := store.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, "legacy-address-original-5697", "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600); err != nil || reason != "" {
		t.Fatalf("seed: %q %v", reason, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `UPDATE requests SET address = ? WHERE id = ?`, strings.ToLower(addr.Hex()), claim.ID); err != nil {
		raw.Close()
		t.Fatal(err)
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	cfg := config.Defaults()
	cfg.FaucetMode = "active"
	cfg.CooldownSeconds = 600
	cfg.DefaultTokenID = "native"
	cfg.DailyBudgetWei = nil
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42)}}
	svc := faucet.NewPersistentReadService(cfg, reopened, reopened, nil)
	history, err := svc.AddressHistory(ctx, addr, 10, 0)
	if err != nil || len(history.Claims) != 1 || history.Claims[0].ID != claim.ID {
		t.Fatalf("hidden history: %v %+v", err, history)
	}
	handler := NewHandler(Dependencies{ReadService: svc})
	for _, path := range []string{"/api/v1/address/" + addr.Hex() + "/status", "/api/v1/faucet/address/" + addr.Hex() + "/eligibility"} {
		t.Run(path, func(t *testing.T) {
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
			if resp.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", resp.Code, resp.Body.String())
			}
			var status faucet.AddressStatusResponse
			if err := json.Unmarshal(resp.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "cooldown_active" || status.CooldownRemainingSeconds < 590 {
				t.Fatalf("legacy-case bypass: %+v", status)
			}
		})
	}
	if _, err := svc.CreateClaim(ctx, faucet.ClaimRequest{Address: addr, IdempotencyKey: "legacy-address-next-5697"}); !errors.Is(err, faucet.ErrCooldownActive) {
		t.Fatalf("new claim bypassed cooldown: %v", err)
	}
	if _, err := reopened.GetClaimByIdempotencyKey(ctx, "legacy-address-next-5697"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected claim reserved idempotency: %v", err)
	}
}
