package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

func TestApproverRolloverDualCustodian6437(t *testing.T) {
	now := time.Date(2026, 12, 4, 17, 0, 0, 0, time.UTC)
	oldKey, oldSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	nextKey, nextSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, otherSecret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = otherKey
	auth := revocationauthority.Authorization{
		TokenID: "test-token", ChainID: 31337,
		ExpectedVersion:  "2026-01-01T00:00:00Z",
		CurrentAuthority: "0x1111111111111111111111111111111111111111",
		Actor:            "operator", Reason: "dual custodian verification",
		Nonce: "dual-proof-6437", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	contents, _ := json.Marshal(auth)
	approvalPath := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(approvalPath, contents, 0600); err != nil {
		t.Fatal(err)
	}
	digest, err := revocationauthority.Digest(auth)
	if err != nil {
		t.Fatal(err)
	}
	sigOld := hex.EncodeToString(ed25519.Sign(oldSecret, digest[:]))
	sigNext := hex.EncodeToString(ed25519.Sign(nextSecret, digest[:]))
	sigOther := hex.EncodeToString(ed25519.Sign(otherSecret, digest[:]))
	base := []string{"--approval", approvalPath, "--primary-public-key", hex.EncodeToString(oldKey),
		"--next-public-key", hex.EncodeToString(nextKey), "--expect-chain-id", "31337", "--expect-token-id", "test-token"}
	test := func(name, first, second string, extra []string, shouldPass bool) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			args := append(append([]string{}, base...), "--signature", first, "--standby-signature", second)
			args = append(args, extra...)
			var out bytes.Buffer
			err := run(args, &out, now)
			if shouldPass {
				if err != nil {
					t.Fatal(err)
				}
				text := out.String()
				for _, expected := range []string{"dual_proof_verified=true", "current=true", "promoted_standby=true", "deployment_authorized=false", "revocation_authorized=false"} {
					if !strings.Contains(text, expected) {
						t.Fatalf("missing %s from %s", expected, text)
					}
				}
			} else if err == nil || out.Len() != 0 {
				t.Fatalf("unsafe dual-custodian proof accepted: %v %q", err, out.String())
			}
		})
	}
	test("two independent signatures", sigOld, sigNext, nil, true)
	test("wrong primary", sigNext, sigOld, nil, false)
	test("wrong standby", sigOld, sigOld, nil, false)
	test("unrelated standby", sigOld, sigOther, nil, false)
	test("single-phase assertion in dual mode", sigOld, sigNext, []string{"--expect-phase", "overlap"}, false)
	test("malformed standby", sigOld, "not-a-signature", nil, false)
	// Same first signature, but a different authorization body: neither custodian
	// is allowed to approve an operator-edited request after signing.
	edited := bytes.Replace(contents, []byte("test-token"), []byte("other-tokn"), 1)
	if err := os.WriteFile(approvalPath, edited, 0600); err != nil {
		t.Fatal(err)
	}
	test("tampered approval", sigOld, sigNext, nil, false)
	if err := os.WriteFile(approvalPath, contents, 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(append(append([]string{}, base...), "--signature", sigOld, "--standby-signature", sigNext), &out, now.Add(time.Hour)); err == nil || out.Len() != 0 {
		t.Fatalf("expired dual proof accepted: %v %q", err, out.String())
	}
}
