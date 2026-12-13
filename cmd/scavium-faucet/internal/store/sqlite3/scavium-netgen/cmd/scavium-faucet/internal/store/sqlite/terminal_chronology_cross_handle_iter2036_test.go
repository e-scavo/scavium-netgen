package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2036: a different SQLite connection can persist a BLOB chronology;
// the receipt writer must recheck committed evidence in its own transaction.
func TestObservedTerminalCrossHandleBlobChronologyIter2036(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chronology-2036.db")
	writer, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	id := "cross-chronology-2036"
	makeSentClaim624(t, writer, id)
	var hash, original string
	if err := reader.db.QueryRow("SELECT tx_hash FROM transactions WHERE request_id=?", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := writer.db.QueryRow("SELECT updated_at FROM transactions WHERE request_id=?", id).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.db.Exec("UPDATE transactions SET updated_at=CAST(? AS BLOB) WHERE request_id=?", original, id); err != nil {
		t.Fatal(err)
	}
	call := func() error {
		return reader.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("cross-handle corruption accepted: %v", err)
	}
	var status string
	if err := writer.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("request mutated: %s", status)
	}
	if _, err := writer.db.Exec("UPDATE transactions SET updated_at=? WHERE request_id=?", original, id); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("repaired evidence rejected: %v", err)
	}
}
