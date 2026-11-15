package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// BroadcastUncertainError means the RPC returned an error after submission was
// attempted. The transaction may already be in the mempool. Retrying the claim
// without reconciling this hash could transfer funds twice.
type BroadcastUncertainError struct {
	Hash  common.Hash
	Cause error
}

func (e *BroadcastUncertainError) Error() string {
	return fmt.Sprintf("transaction broadcast outcome uncertain (hash %s): %v", e.Hash.Hex(), e.Cause)
}
func (e *BroadcastUncertainError) Unwrap() error { return e.Cause }

// IsBroadcastUncertain identifies submission errors even when wrapped.
func IsBroadcastUncertain(err error) bool {
	var uncertain *BroadcastUncertainError
	return errors.As(err, &uncertain)
}

// SenderBlockedError indicates that an earlier broadcast is still unresolved.
// It is not an ordinary send failure: retrying this claim through a queue
// failure transition could dead-letter a valid payment.
type SenderBlockedError struct{ Hash common.Hash }

func (e *SenderBlockedError) Error() string {
	return fmt.Sprintf("sender blocked pending reconciliation of uncertain transaction %s", e.Hash.Hex())
}

func IsSenderBlocked(err error) bool {
	var blocked *SenderBlockedError
	return errors.As(err, &blocked)
}

var _ domain.Sender = (*EthSender)(nil)
var _ domain.Sender = (*DryRunSender)(nil)

// gasLimitETHTransfer is the fixed gas cost of a plain ETH value transfer on EVM.
const gasLimitETHTransfer = uint64(21_000)

// gasLimitERC20Transfer is a conservative legacy gas limit for ERC20 transfer(address,uint256).
const gasLimitERC20Transfer = uint64(100_000)

// GasPolicy holds configurable gas-price constraints for EthSender.
type GasPolicy struct {
	// MinGasPrice is the minimum gas price accepted.  If the node suggests a
	// lower value the floor is used instead.  nil means no floor.
	MinGasPrice *big.Int
}

// SignedTransactionJournal durably records a signed transaction before the
// first network submission. A failed write must prevent the broadcast.
type SignedTransactionJournal interface {
	PrepareSignedTransaction(context.Context, string, common.Hash, []byte, uint64, common.Address, int64) error
}

// EthSender implements domain.Sender by submitting real transactions to an EVM node.
type EthSender struct {
	client    ChainClient
	signer    Signer
	chainID   int64
	nonceMgr  *NonceManager
	gasPolicy GasPolicy
	journal   SignedTransactionJournal
	// sendMu serializes nonce reservation, signing and broadcasting for this sender.
	sendMu sync.Mutex
	// uncertainHash blocks all further payouts after an ambiguous RPC broadcast.
	// It is intentionally never cleared automatically.
	uncertainHash common.Hash
}

// NewEthSender creates a sender that signs and broadcasts transactions.
// A NonceManager is created internally and seeded on first use.
func NewEthSender(client ChainClient, signer Signer, chainID int64, policy GasPolicy) *EthSender {
	return &EthSender{
		client:    client,
		signer:    signer,
		chainID:   chainID,
		nonceMgr:  NewNonceManager(client, signer.Address()),
		gasPolicy: policy,
	}
}

// SetJournal enables fail-closed durable pre-broadcast recording.
// Configure before the sender is started; never mutate it concurrently.
func (s *EthSender) SetJournal(j SignedTransactionJournal) { s.journal = j }

