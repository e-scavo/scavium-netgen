-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_no_update_6488_16
BEFORE UPDATE ON operator_sending_quarantine_6488_16
BEGIN SELECT RAISE(ABORT, 'operator quarantine evidence immutable'); END;
