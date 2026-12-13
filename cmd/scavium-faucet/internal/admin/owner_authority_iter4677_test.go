package admin

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4677PersistentOwnerCannotAuthorizeTransientToken(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "owner.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ctx := context.Background()
	persistent := NewSQLiteReadAdminService(incompleteReads4668{ReadStore: db, AuditStore: db})
	memory := NewSQLiteReadAdminService(readsOnly4668{})
	for _, svc := range []*SQLiteReadAdminService{persistent, memory} {
		svc.fallback.mu.Lock()
		svc.fallback.dynamicTokens["transient4677"] = domain.FaucetTokenCatalogEntry{ID: "transient4677", OwnerAddress: owner, Enabled: true}
		svc.fallback.mu.Unlock()
	}
	if persistent.ownerCanManageToken(ctx, owner, "transient4677") {
		t.Fatal("persistent adapter authorized transient token")
	}
	if !memory.ownerCanManageToken(ctx, owner, "transient4677") {
		t.Fatal("memory-only adapter lost owner authorization")
	}
}
