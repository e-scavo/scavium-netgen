// SCAVIUM Impl26/6550: offline verification of Besu QBFT committed-seal signers.
// This tool never connects to RPC or modifies production state. It does NOT
// independently prove validator-set provenance or administrative independence.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"golang.org/x/sys/unix"
)

const (
	chainID    = 1987374788
	anchor     = 8980223
	anchorHash = "0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f"
	format     = "SCAVIUM_PX61_QBFT_PROOF_6549_V1"
	maxInput   = 192 * 1024
)

type endpoint struct {
	ChainID    int64           `json:"chain_id"`
	Validators []string        `json:"validators"`
	Header     json.RawMessage `json:"header"`
}
type evidence struct {
	Format           string     `json:"format"`
	ChainID          int64      `json:"chain_id"`
	Block            uint64     `json:"block"`
	RPC              []endpoint `json:"rpc"`
	CanonicalRecheck string     `json:"canonical_recheck"`
}
type result struct {
	Status                  string `json:"status"`
	Scope                   string `json:"scope,omitempty"`
	Block                   uint64 `json:"block,omitempty"`
	ChainID                 int64  `json:"chain_id,omitempty"`
	BlockHash               string `json:"block_hash,omitempty"`
	ValidatorCount          int    `json:"validator_count,omitempty"`
	Quorum                  int    `json:"quorum,omitempty"`
	DistinctVerifiedSigners int    `json:"distinct_verified_signers,omitempty"`
	TwoRPCsAgree            bool   `json:"two_rpcs_agree,omitempty"`
	SignatureAuthentication string `json:"signature_authentication,omitempty"`
	ValidatorProvenance     string `json:"validator_provenance,omitempty"`
	QBFTFinality            string `json:"qbft_finality,omitempty"`
	Reason                  string `json:"reason,omitempty"`
}

type parsedExtra struct {
	Fields   []rlp.RawValue
	Embedded []common.Address
	Seals    [][]byte
	Round    uint64
}

func parseExtra(blob []byte) (parsedExtra, error) {
	var f []rlp.RawValue
	if len(blob) > 32768 || len(blob) == 0 {
		return parsedExtra{}, errors.New("extraData absent or oversized")
	}
	if err := rlp.DecodeBytes(blob, &f); err != nil || len(f) != 5 {
		return parsedExtra{}, errors.New("invalid five-field QBFT extraData")
	}
	var vanity []byte
	if err := rlp.DecodeBytes(f[0], &vanity); err != nil || len(vanity) != 32 {
		return parsedExtra{}, errors.New("invalid QBFT vanity")
	}
	var validators []common.Address
	if err := rlp.DecodeBytes(f[1], &validators); err != nil || len(validators) > 64 {
		return parsedExtra{}, errors.New("invalid embedded validator list")
	}
	var vote []rlp.RawValue
	if err := rlp.DecodeBytes(f[2], &vote); err != nil || (len(vote) != 0 && len(vote) != 2) {
		return parsedExtra{}, errors.New("invalid QBFT vote")
	}
	var round uint64
	if err := rlp.DecodeBytes(f[3], &round); err != nil || round > 0xffffffff {
		return parsedExtra{}, errors.New("invalid QBFT round")
	}
	var seals [][]byte
	if err := rlp.DecodeBytes(f[4], &seals); err != nil || len(seals) > 64 {
		return parsedExtra{}, errors.New("invalid committed seals")
	}
	for _, seal := range seals {
		if len(seal) != 65 {
			return parsedExtra{}, errors.New("invalid committed seal length")
		}
	}
	return parsedExtra{Fields: f, Embedded: validators, Seals: seals, Round: round}, nil
}

// Header hash for commit signing retains the QBFT round but replaces the
// committed-seal list with an empty list. Besu's canonical block hash also
// drops the round. Both calculations are kept separate and checked.
func hashFiltered(h *types.Header, extra parsedExtra, dropRound bool) (common.Hash, error) {
	fields := append([]rlp.RawValue(nil), extra.Fields...)
	fields[4] = rlp.RawValue{0xc0} // empty committed-seals list
	if dropRound {
		fields[3] = rlp.RawValue{0x80}
	} // RLP integer zero
	encoded, err := rlp.EncodeToBytes(fields)
	if err != nil {
		return common.Hash{}, err
	}
	copy := types.CopyHeader(h)
	copy.Extra = encoded
	return copy.Hash(), nil
}

