package faucet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/walletproof"

	"github.com/ethereum/go-ethereum/common"
)

const walletChallengeTTL = 5 * time.Minute

type WalletChallenge = domain.WalletChallenge

var ErrWalletChallengeInvalid = domain.ErrWalletChallengeInvalid

type WalletChallengeRequest struct{ Address common.Address }

type WalletChallengeResponse struct {
	ID        string `json:"id"`
	Address   string `json:"address"`
	Nonce     string `json:"nonce"`
	Message   string `json:"message"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
}

type walletChallengeStore interface {
	CreateWalletChallenge(context.Context, WalletChallenge) (WalletChallenge, error)
	GetWalletChallenge(context.Context, string, common.Address, time.Time) (WalletChallenge, error)
	ConsumeWalletChallenge(context.Context, string, common.Address, time.Time) (WalletChallenge, error)
}

func newWalletChallenge(address common.Address, now time.Time) (WalletChallenge, error) {
	// Iter5534: internal callers must observe the same un-signable zero
	// address rejection as the public HTTP boundary.
	if address == (common.Address{}) {
		return WalletChallenge{}, fmt.Errorf("wallet challenge requires nonzero address")
	}
	id, err := randomID("wch")
	if err != nil {
		return WalletChallenge{}, err
	}
	nonce, err := randomHex(16)
	if err != nil {
		return WalletChallenge{}, err
	}
	created := now.UTC()
	msg := fmt.Sprintf("SCAVIUM Faucet wallet challenge\nAddress: %s\nNonce: %s\nIssued At: %s", address.Hex(), nonce, created.Format(time.RFC3339))
	return WalletChallenge{ID: id, Address: address, Nonce: nonce, Message: msg, CreatedAt: created, ExpiresAt: created.Add(walletChallengeTTL)}, nil
}

func walletChallengeResponse(c WalletChallenge) WalletChallengeResponse {
	return WalletChallengeResponse{ID: c.ID, Address: c.Address.Hex(), Nonce: c.Nonce, Message: c.Message, ExpiresAt: c.ExpiresAt.UTC().Format(time.RFC3339), CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339)}
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func verifyWalletSignature(address common.Address, message, signature string) error {
	recovered, err := walletproof.RecoverPersonalSigner(message, signature)
	if err != nil {
		return claimError(ErrClaimRejected, "invalid_wallet_signature")
	}
	if recovered != address {
		return claimError(ErrClaimRejected, "wallet_signature_mismatch")
	}
	return nil
}
