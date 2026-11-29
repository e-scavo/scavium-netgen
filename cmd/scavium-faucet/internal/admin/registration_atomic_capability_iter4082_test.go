package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Expose the legacy registration interface, but deliberately hide the atomic review.
type registrationWithoutAtomicIter4082 struct {
	ReadStore
	domain.FaucetTokenRegistrationStore
	AuditStore
}

func TestAdmin4082RegistrationReviewRequiresAtomicPersistence(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "registration.db"))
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
