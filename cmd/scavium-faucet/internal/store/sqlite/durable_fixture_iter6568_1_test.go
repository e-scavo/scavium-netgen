package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// Only fixture construction is shared. Each call creates an independent file in
// its own test-owned directory, then uses the unmodified production Open path.
// The template has already executed every embedded migration and checkpointed
// its WAL. ACK/accounting tests need that schema, not 114 repeated fsync-heavy
// migration histories for each corruption case. Migration tests retain Open on
// empty files; close/reopen tests below still reopen the actual written file.
func openDurableTestFixture6568_1(t *testing.T, name string) (*Store, string, error) {
	t.Helper()
	path, err := cloneDurableTestSchema6568_1(t.TempDir(), name)
	if err != nil {
		return nil, "", err
	}
	s, err := Open(path)
	if err != nil {
		return nil, path, err
	}
	if err := durableFixturePragmas6568_1(s.db); err != nil {
		_ = s.Close()
		return nil, path, err
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path, nil
}

// The caller supplies a directory owned by t.TempDir, never an operational DB
// path. Basenames cannot introduce traversal, a URI query or a URI fragment.
// O_EXCL refuses files, directories and symlinks already occupying the target.
func cloneDurableTestSchema6568_1(dir, name string) (string, error) {
	if !filepath.IsAbs(dir) || name == "" || name == "." || name == ".." ||
		filepath.Base(name) != name || strings.ContainsAny(name, "/\\?#\x00") {
		return "", errors.New("durable fixture requires an absolute test directory and a plain basename")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("durable fixture requires an existing test directory")
	}
	image, err := migratedTestSchemaImage()
	if err != nil {
		return "", fmt.Errorf("prepare durable fixture schema: %w", err)
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", fmt.Errorf("create independent durable fixture: %w", err)
	}
	if _, err = f.Write(image); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("copy durable fixture schema: %w", err)
	}
	// This initial file is durable too; only redundant migration commits were
	// removed. No synchronous or journal-mode override reaches the test DB.
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("sync durable fixture schema: %w", err)
	}
	if err = f.Close(); err != nil {
		return "", fmt.Errorf("close durable fixture schema: %w", err)
	}
	return path, nil
}

type durablePragmaReader6568_1 interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func durableFixturePragmas6568_1(db durablePragmaReader6568_1) error {
	ctx := context.Background()
	var syncLevel, busyMS int
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&syncLevel); err != nil {
		return err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal); err != nil {
		return err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyMS); err != nil {
		return err
	}
	if syncLevel != 2 || journal != "wal" || busyMS != 5000 {
		return fmt.Errorf("fixture lost production durability: synchronous=%d journal_mode=%s busy_timeout=%d", syncLevel, journal, busyMS)
	}
	return nil
}

func TestDurableFixture6568_1IsolationAndReopen(t *testing.T) {
	a, pathA, err := openDurableTestFixture6568_1(t, "fixture.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	b, pathB, err := openDurableTestFixture6568_1(t, "fixture.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	infoA, err := os.Stat(pathA)
	if err != nil {
		t.Fatal(err)
	}
	infoB, err := os.Stat(pathB)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(infoA, infoB) || infoA.Mode().Perm() != 0600 || infoB.Mode().Perm() != 0600 {
		t.Fatal("fixtures must be independent private files, never hardlinks")
	}
	ctx := context.Background()
	// Hold two connections simultaneously: checking one pooled connection is
	// insufficient to prove that every new connection keeps the same pragmas.
	first, err := a.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.db.Conn(ctx)
	if err != nil {
		_ = first.Close()
		t.Fatal(err)
	}
	for _, conn := range []*sql.Conn{first, second} {
		if err := durableFixturePragmas6568_1(conn); err != nil {
			_ = first.Close()
			_ = second.Close()
			t.Fatal(err)
		}
	}
	_ = first.Close()
	_ = second.Close()
	claim := testClaim("durable-fixture-6568-1")
	if _, err := a.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := b.GetClaim(ctx, claim.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another fixture saw a private write: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(pathA)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := durableFixturePragmas6568_1(reopened.db); err != nil {
		t.Fatal(err)
	}
	got, err := reopened.GetClaim(ctx, claim.ID)
	if err != nil || got.AmountWei == nil || got.AmountWei.Cmp(claim.AmountWei) != 0 || got.Status != claim.Status {
		t.Fatalf("real close/reopen lost committed claim: %+v %v", got, err)
	}
}

func TestDurableFixture6568_1ExclusiveAndInvalidPaths(t *testing.T) {
	dir := t.TempDir()
	occupied := filepath.Join(dir, "occupied.sqlite")
	before := []byte("existing evidence must survive fixture creation")
	if err := os.WriteFile(occupied, before, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := cloneDurableTestSchema6568_1(dir, filepath.Base(occupied)); err == nil {
		t.Fatal("existing fixture overwritten")
	}
	after, err := os.ReadFile(occupied)
	if err != nil || string(after) != string(before) {
		t.Fatalf("existing bytes changed: %q %v", after, err)
	}
	link := filepath.Join(dir, "link.sqlite")
	if err := os.Symlink(occupied, link); err != nil {
		t.Fatal(err)
	}
	if _, err := cloneDurableTestSchema6568_1(dir, filepath.Base(link)); err == nil {
		t.Fatal("existing symlink followed")
	}
	after, err = os.ReadFile(occupied)
	if err != nil || string(after) != string(before) {
		t.Fatalf("symlink target changed: %q %v", after, err)
	}
	for _, name := range []string{"", ".", "..", "../outside.sqlite", filepath.Join(dir, "absolute.sqlite"), "file.sqlite?_pragma=synchronous(OFF)", "file.sqlite#fragment", "folder\\file.sqlite"} {
		if _, err := cloneDurableTestSchema6568_1(dir, name); err == nil {
			t.Fatalf("accepted non-basename or DSN input %q", name)
		}
	}
}

func TestDurableFixture6568_1GuardsOnReopen(t *testing.T) {
	s, path, err := openDurableTestFixture6568_1(t, "guard.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DROP TRIGGER trg_journaled_claim_identity_immutable_101`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(path); err == nil {
		_ = reopened.Close()
		t.Fatal("production reopen accepted a missing historical security guard")
	}
	// Corrupting one copy must not contaminate the shared empty image.
	if _, _, err := openDurableTestFixture6568_1(t, "unmodified.sqlite"); err != nil {
		t.Fatalf("fixture mutation contaminated another copy: %v", err)
	}
}

func TestDurableFixture6568_1CompleteEmptySchema(t *testing.T) {
	s, _, err := openDurableTestFixture6568_1(t, "empty.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			want = append(want, entry.Name())
		}
	}
	sort.Strings(want)
	rows, err := s.db.Query(`SELECT name FROM schema_migrations ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	_ = rows.Close()
	if len(want) == 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("template does not contain every real migration: got=%v want=%v", got, want)
	}
	for _, table := range []string{"requests", "transactions", "signed_transaction_attempts", "wallet_challenges", "owner_campaign_funding_deposits_6562", "owner_campaign_funding_claims_6562", "claim_accounting_audit_6568", "broadcast_inflight"} {
		var count int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("operational data in empty fixture table %s: count=%d err=%v", table, count, err)
		}
	}
}
