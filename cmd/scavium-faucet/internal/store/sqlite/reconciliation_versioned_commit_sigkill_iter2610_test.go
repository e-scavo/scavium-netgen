package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Iter2610: kill the actual fenced resolution transaction at its commit boundary.
func TestVersionedReconciliation2610Child(t *testing.T) {
	if os.Getenv("SCAVIUM_2610_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2610_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), reconciliationCommitCheckpointKey2609{}, func(stage string) {
		if stage == os.Getenv("SCAVIUM_2610_STAGE") {
			fmt.Println("RECONCILIATION2610_" + stage)
			_ = os.Stdout.Sync()
			select {}
		}
	})
	token, err := s.AcquireReconciliationFence(ctx, "owner-2610", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(os.Getenv("SCAVIUM_2610_HASH"))
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, "claim-2610", 3, *token); err != nil {
		t.Fatal(err)
	}
	t.Fatal("checkpoint not reached")
}
func TestVersionedReconciliation2610SIGKILLCommitBoundary(t *testing.T) {
	for _, stage := range []string{"precommit", "postcommit"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			to := common.HexToAddress("0x1234")
			tx := types.NewTx(&types.LegacyTx{Nonce: 29, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(1)})
			signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim-2610',?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, to.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "claim-2610", signed.Hash(), raw, 29, crypto.PubkeyToAddress(key.PublicKey), 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestVersionedReconciliation2610Child$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_2610_CHILD=1", "SCAVIUM_2610_DB="+path, "SCAVIUM_2610_HASH="+signed.Hash().Hex(), "SCAVIUM_2610_STAGE="+stage)
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			// Read one line at a time to avoid mistaking the test runner's initial banner for readiness.
			ready := make(chan bool, 1)
			go func() {
				b := make([]byte, 1)
				var line strings.Builder
				for {
					n, e := stdout.Read(b)
					if n > 0 {
						if b[0] == '\n' {
							if strings.Contains(line.String(), "RECONCILIATION2610_"+stage) {
								ready <- true
								return
							}
							line.Reset()
						} else {
							line.WriteByte(b[0])
						}
					}
					if e != nil {
						ready <- false
						return
					}
				}
			}()
			select {
			case ok := <-ready:
				if !ok {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
					t.Fatal("child exited before checkpoint")
				}
			case <-time.After(15 * time.Second):
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				t.Fatal("checkpoint timeout")
			}
			if err = cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait()
			successor, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer successor.Close()
			var proofs, pending, version int
			if err = successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2610'`).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err = successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2610' AND resolved_at IS NULL`).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err = successor.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id='claim-2610'`).Scan(&version); err != nil {
				t.Fatal(err)
			}
			if version != 1 {
				t.Fatalf("version=%d", version)
			}
			if stage == "precommit" {
				if proofs != 0 || pending != 1 {
					t.Fatalf("partial commit: proofs=%d pending=%d", proofs, pending)
				}
				// The previous owner is still leased; a successor can take over only after expiry.
				if _, err = successor.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
					t.Fatal(err)
				}
				token, err := successor.AcquireReconciliationFence(ctx, "successor-2610", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				rpc := recovery913Canonical(signed.Hash().Hex())
				if err = successor.InspectRecordAndResolveConfirmedFenced(ctx, rpc, "claim-2610", 3, *token); err != nil {
					t.Fatal(err)
				}
				if rpc.sends != 0 {
					t.Fatal("broadcast on recovery")
				}
			} else if proofs != 1 || pending != 0 {
				t.Fatalf("lost commit: proofs=%d pending=%d", proofs, pending)
			}
			if err = successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id='claim-2610'`).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if proofs != 1 {
				t.Fatalf("proofs after recovery=%d", proofs)
			}
		})
	}
}
