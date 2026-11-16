package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func signedJournalRecord705(t *testing.T, claim string, nonce uint64) DurableAttemptRecord {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, To: ptrAddress(common.HexToAddress("0x1234")), Value: big.NewInt(1), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	return DurableAttemptRecord{ClaimID: claim, Hash: signed.Hash(), Signed: raw, Nonce: nonce, Sender: crypto.PubkeyToAddress(key.PublicKey), ChainID: 31337}
}

func TestJournal705RejectsDuplicateSnapshotIdentities(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	cases := []struct {
		name     string
		records  []DurableAttemptRecord
		contains string
	}{
		{"duplicate-claim", []DurableAttemptRecord{first, func() DurableAttemptRecord { r := second; r.ClaimID = "first"; return r }()}, "duplicate claim"},
		{"duplicate-hash", []DurableAttemptRecord{first, func() DurableAttemptRecord { r := first; r.ClaimID = "second"; return r }()}, "duplicate signed hash"},
		{"empty-claim", []DurableAttemptRecord{first, func() DurableAttemptRecord { r := second; r.ClaimID = ""; return r }()}, "invalid journal snapshot"},
		{"empty-hash", []DurableAttemptRecord{first, func() DurableAttemptRecord { r := second; r.Hash = common.Hash{}; return r }()}, "invalid journal snapshot"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reports, err := InspectJournal(context.Background(), attemptSourceStub{records: tc.records}, nil, 2)
			if err == nil || !strings.Contains(err.Error(), tc.contains) || len(reports) != 0 {
				t.Fatalf("accepted corrupt snapshot: reports=%+v err=%v", reports, err)
			}
		})
	}
}

func TestJournal705ValidDistinctPendingRecords(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{first, second}}, client, 2)
	if err != nil || len(reports) != 2 {
		t.Fatalf("reports=%+v err=%v", reports, err)
	}
	for i, r := range reports {
		if r.Err != nil || r.Inspection.ReceiptFound || r.Inspection.Confirmed || r.Inspection.Reverted {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
