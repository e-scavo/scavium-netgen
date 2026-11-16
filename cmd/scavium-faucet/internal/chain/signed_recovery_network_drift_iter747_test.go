package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"
)

// The initial chain-ID observation alone cannot protect recovery against a
// provider changing its network while receipts and canonical headers are read.
type recoveryNetworkDrift747 struct {
	*recoveryRecheckClient699
	chainChecks     int
	switchAfterHead int
}

func (c *recoveryNetworkDrift747) ChainID(ctx context.Context) (*big.Int, error) {
	c.chainChecks++
	if c.headCalls >= c.switchAfterHead && c.switchAfterHead > 0 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}

func TestRecovery747RejectsNetworkSwitchAfterCanonicalHead(t *testing.T) {
	base, raw, hash := recoveryClient699(t)
	c := &recoveryNetworkDrift747{recoveryRecheckClient699: base, switchAfterHead: 2}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "chain ID mismatch") || out.Confirmed || out.Reverted || out.ReceiptFound || c.chainChecks < 2 {
		t.Fatalf("network drift accepted: %+v err=%v checks=%d", out, err, c.chainChecks)
	}
}

func TestRecovery747StableNetworkStillConfirms(t *testing.T) {
	base, raw, hash := recoveryClient699(t)
	c := &recoveryNetworkDrift747{recoveryRecheckClient699: base}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err != nil || !out.Confirmed || c.chainChecks < 2 {
		t.Fatalf("stable network rejected: %+v err=%v checks=%d", out, err, c.chainChecks)
	}
}

// Without canonical headers, pending evidence is observable but never final.
// It must still reject an endpoint that changes chain during the height read.
type pendingNetworkDrift747 struct {
	*inspectionClient
	checks int
}

func (c *pendingNetworkDrift747) ChainID(context.Context) (*big.Int, error) {
	c.checks++
	if c.checks > 1 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func TestRecovery747RejectsPendingNetworkDrift(t *testing.T) {
	base, raw, hash := recoveryClient699(t)
	c := &pendingNetworkDrift747{inspectionClient: &base.inspectionClient}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "chain ID mismatch") || out.ReceiptFound || out.Confirmed || c.checks != 2 {
		t.Fatalf("pending network drift accepted: %+v err=%v checks=%d", out, err, c.checks)
	}
}
