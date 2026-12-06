// Command approver-rollover rehearses an independently signed extraordinary
// revocation approval against the three public-key deployment phases. It never
// handles a private key, changes configuration, or touches the Faucet database.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

const maxApprovalSize = 16 * 1024

func main() {
	if err := run(os.Args[1:], os.Stdout, time.Now().UTC()); err != nil {
		fmt.Fprintln(os.Stderr, "approver-rollover:", err)
		os.Exit(1)
	}
}

// run reports cryptographic acceptance, not authorization to revoke any token.
// Live nonce consumption, token version fencing and durable audit remain the
// responsibility of the HTTP endpoint and SQLite transaction.
func run(args []string, out io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("approver-rollover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	approvalPath := fs.String("approval", "", "standalone signed-authorization JSON")
	signatureHex := fs.String("signature", "", "current phase Ed25519 signature as lowercase hex")
	signatureFile := fs.String("signature-file", "", "file with the current custodian signature; avoids signature in command-line history")
	standbySignatureHex := fs.String("standby-signature", "", "optional independent standby Ed25519 signature over the SAME authorization; enforces dual-custodian proof")
	standbySignatureFile := fs.String("standby-signature-file", "", "file with independent standby custodian signature")
	primaryHex := fs.String("primary-public-key", "", "currently active approver public key, lowercase hex")
	nextHex := fs.String("next-public-key", "", "independent standby public key, lowercase hex")
	expectChain := fs.String("expect-chain-id", "", "known EVM chain ID, canonical decimal")
	expectToken := fs.String("expect-token-id", "", "known intended token ID")
	expectPhase := fs.String("expect-phase", "", "optional acceptance assertion: current|overlap|promoted")
	if err := rejectRepeatedArgs(args); err != nil {
		return err
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *approvalPath == "" || (*signatureHex == "" && *signatureFile == "") || *primaryHex == "" || *nextHex == "" || *expectChain == "" || *expectToken == "" {
		return errors.New("required: --approval --signature|--signature-file --primary-public-key --next-public-key --expect-chain-id --expect-token-id")
	}
	// Iter6495: operators can exchange public signature artifacts via files
	// without disclosing signatures in argv, shell history or terminal logs.
	// A file and an inline signature must never compete for the same role.
	if (*signatureHex != "" && *signatureFile != "") || (*standbySignatureHex != "" && *standbySignatureFile != "") {
		return errors.New("choose exactly one signature source per custodian")
	}
	if *signatureFile != "" {
		var readErr error
		*signatureHex, readErr = readSignatureFile(*signatureFile)
		if readErr != nil {
			return fmt.Errorf("primary signature file: %w", readErr)
		}
	}
	if *standbySignatureFile != "" {
		var readErr error
		*standbySignatureHex, readErr = readSignatureFile(*standbySignatureFile)
		if readErr != nil {
			return fmt.Errorf("standby signature file: %w", readErr)
		}
	}
	if *standbySignatureHex != "" && *expectPhase != "" {
		return errors.New("--standby-signature verifies all phases and cannot be combined with --expect-phase")
	}
	if *expectPhase != "" && *expectPhase != "current" && *expectPhase != "overlap" && *expectPhase != "promoted" {
		return errors.New("invalid --expect-phase")
	}
	chain, err := strconv.ParseUint(*expectChain, 10, 64)
	if err != nil || chain == 0 || strconv.FormatUint(chain, 10) != *expectChain {
		return errors.New("noncanonical expected chain ID")
	}
	primary, err := parseHex(*primaryHex, ed25519.PublicKeySize)
	if err != nil {
		return fmt.Errorf("primary public key: %w", err)
	}
	next, err := parseHex(*nextHex, ed25519.PublicKeySize)
	if err != nil {
		return fmt.Errorf("standby public key: %w", err)
	}
	if bytes.Equal(primary, next) {
		return errors.New("standby must differ from primary")
	}
	signature, err := parseHex(*signatureHex, ed25519.SignatureSize)
	if err != nil {
		return fmt.Errorf("signature: %w", err)
	}
	f, err := os.Open(*approvalPath)
	if err != nil {
		return fmt.Errorf("approval open: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxApprovalSize+1))
	if err != nil {
		return fmt.Errorf("approval read: %w", err)
	}
	if len(raw) == 0 || len(raw) > maxApprovalSize {
		return errors.New("invalid approval size")
	}
	auth, err := parseStrictAuthorization(raw)
	if err != nil {
		return fmt.Errorf("approval: %w", err)
	}
	if auth.ChainID != chain || auth.TokenID != *expectToken {
		return errors.New("approval does not match expected chain/token")
	}
	digest, err := revocationauthority.Digest(auth)
	if err != nil {
		return fmt.Errorf("approval digest: %w", err)
	}
	// The same domain-separated digest and verification rules as the live endpoint.
	oldOK := revocationauthority.Verify(primary, auth, signature, now) == nil
	nextOK := revocationauthority.Verify(next, auth, signature, now) == nil
	if *standbySignatureHex != "" {
		// Strictly prove both independent custodians signed the identical,
		// domain-separated approval and that each signature is accepted only
		// by its intended phase. No private-key access or config mutations.
		standbySignature, e := parseHex(*standbySignatureHex, ed25519.SignatureSize)
		if e != nil {
			return fmt.Errorf("standby signature: %w", e)
		}
		if !oldOK || revocationauthority.Verify(next, auth, standbySignature, now) != nil {
			return errors.New("dual-custodian evidence incomplete, mismatched or expired")
		}
		fingerprintPrimary := sha256.Sum256(primary)
		fingerprintNext := sha256.Sum256(next)
		_, err = fmt.Fprintf(out, "approval_sha256=%x\nprimary_key_sha256=%x\nnext_key_sha256=%x\ndual_proof_verified=true\ncurrent=true\noverlap=true\npromoted_standby=true\ndeployment_authorized=false\nrevocation_authorized=false\n", digest, fingerprintPrimary, fingerprintNext)
		return err
	}
	if !oldOK && !nextOK {
		return errors.New("signature not valid under current or standby public key, or authorization expired")
	}
	accepted := map[string]bool{"current": oldOK, "overlap": oldOK || nextOK, "promoted": nextOK}
	if *expectPhase != "" && !accepted[*expectPhase] {
		return fmt.Errorf("signature rejected in %s phase", *expectPhase)
	}
	fingerprintPrimary := sha256.Sum256(primary)
	fingerprintNext := sha256.Sum256(next)
	// No approval body, signatures, credentials or private keys in output.
	_, err = fmt.Fprintf(out, "approval_sha256=%x\nprimary_key_sha256=%x\nnext_key_sha256=%x\ncurrent=%t\noverlap=%t\npromoted=%t\n", digest, fingerprintPrimary, fingerprintNext, accepted["current"], accepted["overlap"], accepted["promoted"])
	return err
}

// readSignatureFile accepts one canonical lowercase Ed25519 signature,
// optionally followed by a single newline. No private key is ever required.
// This helper never echoes the file content or includes it in errors.
func readSignatureFile(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 129 || info.Size() < 128 {
		return "", errors.New("signature must be a regular, non-symlink file of canonical size")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", errors.New("signature file cannot be opened")
	}
	defer f.Close()
	contents, err := io.ReadAll(io.LimitReader(f, 130))
	if err != nil {
		return "", errors.New("signature file cannot be read")
	}
	if len(contents) == 129 && contents[128] == '\n' {
		contents = contents[:128]
	}
	if len(contents) != 128 {
		return "", errors.New("noncanonical signature file size")
	}
	if _, err := parseHex(string(contents), ed25519.SignatureSize); err != nil {
		return "", errors.New("signature file contains noncanonical Ed25519 signature")
	}
	return string(contents), nil
}

func parseHex(s string, n int) ([]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != n || hex.EncodeToString(b) != s {
		return nil, errors.New("expected canonical lowercase hex of correct length")
	}
	return b, nil
}

func rejectRepeatedArgs(args []string) error {
	seen := make(map[string]bool)
	for _, a := range args {
		if a == "--" {
			break
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name := strings.TrimLeft(strings.SplitN(a, "=", 2)[0], "-")
		if seen[name] {
			return fmt.Errorf("duplicate option %q", name)
		}
		seen[name] = true
	}
	return nil
}

func parseStrictAuthorization(raw []byte) (revocationauthority.Authorization, error) {
	var auth revocationauthority.Authorization
	d := json.NewDecoder(bytes.NewReader(raw))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return auth, errors.New("expected JSON object")
	}
	allowed := map[string]bool{"token_id": true, "chain_id": true, "expected_version": true, "current_authority": true, "actor": true, "reason": true, "nonce": true, "issued_at": true, "expires_at": true}
	seen := map[string]bool{}
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return auth, err
		}
		name, ok := k.(string)
		if !ok || !allowed[name] {
			return auth, errors.New("unknown/noncanonical authorization member")
		}
		if seen[name] {
			return auth, errors.New("duplicate authorization member")
		}
		seen[name] = true
		var v json.RawMessage
		if err := d.Decode(&v); err != nil {
			return auth, err
		}
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return auth, errors.New("invalid authorization closing delimiter")
	}
	if _, err = d.Token(); err != io.EOF {
		return auth, errors.New("trailing authorization JSON")
	}
	// Strict spelling was checked above; the typed decoding validates all values.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&auth); err != nil {
		return auth, err
	}
	if len(seen) != len(allowed) {
		return auth, errors.New("missing authorization member")
	}
	return auth, nil
}
