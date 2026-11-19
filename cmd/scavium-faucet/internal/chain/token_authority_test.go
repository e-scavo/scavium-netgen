package chain

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type authorityMock struct {
	chain            int64
	latest           uint64
	code             []byte
	owner            common.Address
	storage          []byte
	storageSlots     map[common.Hash][]byte
	malformedStorage bool
	callErr          error
	badMetadata      bool
	badSupply        bool
	badBalance       bool
}

func (m authorityMock) ChainID(context.Context) (*big.Int, error)   { return big.NewInt(m.chain), nil }
func (m authorityMock) BlockNumber(context.Context) (uint64, error) { return m.latest, nil }
func (m authorityMock) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}
func (m authorityMock) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return m.code, nil
}
func (m authorityMock) StorageAt(_ context.Context, _ common.Address, slot common.Hash, _ *big.Int) ([]byte, error) {
	if m.malformedStorage {
		return []byte{0}, nil
	}
	if m.storageSlots != nil {
		if value, ok := m.storageSlots[slot]; ok {
			return common.LeftPadBytes(value, 32), nil
		}
	}
	return common.LeftPadBytes(m.storage, 32), nil
}
func (m authorityMock) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	if m.callErr != nil {
		return nil, m.callErr
	}
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("name()"))[:4]) || bytes.Equal(msg.Data, crypto.Keccak256([]byte("symbol()"))[:4]) {
		if m.badMetadata {
			return []byte{1}, nil
		}
		value := "Example"
		if bytes.Equal(msg.Data, crypto.Keccak256([]byte("symbol()"))[:4]) {
			value = "EXM"
		}
		out := make([]byte, 96)
		out[31] = 32
		out[63] = byte(len(value))
		copy(out[64:], value)
		return out, nil
	}
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]) {
		if m.badSupply {
			return []byte{1}, nil
		}
		return make([]byte, 32), nil
	}
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		if m.badBalance {
			return []byte{1}, nil
		}
		return make([]byte, 32), nil
	}
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("decimals()"))[:4]) {
		out := make([]byte, 32)
		out[31] = 18
		return out, nil
	}
	out := make([]byte, 32)
	copy(out[12:], m.owner.Bytes())
	return out, nil
}
func TestVerifyERC20Owner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	base := authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: signer}
	ev, err := VerifyERC20Owner(context.Background(), base, 31337, contract, signer, 12)
	if err != nil || ev.Block != 88 || ev.Owner != signer || ev.Name != "Example" || ev.Symbol != "EXM" || ev.Decimals != 18 {
		t.Fatalf("positive owner: %+v, %v", ev, err)
	}
	cases := []struct {
		name    string
		mock    authorityMock
		chain   int64
		confirm uint64
	}{
		{"wrong chain", base, 1, 0},
		{"insufficient confirmations", base, 31337, 101},
		{"no code", authorityMock{chain: 31337, latest: 100, owner: signer}, 31337, 0},
		{"different owner", authorityMock{chain: 31337, latest: 100, code: base.code, owner: contract}, 31337, 0},
		{"proxy", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, storage: []byte{1}}, 31337, 0},
		{"malformed proxy storage", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, malformedStorage: true}, 31337, 0},
		{"bad metadata", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, badMetadata: true}, 31337, 0},
		{"missing totalSupply", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, badSupply: true}, 31337, 0},
		{"missing balanceOf", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, badBalance: true}, 31337, 0},
		{"rpc failure", authorityMock{chain: 31337, latest: 100, code: base.code, owner: signer, callErr: errors.New("unavailable")}, 31337, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := VerifyERC20Owner(context.Background(), tc.mock, tc.chain, contract, signer, tc.confirm); err == nil {
				t.Fatal("expected manual-review failure")
			}
		})
	}
}

// Even an RPC implementation that ignores cancellation cannot authorize a token.
func TestVerifyERC20OwnerRejectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	_, err := VerifyERC20Owner(ctx, authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, 31337, contract, signer, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context canceled", err)
	}
}

type roleAuthorityMock struct {
	authorityMock
	interfaceResponse        []byte
	invalidInterfaceResponse []byte
	roleResponse             []byte
	calls                    [][]byte
}

func (m *roleAuthorityMock) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("supportsInterface(bytes4)"))[:4]) {
		m.calls = append(m.calls, append([]byte(nil), msg.Data...))
		if bytes.Equal(msg.Data[4:8], []byte{0xff, 0xff, 0xff, 0xff}) {
			if m.invalidInterfaceResponse != nil {
				return m.invalidInterfaceResponse, nil
			}
			return roleBool(0), nil
		}
		return m.interfaceResponse, nil
	}
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		m.calls = append(m.calls, append([]byte(nil), msg.Data...))
		return m.roleResponse, nil
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}

func roleBool(v byte) []byte { out := make([]byte, 32); out[31] = v; return out }

