package sqlite

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

var receiptTriggerName6146 = regexp.MustCompile(`(?i)CREATE\s+TRIGGER\s+IF\s+NOT\s+EXISTS\s+(\w+)`)

// Every migration 076-095 installs exactly one mandatory receipt guard.
// A future migration must not silently escape the coverage list.
func TestMigration6146AllHistoricalReceiptGuardsRejectMissingDDL(t *testing.T) {
	ctx := context.Background()
	count := 0
	for n := 76; n <= 95; n++ {
		n := n
		entries, err := fs.ReadDir(migrations.FS, ".")
		if err != nil {
			t.Fatal(err)
		}
		var name string
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), fmt.Sprintf("%03d_", n)) && strings.HasSuffix(entry.Name(), ".sql") {
				if name != "" {
					t.Fatalf("multiple migrations with prefix %03d", n)
				}
				name = entry.Name()
			}
		}
		if name == "" {
			t.Fatalf("no embedded migration %03d", n)
		}
		source, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			t.Fatal(err)
		}
		match := receiptTriggerName6146.FindSubmatch(source)
		if len(match) != 2 {
			t.Fatalf("migration %s must have one CREATE TRIGGER", name)
		}
		trigger := string(match[1])
		count++
		t.Run(trigger, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "guard.db")
			// This case tests detection of a missing historical guard, not
			// repeated bootstrap of all migration files. Start from the
			// independent, fully migrated durable fixture used elsewhere
			// in this package; Migrate and the reopen below stay real.
			s, err := openFreshDurableTestStore6569_6(t, dbPath)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, "DROP TRIGGER "+trigger)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), trigger) {
				t.Errorf("missing guard %s accepted: %v", trigger, err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(dbPath)
			if err == nil {
				_ = reopened.Close()
				t.Fatalf("reopen accepted missing %s", trigger)
			}
		})
		_ = n
	}
	if count != 20 {
		t.Fatalf("expected 20 receipt guards; got %d", count)
	}
}

func TestMigration6146EquivalentReceiptDDLFormattingAccepted(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "format.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	name := "trg_admin_token_receipt_no_delete_080"
	var ddl string
	if err = s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(ddl, "BEFORE DELETE", "BEFORE\n  DELETE", 1)
	if changed == ddl {
		t.Fatal("fixture did not rewrite DDL")
	}
	if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+name); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, changed); err != nil {
		t.Fatal(err)
	}
	if err = s.Migrate(ctx); err != nil {
		t.Fatalf("format-only DDL considered drift: %v", err)
	}
}
