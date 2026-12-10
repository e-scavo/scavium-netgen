// Command scavium-faucet-recover runs an explicitly authorized, bounded
// SQLite reconciliation pass. It never signs, rebroadcasts, or retries payouts.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

type recoveryOptions5268 struct {
	db, rpc, owner, genesisHash string
	expectedChain               int64
	confirmations               uint64
	limit                       int
	ttl, timeout                time.Duration
	execute                     bool
}

func parseRecoveryOptions5268(args []string) (recoveryOptions5268, error) {
	var o recoveryOptions5268
	// Iter5328: repeated operator flags permit a later value to silently
	// supersede a reviewed command-line authorization or safety bound.
	if err := rejectDuplicateRecoveryFlags5328(args); err != nil {
		return o, err
	}
	flags := flag.NewFlagSet("scavium-faucet-recover", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&o.db, "db", "", "existing SQLite database path (required)")
	flags.StringVar(&o.rpc, "rpc", "", "Ethereum JSON-RPC endpoint (required)")
	flags.StringVar(&o.owner, "owner", "", "unique operator identity (required)")
	flags.StringVar(&o.genesisHash, "genesis-hash", "", "expected canonical genesis block hash, 0x + 64 hex digits (required)")
	flags.Int64Var(&o.expectedChain, "chain-id", 0, "expected EVM chain ID (required)")
	flags.Uint64Var(&o.confirmations, "confirmations", 0, "minimum canonical confirmations (required)")
	flags.IntVar(&o.limit, "max-claims", 0, "maximum unresolved claims, 1..1000 (required)")
	flags.DurationVar(&o.ttl, "lease-ttl", 30*time.Second, "renewable SQLite fencing lease lifetime")
	flags.DurationVar(&o.timeout, "timeout", 2*time.Minute, "hard operator execution timeout")
	flags.BoolVar(&o.execute, "execute", false, "explicitly authorize durable confirmations")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() != 0 {
		return o, errors.New("unexpected positional arguments")
	}
	if !o.execute {
		return o, errors.New("refusing recovery without --execute")
	}
	if o.db == "" || !validRecoveryRPC5291(o.rpc) || !validRecoveryOwner5290(o.owner) || !regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`).MatchString(o.genesisHash) || o.expectedChain <= 0 || o.confirmations == 0 || o.confirmations > uint64(^uint64(0)>>1) || o.limit < 1 || o.limit > 1000 || o.ttl < 300*time.Millisecond || o.ttl > 24*time.Hour || o.timeout <= 0 || o.timeout > time.Hour {
		return o, errors.New("invalid recovery options: require db, rpc, owner, positive chain-id, genesis-hash, confirmations, max-claims, and bounded durations")
	}
	return o, nil
}

// Iter5290: fencing owners are durable identities, not arbitrary log text.
// A canonical ASCII identifier avoids invisible Unicode, whitespace aliases,
// and control characters that make incident response or lease ownership ambiguous.
func validRecoveryOwner5290(owner string) bool {
	if len(owner) == 0 || len(owner) > 128 {
		return false
	}
	for i := 0; i < len(owner); i++ {
		c := owner[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		if i > 0 && (c == '.' || c == '_' || c == ':' || c == '-') {
			continue
		}
		return false
	}
	return true
}

// Iter5291: the recovery command must not unexpectedly dial a local IPC
// endpoint or a malformed URL. Remote JSON-RPC is explicit and transport-bound.
// Preserve URL query strings, as some RPC providers require access tokens there.
func validRecoveryRPC5291(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	// Iter5318: refuse unusable/ambiguous explicit ports before any RPC
	// operation; a syntactically valid URL may still carry port 0 or a
	// value outside the TCP port range.
	// Iter5324: url.URL.Port() returns an empty value for both an absent
	// port and an explicit empty port (https://host:). Reject the latter:
	// reverse proxies and RPC clients disagree on how to interpret it.
	if strings.HasSuffix(u.Host, ":") || strings.HasSuffix(u.Host, "]:") {
		return false
	}
	if port := u.Port(); port != "" {
		// Iter5325: only a canonical decimal TCP port is accepted. A '+' sign
		// or leading zero is interpreted inconsistently by URL consumers.
		if port[0] == '0' {
			return false
		}
		for i := 0; i < len(port); i++ {
			if port[i] < '0' || port[i] > '9' {
				return false
			}
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	switch u.Scheme {
	case "http", "https", "ws", "wss":
		return u.Path == "" || strings.HasPrefix(u.Path, "/")
	default:
		return false
	}
}

func runRecovery5268(ctx context.Context, args []string, out io.Writer) error {
	options, err := parseRecoveryOptions5268(args)
	if err != nil {
		return err
	}
	if ctx == nil {
		return errors.New("recovery requires context")
	}
	// Iter5293: never persist an outcome when its reporting target is nil.
	if out == nil {
		return errors.New("recovery requires an output writer")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Fail closed rather than silently creating a new empty database when an
	// operator mistypes the path. Explicitly prohibit SQLite URI query strings.
	if filepath.Clean(options.db) != options.db || options.db == "." || options.db == "/" {
		return errors.New("recovery requires a normalized database path")
	}
	if !filepath.IsAbs(options.db) {
		return errors.New("recovery requires an absolute SQLite path")
	}
	for _, r := range options.db {
		if r == '?' || r == '#' {
			return errors.New("recovery database path cannot contain SQLite URI delimiters")
		}
	}
	info, err := os.Lstat(options.db)
	if err != nil {
		return fmt.Errorf("recovery database path: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("recovery database cannot be a symbolic link")
	}
	if !info.Mode().IsRegular() {
		return errors.New("recovery database must be an existing regular file")
	}
	// Iter5329: prohibit multiple names for one database inode. SQLite WAL
	// sidecars are path-dependent and alternate hardlinks are unsafe.
	if err := rejectRecoveryHardlink5329(info); err != nil {
		return err
	}
	runCtx, cancel := context.WithTimeout(ctx, options.timeout)
	defer cancel()
	if err := verifyRecoveryDatabase5279(runCtx, options.db); err != nil {
		return err
	}
	initialDB, err := os.Lstat(options.db)
	if err != nil {
		return fmt.Errorf("recovery database identity: %w", err)
	}
	selected, err := chain.NewValidatedClient(runCtx, options.rpc, nil, options.expectedChain)
	if err != nil {
		return fmt.Errorf("validate recovery chain: %w", err)
	}
	defer selected.Client.Close()
	// A chain ID alone cannot distinguish two forks or private networks using
	// the same numeric ID. Refuse all SQLite writes until genesis matches.
	canonical, ok := selected.Client.(chain.CanonicalHeaderClient)
	if !ok {
		return errors.New("recovery RPC lacks canonical header capability")
	}
	genesis, headerErr := canonical.HeaderByNumber(runCtx, big.NewInt(0))
	if headerErr != nil {
		return fmt.Errorf("recovery genesis RPC: %w", headerErr)
	}
	matched, publishedErr := chain.MatchCanonicalHeader6488_18(runCtx, canonical, genesis, big.NewInt(0), common.HexToHash(options.genesisHash))
	if publishedErr != nil {
		return fmt.Errorf("recovery published genesis RPC: %w", publishedErr)
	}
	if !matched {
		return errors.New("recovery genesis hash mismatch")
	}
	if err := runCtx.Err(); err != nil {
		return err
	}
	// Iter5282: RPC validation can take time. Refuse an operator database
	// swapped or redirected during remote chain validation.
	currentDB, err := os.Lstat(options.db)
	if err != nil {
		return fmt.Errorf("recovery database identity after RPC: %w", err)
	}
	if !currentDB.Mode().IsRegular() || !os.SameFile(initialDB, currentDB) {
		return errors.New("recovery database changed during RPC validation")
	}
	if err := verifyRecoveryDatabase5279(runCtx, options.db); err != nil {
		return err
	}
	// Iter5319: the second schema probe has its own file open. Check the
	// selected identity again immediately before opening the writable store.
	if err := sameRecoveryDatabase5319(options.db, initialDB); err != nil {
		return err
	}
	store, err := sqlite.Open(options.db)
	if err != nil {
		return fmt.Errorf("open recovery SQLite: %w", err)
	}
	defer store.Close()
	// Iter5320: detect a pathname replacement during the writable open,
	// before taking a fence or resolving claims. This is best-effort defense;
	// a fully race-free solution requires an fd-bound SQLite connection.
	if err := sameRecoveryDatabase5319(options.db, initialDB); err != nil {
		return err
	}
	summary, err := store.ReconcileConfirmedSignedTransactionsRenewing348(runCtx, selected.Client, options.confirmations, options.owner, options.ttl, options.limit)
	if err != nil {
		return fmt.Errorf("fenced recovery (inspected=%d resolved=%d unresolved=%d): %w", summary.Inspected, summary.Resolved, summary.Unresolved, err)
	}
	_, err = fmt.Fprintf(out, "fenced recovery complete: inspected=%d resolved=%d unresolved=%d\n", summary.Inspected, summary.Resolved, summary.Unresolved)
	if err != nil {
		// Iter5294: the fenced reconciliation already committed. A failed
		// console/pipe write must not be reported as a failed recovery step.
		return fmt.Errorf("recovery completed; summary output failed: %w", err)
	}
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := runRecovery5268(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "recovery refused:", err)
		os.Exit(1)
	}
}
