package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
)

// FailoverDrillReport records an explicitly pinned, read-only failover exercise.
// This does not change the live sender or retry a broadcast transaction.
type FailoverDrillReport struct {
	Selected           string `json:"selected"`
	StandbyVerified    bool   `json:"standby_verified"`
	PrimaryUnavailable bool   `json:"primary_unavailable"`
	ChainID            uint64 `json:"chain_id"`
	AnchorHeight       uint64 `json:"anchor_height"`
	AnchorHash         string `json:"anchor_hash"`
	GenesisHash        string `json:"genesis_hash"`
	Result             string `json:"result"`
}

// runPinnedFailoverDrill permits fallback ONLY for transport unavailability, not
// for a chain mismatch, malformed RPC response, or inconsistent canonical data.
// Trusted genesis/anchor pins are mandatory because an unreachable primary
// cannot be used to establish a safe independent chain identity.
func runPinnedFailoverDrill(ctx context.Context, client *http.Client, primary, secondary string, chainID, anchorHeight, confirmations uint64, genesisPin, anchorPin string) (FailoverDrillReport, error) {
	out := FailoverDrillReport{ChainID: chainID, AnchorHeight: anchorHeight}
	if ctx == nil || client == nil || !validEndpoint(primary) || (secondary != "" && !validEndpoint(secondary)) || chainID == 0 || anchorHeight == 0 || confirmations == 0 || anchorHeight > math.MaxUint64-confirmations || !hexHash.MatchString(genesisPin) || !hexHash.MatchString(anchorPin) {
		return out, errors.New("failover drill requires RPC endpoints, chain ID, confirmation depth, and trusted 32-byte genesis/anchor pins")
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	genesisPin = strings.ToLower(genesisPin)
	anchorPin = strings.ToLower(anchorPin)
	probe := func(label, url string) error {
		ep := endpoint{label: label, uri: url}
		observedID, err := rpcUint(ctx, client, ep, "eth_chainId")
		if err != nil {
			return err
		}
		if observedID != chainID {
			return fmt.Errorf("%w: %s chain ID", ErrChainMismatch, label)
		}
		height, err := rpcUint(ctx, client, ep, "eth_blockNumber")
		if err != nil {
			return err
		}
		if height < anchorHeight+confirmations {
			return fmt.Errorf("%w: %s anchor insufficiently deep", ErrInsufficientHead, label)
		}
		genesis, err := rpcBlock(ctx, client, ep, 0)
		if err != nil {
			return err
		}
		if genesis != genesisPin {
			return fmt.Errorf("%w: %s trusted genesis pin", ErrCanonicalMismatch, label)
		}
		for i := 0; i < 2; i++ {
			hash, err := rpcBlock(ctx, client, ep, anchorHeight)
			if err != nil {
				return err
			}
			if hash != anchorPin {
				return fmt.Errorf("%w: %s trusted anchor pin", ErrCanonicalMismatch, label)
			}
		}
		return ctx.Err()
	}
	err := probe("primary", primary)
	if err == nil {
		// A failover drill must also test standby readiness while the primary is healthy.
		if secondary != "" {
			if standbyErr := probe("secondary", secondary); standbyErr != nil {
				return out, fmt.Errorf("standby not ready: %w", standbyErr)
			}
			out.StandbyVerified = true
		}
		out.Selected = "primary"
	} else {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out, ctxErr
		}
		// ErrRPCInvalid / chain mismatch / canonical mismatch MUST NOT fall back.
		if !errors.Is(err, ErrRPCUnavailable) {
			return out, err
		}
		if secondary == "" {
			return out, err
		}
		out.PrimaryUnavailable = true
		if secondErr := probe("secondary", secondary); secondErr != nil {
			return out, fmt.Errorf("secondary after primary outage: %w", secondErr)
		}
		out.Selected = "secondary"
		out.StandbyVerified = true
	}
	out.GenesisHash = genesisPin
	out.AnchorHash = anchorPin
	out.Result = "PASS: pinned read-only RPC failover drill (not sender failover or finality proof)"
	return out, nil
}
