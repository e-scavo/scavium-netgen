package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2031: terminal receipt evidence must be revalidated from committed
// SQLite state even if a different process/handle changed the storage class.
func TestObservedTerminalCrossHandleBlobFenceIter2031(t *testing.T) {
	path := filepath.Join(t.TempDir(), "observed-2031.db")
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
	id := "cross-observed-2031"
	makeSentClaim624(t, writer, id)
	var hash string
	if err := reader.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.db.Exec(`UPDATE transactions SET tx_hash=CAST(? AS BLOB) WHERE request_id=?`, hash, id); err != nil {
		t.Fatal(err)
	}
	err = reader.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
	if err == nil || !strings.Contains(err.Error(), "observed receipt hash") {
		t.Fatalf("cross-handle BLOB accepted: %v", err)
	}
	var status string
	if err := writer.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("cross-handle mutation despite rejection: %s", status)
	}
	if _, err := writer.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash, id); err != nil {
		t.Fatal(err)
	}
	if err := reader.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000); err != nil {
		t.Fatalf("repaired evidence: %v", err)
	}
}
