package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAdminReceipt6088UpgradeChild(t *testing.T) {
	path := os.Getenv("SCAVIUM_RECEIPT_6088_DB")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("concurrent Open: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAdminReceipt6088ConcurrentLegacyLedgerReplaceUpgrade(t *testing.T) {
	if os.Getenv("SCAVIUM_RECEIPT_6088_DB") != "" {
		return
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-replace6088.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	originals := map[string]string{}
	for _, fixture := range remainingLedgerFixtures6080 {
		if _, err = s.db.ExecContext(ctx, fixture.insert); err != nil {
			t.Fatalf("%s: %v", fixture.name, err)
		}
		originals[fixture.table] = receiptSnapshot6078(t, s, fixture.table)
	}
	for n, fixture := range remainingLedgerFixtures6080 {
		number := 89 + n
		trigger := fmt.Sprintf("trg_%s_receipt_no_replace_%03d", fixture.name, number)
		marker := fmt.Sprintf("%03d_%s_receipt_replace_guard.sql", number, fixture.name)
		if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+trigger); err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE name=?", marker); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	const processes = 3
	var wg sync.WaitGroup
	outcomes := make(chan string, processes)
	for i := 0; i < processes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAdminReceipt6088UpgradeChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_RECEIPT_6088_DB="+path)
			output, runErr := cmd.CombinedOutput()
			if runErr != nil {
				outcomes <- runErr.Error() + ": " + string(output)
			} else {
				outcomes <- ""
			}
		}()
	}
	ready := make(chan struct{})
	go func() { wg.Wait(); close(ready) }()
	select {
	case <-ready:
	case <-time.After(25 * time.Second):
		t.Fatal("multiprocess upgrade did not terminate")
	}
	close(outcomes)
	for outcome := range outcomes {
		if strings.TrimSpace(outcome) != "" {
			t.Error(outcome)
		}
	}
	verified, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer verified.Close()
	for n, fixture := range remainingLedgerFixtures6080 {
		marker := fmt.Sprintf("%03d_%s_receipt_replace_guard.sql", 89+n, fixture.name)
		var count int
		if err = verified.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&count); err != nil || count != 1 {
			t.Fatalf("marker %s count=%d err=%v", marker, count, err)
		}
		if actual := receiptSnapshot6078(t, verified, fixture.table); actual != originals[fixture.table] {
			t.Fatalf("upgrade rewrote receipt %s", fixture.table)
		}
		conn, connErr := verified.db.Conn(ctx)
		if connErr != nil {
			t.Fatal(connErr)
		}
		if _, err = conn.ExecContext(ctx, "PRAGMA recursive_triggers=OFF"); err != nil {
			t.Fatal(err)
		}
		_, err = conn.ExecContext(ctx, "INSERT OR REPLACE INTO "+fixture.table+" SELECT * FROM "+fixture.table)
		conn.Close()
		if err == nil {
			t.Fatalf("missing replace trigger after concurrent upgrade: %s", fixture.table)
		}
	}
}
