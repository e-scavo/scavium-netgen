package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rpc"
	"math/big"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
)

type signer2983 struct{}

func (signer2983) Address() common.Address {
	key, _ := crypto.HexToECDSA("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	return crypto.PubkeyToAddress(key.PublicKey)
}
func (signer2983) Sign(tx *types.Transaction, id int64) (*types.Transaction, error) {
	key, _ := crypto.HexToECDSA("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	return types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(id)), key)
}

type rpc2983 struct {
	mu       sync.Mutex
	store    *Store
	claim    string
	calls    int
	hash     common.Hash
	fail     bool
	mismatch bool
}

func (*rpc2983) ChainId(context.Context) (string, error)  { return "0x7a69", nil }
func (*rpc2983) GasPrice(context.Context) (string, error) { return "0x3b9aca00", nil }
func (*rpc2983) GetBalance(context.Context, common.Address, string) (string, error) {
	return "0x3635c9adc5dea00000", nil
}
func (*rpc2983) GetTransactionCount(context.Context, common.Address, string) (string, error) {
	return "0x2f", nil
}
func (r *rpc2983) SendRawTransaction(ctx context.Context, raw string) (*common.Hash, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	var claim, hash string
	if err := r.store.db.QueryRowContext(ctx, `SELECT claim_id,tx_hash FROM broadcast_inflight WHERE id=1`).Scan(&claim, &hash); err != nil {
		return nil, err
	}
	if claim != r.claim {
		return nil, errors.New("wrong durable RPC claim")
	}
	var signed []byte
	if err := r.store.db.QueryRowContext(ctx, `SELECT signed_tx FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&signed); err != nil {
		return nil, err
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(signed); err != nil {
		return nil, err
	}
	if tx.Hash().Hex() != hash {
		return nil, errors.New("journal and barrier hash mismatch")
	}
	r.hash = tx.Hash()
	if r.fail {
		return nil, errors.New("controlled RPC timeout")
	}
	if r.mismatch {
		wrong := common.HexToHash("0x1234")
		return &wrong, nil
	}
	h := r.hash
	return &h, nil
}

func TestSender2983SQLiteJournalHTTPRPCAndDurableAck(t *testing.T) {
	for _, scenario := range []string{"accepted", "uncertain", "wrong_hash"} {
		fail := scenario != "accepted"
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "sender.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			const id = "rpc-journal-2983"
			signer := signer2983{}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1000000000000000000','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, signer.Address().Hex()); err != nil {
				t.Fatal(err)
			}
			service := &rpc2983{store: s, claim: id, fail: scenario == "uncertain", mismatch: scenario == "wrong_hash"}
			server := rpc.NewServer()
			if err := server.RegisterName("eth", service); err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(server)
			defer httpServer.Close()
			client, err := chain.NewClient(ctx, httpServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			sender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
			sender.SetJournal(s)
			sender.RequireDurableLiveSafety()
			claim := domain.Claim{ID: id, Address: signer.Address(), AmountWei: big.NewInt(1_000_000_000_000_000_000), Status: domain.ClaimStatusQueued}
			result, sendErr := sender.Send(ctx, claim)
			if fail {
				var uncertain *chain.BroadcastUncertainError
				if !errors.As(sendErr, &uncertain) {
					t.Fatalf("expected uncertain: %v", sendErr)
				}
			} else if sendErr != nil {
				t.Fatal(sendErr)
			}
			service.mu.Lock()
			calls, hash := service.calls, service.hash
			service.mu.Unlock()
			if calls != 1 || hash == (common.Hash{}) {
				t.Fatalf("RPC calls=%d hash=%s", calls, hash)
			}
			var remaining int
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&remaining); err != nil || remaining != 0 {
				t.Fatalf("RPC barrier not released: %d %v", remaining, err)
			}
			if fail {
				if _, secondErr := sender.Send(ctx, claim); !chain.IsSenderBlocked(secondErr) {
					t.Fatalf("sender allowed second payout after uncertain RPC: %v", secondErr)
				}
			} else {
				if result.Hash != hash {
					t.Fatalf("hash mismatch %s %s", result.Hash, hash)
				}
				if err = s.Ack(ctx, id, result); err != nil {
					t.Fatalf("durable ACK: %v", err)
				}
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			ok, err := reopened.InspectDurableAck2749(ctx, id, hash)
			if err != nil {
				t.Fatal(err)
			}
			if ok == fail {
				t.Fatalf("durable ACK=%v after reopen, fail=%v", ok, fail)
			}
			// Iter2984: the independent reopened process must retain the signed
			// witness regardless of whether the network response was accepted.
			var storedHash string
			var signedBytes []byte
			if err := reopened.db.QueryRowContext(ctx, `SELECT tx_hash,signed_tx FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&storedHash, &signedBytes); err != nil {
				t.Fatalf("durable signed attempt lost after restart: %v", err)
			}
			var stored types.Transaction
			if err := stored.UnmarshalBinary(signedBytes); err != nil || stored.Hash() != hash || storedHash != hash.Hex() {
				t.Fatalf("durable signed witness corrupted: %v", err)
			}
			if fail {
				var status string
				if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status == "sent" {
					t.Fatalf("uncertain RPC became sent after restart: %q %v", status, err)
				}
			}
		})
	}
}