// Send builds, signs and broadcasts a legacy ETH value-transfer transaction for claim.
// It applies the configured gas floor, checks the faucet balance before sending,
// and resets the nonce manager on any send error.
func (s *EthSender) Send(ctx context.Context, claim domain.Claim) (domain.Transaction, error) {
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if s.uncertainHash != (common.Hash{}) {
		return domain.Transaction{}, &SenderBlockedError{Hash: s.uncertainHash}
	}
	// Never sign a malformed payment, even if a claim reached the queue through
	// an older persistence path. A negative value can produce invalid RLP and
	// an ERC20 value wider than uint256 would otherwise be silently truncated.
	if claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 || claim.AmountWei.BitLen() > 256 {
		return domain.Transaction{}, fmt.Errorf("claim amount must be positive and fit uint256")
	}
	if claim.Address == (common.Address{}) {
		return domain.Transaction{}, fmt.Errorf("claim recipient address is required")
	}
	if claim.TokenType != "" && claim.TokenType != domain.TokenTypeNative && claim.TokenType != domain.TokenTypeERC20 {
		return domain.Transaction{}, fmt.Errorf("unsupported claim token type %q", claim.TokenType)
	}
	// Reject invalid configuration and ERC20 metadata before any RPC or nonce
	// reservation. In particular, a zero token address must never be broadcast.
	if s.chainID <= 0 {
		return domain.Transaction{}, fmt.Errorf("chain ID must be positive")
	}
	if s.gasPolicy.MinGasPrice != nil && s.gasPolicy.MinGasPrice.Sign() < 0 {
		return domain.Transaction{}, fmt.Errorf("minimum gas price must not be negative")
	}
	if claim.TokenType == domain.TokenTypeERC20 && claim.TokenAddress == (common.Address{}) {
		return domain.Transaction{}, fmt.Errorf("ERC20 token address is required")
	}
	// The endpoint may change networks after startup validation (e.g. RPC
	// failover behind a proxy). Check it again before reserving a nonce.
	if err := ValidateChainID(ctx, s.client, s.chainID); err != nil {
		return domain.Transaction{}, fmt.Errorf("preflight chain ID: %w", err)
	}
	gasPrice, err := s.client.SuggestGasPrice(ctx)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("suggest gas price: %w", err)
	}
	if gasPrice == nil || gasPrice.Sign() <= 0 {
		return domain.Transaction{}, fmt.Errorf("node returned invalid gas price")
	}
	// Apply minimum gas price floor when configured.
	if s.gasPolicy.MinGasPrice != nil && gasPrice.Cmp(s.gasPolicy.MinGasPrice) < 0 {
		gasPrice = new(big.Int).Set(s.gasPolicy.MinGasPrice)
	}

	tokenType := claim.TokenType
	if tokenType == "" {
		tokenType = domain.TokenTypeNative
	}

	gasLimit := gasLimitETHTransfer
	txTo := claim.Address
	txValue := claim.AmountWei
	var txData []byte
	if tokenType == domain.TokenTypeERC20 {
		gasLimit = gasLimitERC20Transfer
		txTo = claim.TokenAddress
		txValue = big.NewInt(0)
		txData = erc20TransferData(claim.Address, claim.AmountWei)
	}

	// Balance guard: faucet must hold enough native coin for gas and, for native
	// transfers, the claim value itself. ERC20 token-balance enforcement is left
	// to the node/contract in this ERC20-ready foundation step.
	balance, err := s.client.BalanceAt(ctx, s.signer.Address(), nil)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("balance check: %w", err)
	}
	if balance == nil || balance.Sign() < 0 {
		return domain.Transaction{}, fmt.Errorf("node returned invalid faucet balance")
	}
	gasCost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))
	required := new(big.Int).Set(gasCost)
	if tokenType == domain.TokenTypeNative {
		required.Add(required, claim.AmountWei)
	}
	if balance.Cmp(required) < 0 {
		return domain.Transaction{}, fmt.Errorf(
			"insufficient faucet balance: have %s wei, need %s wei",
			balance.String(), required.String(),
		)
	}

	nonce, err := s.nonceMgr.Next(ctx)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("get nonce: %w", err)
	}

	rawTx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &txTo,
		Value:    txValue,
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     txData,
	})

	signed, err := s.signer.Sign(rawTx, s.chainID)
	if err != nil {
		// Next already advanced the local nonce. Re-seed from the node after
		// a signing failure so the next claim cannot skip a nonce.
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: %w", err)
	}
	if signed == nil {
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: signer returned nil transaction")
	}

	// A signer is an external trust boundary. Never broadcast a transaction
	// whose economic intent or nonce was changed by the signing implementation.
	// Comparing the unsigned payload also supports hardware/remote signers.
	if signed.Nonce() != rawTx.Nonce() || signed.Gas() != rawTx.Gas() ||
		signed.GasPrice().Cmp(rawTx.GasPrice()) != 0 ||
		signed.Value().Cmp(rawTx.Value()) != 0 ||
		(signed.To() == nil) != (rawTx.To() == nil) ||
		(signed.To() != nil && *signed.To() != *rawTx.To()) ||
		!bytes.Equal(signed.Data(), rawTx.Data()) ||
		signed.Type() != rawTx.Type() {
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: signer changed transaction payload")
	}
	// All production payouts require replay-protected signatures bound to the
	// configured chain. An unprotected legacy signature could be replayed on
	// another EVM chain and must never reach the journal or RPC.
	if !signed.Protected() {
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: unprotected signature is forbidden")
	}
	if signed.ChainId().Cmp(big.NewInt(s.chainID)) != 0 {
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: signer returned wrong chain ID")
	}
	// Even a payload-equivalent protected signature is unsafe when the
	// recovered sender differs from the configured faucet account.
	from, recoverErr := types.Sender(types.LatestSignerForChainID(big.NewInt(s.chainID)), signed)
	if recoverErr != nil || from != s.signer.Address() {
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("sign tx: signature does not match faucet address")
	}

	if err := ctx.Err(); err != nil {
		// Cancellation before the broadcast is unambiguously safe to retry.
		s.nonceMgr.Reset()
		return domain.Transaction{}, fmt.Errorf("broadcast cancelled before submission: %w", err)
	}

	if s.journal != nil {
		encoded, encodeErr := signed.MarshalBinary()
		if encodeErr != nil {
			s.nonceMgr.Reset()
			return domain.Transaction{}, fmt.Errorf("encode signed transaction: %w", encodeErr)
		}
		if err := s.journal.PrepareSignedTransaction(ctx, claim.ID, signed.Hash(), encoded, nonce, s.signer.Address(), s.chainID); err != nil {
			// No RPC submission occurred. Do not send when durable recording fails.
			s.nonceMgr.Reset()
			return domain.Transaction{}, fmt.Errorf("persist signed transaction before broadcast: %w", err)
		}
	}
	if err := s.client.SendTransaction(ctx, signed); err != nil {
		// The RPC may have accepted the transaction. Do not re-seed the
		// nonce or submit any more payouts until operator reconciliation.
		s.uncertainHash = signed.Hash()
		return domain.Transaction{}, &BroadcastUncertainError{Hash: signed.Hash(), Cause: err}
	}

	now := time.Now().UTC()
	return domain.Transaction{
		Hash:          signed.Hash(),
		From:          s.signer.Address(),
		To:            claim.Address,
		TokenID:       claim.TokenID,
		TokenSymbol:   claim.TokenSymbol,
		TokenType:     tokenType,
		TokenAddress:  claim.TokenAddress,
		TokenDecimals: claim.TokenDecimals,
		ValueWei:      claim.AmountWei,
		Status:        domain.ClaimStatusSent,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func erc20TransferData(to common.Address, amount *big.Int) []byte {
	if amount == nil {
		amount = big.NewInt(0)
	}
	selector, _ := hex.DecodeString("a9059cbb")
	data := make([]byte, 4+32+32)
	copy(data[:4], selector)
	copy(data[4+12:4+32], to.Bytes())
	amountBytes := amount.Bytes()
	if len(amountBytes) > 32 {
		amountBytes = amountBytes[len(amountBytes)-32:]
	}
	copy(data[len(data)-len(amountBytes):], amountBytes)
	return data
}

// DryRunSender implements domain.Sender without touching the blockchain.
// It is used when DryRun=true or in tests.
type DryRunSender struct {
	from common.Address
}

// NewDryRunSender creates a no-op sender.  from is included in the returned
// Transaction for observability but no RPC calls are made.
func NewDryRunSender(from common.Address) *DryRunSender {
	return &DryRunSender{from: from}
}

// Send returns a fake Transaction with a zero hash.  No blockchain call is made.
func (s *DryRunSender) Send(_ context.Context, claim domain.Claim) (domain.Transaction, error) {
	now := time.Now().UTC()
	return domain.Transaction{
		Hash:          common.Hash{}, // zero hash — no real tx
		From:          s.from,
		To:            claim.Address,
		TokenID:       claim.TokenID,
		TokenSymbol:   claim.TokenSymbol,
		TokenType:     claim.TokenType,
		TokenAddress:  claim.TokenAddress,
		TokenDecimals: claim.TokenDecimals,
		ValueWei:      claim.AmountWei,
		Status:        domain.ClaimStatusSent,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}
