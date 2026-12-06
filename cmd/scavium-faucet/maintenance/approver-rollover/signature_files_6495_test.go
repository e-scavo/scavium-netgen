package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"strings"
	"testing"
	"time"
)

func TestDualCustodianSignatureFiles6495(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	first, firstPrivate, _ := ed25519.GenerateKey(rand.Reader)
	second, secondPrivate, _ := ed25519.GenerateKey(rand.Reader)
	auth := revocationauthority.Authorization{TokenID: "rollover", ChainID: 1987374788,
		ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111",
		Actor: "operator", Reason: "independent custodian rehearsal", Nonce: "signature-artifacts-6495", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
	raw, _ := json.Marshal(auth)
	digest, err := revocationauthority.Digest(auth)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	approval := filepath.Join(dir, "approval.json")
	primary := filepath.Join(dir, "primary.sig")
	standby := filepath.Join(dir, "standby.sig")
	if err = os.WriteFile(approval, raw, 0600); err != nil {
		t.Fatal(err)
	}
	sigFirst := hex.EncodeToString(ed25519.Sign(firstPrivate, digest[:]))
	sigSecond := hex.EncodeToString(ed25519.Sign(secondPrivate, digest[:]))
	if err = os.WriteFile(primary, []byte(sigFirst+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(standby, []byte(sigSecond), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--approval", approval, "--signature-file", primary, "--standby-signature-file", standby,
		"--primary-public-key", hex.EncodeToString(first), "--next-public-key", hex.EncodeToString(second),
		"--expect-chain-id", "1987374788", "--expect-token-id", "rollover"}
	var out bytes.Buffer
	if err := run(args, &out, now); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "dual_proof_verified=true") || strings.Contains(out.String(), sigFirst) || strings.Contains(out.String(), sigSecond) {
		t.Fatalf("unexpected proof output: %s", out.String())
	}
	for _, scenario := range []struct {
		name     string
		makeArgs func() []string
		mutate   func()
	}{
		{"conflicting primary flags", func() []string { return append(append([]string{}, args...), "--signature", sigFirst) }, nil},
		{"conflicting standby flags", func() []string { return append(append([]string{}, args...), "--standby-signature", sigSecond) }, nil},
		{"expired approval", func() []string { return append([]string{}, args...) }, nil},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var output bytes.Buffer
			when := now
			if scenario.name == "expired approval" {
				when = now.Add(2 * time.Hour)
			}
			if err := run(scenario.makeArgs(), &output, when); err == nil || output.Len() != 0 {
				t.Fatalf("accepted invalid proof: %v %q", err, output.String())
			}
		})
	}
	// File parser rejects trailing junk, uppercase, symlinks, and oversized input.
	for name, value := range map[string]string{"upper": strings.ToUpper(sigFirst), "extra-newline": sigFirst + "\n\n", "short": "aabb", "whitespace": sigFirst + " "} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(dir, name)
			os.WriteFile(p, []byte(value), 0600)
			if _, err := readSignatureFile(p); err == nil {
				t.Fatal("accepted malformed signature file")
			}
		})
	}
	target := filepath.Join(dir, "linked.sig")
	if err := os.Symlink(primary, target); err != nil {
		t.Fatal(err)
	}
	if _, err := readSignatureFile(target); err == nil {
		t.Fatal("accepted signature symlink")
	}
	if _, err := readSignatureFile(standby); err != nil {
		t.Fatal(err)
	}
}
