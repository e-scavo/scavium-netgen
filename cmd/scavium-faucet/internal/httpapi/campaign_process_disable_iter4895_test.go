package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

// Iter4895: independent operating-system processes race to disable the same
// campaign with one durable idempotency key. Retrying an uncertain outcome
// must converge without a second disable audit or a stale resurrection.
func TestCampaign4895ProcessDisableWorker(t *testing.T) {
	if os.Getenv("SCAVIUM_4895_CHILD") != "1" {
		return
	}
	db, err := sqlite.Open(os.Getenv("SCAVIUM_4895_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	// Each contender can legitimately receive the API's explicit retryable
	// response while another process commits. Thirty 15ms sleeps gave only
	// 450ms of retry opportunity, less than SQLite's existing 5s busy timeout.
	// Bound the *whole* workflow, but keep the same key on every attempt and
	// fail immediately on any response other than OK or the documented 503.
	deadline := time.Now().Add(15 * time.Second)
	for attempt := 1; ; attempt++ {
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns/process4895/disable", nil).WithContext(ctx)
		req.Header.Set(idempotencyKeyHeader, "process4895-disable-key")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		cancel()
		if rec.Code == http.StatusOK {
			return
		}
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "campaign_disable_retry_required") {
			t.Fatalf("disable attempt %d: %d %s", attempt, rec.Code, rec.Body.String())
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			t.Fatalf("keyed disable never converged after %d attempts; last response: %s", attempt, rec.Body.String())
		}
		pause := 30 * time.Millisecond
		if pause > remaining {
			pause = remaining
		}
		time.Sleep(pause)
	}
}

func TestCampaign4895IndependentProcessesKeyedDisable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "process4895.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"process4895","name":"Original","scope":"public","enabled":true}`))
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
	outs := make([]string, 2)
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4895ProcessDisableWorker$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_4895_CHILD=1", "SCAVIUM_4895_DB="+path)
			out, e := cmd.CombinedOutput()
			errs[i] = e
			outs[i] = string(out)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Fatalf("process %d: %v\n%s", i, e, outs[i])
		}
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	got, err := reopened.GetCampaign(context.Background(), "process4895")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatalf("campaign reenabled: %+v", got)
	}
	audits, err := reopened.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 2 {
		t.Fatalf("expected create and one disable audit, got %d: %+v", len(audits), audits)
	}
}

// Iter4896: a previously committed keyed update is not replayable after a
// different process disables the campaign. The third process reads only
// persisted state and must reject the old receipt without creating an audit.
func TestCampaign4896ProcessSequenceWorker(t *testing.T) {
	mode := os.Getenv("SCAVIUM_4896_MODE")
	if mode == "" {
		return
	}
	db, err := sqlite.Open(os.Getenv("SCAVIUM_4896_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	method, path, body, key, want, code := "PUT", "/api/v1/admin/campaigns/process4896", `{"id":"process4896","name":"Updated","scope":"public","enabled":true}`, "process4896-update", http.StatusOK, ""
	switch mode {
	case "disable":
		method = http.MethodPost
		path += "/disable"
		body = ""
		key = "process4896-disable"
	case "stale":
		want = http.StatusConflict
		code = "campaign_update_superseded"
	case "update":
	default:
		t.Fatalf("unexpected mode %q", mode)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(idempotencyKeyHeader, key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != want || (code != "" && !strings.Contains(rec.Body.String(), code)) {
		t.Fatalf("%s: %d %s", mode, rec.Code, rec.Body.String())
	}
}

func TestCampaign4896IndependentProcessesStaleReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "process4896.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"process4896","name":"Original","scope":"public","enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	create.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	db.Close()
	for _, mode := range []string{"update", "disable", "stale"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4896ProcessSequenceWorker$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_4896_MODE="+mode, "SCAVIUM_4896_DB="+path)
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("%s: %v\n%s", mode, e, out)
		}
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := db.GetCampaign(context.Background(), "process4896")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Name != "Updated" {
		t.Fatalf("stale replay changed campaign: %+v", got)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("expected create/update/disable audit only, got %d: %+v", len(audits), audits)
	}
}
