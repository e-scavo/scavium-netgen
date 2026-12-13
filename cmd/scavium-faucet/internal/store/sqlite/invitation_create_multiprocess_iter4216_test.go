package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation4216ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	invitation := domain.InvitationCode{Code: "invite4216", CampaignID: "campaign4216", MaxUses: 2, Enabled: true}
	if os.Getenv("SCAVIUM_4216_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4216_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 30; i++ {
			_, err = s.CreateInvitationCodeWithAuditKey(context.Background(), invitation, "operator", "key4216")
			if err == nil {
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
	path := filepath.Join(t.TempDir(), "invitations.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.CreateCampaignWithAudit(context.Background(), domain.Campaign{ID: "campaign4216", Name: "Concurrent", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestInvitation4216ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4216_CHILD=1", "SCAVIUM_4216_DB="+path)
			out, e := cmd.CombinedOutput()
			if e != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, e, out)
			}
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM invitation_codes WHERE code='invite4216'`, `SELECT COUNT(*) FROM admin_invitation_request_results WHERE request_key='key4216'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='invite4216' AND action='invitation_create'`} {
		var n int
		if err = s.db.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
