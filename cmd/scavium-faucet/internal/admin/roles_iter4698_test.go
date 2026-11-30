package admin

import (
	"net/http"
	"testing"
)

func TestRole4698OperatorClaimIDs(t *testing.T) {
	for _, id := range []string{"a", "abc-123_xyz", "A09"} {
		if !RoleAllowsRequest(RoleOperator, http.MethodPost, "/api/v1/admin/claim/"+id+"/retry") {
			t.Fatalf("valid claim id rejected: %q", id)
		}
	}
	for _, id := range []string{"", ".", "..", "a.b", "a%2fb", "a%5cb", "a\\b", " a", "a ", "a:b", "a?b", "a#b", "a\nb", "á", "a/b", "a" + string(make([]byte, 257))} {
		if RoleAllowsRequest(RoleOperator, http.MethodPost, "/api/v1/admin/claim/"+id+"/retry") {
			t.Fatalf("unsafe claim id accepted: %q", id)
		}
	}
}
