package admin

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// OwnerCampaignMutationAvailable reports whether an adapter has the atomic
// capability needed for a requested owner mutation. It is advisory preflight:
// the actual admin operation must still enforce ownership and all invariants.
// This lets HTTP preserve one-use Wallet proofs on a deterministically
// unsupported mutation without moving authorization outside the writer.
func (s *InMemoryAdminService) OwnerCampaignMutationAvailable(action string, keyed, versioned bool) bool {
	if s == nil || keyed || versioned {
		return false // no durable replay or CAS in the memory fallback
	}
	switch action {
	case "create", "update", "disable":
		return true
	default:
		return false
	}
}

func (s *SQLiteReadAdminService) OwnerCampaignMutationAvailable(action string, keyed, versioned bool) bool {
	if s == nil || s.reads == nil {
		return false
	}
	switch action {
	case "create":
		if versioned {
			return false
		}
		if keyed {
			_, ok := s.reads.(interface {
				CreateOwnerCampaignWithAuditKey(context.Context, common.Address, domain.Campaign, string, string) (domain.Campaign, error)
			})
			return ok
		}
		_, ok := s.reads.(interface {
			CreateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
		})
		return ok
	case "update":
		if keyed {
			if !versioned {
				return false
			}
			_, ok := s.reads.(interface {
				UpdateOwnerCampaignWithAuditCASKey(context.Context, common.Address, domain.Campaign, string, string, string) (domain.Campaign, error)
			})
			return ok
		}
		if versioned {
			_, ok := s.reads.(interface {
				UpdateOwnerCampaignWithAuditCAS(context.Context, common.Address, domain.Campaign, string, string) (domain.Campaign, error)
			})
			return ok
		}
		_, ok := s.reads.(interface {
			UpdateOwnerCampaignWithAudit(context.Context, common.Address, domain.Campaign, string) (domain.Campaign, error)
		})
		return ok
	case "disable":
		if versioned {
			return false
		}
		if keyed {
			_, ok := s.reads.(interface {
				DisableOwnerCampaignWithAuditKey(context.Context, common.Address, string, string, string) error
			})
			return ok
		}
		_, ok := s.reads.(interface {
			DisableOwnerCampaignWithAudit(context.Context, common.Address, string, string) error
		})
		return ok
	default:
		return false
	}
}
