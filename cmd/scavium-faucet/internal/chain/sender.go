package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strings"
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
	var journalBlocked *JournalBlockedError
	return errors.As(err, &blocked) || errors.As(err, &journalBlocked)
}

// JournalBlockedError means a durable journal write returned an ambiguous
// result. A commit may have succeeded despite the returned error, so the
// sender must remain stopped until operator reconciliation and restart.
type JournalBlockedError struct{ Cause error }

func (e *JournalBlockedError) Error() string {
	return fmt.Sprintf("sender blocked after uncertain signed journal persistence: %v", e.Cause)
}
func (e *JournalBlockedError) Unwrap() error { return e.Cause }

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

// SignedBroadcastAuthorizer is an optional durable pre-RPC authorization gate.
// It rechecks that the exact prepared attempt still owns the journal and that
// no reconciliation writer has acquired the fence. This narrows, but does not
// eliminate, the race between the check and the external RPC call: a durable
// in-flight lease protocol is still required for complete exclusion.
type SignedBroadcastAuthorizer interface {
	AuthorizeSignedBroadcast(context.Context, string, common.Hash) error
}

// SignedBroadcastInFlightGuard atomically marks the RPC window in durable
// storage and excludes reconciliation until the network call has returned.
// A crash leaves the marker in place; no automatic timeout may clear it.
type SignedBroadcastInFlightGuard interface {
	BeginSignedBroadcast(context.Context, string, common.Hash) error
	EndSignedBroadcast(context.Context, string, common.Hash) error
}

// FundingSendGuard6562 preserves owner gas deposits from legacy SCV claims,
// and blocks direct sender bypasses of campaign allocations.
type FundingSendGuard6562 interface {
	AuthorizePayoutFunding6562(context.Context, domain.Claim, *big.Int, *big.Int, *big.Int) error
	FundingContractOutstanding6562(context.Context, common.Address) (*big.Int, error)
}

// EthSender implements domain.Sender by submitting real transactions to an EVM node.
type EthSender struct {
	client           ChainClient
	signer           Signer
	chainID          int64
	nonceMgr         *NonceManager
	gasPolicy        GasPolicy
	journal          SignedTransactionJournal
	fundingGuard6562 FundingSendGuard6562
	// requireJournal enforces durable pre-broadcast evidence for live payouts.
	requireJournal bool
	// sendMu serializes nonce reservation, signing and broadcasting for this sender.
	sendMu sync.Mutex
	// uncertainHash blocks all further payouts after an ambiguous RPC broadcast.
	// It is intentionally never cleared automatically.
	uncertainHash common.Hash
	// journalFailure latches a potentially committed signed attempt. A failed
	// journal RPC/SQL call is not proof that the transaction was not stored.
	journalFailure error
	// configurationFrozen prevents swapping the journal or changing live safety
	// after any send attempt has entered the serialized sender boundary.
	configurationFrozen bool
}

// NewEthSender creates a sender that signs and broadcasts transactions.
// A NonceManager is created internally and seeded on first use.
func NewEthSender(client ChainClient, signer Signer, chainID int64, policy GasPolicy) *EthSender {
	// Iter499: construction must not dereference an absent signer. Send
	// rejects incomplete dependencies before accessing the RPC or nonce state.
	var nonceMgr *NonceManager
	if !nilSenderDependency499(client) && !nilSenderDependency499(signer) {
		nonceMgr = NewNonceManager(client, signer.Address())
	}
	// Iter541: detach configuration from caller-owned mutable integers at
	// construction. Subsequent changes to the caller's policy cannot silently
	// change a live sender's gas floor between payouts.
	if policy.MinGasPrice != nil {
		policy.MinGasPrice = new(big.Int).Set(policy.MinGasPrice)
	}
	return &EthSender{
		client:    client,
		signer:    signer,
		chainID:   chainID,
		nonceMgr:  nonceMgr,
		gasPolicy: policy,
	}
}

