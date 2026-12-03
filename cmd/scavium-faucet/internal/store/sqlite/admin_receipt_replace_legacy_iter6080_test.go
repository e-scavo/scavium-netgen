package sqlite

import (
	"context"
	"testing"
)

// A BEFORE DELETE trigger is not sufficient against SQLite's implicit
// DELETE during INSERT OR REPLACE when recursive_triggers is disabled.
// This set covers every remaining permanently reserved admin receipt table.
var remainingLedgerFixtures6080 = []struct{ name, table, insert string }{
	{"blocklist", "admin_blocklist_request_results", `INSERT INTO admin_blocklist_request_results(actor,request_key,request_hash,operation,key_type,key_value,result_reason,created_at) VALUES ('guard6080','key6080','hash','add','ip','192.0.2.1','test','2026-01-01T00:00:00Z')`},
	{"allowlist", "admin_allowlist_request_results", `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at) VALUES ('guard6080','key6080','hash','campaign','0xabc','note','2026-01-01T00:00:00Z')`},
	{"claim", "admin_claim_control_results", `INSERT INTO admin_claim_control_results(actor,request_key,operation,claim_id,result_status,result_updated_at,created_at) VALUES ('guard6080','key6080','retry','claim','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`},
	{"policy", "admin_runtime_policy_request_results", `INSERT INTO admin_runtime_policy_request_results(actor,request_key,operation,payload_digest,result_revision,created_at) VALUES ('guard6080','key6080','update','hash',1,'2026-01-01T00:00:00Z')`},
	{"mode", "admin_mode_request_results", `INSERT INTO admin_mode_request_results(actor,request_key,requested_mode,audit_id,created_at) VALUES ('guard6080','key6080','active',1,'2026-01-01T00:00:00Z')`},
	{"registration", "admin_registration_review_results", `INSERT INTO admin_registration_review_results(actor,request_key,registration_id,status,reason,created_at) VALUES ('guard6080','key6080','reg','approved','reason','2026-01-01T00:00:00Z')`},
	{"activation", "admin_verified_activation_results", `INSERT INTO admin_verified_activation_results(kind,request_key,actor,target_id,created_at) VALUES ('token','key6080','guard6080','token','2026-01-01T00:00:00Z')`},
}

func TestAdminReceipt6080ReplaceCannotEraseImmutableLedger(t *testing.T) {
	for _, fixture := range remainingLedgerFixtures6080 {
		t.Run(fixture.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, fixture.insert); err != nil {
				t.Fatalf("fixture: %v", err)
			}
			// Use one physical connection for PRAGMA and REPLACE.
			conn, err := s.db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
				t.Fatal(err)
			}
			if _, err = conn.ExecContext(ctx, "INSERT OR REPLACE INTO "+fixture.table+" SELECT * FROM "+fixture.table); err == nil {
				t.Fatalf("REPLACE silently bypassed immutable receipt in %s", fixture.table)
			}
		})
	}
}
