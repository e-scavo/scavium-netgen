package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type legacyTokenIter4017 struct {
	ReadStore
	domain.FaucetTokenCatalogStore
	AuditStore
}

func TestAdmin4017TokenLegacyAuditCannotSplitMutation(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "tokens.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(legacyTokenIter4017{ReadStore: db, FaucetTokenCatalogStore: db, AuditStore: db})
	req := TokenRequest{ID: "iter4017", Symbol: "T17", Name: "Token Test", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: "0x1111111111111111111111111111111111111111"}
	if _, err := svc.CreateToken(ctx, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy create: %v", err)
	}
	if _, err := db.GetFaucetToken(ctx, req.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("legacy create persisted: %v", err)
	}
	atomic := NewSQLiteReadAdminService(db)
	if _, err := atomic.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatalf("atomic create: %v", err)
	}
	req.Name = "Changed"
	if _, err := svc.UpdateToken(ctx, req.ID, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy update: %v", err)
	}
	if err := svc.DisableToken(ctx, req.ID, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy disable: %v", err)
	}
	got, err := db.GetFaucetToken(ctx, req.ID)
	if err != nil || got.Name != "Token Test" || !got.Enabled {
		t.Fatalf("legacy changed token: %+v %v", got, err)
	}
}
