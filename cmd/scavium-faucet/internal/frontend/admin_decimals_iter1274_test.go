package frontend

import (
	"os"
	"strings"
	"testing"
)

func TestAdminERC20ZeroDecimals1274(t *testing.T) {
	data, err := os.ReadFile("admin/admin.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(data)
	if !strings.Contains(js, "rawDecimals === '' ? 18 : Number(rawDecimals)") {
		t.Fatal("admin UI must preserve explicit zero decimals")
	}
}
