package sqlite

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2602: a real process is stopped *inside* Ack's SQLite transaction,
// not merely before calling Ack or after receiving its result.
func TestAck2602VersionedCrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2602_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2602_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	stage := os.Getenv("SCAVIUM_2602_STAGE")
	ctx := context.WithValue(context.Background(), ackWriteCheckpointKey2304{}, func(at string) {
		if at != stage {
			return
		}
		if e := os.WriteFile(os.Getenv("SCAVIUM_2602_READY"), []byte(at), 0600); e != nil {
			t.Fatal(e)
		}
		select {}
	})
	err = s.Ack(ctx, "versioned-2602", domain.Transaction{Hash: common.HexToHash(os.Getenv("SCAVIUM_2602_HASH"))})
	t.Fatalf("ACK returned before crash checkpoint %q: %v", stage, err)
}

func TestAck2602VersionedCrashInsideCommitBoundaries(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux SIGKILL")
	}
	for _, stage := range []string{"request", "transaction", "journal", "precommit", "postcommit"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			dbPath := filepath.Join(dir, "faucet.db")
			ready := filepath.Join(dir, "ready")
			s, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			key, keyErr := crypto.GenerateKey()
			if keyErr != nil {
				t.Fatal(keyErr)
			}
			to := common.HexToAddress("0x1234")
			unsigned := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
			signed, signErr := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if signErr != nil {
				t.Fatal(signErr)
			}
			raw, rawErr := signed.MarshalBinary()
			if rawErr != nil {
				t.Fatal(rawErr)
			}
			hash, sender := signed.Hash(), crypto.PubkeyToAddress(key.PublicKey)
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('versioned-2602',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex())
			if err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "versioned-2602", hash, raw, 7, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestAck2602VersionedCrashChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_2602_CHILD=1", "SCAVIUM_2602_DB="+dbPath, "SCAVIUM_2602_STAGE="+stage, "SCAVIUM_2602_READY="+ready, "SCAVIUM_2602_HASH="+hash.Hex())
			var output bytes.Buffer
			cmd.Stderr = &output
			cmd.Stdout = &output
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			deadline := time.Now().Add(12 * time.Second)
			for {
				if _, e := os.Stat(ready); e == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("ACK did not reach checkpoint %q: %s", stage, output.String())
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err = cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait()
			successor, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer successor.Close()
			var count, unresolved, version int
			var status string
			read := func() {
				t.Helper()
				if e := successor.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='versioned-2602'`).Scan(&count); e != nil {
					t.Fatal(e)
				}
				if e := successor.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='versioned-2602' AND resolved_at IS NULL`).Scan(&unresolved); e != nil {
					t.Fatal(e)
				}
				if e := successor.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id='versioned-2602'`).Scan(&status, &version); e != nil {
					t.Fatal(e)
				}
			}
			read()
			committed := stage == "postcommit"
			if committed && (count != 1 || unresolved != 0 || status != "sent" || version != 1) {
				t.Fatal(fmt.Errorf("postcommit state count=%d pending=%d status=%s version=%d", count, unresolved, status, version))
			}
			if !committed && (count != 0 || unresolved != 1 || status != "sending" || version != 1) {
				t.Fatal(fmt.Errorf("precommit state count=%d pending=%d status=%s version=%d", count, unresolved, status, version))
			}
			evidence := domain.Transaction{Hash: hash}
			if e := successor.Ack(ctx, "versioned-2602", evidence); !committed && e != nil {
				t.Fatalf("successor ACK: %v", e)
			}
			_ = successor.Ack(ctx, "versioned-2602", evidence)
			read()
			if count != 1 || unresolved != 0 || status != "sent" || version != 1 {
				t.Fatalf("final count=%d pending=%d status=%s version=%d", count, unresolved, status, version)
			}
			// Iter2603: a process losing the ACK response cannot replace the
			// committed payout with an unrelated hash after recovery.
			wrong := common.HexToHash("0x2603")
			if e := successor.Ack(ctx, "versioned-2602", domain.Transaction{Hash: wrong}); e == nil {
				t.Fatal("post-crash wrong-hash ACK accepted")
			}
			read()
			if count != 1 || unresolved != 0 || status != "sent" || version != 1 {
				t.Fatalf("wrong-hash replay changed durable state count=%d pending=%d status=%s version=%d", count, unresolved, status, version)
			}
		})
	}
}
