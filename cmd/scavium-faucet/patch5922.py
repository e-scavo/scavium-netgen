from pathlib import Path
D=Path('/mnt/data/impl26-5919-work/cmd/scavium-faucet/internal/store/sqlite')
p=D/'claim_control_key_iter4245.go'
s=p.read_text();s=s.replace('var oldOperation, oldID, oldStatus, oldUpdated string','var oldOperation, oldID, oldStatus, oldUpdated string')
s=s.replace('var currentStatus, currentUpdated string\n\t\terr = tx.QueryRowContext(ctx, `SELECT status,updated_at FROM requests WHERE id=?`, id).Scan(&currentStatus, &currentUpdated)', 'var currentStatus, currentUpdated, currentReason string\n\t\tvar nextAttempt sql.NullString\n\t\terr = tx.QueryRowContext(ctx, `SELECT status,updated_at,reason,next_attempt_at FROM requests WHERE id=?`, id).Scan(&currentStatus, &currentUpdated, &currentReason, &nextAttempt)')
s=s.replace('if currentStatus != oldStatus || currentUpdated != oldUpdated || oldUpdated == "" {\n\t\t\treturn ErrClaimControlReplayStateConflict\n\t\t}\n\t\treturn nil', '''if currentStatus != oldStatus || currentUpdated != oldUpdated || oldUpdated == "" ||
            currentStatus != status || currentReason != reason || nextAttempt.Valid {
            return ErrClaimControlReplayStateConflict
        }
        auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, action, actor, id, "", oldUpdated)
        if auditErr != nil { return auditErr }
        if !auditOK { return ErrClaimControlReplayStateConflict }
        return nil''')
p.write_text(s)
p=D/'invitation_create_key_iter4213.go';s=p.read_text();s=s.replace('var oldHash, result string','var oldHash, result, receiptAt string');s=s.replace('SELECT request_hash,result_json FROM admin_invitation_request_results', 'SELECT request_hash,result_json,created_at FROM admin_invitation_request_results');s=s.replace('.Scan(&oldHash, &result)', '.Scan(&oldHash, &result, &receiptAt)');s=s.replace('if err = ctx.Err(); err != nil {\n\t\t\treturn domain.InvitationCode{}, err\n\t\t}\n\t\tif err = tx.Commit(); err != nil {', '''auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "invitation_create", actor, code.Code, code.CampaignID, receiptAt)
        if auditErr != nil { return domain.InvitationCode{}, auditErr }
        if !auditOK { return domain.InvitationCode{}, ErrAdminInvitationReplayStateConflict }
        if err = ctx.Err(); err != nil {
            return domain.InvitationCode{}, err
        }
        if err = tx.Commit(); err != nil {''');p.write_text(s)
p=D/'token_create_key_iter4207.go';s=p.read_text();s=s.replace('var oldHash, result string','var oldHash, result, receiptAt string');s=s.replace('SELECT request_hash,result_json FROM admin_token_request_results', 'SELECT request_hash,result_json,created_at FROM admin_token_request_results');s=s.replace('.Scan(&oldHash, &result)', '.Scan(&oldHash, &result, &receiptAt)');s=s.replace('if err := ctx.Err(); err != nil {\n\t\t\treturn domain.FaucetTokenCatalogEntry{}, err\n\t\t}\n\t\tif err := tx.Commit(); err != nil {', '''auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "token_create", actor, token.ID, "", receiptAt)
        if auditErr != nil { return domain.FaucetTokenCatalogEntry{}, auditErr }
        if !auditOK { return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict }
        if err := ctx.Err(); err != nil {
            return domain.FaucetTokenCatalogEntry{}, err
        }
        if err := tx.Commit(); err != nil {''');p.write_text(s)
