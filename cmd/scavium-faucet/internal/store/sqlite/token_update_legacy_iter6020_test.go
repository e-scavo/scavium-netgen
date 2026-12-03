package sqlite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A legacy token-update key used pre-canonical raw strings, optionally
// including Source. The stronger replay checks must not reinterpret it as
// a new-format receipt or prevent a legitimate retry of that exact request.
func TestToken6020LegacyUpdateFingerprintsRemainReplayable(t *testing.T) {
	for _, withSource := range []bool{false, true} {
		name := "prior"
		if withSource {
			name = "with_source"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			initial := domain.FaucetTokenCatalogEntry{ID: "token6020", Symbol: "TOK", Name: "original", Type: domain.TokenTypeNative, Enabled: false, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
			if _, err := s.CreateFaucetTokenWithAuditKey(ctx, initial, "operator", "create6020"); err != nil {
				t.Fatal(err)
			}
			token, err := s.GetFaucetToken(ctx, initial.ID)
			if err != nil {
				t.Fatal(err)
			}
			token.Name = " Updated "
			token.Metadata = " Historic Metadata "
			if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "update6020"); err != nil {
				t.Fatal(err)
			}
			fields := []string{"token_update", "operator", token.ID, token.Symbol, token.Name, string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress)}
			if withSource {
				fields = append(fields, token.Source)
			}
			fields = append(fields, token.Metadata)
			encoded, _ := json.Marshal(fields)
			hash := sha256.Sum256(encoded)
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET request_hash=? WHERE actor='operator' AND request_key='update6020'`, hex.EncodeToString(hash[:])); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "update6020"); err != nil {
				t.Fatalf("valid legacy replay: %v", err)
			}
		})
	}
}
