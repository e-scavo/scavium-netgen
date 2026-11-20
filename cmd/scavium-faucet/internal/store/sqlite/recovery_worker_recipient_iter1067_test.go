package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

func TestWorkerPreflight1067RejectsUnsignedSendingRecipient(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('sending1067',?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='sending1067'`, []byte("0x0000000000000000000000000000000000001234")); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "recipient-1067", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil || !strings.Contains(err.Error(), "invalid sending reservation recipient") {
		t.Fatalf("worker accepted malformed recipient: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("worker broadcasted despite corrupt recipient")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='sending1067'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("worker changed reservation state: %q", status)
	}
}