func validatorSet(vals []string) (map[common.Address]bool, error) {
	if len(vals) < 4 || len(vals) > 64 {
		return nil, errors.New("validator set size invalid")
	}
	seen := make(map[common.Address]bool)
	for _, item := range vals {
		if len(item) != 42 || !strings.HasPrefix(item, "0x") || !common.IsHexAddress(item) {
			return nil, errors.New("validator address invalid")
		}
		address := common.HexToAddress(item)
		if seen[address] {
			return nil, errors.New("duplicate validator in RPC list")
		}
		seen[address] = true
	}
	return seen, nil
}

func verifyEndpoint(e endpoint, height uint64, expected common.Hash) (map[common.Address]bool, int, error) {
	if e.ChainID != chainID {
		return nil, 0, errors.New("RPC chain id differs")
	}
	membership, err := validatorSet(e.Validators)
	if err != nil {
		return nil, 0, err
	}
	var rpcHeader struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(e.Header, &rpcHeader); err != nil {
		return nil, 0, errors.New("RPC header JSON invalid")
	}
	// Strict 32-byte hex: do not rely on common.HexToHash's zero-padding.
	if len(rpcHeader.Hash) != 66 || !strings.HasPrefix(rpcHeader.Hash, "0x") {
		return nil, 0, errors.New("RPC block hash malformed")
	}
	for _, r := range rpcHeader.Hash[2:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return nil, 0, errors.New("RPC block hash malformed")
		}
	}
	if !strings.EqualFold(rpcHeader.Hash, expected.Hex()) {
		return nil, 0, errors.New("RPC block hash differs from pinned hash")
	}
	var h types.Header
	if err := json.Unmarshal(e.Header, &h); err != nil {
		return nil, 0, errors.New("unsupported or incomplete Ethereum RPC header")
	}
	if h.Number == nil || h.Number.Sign() < 0 || !h.Number.IsUint64() || h.Number.Uint64() != height {
		return nil, 0, errors.New("RPC block number mismatch")
	}
	extra, err := parseExtra(h.Extra)
	if err != nil {
		return nil, 0, err
	}
	if len(extra.Embedded) == 0 {
		return nil, 0, errors.New("contract-based validator selection needs separately authenticated state proof")
	}
	if len(extra.Embedded) != len(membership) {
		return nil, 0, errors.New("embedded validators differ from RPC set")
	}
	seenEmbedded := make(map[common.Address]bool)
	for _, v := range extra.Embedded {
		if seenEmbedded[v] {
			return nil, 0, errors.New("duplicate embedded QBFT validator")
		}
		seenEmbedded[v] = true
		if !membership[v] {
			return nil, 0, errors.New("embedded validators differ from RPC set")
		}
	}
	signingHash, err := hashFiltered(&h, extra, false)
	if err != nil {
		return nil, 0, err
	}
	canonicalHash, err := hashFiltered(&h, extra, true)
	if err != nil {
		return nil, 0, err
	}
	if canonicalHash != expected {
		return nil, 0, errors.New("reconstructed QBFT block hash differs from RPC/pinned hash")
	}
	signedBy := map[common.Address]bool{}
	for _, rawSeal := range extra.Seals {
		seal := append([]byte(nil), rawSeal...)
		if seal[64] == 27 || seal[64] == 28 {
			seal[64] -= 27
		}
		if seal[64] > 1 {
			return nil, 0, errors.New("invalid committed-seal recovery id")
		}
		r := new(big.Int).SetBytes(seal[:32])
		s := new(big.Int).SetBytes(seal[32:64])
		if !crypto.ValidateSignatureValues(seal[64], r, s, true) {
			return nil, 0, errors.New("invalid ECDSA signature scalar")
		}
		publicKey, err := crypto.SigToPub(signingHash.Bytes(), seal)
		if err != nil {
			return nil, 0, errors.New("committed-seal public-key recovery failed")
		}
		signer := crypto.PubkeyToAddress(*publicKey)
		if !membership[signer] {
			return nil, 0, errors.New("seal not signed by listed validator")
		}
		if signedBy[signer] {
			return nil, 0, errors.New("two seals signed by same validator")
		}
		signedBy[signer] = true
	}
	quorum := (2*len(membership) + 2) / 3
	if len(signedBy) < quorum {
		return nil, 0, errors.New("insufficient authenticated commit-seal quorum")
	}
	return signedBy, quorum, nil
}

