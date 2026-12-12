package faucet

import (
	"context"
	"errors"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// ClaimCommittedError6568 means admission has durably committed but later queue
// work or readback could not be acknowledged. It never means the payment failed
// or permits a replacement claim. Keep the underlying error for internal
// diagnosis and cancellation classification; HTTP only exposes the safe claim
// identity and recovery instruction, never error/provider text or request keys.
type ClaimCommittedError6568 struct {
	ClaimID string
	Stage   string
	Cause   error
}

func (e *ClaimCommittedError6568) Error() string {
	if e == nil || e.Cause == nil {
		return "committed claim result unavailable"
	}
	return e.Cause.Error()
}
func (e *ClaimCommittedError6568) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

type publicClaimKeyReader6568 interface {
	GetClaimByIdempotencyKeyWithPublicPayment6568(context.Context, string) (domain.Claim, error)
}

// GetClaimResultByKey6568 looks up an existing intention only. Unlike a POST
// replay, an absent key cannot become a fresh claim. Admission, CAPTCHA, proof,
// budget, campaign availability and queue state are deliberately not consulted:
// they must not prevent read-only recovery of an already accepted intention.
func (s *PersistentReadService) GetClaimResultByKey6568(ctx context.Context, request ClaimRequest) (ClaimResponse, bool, error) {
	if ctx == nil {
		return ClaimResponse{}, false, errors.New("claim result context unavailable")
	}
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	if request.Address == (common.Address{}) || request.IdempotencyKey == "" ||
		!validClaimIdempotencyKey5541(request.IdempotencyKey) {
		return ClaimResponse{}, false, errors.New("claim result requires valid recipient and key")
	}
	if s == nil {
		return ClaimResponse{}, false, errors.New("claim result service unavailable")
	}
	reader, ok := s.claims.(publicClaimKeyReader6568)
	if !ok {
		return ClaimResponse{}, false, errors.New("read-only claim result capability unavailable")
	}
	existing, err := reader.GetClaimByIdempotencyKeyWithPublicPayment6568(ctx, request.IdempotencyKey)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ClaimResponse{}, false, ctxErr
	}
	if errors.Is(err, domain.ErrNotFound) {
		return ClaimResponse{}, false, nil
	}
	if err != nil {
		return ClaimResponse{}, false, err
	}
	if !idempotentClaimMatchesRequest(existing, request, effectiveDefaultClaimTokenID5607(s.cfg)) {
		// Do not reveal whether the key exists for another recipient/scope.
		return ClaimResponse{}, false, nil
	}
	response := claimResponse(existing, "")
	if err := ctx.Err(); err != nil {
		return ClaimResponse{}, false, err
	}
	return response, true, nil
}

// recoveredEnqueueResult6568 handles the real race between the HTTP postcommit
// Enqueue and the worker's received-claim recovery. Enqueue remains strict: it
// must never move sending/sent/terminal claims backwards. Only an authoritative
// readback of this exact persisted reservation may turn that race into an
// accepted HTTP result. A merely received row, corruption, missing row or
// canceled caller retains the original error and its durable claim ID.
func (s *PersistentReadService) recoveredEnqueueResult6568(ctx context.Context, created domain.Claim, key string) (ClaimResponse, bool) {
	if ctx.Err() != nil {
		return ClaimResponse{}, false
	}
	reader, ok := s.claims.(publicPaymentClaimReader6488_24)
	if !ok {
		return ClaimResponse{}, false
	}
	current, err := reader.GetClaimWithPublicPayment(ctx, created.ID)
	if err != nil || ctx.Err() != nil || current.ID != created.ID || !idempotentClaimMatchesClaim(current, created) {
		return ClaimResponse{}, false
	}
	switch current.Status {
	case domain.ClaimStatusQueued, domain.ClaimStatusSending, domain.ClaimStatusSent, domain.ClaimStatusConfirmed:
		response := claimResponse(current, key)
		if ctx.Err() != nil {
			return ClaimResponse{}, false
		}
		return response, true
	default:
		return ClaimResponse{}, false
	}
}
