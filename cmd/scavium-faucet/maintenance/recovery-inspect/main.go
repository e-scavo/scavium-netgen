// recovery-inspect reports durable pending-broadcast evidence without modifying
// the database, running migrations, contacting an RPC, or sending transactions.
// A report is NEVER approval to remove a fence or rebroadcast a payment.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

var ErrManualReview6410 = errors.New("manual signed-payout recovery review required; no re-broadcast authorized")

type Report6410 struct {
	Status           string                      `json:"status"`
	MarkerPresent    bool                        `json:"marker_present"`
	UnresolvedSigned int                         `json:"unresolved_signed"`
	ClaimID          string                      `json:"claim_id,omitempty"`
	TxHash           string                      `json:"tx_hash,omitempty"`
	JournalVerified  bool                        `json:"journal_verified,omitempty"`
	JournalChainID   int64                       `json:"journal_chain_id,omitempty"`
	Message          string                      `json:"message"`
	RPC              *RecoveryRPCObservation6417 `json:"rpc,omitempty"`
}

func inspect6410(ctx context.Context, filename string, expectedChainID int64) (Report6410, error) {
	result := Report6410{Status: "unverified", Message: "inspection never authorizes payout or marker deletion"}
	if expectedChainID <= 0 {
		return result, errors.New("expected positive chain ID is required")
	}
	store, err := sqlite.OpenBroadcastRecoveryReadOnly6410(ctx, filename)
	if err != nil {
		return result, err
	}
	defer store.Close()
	marker, err := store.HasDurableBroadcastBarrier2770(ctx)
	if err != nil {
		return result, fmt.Errorf("inspect durable broadcast marker: %w", err)
	}
	result.MarkerPresent = marker
	unresolved, err := store.UnresolvedSignedTransactionCount(ctx)
	if err != nil {
		return result, fmt.Errorf("inspect signed journal: %w", err)
	}
	result.UnresolvedSigned = unresolved
	if !marker {
		if unresolved > 0 {
			result.Status = "unresolved_signed"
			return result, ErrManualReview6410
		}
		result.Status = "no_broadcast_marker"
		return result, nil
	}
	ev, err := store.InspectBroadcastRecovery(ctx)
	if err != nil {
		return result, fmt.Errorf("inspect signed broadcast evidence: %w", err)
	}
	result.ClaimID = ev.ClaimID
	result.TxHash = ev.Hash.Hex()
	result.JournalVerified = ev.JournalVerified
	result.JournalChainID = ev.JournalChainID
	if !ev.JournalPending || !ev.ClaimSending || !ev.JournalVerified || ev.JournalChainID != expectedChainID {
		result.Status = "contradictory_pending_barrier"
		return result, ErrManualReview6410
	}
	result.Status = "verified_pending_barrier"
	return result, ErrManualReview6410
}

// readOnlyConnection6417 deliberately exposes no transaction broadcast methods.
type readOnlyConnection6417 interface {
	recoveryRPCReader6417
	Close()
}

func run6410(ctx context.Context, args []string, output io.Writer) error {
	return runWithRPC6417(ctx, args, output, func(ctx context.Context, endpoint string) (readOnlyConnection6417, error) {
		return chain.NewClient(ctx, endpoint)
	})
}

func runWithRPC6417(ctx context.Context, args []string, output io.Writer, dial func(context.Context, string) (readOnlyConnection6417, error)) error {
	if ctx == nil || output == nil {
		return errors.New("context and output required")
	}
	flags := flag.NewFlagSet("recovery-inspect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	database := flags.String("database", "", "path to existing faucet SQLite file (read-only)")
	chainID := flags.Int64("chain-id", 0, "expected EVM chain ID")
	rpcURL := flags.String("rpc-url", "", "optional read-only JSON-RPC endpoint to inspect the pending signed hash")
	secondaryRPC := flags.String("corroborate-rpc-url", "", "optional distinct second read-only RPC for receipt corroboration")
	confirmations := flags.Uint64("min-confirmations", 12, "minimum canonical receipt confirmations for the diagnostic")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *confirmations == 0 || (*rpcURL == "" && (*confirmations != 12 || *secondaryRPC != "")) {
		return errors.New("min-confirmations must be positive and requires --rpc-url")
	}
	if *secondaryRPC != "" && *secondaryRPC == *rpcURL {
		return errors.New("corroboration requires two different RPC endpoints")
	}
	if *rpcURL != "" {
		u, err := url.Parse(*rpcURL)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
			return errors.New("--rpc-url requires a valid HTTP(S) URL without credentials or fragment")
		}
		if *secondaryRPC != "" {
			extra, parseErr := url.Parse(*secondaryRPC)
			if parseErr != nil || extra.Host == "" || (extra.Scheme != "https" && extra.Scheme != "http") || extra.User != nil || extra.Fragment != "" {
				return errors.New("--corroborate-rpc-url requires a valid HTTP(S) URL without credentials or fragment")
			}
		}
		if dial == nil {
			return errors.New("RPC dialer is required")
		}
	}
	report, inspectErr := inspect6410(ctx, *database, *chainID)
	if *rpcURL != "" && report.Status == "verified_pending_barrier" && errors.Is(inspectErr, ErrManualReview6410) {
		// The signed marker remains pending regardless of what the RPC reports.
		rpc, err := dial(ctx, *rpcURL)
		if err != nil {
			report.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
			inspectErr = errors.Join(ErrManualReview6410, fmt.Errorf("RPC unavailable: %w", err))
		} else if rpc == nil {
			report.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
			inspectErr = errors.Join(ErrManualReview6410, errors.New("RPC dial returned nil"))
		} else {
			report, inspectErr = func() (Report6410, error) {
				defer rpc.Close()
				if *secondaryRPC != "" {
					second, dialErr := dial(ctx, *secondaryRPC)
					if dialErr != nil || second == nil {
						report.RPC = &RecoveryRPCObservation6417{Status: "rpc_unverified"}
						return report, errors.Join(ErrManualReview6410, fmt.Errorf("corroborating RPC unavailable: %v", dialErr))
					}
					defer second.Close()
					return corroborateRecoveryRPC6419(ctx, *database, report, rpc, second, *confirmations)
				}
				return observeRecoveryRPC6417(ctx, *database, report, rpc, *confirmations)
			}()
		}
	}
	if encodeErr := json.NewEncoder(output).Encode(report); encodeErr != nil {
		return encodeErr
	}
	return inspectErr
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := run6410(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "recovery-inspect:", err)
		os.Exit(1)
	}
}
