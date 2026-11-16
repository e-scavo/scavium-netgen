package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type intermittentSigner struct {
	fakeSigner
	calls    int
	nilFirst bool
}

func (s *intermittentSigner) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	s.calls++
	if s.calls == 1 {
		if s.nilFirst {
			return nil, nil
		}
		return nil, errors.New("temporary signing failure")
	}
	return s.fakeSigner.Sign(tx, chainID)
}

func TestSigningFailureReseedsNonceBeforeNextAttempt(t *testing.T) {
	for _, nilFirst := range []bool{false, true} {
		client := &fakeClient{chainID: 31337, nonce: 7}
		signer := &intermittentSigner{nilFirst: nilFirst}
		sender := NewEthSender(client, signer, 31337, GasPolicy{})
		claim := fakeClaim()
		if _, err := sender.Send(context.Background(), claim); err == nil {
			t.Fatal("first signing attempt must fail")
		}
		if _, err := sender.Send(context.Background(), claim); err != nil {
			t.Fatalf("second attempt: %v", err)
		}
		if client.nonceCalls < 1 || client.nonceCalls > 2 {
			t.Fatalf("unexpected nonce RPC calls after safe signing failure: %d", client.nonceCalls)
		}
		if client.sendCalled != 1 {
			t.Fatalf("broadcasts = %d, want 1", client.sendCalled)
		}
	}
}

func TestEthSenderRejectsERC20AndConfigurationBeforeRPC(t *testing.T) {
	valid := domain.Claim{ID: "invalid-claim-71", Address: common.HexToAddress("0x1234567890123456789012345678901234567890"), AmountWei: big.NewInt(1)}
	tests := []struct {
		name    string
		claim   domain.Claim
		chainID int64
		policy  GasPolicy
		want    string
	}{
		{"zero chain ID", valid, 0, GasPolicy{}, "chain ID"},
		{"negative gas floor", valid, 1, GasPolicy{MinGasPrice: big.NewInt(-1)}, "gas price"},
		{"missing ERC20 contract", func() domain.Claim { c := valid; c.TokenType = domain.TokenTypeERC20; return c }(), 1, GasPolicy{}, "ERC20 token address"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sender := NewEthSender(&fakeClient{chainID: 31337}, &fakeSigner{}, tc.chainID, tc.policy) // Valid dependencies; reject invalid configuration before RPC.
			_, err := sender.Send(context.Background(), tc.claim)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}
