package main

import (
	"bytes"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

func fixtures(t *testing.T, round uint64) (evidence, common.Hash) {
	t.Helper()
	keys := make([][]byte, 11)
	validators := make([]common.Address, 11)
	addresses := make([]string, 11)
	for i := range keys {
		raw := make([]byte, 32)
		raw[31] = byte(i + 1)
		private, err := crypto.ToECDSA(raw)
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = raw
		validators[i] = crypto.PubkeyToAddress(private.PublicKey)
		addresses[i] = validators[i].Hex()
	}
	header := &types.Header{ParentHash: common.HexToHash("0x1234"), UncleHash: types.EmptyUncleHash,
		Coinbase: common.Address{}, Root: common.HexToHash("0x123"), TxHash: types.EmptyTxsHash,
		ReceiptHash: types.EmptyReceiptsHash, Difficulty: big.NewInt(1),
		Number: big.NewInt(anchor), GasLimit: 30_000_000, GasUsed: 21_000,
		Time: 1765056000, BaseFee: big.NewInt(1)}
	ex := []interface{}{make([]byte, 32), validators, []interface{}{}, round, [][]byte{}}
	raw, err := rlp.EncodeToBytes(ex)
	if err != nil {
		t.Fatal(err)
	}
	header.Extra = raw
	parsed, err := parseExtra(header.Extra)
	if err != nil {
		t.Fatal(err)
	}
	signingHash, err := hashFiltered(header, parsed, false)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := hashFiltered(header, parsed, true)
	if err != nil {
		t.Fatal(err)
	}
	seals := make([][]byte, 0, 8)
	for _, keyBytes := range keys[:8] {
		key, _ := crypto.ToECDSA(keyBytes)
		sig, err := crypto.Sign(signingHash.Bytes(), key)
		if err != nil {
			t.Fatal(err)
		}
		sig[64] += 27 // prove common Besu/Ethereum recovery-ID form is accepted
		seals = append(seals, sig)
	}
	ex[4] = seals
	header.Extra, err = rlp.EncodeToBytes(ex)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["hash"] = canonical.Hex()
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := evidence{Format: format, ChainID: chainID, Block: anchor, CanonicalRecheck: "PASS",
		RPC: []endpoint{{ChainID: chainID, Validators: addresses, Header: b},
			{ChainID: chainID, Validators: addresses, Header: b}}}
	return snapshot, canonical
}

func setSeals(t *testing.T, e *evidence, transform func([][]byte) [][]byte) {
	t.Helper()
	for i := range e.RPC {
		m := map[string]any{}
		if err := json.Unmarshal(e.RPC[i].Header, &m); err != nil {
			t.Fatal(err)
		}
		var raw []byte
		extra, ok := m["extraData"].(string)
		if !ok {
			t.Fatal("missing extra")
		}
		raw = common.FromHex(extra)
		parsed, err := parseExtra(raw)
		if err != nil {
			t.Fatal(err)
		}
		var sigs [][]byte
		if err := rlp.DecodeBytes(parsed.Fields[4], &sigs); err != nil {
			t.Fatal(err)
		}
		fields := append([]rlp.RawValue(nil), parsed.Fields...)
		fields[4], err = rlp.EncodeToBytes(transform(sigs))
		if err != nil {
			t.Fatal(err)
		}
		raw, err = rlp.EncodeToBytes(fields)
		if err != nil {
			t.Fatal(err)
		}
		m["extraData"] = "0x" + common.Bytes2Hex(raw)
		e.RPC[i].Header, err = json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestVerifiedQuorumWithNonZeroRoundAndDualRPC(t *testing.T) {
	e, h := fixtures(t, 3)
	report, err := verifyEvidence(e, h)
	if err != nil {
		t.Fatal(err)
	}
	if report.Quorum != 8 || report.DistinctVerifiedSigners != 8 || !report.TwoRPCsAgree || report.SignatureAuthentication == "" {
		t.Fatal("invalid verified result", report)
	}
}
func TestDuplicateSignerNotCountedTwice(t *testing.T) {
	e, hash := fixtures(t, 0)
	setSeals(t, &e, func(s [][]byte) [][]byte { s[7] = append([]byte{}, s[0]...); return s })
	if _, err := verifyEvidence(e, hash); err == nil || !strings.Contains(err.Error(), "same validator") {
		t.Fatalf("duplicate signer accepted: %v", err)
	}
}
func TestTooFewSignaturesFails(t *testing.T) {
	e, hash := fixtures(t, 0)
	setSeals(t, &e, func(s [][]byte) [][]byte { return s[:7] })
	if _, err := verifyEvidence(e, hash); err == nil || !strings.Contains(err.Error(), "quorum") {
		t.Fatalf("quorum bypass: %v", err)
	}
}
func TestWrongRecoveryIDFails(t *testing.T) {
	e, hash := fixtures(t, 0)
	setSeals(t, &e, func(s [][]byte) [][]byte { s[0][64] = 45; return s })
	if _, err := verifyEvidence(e, hash); err == nil || !strings.Contains(err.Error(), "recovery id") {
		t.Fatalf("signature accepted: %v", err)
	}
}
func TestWrongSignerFails(t *testing.T) {
	e, hash := fixtures(t, 0)
	e.RPC[0].Validators[0] = "0x0000000000000000000000000000000000000001"
	if _, err := verifyEvidence(e, hash); err == nil {
		t.Fatal("untrusted validator set accepted")
	}
}
func TestHeaderTamperedFails(t *testing.T) {
	e, hash := fixtures(t, 0)
	m := map[string]any{}
	if err := json.Unmarshal(e.RPC[0].Header, &m); err != nil {
		t.Fatal(err)
	}
	m["gasUsed"] = "0x55"
	e.RPC[0].Header, _ = json.Marshal(m)
	if _, err := verifyEvidence(e, hash); err == nil {
		t.Fatal("tampered header accepted")
	}
}
func TestRecheckRequired(t *testing.T) {
	e, hash := fixtures(t, 0)
	e.CanonicalRecheck = "FAIL"
	if _, err := verifyEvidence(e, hash); err == nil {
		t.Fatal("recheck bypass")
	}
}
func TestWrongRPCHashFails(t *testing.T) {
	e, hash := fixtures(t, 0)
	m := map[string]any{}
	if err := json.Unmarshal(e.RPC[1].Header, &m); err != nil {
		t.Fatal(err)
	}
	m["hash"] = "0x" + strings.Repeat("a", 64)
	e.RPC[1].Header, _ = json.Marshal(m)
	if _, err := verifyEvidence(e, hash); err == nil {
		t.Fatal("RPC discrepancy accepted")
	}
}
func TestInvalidExtraAndVoteFails(t *testing.T) {
	for _, raw := range [][]byte{nil, {0xc0}, {0x80}, bytes.Repeat([]byte{0xff}, 32769)} {
		if _, err := parseExtra(raw); err == nil {
			t.Fatal("invalid RLP accepted")
		}
	}
}
func TestReadPrivateInputAndSymlinkRefusal(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "source.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readPrivate(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readPrivate(path); err == nil {
		t.Fatal("public file accepted")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readPrivate(link); err == nil {
		t.Fatal("symlink accepted")
	}
}
