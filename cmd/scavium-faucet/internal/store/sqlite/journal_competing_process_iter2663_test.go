package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2663: two independently opened processes contend to durably authorize
// different payouts. Only one journal entry can survive the SQLite commit.
// This tests the actual cross-process serialization, not a mutex in EthSender.
func TestJournal2663CompetingProcessesSingleDurableWinner(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "faucet.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"competing-2663-a", "competing-2663-b"} {
		if _, err = s.db.ExecContext(context.Background(), `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	start := filepath.Join(dir, "start")
	type result struct {
		output []byte
		err    error
	}
	done := make(chan result, 2)
	for _, which := range []string{"a", "b"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestJournal2663CompetingChild$")
		cmd.Env = append(os.Environ(), "SCAVIUM_2663_CHILD="+which, "SCAVIUM_2663_DB="+path, "SCAVIUM_2663_START="+start)
		go func(c *exec.Cmd) { out, e := c.CombinedOutput(); done <- result{out, e} }(cmd)
	}
	// Child startup is intentionally not synchronized on an in-process lock.
	if err = os.WriteFile(start, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	successes := 0
	for i := 0; i < 2; i++ {
		select {
		case r := <-done:
			if r.err == nil {
				successes++
			} else if !strings.Contains(string(r.output), "blocked by durable journal") {
				t.Fatalf("unexpected competing process failure: %v %s", r.err, r.output)
			}
		case <-time.After(20 * time.Second):
			t.Fatal("competing journal process timed out")
		}
	}
	if successes != 1 {
		t.Fatalf("expected one authorized process, got %d", successes)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	var count int
	if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected exactly one durable signed attempt, got %d", count)
	}
	var winner string
	var hashText string
	if err = successor.db.QueryRowContext(context.Background(), `SELECT claim_id,tx_hash FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&winner, &hashText); err != nil {
		t.Fatal(err)
	}
	if winner != "competing-2663-a" && winner != "competing-2663-b" {
		t.Fatalf("unexpected winner %q", winner)
	}
	if err = successor.Ack(context.Background(), winner, domain.Transaction{Hash: common.HexToHash(hashText)}); err != nil {
		t.Fatalf("durable winner ACK: %v", err)
	}
	var txCount, unresolved int
	if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM transactions`).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if txCount != 1 || unresolved != 0 {
		t.Fatalf("ACK must resolve exactly one winner: tx=%d unresolved=%d", txCount, unresolved)
	}
	// Iter2664: a fresh OS process observes the committed ACK and must not
	// silently turn the losing, still-reserved claim into a second payout.
	if err = successor.Close(); err != nil {
		t.Fatal(err)
	}
	observer := exec.Command(os.Args[0], "-test.run=^TestJournal2664SuccessorChild$")
	observer.Env = append(os.Environ(), "SCAVIUM_2664_DB="+path, "SCAVIUM_2664_WINNER="+winner)
	if out, e := observer.CombinedOutput(); e != nil {
		t.Fatalf("successor observation: %v %s", e, out)
	}
}

func TestJournal2663CompetingChild(t *testing.T) {
	which := os.Getenv("SCAVIUM_2663_CHILD")
	if which == "" {
		return
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(os.Getenv("SCAVIUM_2663_START")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("start barrier timeout")
		}
		time.Sleep(5 * time.Millisecond)
	}
	s, err := Open(os.Getenv("SCAVIUM_2663_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	nonce := uint64(63)
	if which == "b" {
		nonce = 64
	}
	hash, raw, sender := signedFixture93(t, nonce)
	err = s.PrepareSignedTransaction(context.Background(), fmt.Sprintf("competing-2663-%s", which), hash, raw, nonce, sender, 31337)
	if err != nil {
		if errors.Is(err, ErrUnresolvedSignedTransaction) || strings.Contains(strings.ToLower(err.Error()), "locked") || strings.Contains(strings.ToLower(err.Error()), "busy") {
			t.Fatal("blocked by durable journal: " + err.Error())
		}
		t.Fatalf("unexpected preparation error: %v", err)
	}
}

// Iter2664: verify durable state from a new process rather than a shared
// connection/cache after ACK. The losing reservation must remain recoverable.
func TestJournal2664SuccessorChild(t *testing.T) {
	path := os.Getenv("SCAVIUM_2664_DB")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	winner := os.Getenv("SCAVIUM_2664_WINNER")
	loser := "competing-2663-a"
	if winner == loser {
		loser = "competing-2663-b"
	}
	var winnerStatus, loserStatus string
	if err = s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, winner).Scan(&winnerStatus); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, loser).Scan(&loserStatus); err != nil {
		t.Fatal(err)
	}
	if winnerStatus != "sent" || loserStatus != "sending" {
		t.Fatalf("incorrect recovered lifecycle winner=%s loser=%s", winnerStatus, loserStatus)
	}
	var txCount, pending int
	if err = s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM transactions`).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if txCount != 1 || pending != 0 {
		t.Fatalf("duplicate or unresolved payment after restart: tx=%d pending=%d", txCount, pending)
	}
}
