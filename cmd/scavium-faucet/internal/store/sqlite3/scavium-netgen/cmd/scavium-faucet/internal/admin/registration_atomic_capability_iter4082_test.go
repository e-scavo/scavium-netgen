package admin

import (
	"context"
	"errors"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Expose the legacy registration interface, but deliberately hide the atomic review.
type registrationWithoutAtomicIter4082 struct {
	ReadStore
	domain.FaucetTokenRegistrationStore
	AuditStore
}

func TestAdmin4082RegistrationReviewRequiresAtomicPersistence(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "registration.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(registrationWithoutAtomicIter4082{ReadStore: db, FaucetTokenRegistrationStore: db, AuditStore: db})
	_, err = svc.ReviewTokenRegistration(ctx, "missing", RegistrationReviewRequest{Status: "approved"}, "operator")
	if !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("missing atomic review: %v", err)
	}
	audits, err := db.ListAdminAudit(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("unexpected audit entries: %d", len(audits))
	}
}
