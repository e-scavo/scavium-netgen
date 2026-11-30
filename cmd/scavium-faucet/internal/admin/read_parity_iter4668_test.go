package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// The adapter exposes persistence and audit but deliberately hides the catalog interfaces.
type incompleteReads4668 struct {
	ReadStore
	AuditStore
}

func TestAdmin4668PersistentMissingReadCapabilitiesFailClosed(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "read-parity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(incompleteReads4668{ReadStore: db, AuditStore: db})
	ctx := context.Background()
	if _, err := svc.ListCampaigns(ctx, 10, 0); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("campaigns: %v", err)
	}
	if _, err := svc.ListTokens(ctx, true, 10, 0); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("tokens: %v", err)
	}
	if _, err := svc.ListTokenRegistrations(ctx, "", 10, 0); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("registrations: %v", err)
	}
	if _, err := svc.ListOwnerCampaigns(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"), 10, 0); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("owner campaigns: %v", err)
	}
	if _, err := svc.BlocklistList(ctx); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("blocklist: %v", err)
	}
	if _, err := svc.RuntimePolicy(ctx); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("runtime policy: %v", err)
	}
	// A genuine in-memory configuration remains supported.
	mem := NewSQLiteReadAdminService(readsOnly4668{})
	if _, err := mem.BlocklistList(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.RuntimePolicy(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.ListCampaigns(ctx, 10, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.ListTokens(ctx, true, 10, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.ListTokenRegistrations(ctx, "", 10, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := mem.ListOwnerCampaigns(ctx, common.HexToAddress("0x1111111111111111111111111111111111111111"), 10, 0); err != nil {
		t.Fatal(err)
	}
}

type readsOnly4668 struct{ ReadStore }
