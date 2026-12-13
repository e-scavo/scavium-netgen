package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2039: the receipt writer must revalidate claim storage classes after
// a different SQLite connection has committed corrupt immutable evidence.
func TestObservedTerminalCrossHandleClaimAmountIter2039(t *testing.T) {
	path := filepath.Join(t.TempDir(), "claim-2039.db")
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
	id := "cross-claim-2039"
	makeSentClaim624(t, writer, id)
	var hash, amount string
	if err := writer.db.QueryRow("SELECT amount_wei FROM requests WHERE id=?", id).Scan(&amount); err != nil {
		t.Fatal(err)
	}
	if err := reader.db.QueryRow("SELECT tx_hash FROM transactions WHERE request_id=?", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.db.Exec("UPDATE requests SET amount_wei=CAST(? AS BLOB) WHERE id=?", amount, id); err != nil {
		t.Fatal(err)
	}
	call := func() error {
		return reader.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
	}
	if err := call(); err == nil || !strings.Contains(err.Error(), "terminal claim evidence") {
		t.Fatalf("cross-handle corruption accepted: %v", err)
	}
	var status string
	if err := writer.db.QueryRow("SELECT status FROM requests WHERE id=?", id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("request mutated: %s", status)
	}
	if _, err := writer.db.Exec("UPDATE requests SET amount_wei=? WHERE id=?", amount, id); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("repaired evidence rejected: %v", err)
	}
}
