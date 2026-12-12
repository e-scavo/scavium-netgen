// accounting-reconcile repairs only derived metadata/gas accounting for an
// already-confirmed ERC20 claim. It cannot create or retransmit a payment.
package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type readOnlyAccountingConnection6568 interface {
	sqlite.AccountingRPC6568
	Close()
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := runAccounting6568(ctx, os.Args[1:], os.Stdout, func(ctx context.Context, endpoint string) (readOnlyAccountingConnection6568, error) {
		return chain.NewClient(ctx, endpoint)
	}); err != nil {
		// RPC errors may contain credential-bearing provider paths. Detailed
		// evidence belongs in a successful report, never a raw transport error.
		fmt.Fprintln(os.Stderr, "accounting reconciliation failed; no success is certified:", err)
		os.Exit(1)
	}
}

func accountingEndpoint6568(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return nil, errors.New("RPC endpoints require HTTP(S) without credentials or fragment")
	}
	return u, nil
}

func runAccounting6568(ctx context.Context, args []string, out io.Writer, dial func(context.Context, string) (readOnlyAccountingConnection6568, error)) error {
	if ctx == nil || out == nil || dial == nil {
		return errors.New("context, output and read-only RPC dialer required")
	}
	flags := flag.NewFlagSet("accounting-reconcile", flag.ContinueOnError)
	flags.SetOutput(out)
	database := flags.String("database", "", "existing SQLite database; plan is strictly read-only")
	claim := flags.String("claim-id", "", "exact already-confirmed claim ID")
	hash := flags.String("tx-hash", "", "exact existing signed transaction hash")
	chainID := flags.Int64("chain-id", 0, "expected chain ID")
	primary := flags.String("rpc-primary", "", "first read-only HTTP(S) RPC endpoint")
	secondary := flags.String("rpc-secondary", "", "independent second read-only HTTP(S) RPC endpoint")
	depth := flags.Uint64("min-confirmations", 12, "required canonical depth; set at least configured Faucet depth")
	apply := flags.String("apply-plan-sha256", "", "apply only this exact previously-reviewed plan SHA256; omitted means plan")
	operator := flags.String("operator", "", "local operator identity, required for apply")
	timeout := flags.Duration("timeout", 45*time.Second, "maximum whole-operation duration")
	reportFile := flags.String("report-file", "", "optional NEW mode-0600 JSON file, never overwrites existing evidence")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *database == "" || *claim == "" || *chainID <= 0 || *depth == 0 || *depth > 1<<63-1 || *timeout <= 0 || *timeout > 10*time.Minute {
		return errors.New("database, exact claim/transaction, positive chain/depth and bounded timeout required")
	}
	if len(*hash) != 66 || !strings.HasPrefix(*hash, "0x") {
		return errors.New("tx-hash must contain 32 exact hexadecimal bytes")
	}
	if _, err := hex.DecodeString((*hash)[2:]); err != nil || common.HexToHash(*hash) == (common.Hash{}) {
		return errors.New("invalid tx-hash")
	}
	first, err := accountingEndpoint6568(*primary)
	if err != nil {
		return err
	}
	second, err := accountingEndpoint6568(*secondary)
	if err != nil {
		return err
	}
	if strings.EqualFold(first.Hostname(), second.Hostname()) {
		return errors.New("two distinct RPC hosts are required; URLs alone do not prove independence")
	}
	if *apply != "" {
		if len(*apply) != 64 || *operator == "" {
			return errors.New("apply requires an exact SHA256 digest and operator identity")
		}
		if _, err := hex.DecodeString(*apply); err != nil {
			return errors.New("invalid apply-plan-sha256")
		}
	} else if *operator != "" {
		return errors.New("operator is used only with apply-plan-sha256")
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	var report *os.File
	if *reportFile != "" {
		report, err = os.OpenFile(*reportFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return errors.New("report-file must be a new writable path")
		}
		defer report.Close()
	}
	store, err := sqlite.OpenAccountingRepair6568(ctx, *database, *apply != "")
	if err != nil {
		return fmt.Errorf("open existing accounting database: %w", err)
	}
	defer store.Close()
	r1, err := dial(ctx, *primary)
	if err != nil || r1 == nil {
		return errors.New("primary read-only RPC connection unavailable")
	}
	defer r1.Close()
	r2, err := dial(ctx, *secondary)
	if err != nil || r2 == nil {
		return errors.New("secondary read-only RPC connection unavailable")
	}
	defer r2.Close()
	options := sqlite.AccountingRepairOptions6568{ClaimID: *claim, TransactionHash: common.HexToHash(*hash), ChainID: *chainID, MinimumConfirmations: *depth}
	var plan sqlite.AccountingRepairPlan6568
	if *apply == "" {
		plan, err = store.PlanHistoricalClaimAccounting6568(ctx, options, r1, r2)
	} else {
		plan, err = store.ApplyHistoricalClaimAccounting6568(ctx, options, r1, r2, *apply, *operator)
	}
	if err != nil {
		return errors.New("accounting evidence, plan, schema or atomic commit did not validate; retain the reviewed digest and inspect service evidence")
	}
	b, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if report != nil {
		if _, err = report.Write(b); err != nil {
			return fmt.Errorf("operation finished; report write failed, query/replay same digest: %w", err)
		}
		if err = report.Sync(); err != nil {
			return fmt.Errorf("operation finished; report sync failed, query/replay same digest: %w", err)
		}
	}
	if _, err = out.Write(b); err != nil {
		return fmt.Errorf("operation finished; output failed, query/replay same digest: %w", err)
	}
	return nil
}