func verifyEvidence(input evidence, expected common.Hash) (result, error) {
	if input.Format != format || input.ChainID != chainID || input.Block != anchor || len(input.RPC) != 2 || input.CanonicalRecheck != "PASS" {
		return result{}, errors.New("evidence schema, chain, block or canonical recheck mismatch")
	}
	a, q, err := verifyEndpoint(input.RPC[0], input.Block, expected)
	if err != nil {
		return result{}, fmt.Errorf("RPC A: %w", err)
	}
	b, qb, err := verifyEndpoint(input.RPC[1], input.Block, expected)
	if err != nil {
		return result{}, fmt.Errorf("RPC B: %w", err)
	}
	if q != qb {
		return result{}, errors.New("RPC validator quorum differs")
	}
	va, err := validatorSet(input.RPC[0].Validators)
	if err != nil {
		return result{}, err
	}
	vb, err := validatorSet(input.RPC[1].Validators)
	if err != nil {
		return result{}, err
	}
	if len(va) != len(vb) {
		return result{}, errors.New("RPC validator sets differ")
	}
	for v := range va {
		if !vb[v] {
			return result{}, errors.New("RPC validator sets differ")
		}
	}
	// Blocks can legally hold different sets of valid seals on different peers:
	// validate quorum independently without demanding identical seal bytes.
	verified := len(a)
	if len(b) < verified {
		verified = len(b)
	}
	return result{Status: "PASS", Scope: "offline authenticated QBFT commits on pinned historical block", Block: input.Block,
		ChainID: chainID, BlockHash: expected.Hex(), ValidatorCount: len(va), Quorum: q, DistinctVerifiedSigners: verified,
		TwoRPCsAgree: true, SignatureAuthentication: "ECDSA_SECP256K1_VERIFIED_BOTH_RPC_SNAPSHOTS",
		ValidatorProvenance: "RPC_AND_HEADER_EMBEDDED_SET_MATCH_PINNED_HASH; HISTORICAL_MEMBERSHIP_NOT_FULLY_AUDITED",
		QBFTFinality:        "COMMIT_CERTIFICATE_VERIFIED_CONDITIONAL_ON_HISTORICAL_MEMBERSHIP_AND_PROTOCOL"}, nil
}

// Reads a private, pre-captured JSON file only. No RPC credentials or URLs.
func readPrivate(path string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("absolute evidence path required")
	}
	parent := filepath.Dir(path)
	ds, err := os.Lstat(parent)
	if err != nil || !ds.IsDir() || ds.Mode()&os.ModeSymlink != 0 || ds.Mode().Perm()&0077 != 0 {
		return nil, errors.New("private evidence directory required")
	}
	if s, ok := ds.Sys().(*syscall.Stat_t); ok && int(s.Uid) != os.Geteuid() {
		return nil, errors.New("evidence directory owner mismatch")
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.New("private evidence could not be opened")
	}
	file := os.NewFile(uintptr(fd), "evidence")
	defer file.Close()
	fs, err := file.Stat()
	if err != nil || !fs.Mode().IsRegular() || fs.Mode().Perm()&0077 != 0 || fs.Size() < 1 || fs.Size() > maxInput {
		return nil, errors.New("evidence owner/mode/type/size invalid")
	}
	if s, ok := fs.Sys().(*syscall.Stat_t); ok && int(s.Uid) != os.Geteuid() {
		return nil, errors.New("evidence owner mismatch")
	}
	data := make([]byte, fs.Size())
	if _, err := file.ReadAt(data, 0); err != nil {
		return nil, errors.New("cannot read evidence")
	}
	return data, nil
}

func main() {
	// Commands accepted only for an already collected offline snapshot.
	if len(os.Args) != 3 || os.Args[1] != "--evidence-file" {
		fmt.Fprintln(os.Stderr, "usage: qbftproof --evidence-file /private/snapshot.json")
		os.Exit(2)
	}
	report := result{Status: "FAIL", Reason: "offline proof rejected"}
	data, err := readPrivate(os.Args[2])
	if err == nil {
		var snapshot evidence
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		err = decoder.Decode(&snapshot)
		if err == nil {
			var trailing any
			next := decoder.Decode(&trailing)
			if next != io.EOF {
				err = errors.New("trailing or invalid JSON")
			}
		}
		if err == nil {
			report, err = verifyEvidence(snapshot, common.HexToHash(anchorHash))
		}
	}
	if err != nil {
		// Static failures only: never echo paths, URLs, tokens or JSON contents.
		report.Reason = err.Error()
	}
	output, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(output))
	if report.Status != "PASS" {
		os.Exit(1)
	}
}
