package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestRegistration4312 verifies that independently opened SQLite connections
// agree on a single durable decision for the same actor/request key.
func TestRegistration4312MultiprocessSameDecision(t *testing.T) {
	runReviewMultiprocess4312(t, false)
}

// TestRegistration4313 verifies that conflicting decisions cannot both commit.
func TestRegistration4313MultiprocessConflictingDecisions(t *testing.T) {
	runReviewMultiprocess4312(t, true)
}

func runReviewMultiprocess4312(t *testing.T, conflict bool) {
	ctx := context.Background()
	if os.Getenv("SCAVIUM_REVIEW_4312_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_REVIEW_4312_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		status := domain.TokenRegistrationRejected
		if os.Getenv("SCAVIUM_REVIEW_4312_APPROVE") == "1" {
			status = domain.TokenRegistrationApproved
		}
		for i := 0; i < 45; i++ {
			_, err = s.ReviewTokenRegistrationAtomicKey4305(ctx, "registration-4312", status, "reviewed", "operator", time.Now().UTC(), "review-key-4312")
			if err == nil || errors.Is(err, ErrRegistrationReviewKeyConflict4305) {
				return
			}
			lower := strings.ToLower(err.Error())
			if !strings.Contains(lower, "locked") && !strings.Contains(lower, "busy") {
				t.Fatal(err)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path := filepath.Join(t.TempDir(), "review.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "registration-4312", TokenID: "token-4312", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := "TestRegistration4312MultiprocessSameDecision"
			if conflict {
				name = "TestRegistration4313MultiprocessConflictingDecisions"
			}
			cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$", "-test.count=1")
			approve := "0"
			if conflict && i%2 == 1 {
				approve = "1"
			}
			cmd.Env = append(os.Environ(), "SCAVIUM_REVIEW_4312_CHILD=1", "SCAVIUM_REVIEW_4312_DB="+path, "SCAVIUM_REVIEW_4312_APPROVE="+approve)
			out, e := cmd.CombinedOutput()
			if e != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, e, out)
			}
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM admin_registration_review_results WHERE request_key='review-key-4312'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target='registration-4312'`} {
		var n int
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	got, err := s.GetTokenRegistration(ctx, reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !conflict && got.Status != domain.TokenRegistrationRejected {
		t.Fatalf("unexpected decision: %s", got.Status)
	}
	if conflict && got.Status != domain.TokenRegistrationRejected && got.Status != domain.TokenRegistrationApproved {
		t.Fatalf("unexpected decision: %s", got.Status)
	}
	var tokens int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id='token-4312'`).Scan(&tokens); err != nil {
		t.Fatal(err)
	}
	want := 0
	if got.Status == domain.TokenRegistrationApproved {
		want = 1
	}
	if tokens != want {
		t.Fatalf("token count %d want %d", tokens, want)
	}
}
