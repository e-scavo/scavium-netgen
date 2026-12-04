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

func TestApproverRollover6340ActualEd25519Stages(t *testing.T) {
	now := time.Now().UTC()
	primary, oldSecret, _ := ed25519.GenerateKey(rand.Reader)
	next, newSecret, _ := ed25519.GenerateKey(rand.Reader)
	auth := revocationauthority.Authorization{TokenID: "rotation-token", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "security-owner", Reason: "rotation rehearsal", Nonce: "unique-6340", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	payload, _ := json.Marshal(auth)
	path := filepath.Join(t.TempDir(), "approval.json")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	digest, _ := revocationauthority.Digest(auth)
	base := []string{"--approval", path, "--primary-public-key", hex.EncodeToString(primary), "--next-public-key", hex.EncodeToString(next), "--expect-chain-id", "31337", "--expect-token-id", "rotation-token"}
	runSigned := func(secret ed25519.PrivateKey, phase string) (string, error) {
		t.Helper()
		args := append(append([]string{}, base...), "--signature", hex.EncodeToString(ed25519.Sign(secret, digest[:])), "--expect-phase", phase)
		var output bytes.Buffer
		err := run(args, &output, now)
		return output.String(), err
	}
	output, err := runSigned(oldSecret, "current")
	if err != nil || !strings.Contains(output, "current=true\noverlap=true\npromoted=false") {
		t.Fatalf("old key: %v %s", err, output)
	}
	if _, err = runSigned(oldSecret, "promoted"); err == nil {
		t.Fatal("retired key accepted after promotion")
	}
	output, err = runSigned(newSecret, "promoted")
	if err != nil || !strings.Contains(output, "current=false\noverlap=true\npromoted=true") {
		t.Fatalf("new key: %v %s", err, output)
	}
	if _, err = runSigned(newSecret, "current"); err == nil {
		t.Fatal("standby key accepted before overlap")
	}
	// End-to-end safety controls used when an operator prepares a rotation.
	for name, change := range map[string]func([]string) []string{
		"wrong-chain": func(a []string) []string {
			for i := range a {
				if a[i] == "31337" {
					a[i] = "1"
					break
				}
			}
			return a
		},
		"wrong-token": func(a []string) []string {
			for i := range a {
				if a[i] == "rotation-token" {
					a[i] = "different"
					break
				}
			}
			return a
		},
		"equal-keys": func(a []string) []string {
			for i := range a {
				if a[i] == "--next-public-key" {
					a[i+1] = hex.EncodeToString(primary)
					break
				}
			}
			return a
		},
	} {
		t.Run(name, func(t *testing.T) {
			args := append(append([]string{}, base...), "--signature", hex.EncodeToString(ed25519.Sign(oldSecret, digest[:])))
			args = change(args)
			var output bytes.Buffer
			if err := run(args, &output, now); err == nil || output.Len() != 0 {
				t.Fatalf("accepted invalid settings: %v %q", err, output.String())
			}
		})
	}
	args := append(append([]string{}, base...), "--signature", hex.EncodeToString(ed25519.Sign(oldSecret, digest[:])))
	if err := run(args, &bytes.Buffer{}, now.Add(time.Hour)); err == nil {
		t.Fatal("expired approval accepted")
	}
	if err := run(append(args, "--approval", path), &bytes.Buffer{}, now); err == nil {
		t.Fatal("duplicate flag accepted")
	}
	// A forged approval or an unsigned digest is never accepted as an approval.
	if err := os.WriteFile(path, bytes.Replace(payload, []byte("rotation-token"), []byte("another-token"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(args, &bytes.Buffer{}, now); err == nil {
		t.Fatal("modified approval accepted")
	}
}

func TestApproverRollover6342StrictJSON(t *testing.T) {
	for _, raw := range []string{`{"token_id":"a","token_id":"b"}`, `{"Token_id":"x"}`, `{"token_id":"x","unknown":true}`, `[]`, `{"token_id":"x"} {}`} {
		if _, err := parseStrictAuthorization([]byte(raw)); err == nil {
			t.Fatalf("accepted ambiguous json: %s", raw)
		}
	}
}