// nilSenderDependency499 rejects typed-nil interfaces as well as nil values.
func nilSenderDependency499(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// SetJournal enables fail-closed durable pre-broadcast recording.
// Journal identity is immutable after the first send attempt: replacing it
// could hide a previously prepared signed transaction.
func (s *EthSender) SetJournal(j SignedTransactionJournal) {
	if s == nil {
		return
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if s.configurationFrozen {
		return
	}
	s.journal = j
}

// SetFundingGuard6562 freezes alongside journal identity before the first send.
func (s *EthSender) SetFundingGuard6562(guard FundingSendGuard6562) {
	if s == nil {
		return
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if s.configurationFrozen {
		return
	}
	s.fundingGuard6562 = guard
}

// RequireDurableLiveSafety enables mandatory signed journaling and pending nonce
// RPC for production. Configure before the sender is started.
func (s *EthSender) RequireDurableLiveSafety() {
	if s == nil {
		return
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if s.configurationFrozen {
		return
	}
	s.requireJournal = true
	if s.nonceMgr != nil {
		s.nonceMgr.RequirePendingNonce()
	}
}

// Send builds, signs and broadcasts a legacy ETH value-transfer transaction for claim.
// It applies the configured gas floor, checks the faucet balance before sending,
// and resets the nonce manager on any send error.
func (s *EthSender) Send(ctx context.Context, claim domain.Claim) (domain.Transaction, error) {
	// Iter499: reject invalid dependencies and context without panicking or
	// reserving a nonce. In particular, nil typed interfaces are not usable.
	if s == nil || nilSenderDependency499(s.client) || nilSenderDependency499(s.signer) || s.nonceMgr == nil {
		return domain.Transaction{}, errors.New("sender requires client, signer and nonce manager")
	}
	if ctx == nil {
		return domain.Transaction{}, errors.New("sender requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, err
	}
	// Iter520: take the sender lock before reading the signer identity. The
	// entire send operation must use one captured account, including its
	// balance, recovered signature, journal record and returned transaction.
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	// Iter2452: a context may expire while waiting for the sender mutex.
	// Recheck after acquiring it, before touching signer, RPC, nonce or journal.
	// The pre-lock check alone cannot protect this concurrent wait window.
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, err
	}
	// Freeze security configuration before any RPC, nonce or signing work.
	s.configurationFrozen = true
	// Iter532: a blocked sender must fail before consulting even a mutable or
	// remote signer. The journal/broadcast ambiguity latch takes precedence.
	if s.uncertainHash != (common.Hash{}) {
		return domain.Transaction{}, &SenderBlockedError{Hash: s.uncertainHash}
	}
	if s.journalFailure != nil {
		return domain.Transaction{}, &JournalBlockedError{Cause: s.journalFailure}
	}
	// Iter511: the nonce manager is bound to one account at construction.
	// Reject a signer whose identity changed rather than consuming a nonce
	// from another account and leaving an ambiguous signed attempt.
	account := s.signer.Address()
	// Iter2487: Address may be served by a remote signer that returns after
	// cancelling the request. Never perform chain RPC or reserve a nonce
	// after that identity lookup has invalidated the caller context.
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, fmt.Errorf("signer identity returned after cancellation: %w", err)
	}
	if account == (common.Address{}) {
		return domain.Transaction{}, errors.New("sender requires nonzero faucet address")
	}
	if s.nonceMgr.address != account {
		return domain.Transaction{}, errors.New("nonce manager faucet address differs from signer")
	}
	if s.requireJournal && nilSenderDependency499(s.journal) {
		return domain.Transaction{}, errors.New("live sender requires durable signed transaction journal")
	}
	// Never sign a malformed payment, even if a claim reached the queue through
	// an older persistence path. A negative value can produce invalid RLP and
	// an ERC20 value wider than uint256 would otherwise be silently truncated.
	if claim.ID == "" || strings.TrimSpace(claim.ID) != claim.ID {
		return domain.Transaction{}, fmt.Errorf("claim ID must be nonempty and canonical")
	}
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
	if s.gasPolicy.MinGasPrice != nil && (s.gasPolicy.MinGasPrice.Sign() < 0 || s.gasPolicy.MinGasPrice.BitLen() > 256) {
		return domain.Transaction{}, fmt.Errorf("minimum gas price must be nonnegative uint256")
	}
	// Iter538: snapshot policy configuration before any RPC callback. A client
	// may hold a reference to the policy's *big.Int and mutate it during
	// preflight; this payment must use the configuration observed at entry.
	var minGasPrice *big.Int
	if s.gasPolicy.MinGasPrice != nil {
		minGasPrice = new(big.Int).Set(s.gasPolicy.MinGasPrice)
	}
	// Iter535: snapshot the mutable big.Int supplied by callers. RPC hooks,
	// signers and concurrent callers must not change the economic intent while
	// a payment is being prepared or mutate the returned transaction later.
	amountWei := new(big.Int).Set(claim.AmountWei)
	// Iter2665: direct sender callers must obey the same economic identity
	// contract as the worker. Otherwise a native transfer could silently
	// discard ERC20 metadata while journaling and broadcasting value.
	if (claim.TokenType == "" || claim.TokenType == domain.TokenTypeNative) &&
		(claim.TokenAddress != (common.Address{}) || !validNativeSenderMetadata2989(claim.TokenID, claim.TokenDecimals)) {
		return domain.Transaction{}, fmt.Errorf("native claim carries unsupported token metadata")
	}
	if claim.TokenType == domain.TokenTypeERC20 {
		if claim.TokenAddress == (common.Address{}) {
			return domain.Transaction{}, fmt.Errorf("ERC20 token address is required")
		}
		// Iter500: the sender is also a trust boundary when called directly,
		// without the worker's queue validation.
		if claim.TokenDecimals < 0 || claim.TokenDecimals > 255 {
			return domain.Transaction{}, fmt.Errorf("ERC20 decimals must fit uint8")
		}
	}
	// The endpoint may change networks after startup validation (e.g. RPC
	// failover behind a proxy). Check it again before reserving a nonce.
	if err := ValidateChainID(ctx, s.client, s.chainID); err != nil {
		return domain.Transaction{}, fmt.Errorf("preflight chain ID: %w", err)
	}
	gasPrice, err := s.client.SuggestGasPrice(ctx)
	// Iter2490: cancellation takes precedence over a misleading RPC error.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.Transaction{}, fmt.Errorf("suggest gas price cancelled: %w", ctxErr)
	}
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("suggest gas price: %w", err)
	}
	// Iter2483: RPC implementations can return a value after cancelling the
	// caller. Do not continue to balance/nonce/signing on that dead request.
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, fmt.Errorf("gas price returned after cancellation: %w", err)
	}
	if gasPrice == nil || gasPrice.Sign() <= 0 || gasPrice.BitLen() > 256 {
		return domain.Transaction{}, fmt.Errorf("node returned invalid gas price")
	}
	// Apply minimum gas price floor when configured.
	if minGasPrice != nil && gasPrice.Cmp(minGasPrice) < 0 {
		gasPrice = new(big.Int).Set(minGasPrice)
	}
	// Iter536: the RPC may return a shared *big.Int. Never retain an alias.
	gasPrice = new(big.Int).Set(gasPrice)

	tokenType := claim.TokenType
	if tokenType == "" {
		tokenType = domain.TokenTypeNative
	}

	gasLimit := gasLimitETHTransfer
	txTo := claim.Address
	txValue := amountWei
	var txData []byte
	if tokenType == domain.TokenTypeERC20 {
		gasLimit = gasLimitERC20Transfer
		txTo = claim.TokenAddress
		txValue = big.NewInt(0)
		txData = erc20TransferData(claim.Address, amountWei)
	}

	// Balance guard: faucet must hold enough native coin for gas and, for native
	// transfers, the claim value itself. ERC20 token-balance enforcement is left
	// to the node/contract in this ERC20-ready foundation step.
	balance, err := s.client.BalanceAt(ctx, account, nil)
	// Iter2491: a non-cooperative balance provider can cancel and return a
	// transport error; preserve the cancellation signal to the worker.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.Transaction{}, fmt.Errorf("balance check cancelled: %w", ctxErr)
	}
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("balance check: %w", err)
	}
	// Iter2484: a successful balance RPC response is not evidence that the
	// context remains live. Stop before reserving a nonce or signing.
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, fmt.Errorf("balance returned after cancellation: %w", err)
	}
	if balance == nil || balance.Sign() < 0 || balance.BitLen() > 256 {
		return domain.Transaction{}, fmt.Errorf("node returned invalid uint256 faucet balance")
	}
	gasCost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))
	required := new(big.Int).Set(gasCost)
	if tokenType == domain.TokenTypeNative {
		required.Add(required, amountWei)
	}
	// Iter506: EVM balances and transaction values are uint256. Reject
	// impossible total costs before consuming a nonce or signing.
	if gasCost.BitLen() > 256 || required.BitLen() > 256 {
		return domain.Transaction{}, fmt.Errorf("transaction total cost exceeds uint256")
	}
	if balance.Cmp(required) < 0 {
		return domain.Transaction{}, fmt.Errorf(
			"insufficient faucet balance: have %s wei, need %s wei",
			balance.String(), required.String(),
		)
	}

	// 6562: shared-account solvency is checked before reserving a nonce or
	// signing. A native payout must not spend any owner campaign's gas escrow.
	if s.fundingGuard6562 != nil {
		var chainTokenBalance *big.Int
		if tokenType == domain.TokenTypeERC20 {
			outstanding, guardErr := s.fundingGuard6562.FundingContractOutstanding6562(ctx, claim.TokenAddress)
			if guardErr != nil {
				return domain.Transaction{}, fmt.Errorf("funding contract guard: %w", guardErr)
			}
			if outstanding.Sign() > 0 {
				caller, ok := s.client.(ContractCaller)
				if !ok {
					return domain.Transaction{}, fmt.Errorf("funded token requires ERC20 balance reader")
				}
				chainTokenBalance, guardErr = ERC20BalanceOf(ctx, caller, claim.TokenAddress, account)
				if guardErr != nil {
					return domain.Transaction{}, fmt.Errorf("funded token balance unavailable: %w", guardErr)
				}
			}
		}
		if err := s.fundingGuard6562.AuthorizePayoutFunding6562(ctx, claim, gasCost, balance, chainTokenBalance); err != nil {
			return domain.Transaction{}, fmt.Errorf("owner campaign funding guard: %w", err)
		}
	}

	nonce, err := s.nonceMgr.Next(ctx)
	// Iter2492: preserve cancellation even when nonce RPC returns a different
	// failure after the context expires. No reservation exists on error.
	if err != nil && ctx.Err() != nil {
		return domain.Transaction{}, fmt.Errorf("get nonce cancelled: %w", ctx.Err())
	}
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("get nonce: %w", err)
	}
	// Iter2485: the context can expire between the nonce manager's final
	// check and returning to the sender. This reservation has not been
	// signed, journaled or broadcast and can therefore be released safely.
	if err := ctx.Err(); err != nil {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("nonce reserved after cancellation: %w", err)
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
	// Iter2493: remote signers may cancel the caller and still return an
	// unrelated signing error (or nil). The nonce has not been journaled or
	// submitted, so release it and preserve the cancellation cause for the
	// worker. Do not interpret a late signature as a live authorization.
	if ctxErr := ctx.Err(); ctxErr != nil {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx cancelled: %w", ctxErr)
	}
	if err != nil {
		// Next already advanced the local nonce. Re-seed from the node after
		// a signing failure so the next claim cannot skip a nonce.
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx: %w", err)
	}
	if signed == nil {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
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
		signed.Type() != rawTx.Type() ||
		!sameSignedEnvelope2578(signed, rawTx) {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx: signer changed transaction payload")
	}
	// All production payouts require replay-protected signatures bound to the
	// configured chain. An unprotected legacy signature could be replayed on
	// another EVM chain and must never reach the journal or RPC.
	if !signed.Protected() {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx: unprotected signature is forbidden")
	}
	if signed.ChainId().Cmp(big.NewInt(s.chainID)) != 0 {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx: signer returned wrong chain ID")
	}
	// Even a payload-equivalent protected signature is unsafe when the
	// recovered sender differs from the configured faucet account.
	from, recoverErr := types.Sender(types.LatestSignerForChainID(big.NewInt(s.chainID)), signed)
	if recoverErr != nil || from != account {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("sign tx: signature does not match faucet address")
	}

	// Iter2478: a remote signer may return a valid signature after the caller
	// cancelled. Do not issue another network preflight on that dead request.
	// Nothing has been journaled or submitted, so release the nonce reservation.
	if err := ctx.Err(); err != nil {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("signing completed after cancellation: %w", err)
	}

	// Iter544: the RPC endpoint can fail over while gas, balance and signing
	// are in progress. Revalidate immediately before persisting signed evidence;
	// a transaction signed for another network must not enter the live journal.
	// No journal write or broadcast has happened yet, so this reservation can
	// be released safely on a definite pre-submission validation failure.
	if err := ValidateChainID(ctx, s.client, s.chainID); err != nil {
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("pre-journal chain ID recheck: %w", err)
	}

	if err := ctx.Err(); err != nil {
		// Cancellation before the broadcast is unambiguously safe to retry.
		s.nonceMgr.ReleaseUnbroadcast(nonce)
		return domain.Transaction{}, fmt.Errorf("broadcast cancelled before submission: %w", err)
	}

	if !nilSenderDependency499(s.journal) {
		encoded, encodeErr := signed.MarshalBinary()
		if encodeErr != nil {
			s.nonceMgr.ReleaseUnbroadcast(nonce)
			return domain.Transaction{}, fmt.Errorf("encode signed transaction: %w", encodeErr)
		}
		if err := s.journal.PrepareSignedTransaction(ctx, claim.ID, signed.Hash(), encoded, nonce, account, s.chainID); err != nil {
			// The journal may have committed before returning an error (e.g.
			// cancellation after SQLite COMMIT). Never reuse this nonce or
			// send another payout from this sender without reconciliation.
			s.journalFailure = err
			return domain.Transaction{}, &JournalBlockedError{Cause: err}
		}
	}
	// Iter547: the RPC endpoint can switch networks during journal I/O.
	// A prepared signed attempt must not be broadcast to a different network.
	// Once durable preparation succeeds, any failed network recheck is ambiguous
	// for recovery purposes: keep the nonce and stop this sender until the
	// signed attempt is reconciled. Never release or silently retry it.
	if !nilSenderDependency499(s.journal) {
		if err := ValidateChainID(ctx, s.client, s.chainID); err != nil {
			s.journalFailure = fmt.Errorf("post-journal chain ID recheck: %w", err)
			return domain.Transaction{}, &JournalBlockedError{Cause: s.journalFailure}
		}
	}
	// Iter533: the journal may cancel the request *after* a successful durable
	// commit. Do not call the broadcast RPC with an already-cancelled context.
	// Preserve the prepared attempt and fail-stop until startup reconciliation;
	// releasing the nonce would discard evidence needed after a restart.
	if err := ctx.Err(); err != nil {
		s.journalFailure = fmt.Errorf("context cancelled after signed journal preparation: %w", err)
		return domain.Transaction{}, &JournalBlockedError{Cause: s.journalFailure}
	}
	// Iter2685: verify the prepared attempt and reconciliation fence once more
	// immediately before RPC. A failed/ambiguous authorization must stop this
	// sender; the signed nonce remains journaled for canonical recovery.
	if gate, ok := s.journal.(SignedBroadcastAuthorizer); ok {
		if err := gate.AuthorizeSignedBroadcast(ctx, claim.ID, signed.Hash()); err != nil {
			s.journalFailure = fmt.Errorf("pre-broadcast durable authorization: %w", err)
			return domain.Transaction{}, &JournalBlockedError{Cause: s.journalFailure}
		}
	}
	// Iter2481: an RPC may return nil even after the caller was cancelled.
	// Treat a successful submission with lost caller acknowledgement as
	// uncertain: signed evidence is durable, but the worker must reconcile
	// instead of assuming that the cancelled call completed normally.
	// Iter2695: a second atomic check plus a durable in-flight marker
	// closes the authorization-to-RPC gap against reconciliation ownership.
	// Use a separate cleanup context: the caller may be cancelled after RPC.
	guard, guarded := s.journal.(SignedBroadcastInFlightGuard)
	if guarded {
		if err := guard.BeginSignedBroadcast(ctx, claim.ID, signed.Hash()); err != nil {
			s.journalFailure = fmt.Errorf("begin durable RPC window: %w", err)
			return domain.Transaction{}, &JournalBlockedError{Cause: s.journalFailure}
		}
	}
	// Keep the barrier until RPC returns. Any release failure is ambiguous:
	// fail-stop instead of silently allowing further payouts.
	rpcErr := s.client.SendTransaction(ctx, signed)
	if guarded {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		endErr := guard.EndSignedBroadcast(cleanupCtx, claim.ID, signed.Hash())
		cancel()
		if endErr != nil {
			s.uncertainHash = signed.Hash()
			return domain.Transaction{}, &BroadcastUncertainError{Hash: signed.Hash(), Cause: fmt.Errorf("durable RPC window release: %w (RPC result: %v)", endErr, rpcErr)}
		}
	}
	if err := rpcErr; err != nil {
		// The RPC may have accepted the transaction. Do not re-seed the
		// nonce or submit any more payouts until operator reconciliation.
		s.uncertainHash = signed.Hash()
		return domain.Transaction{}, &BroadcastUncertainError{Hash: signed.Hash(), Cause: err}
	}

	// Iter2481: the RPC may accept the transaction and then cancel the
	// caller before returning nil. Never report ordinary success when the
	// caller cannot safely ACK. Preserve nonce and durable journal evidence.
	if err := ctx.Err(); err != nil {
		s.uncertainHash = signed.Hash()
		return domain.Transaction{}, &BroadcastUncertainError{Hash: signed.Hash(), Cause: err}
	}

	now := time.Now().UTC()
	return domain.Transaction{
		Hash:          signed.Hash(),
		From:          account,
		To:            claim.Address,
		TokenID:       claim.TokenID,
		TokenSymbol:   claim.TokenSymbol,
		TokenType:     tokenType,
		TokenAddress:  claim.TokenAddress,
		TokenDecimals: claim.TokenDecimals,
		ValueWei:      new(big.Int).Set(amountWei),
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
func (s *DryRunSender) Send(ctx context.Context, claim domain.Claim) (domain.Transaction, error) {
	// Iter539: dry-run must respect cancellation and not return a mutable
	// alias to caller-owned payment amounts, just like the live sender.
	if s == nil {
		return domain.Transaction{}, errors.New("dry-run sender is nil")
	}
	if ctx == nil {
		return domain.Transaction{}, errors.New("dry-run sender requires context")
	}
	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, err
	}
	// Iter542: simulation must reject malformed payment intent just as the
	// live sender does. Otherwise dry-run can report a successful payout that
	// production would reject before reaching the RPC.
	if claim.ID == "" {
		return domain.Transaction{}, errors.New("dry-run claim ID is required")
	}
	if claim.Address == (common.Address{}) {
		return domain.Transaction{}, errors.New("dry-run claim recipient address is required")
	}
	if claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 || claim.AmountWei.BitLen() > 256 {
		return domain.Transaction{}, errors.New("dry-run claim amount must be positive uint256")
	}
	if claim.TokenType != "" && claim.TokenType != domain.TokenTypeNative && claim.TokenType != domain.TokenTypeERC20 {
		return domain.Transaction{}, errors.New("dry-run unsupported token type")
	}
	if claim.TokenType == domain.TokenTypeERC20 && (claim.TokenAddress == (common.Address{}) || claim.TokenDecimals < 0 || claim.TokenDecimals > 255) {
		return domain.Transaction{}, errors.New("dry-run invalid ERC20 metadata")
	}
	amountWei := new(big.Int).Set(claim.AmountWei)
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
		ValueWei:      amountWei,
		Status:        domain.ClaimStatusSent,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// sameSignedEnvelope2578 compares the typed transaction fields that GasPrice
// alone does not capture. In particular, an EIP-1559 signer could change the
// priority fee without changing GasFeeCap (and thus GasPrice), or change the
// EIP-2930 access list while preserving all fields checked by Send.
// Both alter the signed economic/execution intent. Reject before journal/RPC.
func sameSignedEnvelope2578(signed, requested *types.Transaction) bool {
	if signed == nil || requested == nil || signed.Type() != requested.Type() {
		return false
	}
	if signed.GasTipCap().Cmp(requested.GasTipCap()) != 0 || signed.GasFeeCap().Cmp(requested.GasFeeCap()) != 0 {
		return false
	}
	return reflect.DeepEqual(signed.AccessList(), requested.AccessList())
}

// Keep the sender's direct-call trust boundary aligned with the native
// representations emitted by the SQLite queue and legacy requests.
func validNativeSenderMetadata2989(id string, decimals int) bool {
	return (id == "" && decimals == 0) || (id == "native" && decimals == 18)
}
