package httpapi

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"net/http"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type ownerCampaignAtomicWriter5801 interface {
	CreateOwnerCampaignWalletAtomic5801(context.Context, common.Address, string, string, admin.CampaignRequest, string) (domain.Campaign, error)
	UpdateOwnerCampaignWalletAtomic5801(context.Context, common.Address, string, string, string, admin.CampaignRequest, string) (domain.Campaign, error)
	DisableOwnerCampaignWalletAtomic5801(context.Context, common.Address, string, string, string, string, string) error
}

// Only the same real SQLite store can couple campaign/audit/receipt writes
// with Wallet challenge consumption. Other adapters keep their old protocol;
// neither a claim about a capability nor a matching filename is sufficient.
func ownerCampaignAtomicWriterFor5801(read faucet.ReadService, ownerSvc admin.OwnerCampaignService) (ownerCampaignAtomicWriter5801, bool) {
	proofSource, ok := read.(interface{ WalletChallengeAtomicStore5801() any })
	if !ok {
		return nil, false
	}
	ownerSource, ok := ownerSvc.(interface{ OwnerCampaignAtomicStore5801() any })
	if !ok {
		return nil, false
	}
	proofStore, ok := proofSource.WalletChallengeAtomicStore5801().(*sqlite.Store)
	if !ok || proofStore == nil {
		return nil, false
	}
	ownerStore, ok := ownerSource.OwnerCampaignAtomicStore5801().(*sqlite.Store)
	if !ok || proofStore != ownerStore {
		return nil, false
	}
	writer, ok := ownerSvc.(ownerCampaignAtomicWriter5801)
	return writer, ok
}

// Distinguish invalid/consumed proof races from storage outages even when the
// proof became invalid after a successful read-only signature check.
func ownerCampaignAtomicProofError5801(w http.ResponseWriter, r *http.Request, err error) bool {
	if errors.Is(err, domain.ErrWalletChallengeInvalid) {
		WriteError(w, r, http.StatusUnauthorized, "invalid_wallet_proof", "invalid wallet proof", nil)
		return true
	}
	return false
}

// Official SQLite owner and Wallet adapters must share the exact same Store
// instance. A miswired deployment must fail closed instead of silently falling
// back to the legacy proof-first write, which could burn authorization on a
// failed or concurrent administrative transaction.
func ownerCampaignStoreCompatible5809(w http.ResponseWriter, r *http.Request, read faucet.ReadService, ownerSvc admin.OwnerCampaignService) bool {
	_, persistent := read.(*faucet.PersistentReadService)
	_, adminSQLite := ownerSvc.(*admin.SQLiteReadAdminService)
	if persistent && adminSQLite {
		if _, ok := ownerCampaignAtomicWriterFor5801(read, ownerSvc); !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "owner_campaigns_unavailable", "owner campaigns unavailable", nil)
			return false
		}
	}
	return true
}
