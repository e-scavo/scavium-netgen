package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2661-2662: kill the actual preparation process on both sides of COMMIT.
// The successor must distinguish rollback from durable ambiguity, never infer
// successful broadcast from the journal alone, and never release a prepared claim.
func TestJournal2661And2662KilledPrepareCommitBoundaries(t *testing.T) {
	for _, stage := range []string{"precommit", "postcommit"} {
		t.Run(stage, func(t *testing.T) {
			image, err := migratedTestSchemaImage()
			if err != nil {
				t.Fatal(err)
			}
			path := testDatabasePath(t, "journal-crash-2661.db")
			if err = os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
				t.Fatal(err)
			}
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			const id = "journal-crash-2661"
			if _, err = s.db.ExecContext(context.Background(), `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			child := exec.Command(os.Args[0], "-test.run=^TestJournal2661KilledPrepareChild$")
			child.Env = append(os.Environ(), "SCAVIUM_2661_PATH="+path, "SCAVIUM_2661_STAGE="+stage)
			if out, err := child.CombinedOutput(); err == nil || !strings.Contains(string(out), "CRASH_BOUNDARY_2661") {
				t.Fatalf("child did not reach crash boundary: %v %s", err, out)
			}
			successor, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer successor.Close()
			var attempts int
			if err = successor.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&attempts); err != nil {
				t.Fatal(err)
			}
			want := 0
			if stage == "postcommit" {
				want = 1
			}
			if attempts != want {
				t.Fatalf("crash stage %s journal=%d want=%d", stage, attempts, want)
			}
			hash, raw, sender := signedFixture93(t, 17)
			err = successor.PrepareSignedTransaction(context.Background(), id, hash, raw, 17, sender, 31337)
			if stage == "postcommit" {
				if !errors.Is(err, ErrUnresolvedSignedTransaction) {
					t.Fatalf("durable signed attempt bypassed: %v", err)
				}
				var committedHash string
				if err = successor.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&committedHash); err != nil {
					t.Fatal(err)
				}
				if err = successor.Ack(context.Background(), id, domain.Transaction{Hash: common.HexToHash(committedHash)}); err != nil {
					t.Fatalf("ACK recovered committed journal: %v", err)
				}
			} else if err != nil {
				t.Fatalf("rolled-back prepare prevented valid successor: %v", err)
			}
			var status string
			if err = successor.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if stage == "postcommit" && status != "sent" {
				t.Fatalf("ACK not durable: %s", status)
			}
			if stage == "precommit" && status != "sending" {
				t.Fatalf("rollback changed reservation: %s", status)
			}
		})
	}
}

func TestJournal2661KilledPrepareChild(t *testing.T) {
	path := os.Getenv("SCAVIUM_2661_PATH")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 17)
	ctx := context.WithValue(context.Background(), signedPrepareCheckpointKey2460{}, func(stage string) {
		if stage == os.Getenv("SCAVIUM_2661_STAGE") {
			// The parent observes this marker and the abnormal process exit.
			os.Stderr.WriteString("CRASH_BOUNDARY_2661:" + stage + "\n")
			os.Exit(97)
		}
	})
	if err = s.PrepareSignedTransaction(ctx, "journal-crash-2661", hash, raw, 17, sender, 31337); err != nil {
		t.Fatal(err)
	}
	t.Fatal("child returned without reaching requested crash boundary")
}
