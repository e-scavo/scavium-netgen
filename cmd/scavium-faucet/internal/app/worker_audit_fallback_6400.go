package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// workerAuditReadClient6400 selects a read-only dependency for the periodic
// canonical audit. The worker's recovery preflight, sender and nonce manager
// continue using the original selected RPC. There is NO broadcast failover.
func workerAuditReadClient6400(ctx context.Context, cfg config.Config, selectedURL string, primary chain.ChainClient) (chain.ChainClient, error) {
	if !cfg.WorkerAuditReadFailoverEnabled {
		return primary, nil
	}
	if ctx == nil || primary == nil {
		return nil, errors.New("worker audit fallback requires context and primary RPC")
	}
	urls := chain.CandidateRPCURLs(cfg.RPCURL, cfg.RPCSecondaryURLs)
	standbys := make([]string, 0, len(urls))
	for _, u := range urls {
		if u != selectedURL {
			standbys = append(standbys, u)
		}
	}
	if len(standbys) == 0 {
		return nil, errors.New("worker audit fallback requires a distinct standby RPC")
	}
	anchorCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	observer, err := chain.NewWatcherReadFallback6388(anchorCtx, primary, standbys, cfg.ChainID, 12)
	if err != nil {
		return nil, fmt.Errorf("configure worker canonical audit read fallback: %w", err)
	}
	return observer, nil
}
