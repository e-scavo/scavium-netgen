-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_no_delete_6488_16
BEFORE DELETE ON operator_sending_quarantine_6488_16
BEGIN SELECT RAISE(ABORT, 'operator quarantine evidence immutable'); END;
