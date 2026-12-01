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

func TestApprove5363OfflineDigestAndIndependentVerification(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	approval := revocationauthority.Authorization{TokenID: "token5363", ChainID: 31337, ExpectedVersion: "2026-12-01T10:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "security-reviewer", Reason: "emergency independently approved", Nonce: "nonce5363", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(approval)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"--approval", file}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), hex.EncodeToString(digest[:])) || !strings.Contains(out.String(), "NOT_VERIFIED") {
		t.Fatal(out.String())
	}
	out.Reset()
	args := []string{"--approval", file, "--public-key", hex.EncodeToString(pub), "--signature", hex.EncodeToString(ed25519.Sign(priv, digest[:]))}
	if err := run(args, &out); err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.Sum256(pub)
	if !strings.Contains(out.String(), "approver_key_sha256="+hex.EncodeToString(fingerprint[:])) {
		t.Fatalf("verified approval did not identify public key: %s", out.String())
	}
	if !strings.Contains(out.String(), "signature=VERIFIED") {
		t.Fatal(out.String())
	}
	out.Reset()
	args[5] = strings.Repeat("0", 128)
	if err := run(args, &out); err == nil || out.Len() != 0 {
		t.Fatal("invalid signature was accepted or output leaked")
	}
}
func TestApprove5364RejectsAmbiguousAndUnsafeInput(t *testing.T) {
	for _, raw := range []string{
		`{"token_id":"a","token_id":"b"}`,
		`{"token_id":"a","token_\u0069d":"b"}`,
		`{"token_id":"a","unexpected":true}`,
		`{"token_id":"a"} {"token_id":"b"}`,
		`[]`,
		`{"token_id":"a","chain_id":0}`,
	} {
		file := filepath.Join(t.TempDir(), "approval.json")
		if err := os.WriteFile(file, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run([]string{"--approval", file}, &out); err == nil || out.Len() != 0 {
			t.Fatalf("accepted invalid approval %s output=%s", raw, out.String())
		}
	}
	var out bytes.Buffer
	if err := run([]string{"--approval", "nonexistent", "--public-key", "abcdef"}, &out); err == nil {
		t.Fatal("accepted missing signature")
	}
}