func TestVerifyERC20Role(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	newMock := func() *roleAuthorityMock {
		return &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}
	}
	m := newMock()
	ev, err := VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
	if err != nil || ev.Block != 88 || ev.Mechanism != "access_control:"+role.Hex() || ev.Owner != signer || len(m.calls) != 8 {
		t.Fatalf("positive role verification: %+v, %v, calls=%d", ev, err, len(m.calls))
	}
	if !bytes.Equal(m.calls[3][4:36], role[:]) || !bytes.Equal(m.calls[3][48:68], signer.Bytes()) {
		t.Fatal("role call not bound to trusted role and wallet signer")
	}
	for _, tc := range []struct {
		name  string
		setup func(*roleAuthorityMock)
		role  common.Hash
	}{
		{"default admin forbidden", nil, common.Hash{}},
		{"missing interface", func(m *roleAuthorityMock) { m.interfaceResponse = roleBool(0) }, role},
		{"invalid ERC165 interface accepted", func(m *roleAuthorityMock) { m.invalidInterfaceResponse = roleBool(1) }, role},
		{"invalid ERC165 response", func(m *roleAuthorityMock) { m.invalidInterfaceResponse = []byte{1} }, role},
		{"missing role", func(m *roleAuthorityMock) { m.roleResponse = roleBool(0) }, role},
		{"malformed interface", func(m *roleAuthorityMock) { m.interfaceResponse = []byte{1} }, role},
		{"noncanonical bool", func(m *roleAuthorityMock) { m.roleResponse = roleBool(2) }, role},
		{"proxy", func(m *roleAuthorityMock) { m.storage = []byte{1} }, role},
		{"metadata", func(m *roleAuthorityMock) { m.badMetadata = true }, role},
		{"missing supply", func(m *roleAuthorityMock) { m.badSupply = true }, role},
		{"missing balance", func(m *roleAuthorityMock) { m.badBalance = true }, role},
		{"wrong chain", func(m *roleAuthorityMock) { m.chain = 1 }, role},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock()
			if tc.setup != nil {
				tc.setup(mock)
			}
			if _, err := VerifyERC20Role(context.Background(), mock, 31337, contract, signer, 12, tc.role); err == nil {
				t.Fatal("unsafe role authorization accepted")
			}
		})
	}
}

// A proxy with an admin slot must never be approved as a plain Ownable ERC20,
// even when owner() and metadata happen to return plausible values.
func TestVerifyERC20OwnerRejectsEIP1967AdminSlot(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	slot := common.BigToHash(new(big.Int).Sub(crypto.Keccak256Hash([]byte("eip1967.proxy.admin")).Big(), big.NewInt(1)))
	mock := authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: signer, storageSlots: map[common.Hash][]byte{slot: {1}}}
	if _, err := VerifyERC20Owner(context.Background(), mock, 31337, contract, signer, 12); err == nil {
		t.Fatal("proxy admin slot must force manual review")
	}
}

// The shared authority policy must never silently accept an unauthorized role.
func TestVerifyERC20AuthorityPolicy(t *testing.T) {
	ctx := context.Background()
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	own := authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}
	ev, err := VerifyERC20Authority(ctx, own, 31337, contract, signer, 12, common.Hash{})
	if err != nil || ev.Mechanism != "owner()" {
		t.Fatalf("owner policy: %+v %v", ev, err)
	}
	noOwner := authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: other}
	if _, err := VerifyERC20Authority(ctx, noOwner, 31337, contract, signer, 12, common.Hash{}); err == nil {
		t.Fatal("wrong owner without operator role must fail")
	}
	m := &roleAuthorityMock{authorityMock: noOwner, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}
	ev, err = VerifyERC20Authority(ctx, m, 31337, contract, signer, 12, role)
	if err != nil || ev.Mechanism != "access_control:"+role.Hex() {
		t.Fatalf("role policy: %+v %v", ev, err)
	}
	m.roleResponse = roleBool(0)
	if _, err := VerifyERC20Authority(ctx, m, 31337, contract, signer, 12, role); err == nil {
		t.Fatal("unauthorized role must fail")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := VerifyERC20Authority(canceled, m, 31337, contract, signer, 12, role); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation must fail closed: %v", err)
	}
}

// The Ownable-to-AccessControl fallback must never obtain a second block tip
// or use evidence from two different confirmation-delayed snapshots.
// A final head recheck is permitted, but contract reads remain pinned.
type changingTipAuthorityMock struct {
	*roleAuthorityMock
	blockReads     int
	observedBlocks []uint64
}

func (m *changingTipAuthorityMock) BlockNumber(context.Context) (uint64, error) {
	m.blockReads++
	return 100 + uint64(m.blockReads-1), nil
}
func (m *changingTipAuthorityMock) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	m.observedBlocks = append(m.observedBlocks, at.Uint64())
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestVerifyERC20AuthorityFallbackUsesOneConfirmedSnapshot(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	mock := &changingTipAuthorityMock{roleAuthorityMock: &roleAuthorityMock{
		authorityMock:     authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: contract},
		interfaceResponse: roleBool(1), roleResponse: roleBool(1),
	}}
	evidence, err := VerifyERC20Authority(context.Background(), mock, 31337, contract, signer, 12, role)
	if err != nil {
		t.Fatal(err)
	}
	if mock.blockReads != 2 || evidence.Block != 88 {
		t.Fatalf("mixed authority snapshots: block reads=%d evidence=%d", mock.blockReads, evidence.Block)
	}
	for _, block := range mock.observedBlocks {
		if block != 88 {
			t.Fatalf("call at block %d instead of 88", block)
		}
	}
}

// A latest-head read is not a confirmed snapshot. The verifier must never
// silently accept an operator misconfiguration that requests zero confirmations.
func TestAuthorityRejectsZeroConfirmations(t *testing.T) {
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	if _, err := VerifyERC20Authority(context.Background(), nil, 31337, contract, signer, 0, common.Hash{}); err == nil {
		t.Fatal("zero-confirmation authority accepted")
	}
	if _, err := VerifyERC20Owner(context.Background(), nil, 31337, contract, signer, 0); err == nil {
		t.Fatal("zero-confirmation owner accepted")
	}
}
