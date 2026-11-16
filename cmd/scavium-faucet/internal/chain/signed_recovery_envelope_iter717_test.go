package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter715: an EIP-155 envelope can have a protected chain ID and a matching
// transaction hash while its signature is not recoverable.
func TestRecovery717RejectsUnrecoverableSignatureBeforeRPC(t *testing.T) {
	tx := types.NewTx(&types.LegacyTx{Nonce: 1, To: ptrAddress(common.HexToAddress("0x1234")), Gas: 21000, GasPrice: big.NewInt(1), Value: big.NewInt(1), V: big.NewInt(2*31337 + 35), R: big.NewInt(0), S: big.NewInt(0)})
	raw, err := tx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}}
	out, err := InspectSignedAttempt(context.Background(), client, 31337, tx.Hash(), raw, 2)
	if err == nil || !strings.Contains(err.Error(), "signature") || out.Confirmed || out.ReceiptFound {
		t.Fatalf("invalid signature accepted: %+v %v", out, err)
	}
}

// Iter716: journal metadata is checked against the signed bytes before any
// network observation. The report contract remains per-claim for bad records.
func TestRecovery717RejectsForgedJournalEnvelope(t *testing.T) {
	base := signedJournalRecord705(t, "claim", 3)
	cases := []struct {
		name   string
		change func(*DurableAttemptRecord)
		want   string
	}{
		{"wrong-hash", func(r *DurableAttemptRecord) { r.Hash = common.HexToHash("0x1234") }, "hash"},
		{"wrong-chain", func(r *DurableAttemptRecord) { r.ChainID = 1 }, "chain"},
		{"invalid-chain", func(r *DurableAttemptRecord) { r.ChainID = -1 }, "metadata"},
		{"oversized-envelope", func(r *DurableAttemptRecord) { r.Signed = make([]byte, 128*1024+1) }, "envelope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record := base
			tc.change(&record)
			reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{record}}, nil, 2)
			if err != nil || len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), tc.want) {
				t.Fatalf("invalid metadata accepted: %+v %v", reports, err)
			}
		})
	}
}
