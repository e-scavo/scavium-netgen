package admin

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// OwnerCampaignAtomicStore5801 allows HTTP to match the actual Wallet proof
// store with the administrative writer. Two separate SQLite databases MUST NOT
// be presented as one atomic commit, even if they share the same schema.
func (s *SQLiteReadAdminService) OwnerCampaignAtomicStore5801() any {
	if s == nil {
		return nil
	}
	return s.reads
}

type ownerWalletMutationRunner5801 interface {
	RunOwnerCampaignWalletMutation(context.Context, common.Address, string, string, func(context.Context) error) error
}

func (s *SQLiteReadAdminService) CreateOwnerCampaignWalletAtomic5801(ctx context.Context, owner common.Address, challenge, signature string, req CampaignRequest, actor string) (domain.Campaign, error) {
	if s == nil || s.reads == nil {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	runner, ok := s.reads.(ownerWalletMutationRunner5801)
	if !ok {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	var created domain.Campaign
	err := runner.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, func(txCtx context.Context) error {
		var mutationErr error
		created, mutationErr = s.CreateOwnerCampaign(txCtx, owner, req, actor)
		return mutationErr
	})
	if err != nil {
		return domain.Campaign{}, err
	}
	return created, nil
}

func (s *SQLiteReadAdminService) UpdateOwnerCampaignWalletAtomic5801(ctx context.Context, owner common.Address, challenge, signature, id string, req CampaignRequest, actor string) (domain.Campaign, error) {
	if s == nil || s.reads == nil {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	runner, ok := s.reads.(ownerWalletMutationRunner5801)
	if !ok {
		return domain.Campaign{}, ErrAtomicAuditRequired
	}
	var updated domain.Campaign
	err := runner.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, func(txCtx context.Context) error {
		var mutationErr error
		updated, mutationErr = s.UpdateOwnerCampaign(txCtx, owner, id, req, actor)
		return mutationErr
	})
	if err != nil {
		return domain.Campaign{}, err
	}
	return updated, nil
}

func (s *SQLiteReadAdminService) DisableOwnerCampaignWalletAtomic5801(ctx context.Context, owner common.Address, challenge, signature, id, actor, requestKey string) error {
	if s == nil || s.reads == nil {
		return ErrAtomicAuditRequired
	}
	runner, ok := s.reads.(ownerWalletMutationRunner5801)
	if !ok {
		return ErrAtomicAuditRequired
	}
	return runner.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, func(txCtx context.Context) error {
		if requestKey != "" {
			return s.DisableOwnerCampaignKey(txCtx, owner, id, actor, requestKey)
		}
		return s.DisableOwnerCampaign(txCtx, owner, id, actor)
	})
}
