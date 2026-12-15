package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The r2 examples have synthetic values, dates and opaque versions. Compare
// their required wire keys and JSON types to actual handler responses; value
// and security assertions use the actual fixture state and signed requests.
func checkLifecycleWire6572(t *testing.T, name string, actual map[string]any, optional ...string) {
	t.Helper()
	raw, e := os.ReadFile("../ownerintent/testdata/contract6572.json")
	if e != nil {
		t.Fatal(e)
	}
	var doc struct {
		Cases map[string]struct {
			Body map[string]any `json:"body"`
		} `json:"http_cases"`
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	if e = d.Decode(&doc); e != nil {
		t.Fatal(e)
	}
	want, ok := doc.Cases[name]
	if !ok {
		t.Fatal("fixture missing", name)
	}
	skip := map[string]bool{}
	for _, p := range optional {
		skip[p] = true
	}
	var compare func(string, any, any)
	compare = func(path string, want, got any) {
		switch v := want.(type) {
		case map[string]any:
			m, ok := got.(map[string]any)
			if !ok {
				t.Fatalf("%s %s: expected object, got %T", name, path, got)
			}
			for k, x := range v {
				p := path + "." + k
				y, ok := m[k]
				if !ok {
					if skip[p] {
						continue
					}
					t.Fatalf("%s: missing %s", name, p)
				}
				compare(p, x, y)
			}
		case []any:
			a, ok := got.([]any)
			if !ok || len(a) == 0 && len(v) > 0 {
				t.Fatalf("%s %s: expected array", name, path)
			}
			if len(v) > 0 {
				compare(path+"[0]", v[0], a[0])
			}
		default:
			if reflect.TypeOf(want) != reflect.TypeOf(got) {
				t.Fatalf("%s %s: expected %T, got %T", name, path, want, got)
			}
		}
	}
	compare("", want.Body, actual)
}

func TestIter6572TimingExactRoutes(t *testing.T) {
	for _, c := range []struct {
		method, path string
		op, write    int
	}{
		{"POST", "/api/v1/wallet/intent-challenge", 12, 15},
		{"POST", "/api/v1/faucet/wallet/intent-challenge", 12, 15},
		{"GET", "/api/v1/wallet/operations/safe-key", 12, 15},
		{"GET", "/api/v1/faucet/wallet/operations/deposit:0x" + strings.Repeat("a", 64), 12, 15},
		{"POST", "/api/v1/wallet/campaigns", 25, 28},
		{"PUT", "/api/v1/faucet/wallet/campaigns/draft-a", 25, 28},
		{"POST", "/api/v1/wallet/tokens/token-a/enable-verified", 25, 28},
		{"POST", "/api/v1/faucet/wallet/tokens/token-a/disable", 25, 28},
		{"POST", "/api/v1/wallet/campaigns/draft-a/enable-verified", 25, 28},
		{"POST", "/api/v1/wallet/campaigns/draft-a/disable", 25, 28},
		{"GET", "/api/v1/wallet/campaigns/draft-a/funding", 25, 28},
		{"POST", "/api/v1/wallet/campaigns/draft-a/funding/deposits", 25, 28},
		{"GET", "/api/v1/faucet/wallet/campaigns/draft-a/funding/deposits/0x" + strings.Repeat("a", 64), 12, 15},
		{"PUT", "/api/v1/admin/owner-lifecycle/token/token-a", 25, 28},
		{"GET", "/api/v1/admin/owner-lifecycle/campaign/draft-a", 25, 28},
		{"GET", "/api/v1/wallet/intent-challenge", 0, 0},
		{"POST", "/api/v1/wallet/operations/safe-key", 0, 0},
		{"POST", "/api/v1/wallet/tokens/a/b/enable-verified", 0, 0},
		{"GET", "/api/v1/wallet/campaigns/draft-a/funding/deposits/bad", 0, 0},
		{"POST", "/api/v1/claim", 0, 0},
		{"GET", "/health", 0, 0},
	} {
		t.Run(c.method+c.path, func(t *testing.T) {
			w := &timingRecorder6571{ResponseRecorder: httptest.NewRecorder()}
			op, wr := ownerLifecycleBudget6572(c.method, c.path)
			if op != time.Duration(c.op)*time.Second || wr != time.Duration(c.write)*time.Second {
				t.Fatal(op, wr)
			}
			called := false
			h := RegistrationTiming6571(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				d, ok := r.Context().Deadline()
				if c.op == 0 {
					if ok {
						t.Fatal("unexpected deadline")
					}
				} else if !ok || time.Until(d) > op || time.Until(d) < op-time.Second {
					t.Fatal(d, ok)
				}
				w.WriteHeader(204)
			}))
			h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
			if !called || w.Code != 204 || (c.op == 0 && w.calls != 0) || (c.op > 0 && w.calls != 1) {
				t.Fatal(called, w.Code, w.calls)
			}
		})
	}
}
