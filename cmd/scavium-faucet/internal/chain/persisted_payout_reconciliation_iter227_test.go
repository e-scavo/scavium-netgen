package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func persistedFixture(t *testing.T) (PersistedPayoutIdentity, []byte) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x1234")
	tx := types.NewTx(&types.LegacyTx{Nonce: 9, To: &to, Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	return PersistedPayoutIdentity{TxHash: signed.Hash().Hex(), SenderAddress: crypto.PubkeyToAddress(key.PublicKey).Hex(), Nonce: 9, ChainID: 31337}, raw
}

func TestInspectPersistedPayoutRejectsJournalMismatch227(t *testing.T) {
	ref, raw := persistedFixture(t)
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	cases := []struct {
		name   string
		change func(*PersistedPayoutIdentity)
	}{
		{"nonce", func(r *PersistedPayoutIdentity) { r.Nonce++ }},
		{"sender", func(r *PersistedPayoutIdentity) { r.SenderAddress = common.HexToAddress("0x1234").Hex() }},
		{"chain", func(r *PersistedPayoutIdentity) { r.ChainID = 1 }},
		{"hash", func(r *PersistedPayoutIdentity) { r.TxHash = common.HexToHash("0x1234").Hex() }},
		{"malformed hash", func(r *PersistedPayoutIdentity) { r.TxHash = "0x1234" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := ref
			tc.change(&changed)
			if _, err := InspectPersistedPayout(context.Background(), client, changed, raw, 2); err == nil {
				t.Fatal("journal mismatch accepted")
			}
		})
	}
}
func TestInspectPersistedPayoutUnminedRemainsUnresolved228(t *testing.T) {
	ref, raw := persistedFixture(t)
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	out, err := InspectPersistedPayout(context.Background(), client, ref, raw, 2)
	if err != nil || out.ReceiptFound || out.Confirmed || out.Reverted {
		t.Fatalf("unmined payout incorrectly resolved: %+v %v", out, err)
	}
}
func TestInspectPersistedPayoutFinality229(t *testing.T) {
	ref, raw := persistedFixture(t)
	hash := common.HexToHash(ref.TxHash)
	client := &changingCanonical246{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 50}, receipt: &types.Receipt{TxHash: hash, BlockHash: (&types.Header{Number: big.NewInt(50)}).Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful}}, header: &types.Header{Number: big.NewInt(50)}}
	out, err := InspectPersistedPayout(context.Background(), client, ref, raw, 2)
	if err != nil || !out.ReceiptFound || out.Confirmed {
		t.Fatalf("premature finality: %+v %v", out, err)
	}
	client.blockNumber = 51
	out, err = InspectPersistedPayout(context.Background(), client, ref, raw, 2)
	if err != nil || !out.Confirmed || out.Confirmations != 2 {
		t.Fatalf("finality not observed: %+v %v", out, err)
	}
}

// Iter244-245: canonical rechecks must reject a reorg between RPC reads.
type changingCanonical246 struct {
	*inspectionClient
	header *types.Header
	reads  int
	change bool
}

func (c *changingCanonical246) HeaderByNumber(_ context.Context, _ *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.reads++
	if c.change && c.reads > 1 {
		return &types.Header{Number: big.NewInt(50), Extra: []byte("reorg")}, nil
	}
	return c.header, nil
}
func TestPersistedPayoutCanonicalRecheck246(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	base := &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful}}
	client := &changingCanonical246{inspectionClient: base, header: header}
	out, err := InspectPersistedPayout(context.Background(), client, ref, raw, 2)
	if err != nil || !out.Confirmed || client.reads != 8 {
		t.Fatalf("stable canonical receipt: %+v %v reads=%d", out, err, client.reads)
	}
	client.reads = 0
	client.change = true
	out, err = InspectPersistedPayout(context.Background(), client, ref, raw, 2)
	if err == nil || out.Confirmed {
		t.Fatalf("reorg accepted: %+v %v", out, err)
	}
}

// Iter251: refuse oversized or missing signed bytes before any RPC call.
func TestPersistedPayoutRejectsInvalidPayload251(t *testing.T) {
	ref, _ := persistedFixture(t)
	for _, payload := range [][]byte{nil, make([]byte, 128*1024+1)} {
		if _, err := InspectPersistedPayout(context.Background(), nil, ref, payload, 2); err == nil {
			t.Fatal("invalid signed payload accepted")
		}
	}
}
