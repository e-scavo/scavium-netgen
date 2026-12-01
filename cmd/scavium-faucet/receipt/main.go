// Command receipt independently verifies an extraordinary-revocation receipt
// against the canonical SQLite ledger and the associated audit event. It is
// deliberately read-only and never opens the application's migrating Store.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "receipt inspection:", err)
		os.Exit(1)
	}
}

// run only emits a report after every check has passed. Expected values are
// supplied independently, rather than copied from untrusted database rows.
func run(args []string, out io.Writer) error {
	seen := map[string]bool{}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
		if name == "" {
			continue
		}
		if seen[name] {
			return fmt.Errorf("repeated receipt option: %s", name)
		}
		seen[name] = true
	}
	fs := flag.NewFlagSet("receipt", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("db", "", "SQLite Faucet database path")
	nonce := fs.String("nonce", "", "exact consumed approval nonce")
	digest := fs.String("expect-digest", "", "expected canonical approval digest SHA256")
	fingerprint := fs.String("expect-key-sha256", "", "expected approving public key SHA256")
	token := fs.String("expect-token-id", "", "expected revoked token ID")
	chain := fs.String("expect-chain-id", "", "expected chain ID in canonical positive decimal")
	approvalPath := fs.String("approval", "", "optional signed authorization JSON for archival Ed25519 check")
	publicKey := fs.String("public-key", "", "optional Ed25519 public key hex")
	signature := fs.String("signature", "", "optional signed approval Ed25519 signature hex")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *path == "" || *nonce == "" || *digest == "" || *fingerprint == "" || *token == "" || *chain == "" {
		return errors.New("usage: receipt --db FILE --nonce NONCE --expect-digest HEX --expect-key-sha256 HEX --expect-token-id ID --expect-chain-id N")
	}
	if len(*nonce) > 128 || len(*token) > 256 || strings.TrimSpace(*nonce) != *nonce || strings.TrimSpace(*token) != *token {
		return errors.New("invalid receipt identity")
	}
	if !canonicalSHA256(*digest) || !canonicalSHA256(*fingerprint) || *chain == "0" || (*chain)[0] < '1' || (*chain)[0] > '9' {
		return errors.New("invalid expected digest, fingerprint or chain")
	}
	if n, err := strconv.ParseUint(*chain, 10, 64); err != nil || n == 0 || strconv.FormatUint(n, 10) != *chain {
		return errors.New("invalid expected chain")
	}
	if (*approvalPath == "") != (*publicKey == "") || (*approvalPath == "") != (*signature == "") {
		return errors.New("archival signature verification requires approval, public key and signature together")
	}
	// An independent verifier never creates a database, follows a symbolic link,
	// or triggers the production schema migrations.
	absolute, err := filepath.Abs(*path)
	if err != nil {
		return err
	}
	for walk := absolute; ; walk = filepath.Dir(walk) {
		info, err := os.Lstat(walk)
		if err != nil {
			return fmt.Errorf("inspect database path: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("symbolic links are forbidden in database path")
		}
		if walk == filepath.Dir(walk) {
			break
		}
	}
	info, err := os.Stat(absolute)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("database must be a pre-existing, non-empty regular file")
	}
	if err := rejectReceiptHardlink5391(info); err != nil {
		return err
	}
	// SQLite URI query mode=ro prevents accidental writes even when schema is old.
	uri := "file:" + (&url.URL{Path: absolute}).EscapedPath() + "?mode=ro"
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, "PRAGMA query_only=ON"); err != nil {
		return fmt.Errorf("enable SQLite query-only: %w", err)
	}
	var gotDigest, gotFingerprint, gotToken, gotActor, gotVersion, gotResult, gotChain string
	err = db.QueryRowContext(ctx, `SELECT approval_digest,approver_key_sha256,token_id,actor,signed_version,result_version,chain_id FROM admin_extraordinary_token_revocations WHERE nonce=?`, *nonce).Scan(&gotDigest, &gotFingerprint, &gotToken, &gotActor, &gotVersion, &gotResult, &gotChain)
	if err != nil {
		return fmt.Errorf("durable approval receipt not available: %w", err)
	}
	if gotDigest != *digest || gotFingerprint != *fingerprint || gotToken != *token || gotChain != *chain || gotActor == "" || gotVersion == "" || gotResult == "" {
		return errors.New("durable receipt does not match independently expected evidence")
	}
	// Match both the immutable receipt and the audit, including encoded nonce
	// and approval/key digests. Audit text may contain arbitrary user-controlled
	// reasons, so compare exact metadata markers rather than splitting on ';'.
	// 5388: require one canonical, fully parsed audit entry rather than three
	// independent substring matches. Appending misleading evidence fields to an
	// audit row must not make an invalid receipt appear authentic.
	rows, err := db.QueryContext(ctx, `SELECT detail FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target=? AND actor=? AND created_at=?`, gotToken, gotActor, gotResult)
	if err != nil {
		return fmt.Errorf("audit lookup failed: %w", err)
	}
	var matchingDetail string
	count := 0
	for rows.Next() {
		count++
		if err = rows.Scan(&matchingDetail); err != nil {
			break
		}
	}
	if rowErr := rows.Err(); err == nil {
		err = rowErr
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("audit lookup failed: %w", err)
	}
	if count != 1 || !canonicalExtraordinaryAudit5388(matchingDetail, gotDigest, gotFingerprint, *nonce) {
		return errors.New("matching extraordinary audit evidence missing or ambiguous")
	}
	var enabled int
	var currentVersion string
	err = db.QueryRowContext(ctx, `SELECT enabled,updated_at FROM faucet_tokens WHERE id=?`, gotToken).Scan(&enabled, &currentVersion)
	if err != nil || enabled != 0 || currentVersion != gotResult {
		return errors.New("current token state does not match durable revocation")
	}
	var activeCampaigns int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE token_id=? AND enabled=1`, gotToken).Scan(&activeCampaigns); err != nil || activeCampaigns != 0 {
		return errors.New("dependent campaign state does not match durable revocation")
	}
	// An immutable approval ledger is not by itself proof of a cryptographic
	// signature. Historical approvals may be expired today; archival signature
	// verification therefore checks the canonical digest and Ed25519 signature
	// rather than requiring the signed expiration window to be current.
	signatureVerified := false
	if *approvalPath != "" {
		publicBytes, err := hex.DecodeString(*publicKey)
		if err != nil || len(publicBytes) != ed25519.PublicKeySize || hex.EncodeToString(publicBytes) != *publicKey {
			return errors.New("invalid archival public key")
		}
		signatureBytes, err := hex.DecodeString(*signature)
		if err != nil || len(signatureBytes) != ed25519.SignatureSize || hex.EncodeToString(signatureBytes) != *signature {
			return errors.New("invalid archival signature")
		}
		keyFingerprint := sha256.Sum256(publicBytes)
		if hex.EncodeToString(keyFingerprint[:]) != gotFingerprint {
			return errors.New("archival public key differs from recorded approver")
		}
		info, err := os.Lstat(*approvalPath)
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("archival approval must be a regular file")
		}
		f, err := os.Open(*approvalPath)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(f, 16*1024+1))
		closeErr := f.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		if len(data) > 16*1024 {
			return errors.New("archival approval too large")
		}
		if err := rejectDuplicateApprovalJSON5384(data); err != nil {
			return err
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		var approval revocationauthority.Authorization
		if err := dec.Decode(&approval); err != nil {
			return err
		}
		if _, err := dec.Token(); err != io.EOF {
			return errors.New("trailing archival approval JSON")
		}
		signedDigest, err := revocationauthority.Digest(approval)
		if err != nil {
			return err
		}
		if hex.EncodeToString(signedDigest[:]) != gotDigest || approval.Nonce != *nonce || approval.TokenID != gotToken || approval.Actor != gotActor || approval.ExpectedVersion != gotVersion || strconv.FormatUint(approval.ChainID, 10) != gotChain {
			return errors.New("signed approval does not match durable receipt")
		}
		// 5389: a valid archived signature must also account for the original
		// reason in the durable audit row; otherwise an edited reason could be
		// silently treated as a fully verified evidence package.
		if !strings.HasSuffix(matchingDetail, ";reason_hex="+hex.EncodeToString([]byte(approval.Reason))) {
			return errors.New("archival approval reason differs from durable audit")
		}
		if !ed25519.Verify(publicBytes, signedDigest[:], signatureBytes) {
			return errors.New("archival Ed25519 signature invalid")
		}
		signatureVerified = true
	}
	// 5392: a path switch while inspecting can produce a receipt belonging to
	// a different physical SQLite file. Reject a substituted inode before
	// emitting a report, without claiming this closes all OS-level races.
	current, err := os.Lstat(absolute)
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(info, current) {
		return errors.New("receipt SQLite database changed during inspection")
	}
	if err := rejectReceiptHardlink5391(current); err != nil {
		return err
	}
	// Never print raw nonce, signature, approval reason or mutable user content.
	if _, err := fmt.Fprintf(out, "receipt_consistent=true\nsignature_verified=%t\ntoken_id=%s\nchain_id=%s\napproval_sha256=%s\napprover_key_sha256=%s\n", signatureVerified, gotToken, gotChain, gotDigest, gotFingerprint); err != nil {
		return err
	}
	return nil
}

func canonicalSHA256(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	bytes, err := hex.DecodeString(value)
	return err == nil && hex.EncodeToString(bytes) == value
}

// 5388: canonical output of disableTokenCascadeWithAction5348. Strict field
// order and a single occurrence prevent substring splicing from passing audit
// verification. Reason remains opaque without a separately signed approval.
var extraordinaryAuditPattern5388 = regexp.MustCompile(`^dependent_campaigns_disabled=(0|[1-9][0-9]*);approval_sha256=([0-9a-f]{64});approver_key_sha256=([0-9a-f]{64});nonce_hex=([0-9a-f]+);reason_hex=([0-9a-f]+)$`)

func canonicalExtraordinaryAudit5388(detail, digest, fingerprint, nonce string) bool {
	fields := extraordinaryAuditPattern5388.FindStringSubmatch(detail)
	return fields != nil && fields[2] == digest && fields[3] == fingerprint && fields[4] == hex.EncodeToString([]byte(nonce))
}
