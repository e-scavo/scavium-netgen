package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Synthetic chain only. The fixture has no broadcast capability.
type managedRPCFixture6572 struct {
	owner, distributor common.Address
	native, token      *big.Int
	tx                 *types.Transaction
	receipt            *types.Receipt
	head               uint64
	fail               bool
	reorg              bool
	onReceipt          func()
	onCode             func()
}

func (m *managedRPCFixture6572) ChainID(context.Context) (*big.Int, error) {
	if m.fail {
		return nil, errors.New("fixture RPC unavailable")
	}
	return big.NewInt(31337), nil
}
func (m *managedRPCFixture6572) BlockNumber(context.Context) (uint64, error) { return m.head, nil }
func (m *managedRPCFixture6572) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	if n == nil {
		return nil, errors.New("fixture requires explicit block")
	}
	h := &types.Header{Number: new(big.Int).Set(n), Difficulty: big.NewInt(1), GasLimit: 30000000, Time: 1234}
	if m.reorg {
		h.Time++
	}
	return h, nil
}
func (m *managedRPCFixture6572) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(m.HeaderByNumber(ctx, n))
}
func (m *managedRPCFixture6572) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	if m.onCode != nil {
		m.onCode()
	}
	return []byte{0x60, 0x00}, nil
}
func (m *managedRPCFixture6572) StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error) {
	return make([]byte, 32), nil
}
func (m *managedRPCFixture6572) CallContract(_ context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if at == nil {
		return nil, errors.New("unbound observation")
	}
	if len(msg.Data) < 4 {
		return nil, errors.New("short call")
	}
	for _, item := range []struct{ sig, value string }{{"name()", "Example Token"}, {"symbol()", "MOCK"}} {
		if bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte(item.sig))[:4]) {
			out := make([]byte, 96)
			out[31] = 32
			out[63] = byte(len(item.value))
			copy(out[64:], item.value)
			return out, nil
		}
	}
	word := make([]byte, 32)
	switch {
	case bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("owner()"))[:4]):
		copy(word[12:], m.owner.Bytes())
	case bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("decimals()"))[:4]):
		word[31] = 18
	case bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("totalSupply()"))[:4]):
		big.NewInt(9000000000000000000).FillBytes(word)
	case bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]):
		if len(msg.Data) != 36 {
			return nil, errors.New("invalid fixture calldata")
		}
		if common.BytesToAddress(msg.Data[16:]) == m.distributor {
			m.token.FillBytes(word)
		}
	default:
		return nil, errors.New("unexpected fixture call")
	}
	return word, nil
}
func (m *managedRPCFixture6572) BalanceAt(_ context.Context, a common.Address, n *big.Int) (*big.Int, error) {
	if a != m.distributor || n == nil {
		return nil, errors.New("unbound balance")
	}
	return new(big.Int).Set(m.native), nil
}
func (m *managedRPCFixture6572) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1000), nil
}
func (m *managedRPCFixture6572) TransactionByHash(_ context.Context, h common.Hash) (*types.Transaction, bool, error) {
	if m.tx == nil || h != m.tx.Hash() {
		return nil, false, errors.New("no fixture tx")
	}
	return m.tx, false, nil
}
func (m *managedRPCFixture6572) TransactionReceipt(_ context.Context, h common.Hash) (*types.Receipt, error) {
	if m.onReceipt != nil {
		m.onReceipt()
	}
	if m.receipt == nil || h != m.receipt.TxHash {
		return nil, errors.New("no fixture receipt")
	}
	return m.receipt, nil
}
func (m *managedRPCFixture6572) setDeposit(t *testing.T, contract common.Address, asset string, amount *big.Int, nonce uint64) {
	t.Helper()
	key, e := crypto.HexToECDSA(strings.Repeat("0", 63) + "1")
	if e != nil {
		t.Fatal(e)
	}
	target := m.distributor
	value := new(big.Int).Set(amount)
	var data []byte
	var logs []*types.Log
	if asset == "erc20" {
		target = contract
		value.SetInt64(0)
		data = make([]byte, 68)
		copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
		copy(data[16:36], m.distributor.Bytes())
		amount.FillBytes(data[36:68])
		logs = []*types.Log{{Address: contract, Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(m.owner.Bytes()), common.BytesToHash(m.distributor.Bytes())}, Data: common.LeftPadBytes(amount.Bytes(), 32)}}
	}
	m.tx, e = types.SignTx(types.NewTx(&types.LegacyTx{Nonce: nonce, To: &target, Value: value, GasPrice: big.NewInt(1000), Gas: 100000, Data: data}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if e != nil {
		t.Fatal(e)
	}
	h, e := m.HeaderByNumber(context.Background(), big.NewInt(50))
	if e != nil {
		t.Fatal(e)
	}
	m.receipt = &types.Receipt{TxHash: m.tx.Hash(), Status: types.ReceiptStatusSuccessful, BlockNumber: big.NewInt(50), BlockHash: h.Hash(), Logs: logs}
}
func managedDepositFixture6572(t *testing.T, r lifecycleRuntime6572, l lifecycleToken6572, c lifecycleCampaign6572, m *managedRPCFixture6572, p ownerintent.Policy6572, origin string, asset string) ownerintent.Intent {
	t.Helper()
	fixture := "deposit_erc20_original"
	if asset == "scv" {
		fixture = "deposit_scv"
	}
	hash := strings.ToLower(m.tx.Hash().Hex())
	i := managedIntentFixture6572(t, r, l, fixture, c.campaign.ID, "deposit:"+hash)
	for k, v := range map[string]string{"asset": asset, "tx_hash": hash, "origin_policy_id": origin, "policy_id": p.PolicyID, "policy_revision": p.Revision, "policy_expires_at": p.ExpiresAt, "erc20_recipient": p.ERC20Recipient, "scv_recipient": p.SCVRecipient, "min_canonical_confirmations": "3"} {
		i[k] = v
	}
	return i
}
func TestIter6572LifecycleEconomicCreditActivation(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "managed-economy.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	reg := createManagedApproval6572(t, s, "managed-economic-token", common.HexToAddress("0x1234"))
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	r := managedRuntimeFixture6572()
	if e = s.setLifecycleRuntime6572(ctx, &r); e != nil {
		t.Fatal(e)
	}
	r.bound = true
	l := readManagedTokenFixture6572(t, s, reg.TokenID, reg.OwnerAddress)
	createManagedDraftFixture6572(t, s, r, l, "funding-campaign")
	c := readManagedCampaignFixture6572(t, s, r, "funding-campaign", reg.OwnerAddress)
	rpc := &managedRPCFixture6572{owner: reg.OwnerAddress, distributor: r.distributor, native: big.NewInt(900000000), token: big.NewInt(2000000000000000000), head: 100}
	p := funding.NewProcessor(s, rpc, rpc, r.distributor, r.chainID, r.confirmations, big.NewInt(1000))
	getPolicy := func() ownerintent.Policy6572 {
		snap, e := s.readManagedFunding6572(ctx, r, p, reg.OwnerAddress, c.campaign.ID)
		if e != nil {
			t.Fatal(e)
		}
		if snap["owner_lifecycle"].(map[string]any)["distribution_enabled"] != false {
			t.Fatal("premature enable")
		}
		return snap["deposit_policy"].(ownerintent.Policy6572)
	}
	// No funded activation even with correct authority and real distributor balance.
	enable := managedIntentFixture6572(t, r, l, "token_enable_verified", l.token.ID, "enable-unfunded")
	enable["campaign_id"] = c.campaign.ID
	enable["expected_version"] = l.version
	enable["expected_campaign_version"] = c.version
	ch, e := issueManagedFixture6572(t, s, r, enable, "generic-enable-unfunded")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.executeManagedActivation6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), enable); !errors.Is(e, errLifecycleFunding6572) {
		t.Fatal("unfunded activation", e)
	}
	// The failed activation must not leave the token enabled. Deposit separately
	// against durable, positive policy even though raw distribution is false.
	for n, asset := range []string{"erc20", "scv"} {
		policy := getPolicy()
		amount := big.NewInt(1000000000000000000)
		if asset == "scv" {
			amount = big.NewInt(300000000)
		}
		rpc.setDeposit(t, reg.Address, asset, amount, uint64(n+1))
		i := managedDepositFixture6572(t, r, l, c, rpc, policy, policy.PolicyID, asset)
		ch, e := issueManagedFixture6572(t, s, r, i, "generic-credit-"+asset)
		if e != nil {
			t.Fatal(e)
		}
		res, e := s.executeManagedDeposit6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), i)
		if e != nil || res.depositHash != i["tx_hash"] {
			t.Fatal(res, e)
		}
		rec, e := s.ReconcileFundingDeposit6566(ctx, reg.OwnerAddress, c.campaign.ID, asset, rpc.tx.Hash(), r.chainID)
		if e != nil || rec.Status != "credited" || rec.CreditedAmountWei != amount.String() {
			t.Fatal(rec, e)
		}
		receipt, e := s.readManagedOperation6572(ctx, r, reg.OwnerAddress, i["request_key"])
		if e != nil || receipt["status"] != "committed" || receipt["credited_amount_wei"] != amount.String() {
			t.Fatal(receipt, e)
		}
	}
	snap, e := s.readManagedFunding6572(ctx, r, p, reg.OwnerAddress, c.campaign.ID)
	if e != nil || snap["affordable_claims"] != "1" || snap["solvent"] != true || snap["enabled"] != false {
		t.Fatal(snap, e)
	}
	// Resolve the previous failed activation before another cycle authorization.
	// It did not commit, and this test explicitly terminates the proven rollback.
	a, e := currentIntent6572ForTest(ctx, s, enable)
	if e != nil {
		t.Fatal(e)
	}
	if a.state == "running" {
		if e = s.abortOwnerIntent6572(ctx, a); e != nil {
			t.Fatal(e)
		}
	}
	enable["request_key"] = "enable-funded"
	ch, e = issueManagedFixture6572(t, s, r, enable, "generic-enable-funded")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.executeManagedActivation6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), enable); e != nil {
		t.Fatal(e)
	}
	l = readManagedTokenFixture6572(t, s, l.token.ID, reg.OwnerAddress)
	c = readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if !l.effective || !l.token.Enabled || c.effective || c.campaign.Enabled {
		t.Fatal(l.projection(), c.projection())
	}
	activate := managedIntentFixture6572(t, r, l, "campaign_enable_verified", c.campaign.ID, "enable-funded-campaign")
	activate["expected_version"] = c.version
	ch, e = issueManagedFixture6572(t, s, r, activate, "generic-enable-campaign")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.executeManagedActivation6572(ctx, r, p, reg.OwnerAddress, ch.ID, signIntent6572(t, ch.Message), activate); e != nil {
		t.Fatal(e)
	}
	c = readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if !c.effective || !c.campaign.Enabled || c.activationGeneration != l.generation {
		t.Fatal(c.projection())
	}
	// The public token listing and SQL claim gate must use effective, not raw authorization.
	checkGate := func(want bool) {
		t.Helper()
		var got bool
		if e := s.db.QueryRowContext(ctx, "SELECT "+lifecycleCampaignGateSQL6572("?", "?"), l.token.ID, l.token.ID, l.token.ID, c.campaign.ID, l.token.ID).Scan(&got); e != nil || got != want {
			t.Fatal("effective claim gate", got, want, e)
		}
		tokens, e := s.ListEnabledFaucetTokens(ctx)
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, v := range tokens {
			if v.ID == l.token.ID {
				found = true
			}
		}
		if found != want {
			t.Fatal("effective token listing", found, want)
		}
	}
	checkGate(true)
	if _, e = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, l.token.ID); e == nil {
		t.Fatal("legacy token update bypassed permit")
	}
	// Hold preserves both flags and both credits while invalidating effective
	// authorization and generations. Release never enables either automatically.
	hold, e := s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, lifecycleAdminRequest6572{Action: "hold", Reason: "fixture funded hold", RequestKey: "hold-funded", ExpectedVersion: l.version})
	if e != nil {
		t.Fatal(e)
	}
	c = readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	checkGate(false)
	if c.effective || !c.campaign.Enabled || !c.token.token.Enabled || !c.held {
		t.Fatal(c.projection())
	}
	snap, e = s.readManagedFunding6572(ctx, r, p, reg.OwnerAddress, c.campaign.ID)
	if e != nil || snap["token_credited_wei"] != "1000000000000000000" || snap["gas_credited_wei"] != "300000000" || snap["deposit_policy"].(ownerintent.Policy6572).CanCreditERC20 {
		t.Fatal(snap, e)
	}
	if _, e = s.applyManagedAdminState6572(ctx, r, "fixture-admin", "token", l.token.ID, lifecycleAdminRequest6572{Action: "release", Reason: "fixture resolved", RequestKey: "release-funded", ExpectedVersion: hold["resource_version"].(string)}); e != nil {
		t.Fatal(e)
	}
	c = readManagedCampaignFixture6572(t, s, r, c.campaign.ID, reg.OwnerAddress)
	if c.effective || c.token.effective || !c.campaign.Enabled || c.state != "resume_required" {
		t.Fatal(c.projection())
	}
	checkGate(false)
	if e = s.DisableOwnerLifecycleRuntime6572(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = s.readManagedFunding6572(ctx, r, p, reg.OwnerAddress, c.campaign.ID); e == nil {
		t.Fatal("stale bound adapter emitted funding policy")
	}

}

func currentIntent6572ForTest(ctx context.Context, s *Store, i ownerintent.Intent) (attempt6572, error) {
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return attempt6572{}, e
	}
	defer tx.Rollback()
	return currentIntent6572(ctx, tx, i["owner_address"], i["request_key"])
}
