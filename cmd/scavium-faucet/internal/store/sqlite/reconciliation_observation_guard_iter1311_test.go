package sqlite

import (
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestRecordedInspectionEvidenceGuard1310(t *testing.T) {
	good := SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification:     SendingUnresolvedJournal,
		SignedAttemptCount: 1, UnresolvedSignedAttemptCount: 1,
		UpdatedAt: time.Now().UTC(),
	}}
	if err := validateRecordedInspection1310(&good); err != nil {
		t.Fatal(err)
	}
	if err := validateRecordedInspection1310(nil); err == nil {
		t.Fatal("nil report accepted")
	}
	for _, mutate := range []func(*SendingRPCInspection){
		func(r *SendingRPCInspection) { r.Evidence.Classification = SendingResolvedJournal },
		func(r *SendingRPCInspection) { r.Evidence.SignedAttemptCount = 2 },
		func(r *SendingRPCInspection) { r.Evidence.UnresolvedSignedAttemptCount = 0 },
		func(r *SendingRPCInspection) { r.Evidence.UpdatedAt = time.Time{} },
	} {
		invalid := good
		mutate(&invalid)
		if err := validateRecordedInspection1310(&invalid); err == nil {
			t.Fatalf("invalid evidence accepted: %+v", invalid)
		}
	}
}

func TestRecordedInspectionReceiptGuard1311(t *testing.T) {
	good := SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	for _, flags := range []struct {
		found, confirmed, reverted bool
		valid                      bool
	}{
		{false, false, false, true}, {true, false, false, true},
		{true, true, false, true}, {true, true, true, false},
		{false, true, false, false}, {false, false, true, false},
	} {
		report := good
		report.Chain.ReceiptFound = flags.found
		if flags.found {
			report.Chain.BlockHash = common.HexToHash("0x1")
			report.Chain.BlockNumber = 100
		}
		report.Chain.Confirmed = flags.confirmed
		if flags.confirmed {
			report.Chain.ReceiptStatus = 1
			report.Chain.GasUsed = 21000
			report.Chain.ReceiptEvidenceHash = common.HexToHash("0x2")
		}
		report.Chain.Reverted = flags.reverted
		if flags.confirmed {
			report.Chain.Confirmations = 1
		}
		if (validateRecordedInspection1310(&report) == nil) != flags.valid {
			t.Fatalf("receipt flags=%+v unexpected validation", flags)
		}
	}
}
