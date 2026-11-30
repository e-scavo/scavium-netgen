package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Deliberately exposes persistent catalog CRUD without transactional audit writers.
type tokenLegacy4665 struct {
	ReadStore
	domain.FaucetTokenCatalogStore
}

func TestAdmin4665PersistentTokenMutationsRequireAtomicAudit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "legacy-token.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	initial := domain.FaucetTokenCatalogEntry{}
	req := TokenRequest{ID: "token4665", Symbol: "T65", Name: "Before", Type: "erc20", Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true}
	initial, err = tokenFromRequest(req, time.Now().UTC(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.CreateFaucetToken(ctx, initial); err != nil {
		t.Fatal(err)
	}
	svc := NewSQLiteReadAdminService(tokenLegacy4665{ReadStore: db, FaucetTokenCatalogStore: db})
	createReq := req
	createReq.ID = "new4665"
	if _, err = svc.CreateToken(ctx, createReq, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("create: %v", err)
	}
	if _, err = db.GetFaucetToken(ctx, createReq.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("created token: %v", err)
	}
	change := req
	change.Name = "After"
	if _, err = svc.UpdateToken(ctx, req.ID, change, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("update: %v", err)
	}
	if err = svc.DisableToken(ctx, req.ID, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("disable: %v", err)
	}
	current, err := db.GetFaucetToken(ctx, req.ID)
	if err != nil || current.Name != "Before" || !current.Enabled {
		t.Fatalf("mutated token: %+v %v", current, err)
	}
}
