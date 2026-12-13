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

func TestHTTPPublicConfirmedPayment6488_24(t *testing.T) {
	path := filepath.Join(t.TempDir(), "public-claim.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	id := "public-http-6488-24"
	hash := "0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497"
	now := time.Now().UTC()
	claim := domain.Claim{
		ID: id, Address: common.HexToAddress("0xC59cb44013B6671fe4d11A4257053d944Caa5aBB"),
		TokenID: "native", TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative,
		AmountWei: big.NewInt(1000000000000000000), Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	service := faucet.NewPersistentReadService(config.Config{}, store, store, store)
	handler := NewHandler(Dependencies{ReadService: service})
	get := func() (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/claim/"+id, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var response map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return rec.Code, response
	}
	if status, body := get(); status != 200 || body["tx_hash"] != nil {
		t.Fatalf("queued http=%d body=%v", status, body)
	}
	for _, status := range []string{"sent", "confirmed"} {
		if _, err := db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, status, id); err != nil {
			t.Fatal(err)
		}
		if status == "sent" {
			_, err = db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at)
                VALUES(?,?,?,?,?,?,?,?)`, id, hash, "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4", claim.Address.Hex(), "1000000000000000000", status, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
		} else {
			_, err = db.ExecContext(ctx, `UPDATE transactions SET status='confirmed' WHERE request_id=?`, id)
		}
		if err != nil {
			t.Fatal(err)
		}
		code, body := get()
		if code != 200 || body["status"] != status || body["tx_hash"] != hash || body["amount_wei"] != "1000000000000000000" {
			t.Fatalf("%s http=%d body=%v", status, code, body)
		}
	}
	if _, err := db.ExecContext(ctx, `UPDATE transactions SET tx_hash='invalid' WHERE request_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if code, body := get(); code != 500 || body["tx_hash"] != nil {
		t.Fatalf("corrupt hash leaked http=%d body=%v", code, body)
	}
}
