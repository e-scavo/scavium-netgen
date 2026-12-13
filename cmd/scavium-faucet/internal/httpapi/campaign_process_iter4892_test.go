package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// TestCampaign4892ProcessWorker is intentionally executed in a separate Go
// process. Each invocation opens its own SQLite connection and service. It
// never shares in-memory idempotency state with the parent or its peer.
func TestCampaign4892ProcessWorker(t *testing.T) {
	if os.Getenv("SCAVIUM_4892_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_4892_DB")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	body := `{"id":"process4892","name":"Updated","scope":"public","enabled":true}`
	// In the full suite multiple SQLite-heavy packages compete for CPU. A
	// fixed 20 x 15ms retry budget measures scheduling, not convergence.
	deadline := time.Now().Add(12 * time.Second)
	var lastUncertain string
	for attempt := 0; time.Now().Before(deadline); attempt++ {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/campaigns/process4892", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(idempotencyKeyHeader, "process4892-key")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			return
		}
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "campaign_update_uncertain") {
			t.Fatalf("unexpected response %d: %s", rec.Code, rec.Body.String())
		}
		lastUncertain = rec.Body.String()
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("keyed update did not converge before deadline; last uncertain response: %s", lastUncertain)
}

// Iter4892-4893: two independent OS processes race on one SQLite database.
// A retry after an uncertain result must converge on one durable update and
// one audit record, including after both processes exit.
func TestCampaign4892IndependentProcessesKeyedUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "process4892.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"process4892","name":"Original","scope":"public","enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	create.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create %d: %s", rec.Code, rec.Body.String())
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	outputs := make([]string, 2)
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4892ProcessWorker$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_4892_CHILD=1", "SCAVIUM_4892_DB="+path)
			out, e := cmd.CombinedOutput()
			errs[i] = e
			outputs[i] = string(out)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Fatalf("process %d: %v\n%s", i, e, outputs[i])
		}
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.GetCampaign(context.Background(), "process4892")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Updated" {
		t.Fatalf("wrong final campaign: %+v", got)
	}
	audits, err := reopened.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 2 {
		t.Fatalf("expected create and exactly one update audit, got %d: %+v", len(audits), audits)
	}
}
