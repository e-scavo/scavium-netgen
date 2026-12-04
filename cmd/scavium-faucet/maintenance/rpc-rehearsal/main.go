// rpc-rehearsal performs a read-only JSON-RPC network/canonical-head preflight.
// It never sends transactions or loads wallet keys.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	ErrChainMismatch     = errors.New("RPC chain identity mismatch")
	ErrCanonicalMismatch = errors.New("RPC canonical block mismatch")
	ErrInsufficientHead  = errors.New("RPC head below requested confirmation depth")
	ErrRPCInvalid        = errors.New("RPC malformed response")
	ErrRPCUnavailable    = errors.New("RPC endpoint unavailable")
	ErrReceiptFailed     = errors.New("RPC transaction receipt reports failed execution")
)

const maxRPCBody = 256 << 10

var hexHash = regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`)

type Report struct {
	ExpectedChainID uint64         `json:"expected_chain_id"`
	PrimaryHead     uint64         `json:"primary_head"`
	SecondaryHead   *uint64        `json:"secondary_head,omitempty"`
	Confirmations   uint64         `json:"confirmations"`
	ComparedHeight  uint64         `json:"compared_height"`
	GenesisHash     string         `json:"genesis_hash"`
	StableHash      string         `json:"stable_block_hash"`
	CrossChecked    bool           `json:"cross_checked"`
	Result          string         `json:"result"`
	Receipt         *ReceiptReport `json:"receipt,omitempty"`
}
type endpoint struct {
	label   string
	uri     string
	head    uint64
	genesis string
}
type rpcWire struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

func validEndpoint(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.Fragment == "" && u.Opaque == ""
}
func rpcCall(ctx context.Context, client *http.Client, ep endpoint, method string, params ...any) (json.RawMessage, error) {
	request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return nil, ErrRPCInvalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.uri, bytes.NewReader(request))
	if err != nil {
		return nil, ErrRPCInvalid
	}
	req.Header.Set("Content-Type", "application/json")
	// Never forward a read-only probe to an unreviewed host through an HTTP
	// redirect. A canonical RPC URL must be configured explicitly.
	direct := *client
	direct.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := direct.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %s %s", ErrRPCUnavailable, ep.label, method)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s %s", ErrRPCUnavailable, ep.label, method)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRPCBody+1))
	if err != nil || len(data) > maxRPCBody {
		return nil, fmt.Errorf("%w: oversized/invalid response from %s", ErrRPCInvalid, ep.label)
	}
	var wire rpcWire
	decoder := json.NewDecoder(bytes.NewReader(data))
	if decoder.Decode(&wire) != nil || decoder.Decode(new(any)) != io.EOF || wire.JSONRPC != "2.0" || wire.ID != 1 || len(wire.Error) > 0 && string(wire.Error) != "null" || len(wire.Result) == 0 || string(wire.Result) == "null" {
		return nil, fmt.Errorf("%w: %s %s", ErrRPCInvalid, ep.label, method)
	}
	return wire.Result, nil
}
func parseHexUint(raw string) (uint64, error) {
	if !strings.HasPrefix(raw, "0x") || len(raw) < 3 {
		return 0, ErrRPCInvalid
	}
	n, err := strconv.ParseUint(raw[2:], 16, 64)
	if err != nil {
		return 0, ErrRPCInvalid
	}
	return n, nil
}
func rpcUint(ctx context.Context, client *http.Client, ep endpoint, method string) (uint64, error) {
	data, err := rpcCall(ctx, client, ep, method)
	if err != nil {
		return 0, err
	}
	var raw string
	if json.Unmarshal(data, &raw) != nil {
		return 0, ErrRPCInvalid
	}
	return parseHexUint(raw)
}
func rpcBlock(ctx context.Context, client *http.Client, ep endpoint, height uint64) (string, error) {
	data, err := rpcCall(ctx, client, ep, "eth_getBlockByNumber", fmt.Sprintf("0x%x", height), false)
	if err != nil {
		return "", err
	}
	var block struct {
		Hash   string `json:"hash"`
		Number string `json:"number"`
	}
	if json.Unmarshal(data, &block) != nil || !hexHash.MatchString(block.Hash) {
		return "", ErrRPCInvalid
	}
	number, err := parseHexUint(block.Number)
	if err != nil || number != height {
		return "", ErrRPCInvalid
	}
	return strings.ToLower(block.Hash), nil
}
func runRehearsal(ctx context.Context, client *http.Client, primary, secondary string, expectedChainID, confirmations uint64) (Report, error) {
	report := Report{ExpectedChainID: expectedChainID, Confirmations: confirmations}
	if ctx == nil || expectedChainID == 0 || confirmations == 0 || !validEndpoint(primary) || secondary != "" && !validEndpoint(secondary) || client == nil {
		return report, errors.New("primary HTTP(S) URL, positive chain ID, confirmation depth and client required")
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	endpoints := []endpoint{{label: "primary", uri: primary}}
	if secondary != "" {
		endpoints = append(endpoints, endpoint{label: "secondary", uri: secondary})
	}
	for i := range endpoints {
		ep := &endpoints[i]
		chain, err := rpcUint(ctx, client, *ep, "eth_chainId")
		if err != nil {
			return report, err
		}
		if chain != expectedChainID {
			return report, fmt.Errorf("%w: %s", ErrChainMismatch, ep.label)
		}
		head, err := rpcUint(ctx, client, *ep, "eth_blockNumber")
		if err != nil {
			return report, err
		}
		ep.head = head
		if head < confirmations {
			return report, fmt.Errorf("%w: %s", ErrInsufficientHead, ep.label)
		}
		genesis, err := rpcBlock(ctx, client, *ep, 0)
		if err != nil {
			return report, err
		}
		ep.genesis = genesis
	}
	report.PrimaryHead = endpoints[0].head
	height := endpoints[0].head
	if len(endpoints) > 1 {
		other := endpoints[1].head
		report.SecondaryHead = &other
		if other < height {
			height = other
		}
		if endpoints[0].genesis != endpoints[1].genesis {
			return report, fmt.Errorf("%w: genesis", ErrCanonicalMismatch)
		}
	}
	report.GenesisHash = endpoints[0].genesis
	report.ComparedHeight = height - confirmations
	for i, ep := range endpoints {
		first, err := rpcBlock(ctx, client, ep, report.ComparedHeight)
		if err != nil {
			return report, err
		}
		second, err := rpcBlock(ctx, client, ep, report.ComparedHeight)
		if err != nil {
			return report, err
		}
		if first != second {
			return report, fmt.Errorf("%w: %s changed during sampling", ErrCanonicalMismatch, ep.label)
		}
		if i > 0 && first != report.StableHash {
			return report, fmt.Errorf("%w: endpoints disagree", ErrCanonicalMismatch)
		}
		if i == 0 {
			report.StableHash = first
		}
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	report.CrossChecked = len(endpoints) > 1
	report.Result = "PASS: read-only sampled RPC identity and block consistency"
	return report, nil
}
func main() {
	primary := flag.String("primary", "", "primary HTTP(S) EVM JSON-RPC endpoint")
	secondary := flag.String("secondary", "", "optional independent HTTP(S) JSON-RPC endpoint")
	chainID := flag.Uint64("chain-id", 0, "expected EVM chain ID (required)")
	confirmations := flag.Uint64("confirmations", 12, "blocks behind common head to compare")
	txHash := flag.String("tx-hash", "", "optional mined test transaction hash; read-only receipt verification")
	timeout := flag.Duration("timeout", 15*time.Second, "total read-only probe timeout")
	samples := flag.Int("samples", 1, "number of temporal RPC observations (1..100, default one snapshot)")
	interval := flag.Duration("interval", 2*time.Second, "delay between observations when --samples > 1")
	failoverDrill := flag.Bool("failover-drill", false, "explicit read-only primary-outage rehearsal using trusted chain pins")
	pinnedGenesis := flag.String("expected-genesis", "", "trusted genesis hash required for failover drill")
	pinnedAnchorHeight := flag.Uint64("anchor-height", 0, "trusted canonical block number for failover drill")
	pinnedAnchorHash := flag.String("anchor-hash", "", "trusted canonical block hash required for failover drill")
	flag.Parse()
	if flag.NArg() != 0 || *timeout <= 0 || *samples < 1 || *samples > 100 || (*samples > 1 && *interval < 100*time.Millisecond) || (*failoverDrill && (*samples != 1 || *txHash != "" || *secondary == "")) {
		fmt.Fprintln(os.Stderr, "invalid arguments")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	client := &http.Client{Timeout: *timeout}
	var result any
	var err error
	if *failoverDrill {
		result, err = runPinnedFailoverDrill(ctx, client, *primary, *secondary, *chainID, *pinnedAnchorHeight, *confirmations, *pinnedGenesis, *pinnedAnchorHash)
	} else if *samples == 1 {
		result, err = runReceiptRehearsal(ctx, client, *primary, *secondary, *chainID, *confirmations, *txHash)
	} else {
		result, err = runTimeline(ctx, client, *primary, *secondary, *chainID, *confirmations, *txHash, *samples, *interval)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "RPC rehearsal failed:", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		os.Exit(1)
	}
}
