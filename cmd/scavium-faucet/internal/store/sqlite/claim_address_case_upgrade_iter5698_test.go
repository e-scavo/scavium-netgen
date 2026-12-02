package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A production database upgraded from migration 068 must keep historical
// claims and must install the new caseless lookup index without rewriting data.
func TestIter5698AddressCaseIndexUpgradePreservesExistingClaims(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade-5698.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	addr := common.HexToAddress("0xabcdefabcdefabcdefabcdefabcdefabcdefabcd")
	created := time.Now().UTC().Add(-time.Hour)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`,
		"upgrade-history-5698", strings.ToLower(addr.Hex()), "native", "SCAV", "1", string(domain.ClaimStatusQueued), formatTime(created), formatTime(created)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_requests_address_nocase_5696`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='069_claim_address_nocase_index.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if claim, err := reopened.LastClaimByAddressAndToken(ctx, addr, "native"); err != nil || claim.ID != "upgrade-history-5698" {
		t.Fatalf("history lost after upgrade: %+v %v", claim, err)
	}
	var count int
	if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE name='069_claim_address_nocase_index.sql'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration missing: count=%d err=%v", count, err)
	}
	if err := reopened.Migrate(ctx); err != nil {
		t.Fatalf("idempotent second migrate: %v", err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id='upgrade-history-5698'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("historic row changed: count=%d err=%v", count, err)
	}
}
