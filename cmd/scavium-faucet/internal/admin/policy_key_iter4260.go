package admin

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
)

// RuntimePolicyWithAuditKey is available only when the persistent store
// supports atomic policy, audit and idempotency receipts.
func (s *SQLiteReadAdminService) RuntimePolicyWithAuditKey(ctx context.Context, clear bool, req SetRuntimePolicyRequest, actor, key string) (RuntimePolicyResponse, error) {
	if strings.TrimSpace(actor) == "" {
		return RuntimePolicyResponse{}, ErrInvalidCampaign
	}

	adapter, ok := s.reads.(interface {
		AdminRuntimePolicyWithAuditKey(context.Context, bool, domain.RuntimePolicy, string, string, func(domain.RuntimePolicy) string) error
	})
	if !ok {
		return RuntimePolicyResponse{}, ErrAtomicAuditRequired
	}
	var policy domain.RuntimePolicy
	var err error
	if !clear {
		policy, err = runtimePolicyFromRequest(req)
		if err != nil {
			return RuntimePolicyResponse{}, err
		}
	}
	after := runtimePolicyResponse(policy, runtimePolicySource(policy))
	summarize := func(before domain.RuntimePolicy) string {
		if clear {
			return runtimePolicySummary(runtimePolicyResponse(before, runtimePolicySource(before)))
		}
		return runtimePolicyChangeSummary(runtimePolicyResponse(before, runtimePolicySource(before)), after)
	}
	if err = adapter.AdminRuntimePolicyWithAuditKey(ctx, clear, policy, actor, key, summarize); err != nil {
		return RuntimePolicyResponse{}, err
	}
	return after, nil
}
