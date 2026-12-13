package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
	_ "modernc.org/sqlite"
)

// Real HTTP handler + SQLite payout history, no wallet or sender RPC required.
func TestPublicHistoryHTTP6488_27ConfirmedExplorerLinkAndBadEvidence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "public-history.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	address := common.HexToAddress("0xC59cb44013B6671fe4d11A4257053d944Caa5aBB")
	now := time.Now().UTC()
	claim := domain.Claim{ID: "history-http-6488-27", Address: address, TokenID: "native", TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative, AmountWei: big.NewInt(1000000000000000000), Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now}
	if _, err = store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hash := "0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497"
	handler := NewHandler(Dependencies{ReadService: faucet.NewPersistentReadService(config.Config{}, store, store, store)})
	get := func() (int, faucet.AddressHistoryResponse) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/address/"+address.Hex()+"/history?limit=1&offset=0", nil))
		var body faucet.AddressHistoryResponse
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, body
	}
	code, page := get()
	if code != 200 || len(page.Claims) != 1 || page.Claims[0].TxHash != "" {
		t.Fatalf("unpaid history http=%d claims=%+v", code, page.Claims)
	}
	if _, err = db.ExecContext(ctx, "UPDATE requests SET status='confirmed' WHERE id=?", claim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, claim.ID, hash, "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4", address.Hex(), "1000000000000000000", "confirmed", now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	code, page = get()
	if code != 200 || len(page.Claims) != 1 || page.Claims[0].TxHash != hash {
		t.Fatalf("confirmed history http=%d claims=%+v", code, page.Claims)
	}
	if _, err = db.ExecContext(ctx, "UPDATE transactions SET tx_hash='invalid' WHERE request_id=?", claim.ID); err != nil {
		t.Fatal(err)
	}
	if code, _ = get(); code != 500 {
		t.Fatalf("invalid payment history must be HTTP 500, got %d", code)
	}
}
