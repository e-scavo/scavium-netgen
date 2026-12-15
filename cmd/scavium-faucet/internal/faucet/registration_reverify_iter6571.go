package faucet

import (
	"context"
	"errors"
	"math/big"
	"reflect"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Only the registration paths use this larger, bounded budget. The existing
// 5s publication-metadata path retains its own budget. No authority check is removed.
const registrationAuthorityBudget6571 = 18 * time.Second

type registrationReverifyStore6571 interface {
	GetTokenRegistration(context.Context, string) (domain.FaucetTokenRegistration, error)
	ReverifyPendingRegistration6571(context.Context, domain.FaucetTokenRegistration, domain.WalletChallenge, chain.AuthorityEvidence, chain.AuthorityReader, int64, uint64, common.Hash) (domain.FaucetTokenRegistration, error)
}

// Timings contain only method classes and counts. Keep the published canonical
// identity capability of the real client; never substitute a local header hash.
type registrationTimedReader6571 struct {
	chain.AuthorityReader
	trace *RegistrationTrace6570
}

func observeRegistrationRPC6571[T any](r *registrationTimedReader6571, method string, call func() (T, error)) (T, error) {
	started := time.Now()
	r.trace.RPCCalls6571++
	r.trace.RPCLastMethod6571 = method
	v, err := call()
	r.trace.RPCTime6571 += time.Since(started)
	if r.trace.RPCMethods6571 == nil {
		r.trace.RPCMethods6571 = make(map[string]int64)
	}
	r.trace.RPCMethods6571[method] += time.Since(started).Milliseconds()
	return v, err
}
func (r *registrationTimedReader6571) ChainID(ctx context.Context) (*big.Int, error) {
	return observeRegistrationRPC6571(r, "chain_id", func() (*big.Int, error) { return r.AuthorityReader.ChainID(ctx) })
}
func (r *registrationTimedReader6571) BlockNumber(ctx context.Context) (uint64, error) {
	return observeRegistrationRPC6571(r, "head", func() (uint64, error) { return r.AuthorityReader.BlockNumber(ctx) })
}
func (r *registrationTimedReader6571) HeaderByNumber(ctx context.Context, n *big.Int) (*types.Header, error) {
	return observeRegistrationRPC6571(r, "header", func() (*types.Header, error) { return r.AuthorityReader.HeaderByNumber(ctx, n) })
}
func (r *registrationTimedReader6571) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	return observeRegistrationRPC6571(r, "published_block", func() (chain.CanonicalRPCBlock6488_18, error) {
		p, ok := r.AuthorityReader.(chain.CanonicalRPCBlockReader6488_18)
		if !ok {
			return chain.CanonicalRPCBlock6488_18{}, canonicalrpc.ErrUnavailable
		}
		return p.CanonicalRPCBlockByNumber6488_18(ctx, n)
	})
}
func (r *registrationTimedReader6571) CodeAt(ctx context.Context, a common.Address, n *big.Int) ([]byte, error) {
	return observeRegistrationRPC6571(r, "code", func() ([]byte, error) { return r.AuthorityReader.CodeAt(ctx, a, n) })
}
func (r *registrationTimedReader6571) StorageAt(ctx context.Context, a common.Address, slot common.Hash, n *big.Int) ([]byte, error) {
	return observeRegistrationRPC6571(r, "storage", func() ([]byte, error) { return r.AuthorityReader.StorageAt(ctx, a, slot, n) })
}
func (r *registrationTimedReader6571) CallContract(ctx context.Context, m ethereum.CallMsg, n *big.Int) ([]byte, error) {
	return observeRegistrationRPC6571(r, "contract_call", func() ([]byte, error) { return r.AuthorityReader.CallContract(ctx, m, n) })
}

func (s *PersistentReadService) registrationAuthorityReader6571(trace *RegistrationTrace6570) chain.AuthorityReader {
	s.modeMu.RLock()
	reader := s.authorityReader
	s.modeMu.RUnlock()
	if reader == nil {
		return nil
	}
	v := reflect.ValueOf(reader)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		if v.IsNil() {
			return nil
		}
	}
	return &registrationTimedReader6571{AuthorityReader: reader, trace: trace}
}

// ReverifyRegistration6571 is a separate, owner-authorized operation on an
// existing pending submission. It cannot create a new registration or enable
// distribution. No evidence or economic fields are supplied by the requester.
func (s *PersistentReadService) ReverifyRegistration6571(ctx context.Context, id string, owner common.Address, challengeID, signature string) (_ domain.FaucetTokenRegistration, retErr error) {
	stage := "service.reverify.preflight"
	defer func() { retErr = domain.RegistrationStage6570(stage, retErr) }()
	if s == nil || ctx == nil || id == "" || strings.TrimSpace(id) != id || owner == (common.Address{}) || challengeID == "" || strings.TrimSpace(challengeID) != challengeID || strings.TrimSpace(signature) == "" {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceInvalid6569
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	trace := registrationTrace6570(ctx)
	trace.Authority = "disabled"
	if !s.cfg.TokenAutoApprove {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	repo, ok := s.claims.(registrationReverifyStore6571)
	proofStore, proofOK := s.claims.(walletChallengeStore)
	if !ok || !proofOK {
		return domain.FaucetTokenRegistration{}, errors.New("atomic reverify adapter unavailable")
	}
	stage = "service.challenge.read"
	proof, err := proofStore.GetWalletChallenge(ctx, challengeID, owner, s.now().UTC())
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.signature"
	if err = verifyWalletSignature(owner, proof.Message, signature); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "service.reverify.read"
	reg, err := repo.GetTokenRegistration(ctx, id)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if reg.OwnerAddress != owner {
		return domain.FaucetTokenRegistration{}, domain.ErrNotFound
	}
	if reg.Status != domain.TokenRegistrationPending || reg.Type != domain.TokenTypeERC20 || reg.Address == (common.Address{}) || reg.WalletChallengeID == "" || reg.WalletChallengeID == challengeID {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	for _, token := range s.cfg.NormalizedTokens() {
		if strings.EqualFold(token.ID, reg.TokenID) || token.Type == domain.TokenTypeERC20 && token.Address == reg.Address {
			return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
		}
	}
	stage = "service.authority.verify"
	reader := s.registrationAuthorityReader6571(trace)
	trace.Authority = "reader_unavailable"
	if reader == nil {
		return domain.FaucetTokenRegistration{}, errors.New("authority unavailable")
	}
	verifyCtx, cancel := context.WithTimeout(ctx, registrationAuthorityBudget6571)
	evidence, err := chain.VerifyERC20Authority(verifyCtx, reader, s.cfg.ChainID, reg.Address, owner, s.cfg.MinConfirmations, s.cfg.TokenAuthorityRole)
	verifyDeadline := verifyCtx.Err()
	cancel()
	trace.Authority = "verification_failed"
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(verifyDeadline, context.DeadlineExceeded) {
		trace.Authority = "verification_timeout"
	}
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if verifyDeadline != nil {
		return domain.FaucetTokenRegistration{}, verifyDeadline
	}
	if evidence.Name != reg.Name || evidence.Symbol != reg.Symbol || int(evidence.Decimals) != reg.Decimals {
		trace.Authority = "metadata_mismatch"
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	trace.Authority = "verified"
	stage = "service.reverify.write"
	if err = ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	result, err := repo.ReverifyPendingRegistration6571(ctx, reg, proof, evidence, reader, s.cfg.ChainID, s.cfg.MinConfirmations, s.cfg.TokenAuthorityRole)
	trace.Persisted = err == nil
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err = ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return result, nil
}
