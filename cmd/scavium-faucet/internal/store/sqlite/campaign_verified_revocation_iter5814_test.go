package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

// revokeVerifiedCampaign5814 migrates pre-authority lifecycle fixtures to the
// explicit, independently signed revocation contract. Never relax the ordinary
// token-disable fence merely to preserve a historical test expectation.
func revokeVerifiedCampaign5814(t *testing.T, s *Store, tokenID, campaignID string) {
	t.Helper()
	ctx := context.Background()
	var version, owner, campaignVersion string
	var tokenEnabled, campaignEnabled int
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at,owner_address,enabled FROM faucet_tokens WHERE id=?`, tokenID).Scan(&version, &owner, &tokenEnabled); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at,enabled FROM campaigns WHERE id=?`, campaignID).Scan(&campaignVersion, &campaignEnabled); err != nil {
		t.Fatal(err)
	}
	if tokenEnabled != 1 || campaignEnabled != 1 {
		t.Fatalf("precondition: token=%d campaign=%d", tokenEnabled, campaignEnabled)
	}
	var beforeAudit int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, tokenID).Scan(&beforeAudit); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, tokenID, "operator"); !errors.Is(err, ErrTokenDisableAuthorityConflict) {
		t.Fatalf("ordinary verified disable must conflict: %v", err)
	}
	// Verify that the keyed ordinary writer also fails without reserving a receipt.
	key := "legacy-protected-" + campaignID
	if err := s.DisableTokenWithAuditKey(ctx, tokenID, "operator", key); !errors.Is(err, ErrTokenDisableAuthorityConflict) {
		t.Fatalf("keyed ordinary verified disable must conflict: %v", err)
	}
	var afterVersion, afterCampaignVersion string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at,enabled FROM faucet_tokens WHERE id=?`, tokenID).Scan(&afterVersion, &tokenEnabled); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at,enabled FROM campaigns WHERE id=?`, campaignID).Scan(&afterCampaignVersion, &campaignEnabled); err != nil {
		t.Fatal(err)
	}
	var afterAudit, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, tokenID).Scan(&afterAudit); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key=?`, key).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if tokenEnabled != 1 || campaignEnabled != 1 || version != afterVersion || campaignVersion != afterCampaignVersion || beforeAudit != afterAudit || receipts != 0 {
		t.Fatalf("ordinary rejection mutated durable state token=%d campaign=%d version=%q/%q campaignVersion=%q/%q audit=%d/%d receipts=%d", tokenEnabled, campaignEnabled, version, afterVersion, campaignVersion, afterCampaignVersion, beforeAudit, afterAudit, receipts)
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{
		TokenID: tokenID, ChainID: 31337, ExpectedVersion: version, CurrentAuthority: owner,
		Actor: "independent-security-officer", Reason: "verified token extraordinary revocation",
		Nonce: fmt.Sprintf("legacy-verified-%s", campaignID), IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	signature := ed25519.Sign(private, digest[:])
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, public, approval, signature, now); err != nil {
		t.Fatalf("signed extraordinary revocation: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, tokenID).Scan(&tokenEnabled); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, campaignID).Scan(&campaignEnabled); err != nil {
		t.Fatal(err)
	}
	var ordinary, extraordinary, nonceCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='token_disable'`, tokenID).Scan(&ordinary); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='token_disable_extraordinary'`, tokenID).Scan(&extraordinary); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_extraordinary_token_revocations WHERE nonce=?`, approval.Nonce).Scan(&nonceCount); err != nil {
		t.Fatal(err)
	}
	if tokenEnabled != 0 || campaignEnabled != 0 || ordinary != 0 || extraordinary != 1 || nonceCount != 1 {
		t.Fatalf("extraordinary revocation token=%d campaign=%d ordinaryAudit=%d extraordinaryAudit=%d nonce=%d", tokenEnabled, campaignEnabled, ordinary, extraordinary, nonceCount)
	}
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, public, approval, signature, time.Now().UTC()); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("signed revocation replay should conflict: %v", err)
	}
}
