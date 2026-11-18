package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Regression: all three public authority entrypoints reject a canceled context
// before accessing RPC or returning positive authority evidence.
func TestAuthority979CanceledContextNeverProducesEvidence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	rpc := authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}
	for name, verify := range map[string]func() (AuthorityEvidence, error){
		"policy": func() (AuthorityEvidence, error) {
			return VerifyERC20Authority(ctx, rpc, 31337, contract, signer, 12, common.Hash{})
		},
		"owner": func() (AuthorityEvidence, error) { return VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12) },
		"role": func() (AuthorityEvidence, error) {
			return VerifyERC20Role(ctx, rpc, 31337, contract, signer, 12, common.HexToHash("0x01"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			ev, err := verify()
			if !errors.Is(err, context.Canceled) || ev.Mechanism != "" {
				t.Fatalf("evidence=%+v err=%v", ev, err)
			}
		})
	}
}
