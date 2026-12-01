// Command approve is an offline, read-only inspector for extraordinary revocation
// approvals. It NEVER loads, generates, stores, or signs with private keys.
// Run it on an independent review workstation, not as the Faucet service.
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

const maxApprovalBytes = 16 * 1024

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "approval inspector:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	// Reject repeated options before filesystem access: last-wins parsing can
	// make a reviewed command inspect a different approval or public key.
	seenFlags := make(map[string]bool)
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
		if name == "" {
			continue
		}
		if seenFlags[name] {
			return fmt.Errorf("repeated approval inspector option: %s", name)
		}
		seenFlags[name] = true
	}
	fs := flag.NewFlagSet("approve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("approval", "", "path to the standalone authorization JSON")
	keyHex := fs.String("public-key", "", "independent approver public key, lowercase hex (verify mode)")
	signatureHex := fs.String("signature", "", "independent signature, lowercase hex (verify mode)")
	expectDigest := fs.String("expect-digest", "", "expected canonical approval SHA-256, lowercase hex")
	expectKey := fs.String("expect-key-sha256", "", "expected SHA-256 of verified approver public key, lowercase hex")
	expectChainID := fs.String("expect-chain-id", "", "expected trusted EVM chain ID (decimal)")
	expectTokenID := fs.String("expect-token-id", "", "expected token identifier")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *path == "" {
		return errors.New("usage: approve --approval file.json [--public-key HEX --signature HEX]")
	}
	if *expectKey != "" && *keyHex == "" {
		return errors.New("expected approver fingerprint requires independent signature verification")
	}
	if (*keyHex == "") != (*signatureHex == "") {
		return errors.New("public key and signature must both be provided for verification")
	}
	f, err := os.Open(*path)
	if err != nil {
		return fmt.Errorf("open approval: %w", err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxApprovalBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxApprovalBytes {
		return errors.New("approval exceeds maximum size")
	}
	if err := rejectDuplicates(raw); err != nil {
		return fmt.Errorf("ambiguous approval JSON: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var a revocationauthority.Authorization
	if err := dec.Decode(&a); err != nil {
		return fmt.Errorf("invalid approval: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing JSON data")
	}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		return fmt.Errorf("invalid signed fields: %w", err)
	}
	if *expectChainID != "" {
		want, err := strconv.ParseUint(*expectChainID, 10, 64)
		if err != nil || want == 0 || strconv.FormatUint(want, 10) != *expectChainID {
			return errors.New("expected chain ID must be canonical positive decimal")
		}
		if a.ChainID != want {
			return errors.New("approval chain does not match expected chain ID")
		}
	}
	if *expectTokenID != "" && *expectTokenID != a.TokenID {
		return errors.New("approval token does not match expected token ID")
	}
	// Fail without emitting even the digest if the independently supplied
	// expected approval identity disagrees with the canonical signed fields.
	if *expectDigest != "" {
		want, err := canonicalHex(*expectDigest, sha256.Size)
		if err != nil {
			return fmt.Errorf("invalid expected digest: %w", err)
		}
		if !bytes.Equal(want, digest[:]) {
			return errors.New("approval digest does not match expected value")
		}
	}
	if *keyHex != "" {
		key, err := canonicalHex(*keyHex, ed25519.PublicKeySize)
		if err != nil {
			return fmt.Errorf("invalid public key: %w", err)
		}
		sig, err := canonicalHex(*signatureHex, ed25519.SignatureSize)
		if err != nil {
			return fmt.Errorf("invalid signature: %w", err)
		}
		if err := revocationauthority.Verify(ed25519.PublicKey(key), a, sig, time.Now().UTC()); err != nil {
			return fmt.Errorf("approval verification failed: %w", err)
		}
		if *expectKey != "" {
			want, err := canonicalHex(*expectKey, sha256.Size)
			if err != nil {
				return fmt.Errorf("invalid expected key fingerprint: %w", err)
			}
			fingerprint := sha256.Sum256(key)
			if !bytes.Equal(want, fingerprint[:]) {
				return errors.New("verified signer does not match expected approver fingerprint")
			}
		}
	}
	// Never print approval material or a signature. Only the canonical digest and
	// verification status leave the program. No network or database access.
	if _, err := fmt.Fprintf(out, "approval_sha256=%x\n", digest); err != nil {
		return err
	}
	if *keyHex != "" {
		key, _ := hex.DecodeString(*keyHex) // Already checked before output.
		keyDigest := sha256.Sum256(key)
		if _, err := fmt.Fprintf(out, "approver_key_sha256=%x\n", keyDigest); err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, "signature=VERIFIED")
	} else {
		_, err = fmt.Fprintln(out, "signature=NOT_VERIFIED (digest only)")
	}
	return err
}

func canonicalHex(s string, size int) ([]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != size || hex.EncodeToString(b) != s {
		return nil, errors.New("noncanonical hex or unexpected length")
	}
	return b, nil
}

// The standalone tool must not accept duplicate JSON members, including
// aliases written with Unicode escapes. Reject before schema decoding.
func rejectDuplicates(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if err := walk(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("trailing token")
	}
	return nil
}
func walk(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("excessive nesting")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	opener, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	var closer json.Delim
	switch opener {
	case '{':
		closer = '}'
		seen := map[string]bool{}
		for d.More() {
			t, err = d.Token()
			if err != nil {
				return err
			}
			k, ok := t.(string)
			if !ok {
				return errors.New("object member is not a string")
			}
			// Iter5421: the archive reviewer must apply the same exact
			// spelling policy as the HTTP revocation endpoint. Go otherwise
			// accepts one case-variant alias via struct field matching.
			for i := 0; i < len(k); i++ {
				if k[i] < 0x20 || k[i] > 0x7e {
					return errors.New("noncanonical approval member name")
				}
			}
			if k != strings.ToLower(k) {
				return errors.New("noncanonical approval member spelling")
			}
			if seen[k] {
				return errors.New("duplicate member")
			}
			seen[k] = true
			if err := walk(d, depth+1); err != nil {
				return err
			}
		}
	case '[':
		closer = ']'
		for d.More() {
			if err := walk(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return errors.New("unexpected closing delimiter")
	}
	end, err := d.Token()
	if err != nil || end != closer {
		return errors.New("mismatched delimiter")
	}
	return nil
}
