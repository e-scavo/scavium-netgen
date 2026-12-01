package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

func TestApprove5374ExpectedDigestAndKeyFailClosed(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "token5374", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "reviewer", Reason: "approved emergency", Nonce: "nonce5374", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	fp := sha256.Sum256(pub)
	args := []string{"--approval", path, "--public-key", hex.EncodeToString(pub), "--signature", hex.EncodeToString(ed25519.Sign(priv, digest[:])), "--expect-digest", hex.EncodeToString(digest[:]), "--expect-key-sha256", hex.EncodeToString(fp[:])}
	var out bytes.Buffer
	if err := run(args, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "signature=VERIFIED") {
		t.Fatal(out.String())
	}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"wrong digest", replaceArg5374(args, "--expect-digest", strings.Repeat("0", 64))},
		{"wrong signer fingerprint", replaceArg5374(args, "--expect-key-sha256", strings.Repeat("0", 64))},
		{"noncanonical digest", replaceArg5374(args, "--expect-digest", strings.ToUpper(hex.EncodeToString(digest[:])))},
		{"noncanonical key", replaceArg5374(args, "--expect-key-sha256", strings.ToUpper(hex.EncodeToString(fp[:])))},
		{"no signature with expected key", []string{"--approval", path, "--expect-key-sha256", hex.EncodeToString(fp[:])}},
		{"duplicate path", append(append([]string{}, args...), "--approval", "another.json")},
		{"duplicate key", append(append([]string{}, args...), "--public-key="+strings.Repeat("0", 64))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out.Reset()
			if err := run(tc.args, &out); err == nil || out.Len() != 0 {
				t.Fatalf("err=%v output=%q", err, out.String())
			}
		})
	}
	// Comparing an expected digest without a signature is still only a digest comparison.
	out.Reset()
	if err := run([]string{"--approval", path, "--expect-digest", hex.EncodeToString(digest[:])}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "NOT_VERIFIED") {
		t.Fatal(out.String())
	}
}

func replaceArg5374(args []string, name, value string) []string {
	copyArgs := append([]string(nil), args...)
	for i := 0; i+1 < len(copyArgs); i++ {
		if copyArgs[i] == name {
			copyArgs[i+1] = value
			break
		}
	}
	return copyArgs
}

func TestApprove5378ExpectedChainAndToken(t *testing.T) {
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "token5378", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "reviewer", Reason: "emergency", Nonce: "nonce5378", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, chain, token string
		allowed            bool
	}{
		{"matching", "31337", "token5378", true},
		{"wrong chain", "1", "token5378", false},
		{"zero chain", "0", "token5378", false},
		{"noncanonical chain", "031337", "token5378", false},
		{"wrong token", "31337", "other", false},
		{"matching token only", "", "token5378", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--approval", path}
			if tc.chain != "" {
				args = append(args, "--expect-chain-id", tc.chain)
			}
			if tc.token != "" {
				args = append(args, "--expect-token-id", tc.token)
			}
			var out bytes.Buffer
			err := run(args, &out)
			if tc.allowed && (err != nil || !strings.Contains(out.String(), "NOT_VERIFIED")) {
				t.Fatalf("err=%v out=%s", err, out.String())
			}
			if !tc.allowed && (err == nil || out.Len() != 0) {
				t.Fatalf("err=%v out=%s", err, out.String())
			}
		})
	}
}
