package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type alteringSigner struct {
	fakeSigner
	alter func(*types.Transaction) *types.Transaction
}

func (s *alteringSigner) Sign(tx *types.Transaction, _ int64) (*types.Transaction, error) {
	return s.alter(tx), nil
}

func TestSenderRejectsSignerPayloadAlterationsBeforeBroadcast(t *testing.T) {
	tests := []struct {
		name  string
		alter func(*types.Transaction) *types.Transaction
	}{
		{"recipient", func(tx *types.Transaction) *types.Transaction {
			to := tx.To()
			*to = [20]byte{1}
			return types.NewTx(&types.LegacyTx{Nonce: tx.Nonce(), To: to, Gas: tx.Gas(), GasPrice: tx.GasPrice(), Value: tx.Value()})
		}},
		{"amount", func(tx *types.Transaction) *types.Transaction {
			return types.NewTx(&types.LegacyTx{Nonce: tx.Nonce(), To: tx.To(), Gas: tx.Gas(), GasPrice: tx.GasPrice(), Value: new(big.Int).Add(tx.Value(), big.NewInt(1))})
		}},
		{"nonce", func(tx *types.Transaction) *types.Transaction {
			return types.NewTx(&types.LegacyTx{Nonce: tx.Nonce() + 1, To: tx.To(), Gas: tx.Gas(), GasPrice: tx.GasPrice(), Value: tx.Value()})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := &fakeClient{chainID: 31337, nonce: 5}
			sender := NewEthSender(client, &alteringSigner{alter: tc.alter}, 31337, GasPolicy{})
			_, err := sender.Send(context.Background(), fakeClaim())
			if err == nil || !strings.Contains(err.Error(), "signer changed transaction payload") {
				t.Fatalf("unexpected error: %v", err)
			}
			if client.sendCalled != 0 {
				t.Fatalf("broadcast count = %d", client.sendCalled)
			}
		})
	}
}
