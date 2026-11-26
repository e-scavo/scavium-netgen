package chain

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// A real ethclient HTTP wire round-trip, with a deterministic JSON-RPC server.
// The signed envelope must exist on disk before eth_sendRawTransaction runs.
type signedRPCService2980 struct {
	mu           sync.Mutex
	witness      string
	received     common.Hash
	calls        int
	fail         bool
	mismatch     bool
	nullResponse bool
}

func (s *signedRPCService2980) ChainId(context.Context) (string, error)  { return "0x7a69", nil }
func (s *signedRPCService2980) GasPrice(context.Context) (string, error) { return "0x3b9aca00", nil }
func (s *signedRPCService2980) GetBalance(context.Context, common.Address, string) (string, error) {
	return "0x3635c9adc5dea00000", nil
}
func (s *signedRPCService2980) GetTransactionCount(context.Context, common.Address, string) (string, error) {
	return "0x2f", nil
}
func (s *signedRPCService2980) SendRawTransaction(_ context.Context, raw string) (*common.Hash, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	bytes, err := hex.DecodeString(strings.TrimPrefix(raw, "0x"))
	if err != nil {
		return nil, err
	}
	saved, err := os.ReadFile(s.witness)
	if err != nil {
		return nil, errors.New("RPC called before durable journal")
	}
	if string(saved) != string(bytes) {
		return nil, errors.New("RPC payload differs from journal")
	}
	var tx types.Transaction
	if err = tx.UnmarshalBinary(bytes); err != nil {
		return nil, err
	}
	s.received = tx.Hash()
	if s.fail {
		return nil, errors.New("controlled broadcast uncertainty")
	}
	if s.mismatch {
		wrong := common.HexToHash("0x1234")
		return &wrong, nil
	}
	if s.nullResponse {
		return nil, nil
	}
	hash := tx.Hash()
	return &hash, nil
}
func TestSender2980RealHTTPRPCDurableBeforeBroadcast(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "accepted", true: "ambiguous"}[fail], func(t *testing.T) {
			witness := filepath.Join(t.TempDir(), "signed.tx")
			svc := &signedRPCService2980{witness: witness, fail: fail}
			server := rpc.NewServer()
			if err := server.RegisterName("eth", svc); err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(server)
			defer httpServer.Close()
			ec, err := ethclient.Dial(httpServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer ec.Close()
			sender := NewEthSender(&Client{ec: ec}, &fakeSigner{}, 31337, GasPolicy{})
			sender.SetJournal(&fileJournal943{path: witness})
			sender.RequireDurableLiveSafety()
			result, sendErr := sender.Send(context.Background(), fakeClaim())
			if fail {
				var uncertain *BroadcastUncertainError
				if !errors.As(sendErr, &uncertain) {
					t.Fatalf("want uncertainty, got %v", sendErr)
				}
			} else if sendErr != nil {
				t.Fatal(sendErr)
			}
			svc.mu.Lock()
			calls, received := svc.calls, svc.received
			svc.mu.Unlock()
			if calls != 1 || received == (common.Hash{}) {
				t.Fatalf("broadcast calls=%d hash=%s", calls, received)
			}
			raw, err := os.ReadFile(witness)
			if err != nil {
				t.Fatal(err)
			}
			var signed types.Transaction
			if err := signed.UnmarshalBinary(raw); err != nil {
				t.Fatal(err)
			}
			if signed.Hash() != received || signed.Nonce() != 47 || signed.ChainId().Cmp(big.NewInt(31337)) != 0 {
				t.Fatalf("journal identity mismatch: %s", received)
			}
			if !fail && result.Hash != received {
				t.Fatalf("ACK candidate hash=%s want=%s", result.Hash, received.Hex())
			}
			if fail {
				_, secondErr := sender.Send(context.Background(), fakeClaim())
				var blocked *SenderBlockedError
				if !errors.As(secondErr, &blocked) {
					t.Fatalf("ambiguous send must block next payout: %v", secondErr)
				}
				svc.mu.Lock()
				after := svc.calls
				svc.mu.Unlock()
				if after != 1 {
					t.Fatal("rebroadcast after uncertainty")
				}
			}
		})
	}
}

// Iter2981: the production RPC adapter must not silently accept a forged
// success hash; the sender keeps its journal and blocks subsequent payouts.
func TestSender2981HTTPRPCWrongSuccessHashBlocks(t *testing.T) {
	witness := filepath.Join(t.TempDir(), "signed.tx")
	svc := &signedRPCService2980{witness: witness, mismatch: true}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ec, err := ethclient.Dial(httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ec.Close()
	sender := NewEthSender(&Client{ec: ec}, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(&fileJournal943{path: witness})
	sender.RequireDurableLiveSafety()
	_, sendErr := sender.Send(context.Background(), fakeClaim())
	var uncertain *BroadcastUncertainError
	if !errors.As(sendErr, &uncertain) {
		t.Fatalf("wrong RPC hash must be uncertain: %v", sendErr)
	}
	if !strings.Contains(sendErr.Error(), "returned transaction hash") {
		t.Fatal(sendErr)
	}
	if _, err := os.Stat(witness); err != nil {
		t.Fatal("signed journal missing", err)
	}
	_, secondErr := sender.Send(context.Background(), fakeClaim())
	var blocked *SenderBlockedError
	if !errors.As(secondErr, &blocked) {
		t.Fatalf("second send must be blocked: %v", secondErr)
	}
	svc.mu.Lock()
	calls := svc.calls
	svc.mu.Unlock()
	if calls != 1 {
		t.Fatalf("unexpected RPC replay: %d", calls)
	}
}

// Iter2982: a JSON-RPC null success result is not a receipt of broadcast.
// It must preserve the prepared signed envelope and block automatic retry.
func TestSender2982HTTPRPCNullSuccessBlocks(t *testing.T) {
	witness := filepath.Join(t.TempDir(), "signed.tx")
	svc := &signedRPCService2980{witness: witness, nullResponse: true}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	ec, err := ethclient.Dial(httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ec.Close()
	sender := NewEthSender(&Client{ec: ec}, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(&fileJournal943{path: witness})
	sender.RequireDurableLiveSafety()
	_, sendErr := sender.Send(context.Background(), fakeClaim())
	var uncertain *BroadcastUncertainError
	if !errors.As(sendErr, &uncertain) {
		t.Fatalf("null RPC response must be uncertain: %v", sendErr)
	}
	if _, err := os.Stat(witness); err != nil {
		t.Fatal("signed journal missing", err)
	}
	_, secondErr := sender.Send(context.Background(), fakeClaim())
	var blocked *SenderBlockedError
	if !errors.As(secondErr, &blocked) {
		t.Fatalf("second send must be blocked: %v", secondErr)
	}
	svc.mu.Lock()
	calls := svc.calls
	svc.mu.Unlock()
	if calls != 1 {
		t.Fatalf("unexpected RPC replay: %d", calls)
	}
}
