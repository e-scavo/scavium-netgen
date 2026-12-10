package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type roleCanonicalDrift1013 struct {
	roleAuthorityMock
	reads int
	drift bool
}

func (m *roleCanonicalDrift1013) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	h := &types.Header{Number: new(big.Int).Set(n)}
	if m.drift && m.reads == 2 {
		h.Extra = []byte("reorg during role verification")
	}
	return h, nil
}

func TestAuthority1013RoleCanonicalDriftAndStable(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	for _, drift := range []bool{false, true} {
		t.Run(map[bool]string{false: "stable", true: "reorg"}[drift], func(t *testing.T) {
			m := &roleCanonicalDrift1013{roleAuthorityMock: roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: contract}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: drift}
			evidence, err := VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
			expectedReads := 3
			if drift {
				expectedReads = 2
			}
			if m.reads != expectedReads {
				t.Fatalf("canonical reads: %d", m.reads)
			}
			if drift {
				if err == nil || !strings.Contains(err.Error(), "canonical block changed") || evidence.Mechanism != "" {
					t.Fatalf("drift accepted: %+v %v", evidence, err)
				}
			} else if err != nil || evidence.BlockHash == (common.Hash{}) || evidence.Mechanism == "" {
				t.Fatalf("stable role rejected: %+v %v", evidence, err)
			}
		})
	}
}

func TestAuthority1013FallbackCanonicalDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	m := &roleCanonicalDrift1013{roleAuthorityMock: roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: contract}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: true}
	evidence, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
	if err == nil || !strings.Contains(err.Error(), "canonical block changed") || evidence.Mechanism != "" || m.reads != 2 {
		t.Fatalf("fallback drift accepted: %+v %v, reads=%d", evidence, err, m.reads)
	}
}
