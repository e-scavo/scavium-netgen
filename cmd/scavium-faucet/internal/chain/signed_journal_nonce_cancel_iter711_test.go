package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestJournal711RejectsConflictingSignerNonceBeforeRPC(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	mk := func(claim string, value int64) DurableAttemptRecord {
		t.Helper()
		tx := types.NewTx(&types.LegacyTx{Nonce: 9, To: ptrAddress(common.HexToAddress("0x1234")), Value: big.NewInt(value), Gas: 21000, GasPrice: big.NewInt(1)})
		signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := signed.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		return DurableAttemptRecord{ClaimID: claim, Hash: signed.Hash(), Signed: raw, Nonce: 9, Sender: crypto.PubkeyToAddress(key.PublicKey), ChainID: 31337}
	}
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{mk("one", 1), mk("two", 2)}}, nil, 2)
	if err == nil || !strings.Contains(err.Error(), "duplicate signer nonce") || len(reports) != 0 {
		t.Fatalf("conflicting nonce accepted: %+v %v", reports, err)
	}
}

type journalCancelRPC711 struct {
	*inspectionClient
	cancel context.CancelFunc
}

func (c *journalCancelRPC711) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.cancel()
	return nil, ethereum.NotFound
}
func TestJournal711CancellationDuringRPCRejectsPartialReports(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &journalCancelRPC711{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337}}, cancel: cancel}
	reports, err := InspectJournal(ctx, attemptSourceStub{records: []DurableAttemptRecord{first, second}}, client, 2)
	if !errors.Is(err, context.Canceled) || len(reports) != 0 {
		t.Fatalf("partial reports returned after cancellation: %+v %v", reports, err)
	}
}
