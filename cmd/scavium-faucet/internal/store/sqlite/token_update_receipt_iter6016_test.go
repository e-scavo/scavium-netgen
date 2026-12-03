package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken6016UpdateReplayRejectsAuditChronologyAndPayloadDrift(t *testing.T) {
	for _, drift := range []string{"deleted_audit", "duplicate_audit", "shifted_receipt_time", "changed_request_fields"} {
		t.Run(drift, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			token := domain.FaucetTokenCatalogEntry{ID: "token6016", Symbol: "TOK", Name: "original", Type: domain.TokenTypeNative, Enabled: false, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0), Source: "admin"}
			_, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create6016")
			if err != nil {
				t.Fatal(err)
			}
			token, err = s.GetFaucetToken(ctx, token.ID)
			if err != nil {
				t.Fatal(err)
			}
			token.Name = "updated"
			apply := func() (domain.FaucetTokenCatalogEntry, error) {
				return s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "update6016")
			}
			saved, err := apply()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := apply(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			switch drift {
			case "deleted_audit":
				_, err = s.db.ExecContext(ctx, `DELETE FROM admin_audit_logs WHERE target='token6016' AND action='token_update'`)
			case "duplicate_audit":
				_, err = s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE target='token6016' AND action='token_update'`)
			case "shifted_receipt_time":
				moved := saved.UpdatedAt.Add(time.Minute)
				saved.UpdatedAt = moved
				payload, _ := json.Marshal(saved)
				if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id='token6016'`, formatTime(moved)); err != nil {
					t.Fatal(err)
				}
				_, err = s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET result_json=? WHERE request_key='update6016'`, string(payload))
			case "changed_request_fields":
				saved.Name = "forged"
				payload, _ := json.Marshal(saved)
				if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET name=? WHERE id='token6016'`, saved.Name); err != nil {
					t.Fatal(err)
				}
				_, err = s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET result_json=? WHERE request_key='update6016'`, string(payload))
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := apply(); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("%s replay accepted: %v", drift, err)
			}
		})
	}
}
