package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type attemptSourceStub struct {
	records []DurableAttemptRecord
	err     error
}

func (s attemptSourceStub) ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error) {
	return s.records, s.err
}

func TestInspectJournalValidatesSignedNonceAndSender(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	tx := types.NewTx(&types.LegacyTx{Nonce: 4, To: ptrAddress(common.HexToAddress("0x1234")), Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	b, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	base := DurableAttemptRecord{ClaimID: "claim", Hash: signed.Hash(), Signed: b, Nonce: 4, Sender: sender, ChainID: 31337}
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	cases := []struct {
		name      string
		record    DurableAttemptRecord
		wantError bool
	}{
		{"valid-unmined", base, false},
		{"nonce-mismatch", func() DurableAttemptRecord { r := base; r.Nonce++; return r }(), true},
		{"sender-mismatch", func() DurableAttemptRecord { r := base; r.Sender = common.HexToAddress("0x9876"); return r }(), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{tc.record}}, client, 2)
			if err != nil || len(reports) != 1 || (reports[0].Err != nil) != tc.wantError || reports[0].Inspection.Confirmed {
				t.Fatalf("reports=%+v err=%v", reports, err)
			}
		})
	}
	_, err = InspectJournal(context.Background(), attemptSourceStub{err: errors.New("db unavailable")}, client, 2)
	if err == nil {
		t.Fatal("journal read failure ignored")
	}
}
