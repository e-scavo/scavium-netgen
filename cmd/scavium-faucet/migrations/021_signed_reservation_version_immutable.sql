-- migration:single-statement
-- Iter2582: reserve semantics are chosen at INSERT and may never be rewritten.
-- In particular, upgrading a legacy row to version 1 does not retroactively
-- certify its historical payload, and downgrading a new row to version 0 must
-- never bypass signed-payout validation. This guard is enforced by SQLite,
-- including direct SQL callers and other processes.
CREATE TRIGGER IF NOT EXISTS requests_signed_reservation_version_immutable_2582
BEFORE UPDATE OF signed_payout_reservation_version ON requests
FOR EACH ROW
WHEN NEW.signed_payout_reservation_version <> OLD.signed_payout_reservation_version
BEGIN
    SELECT RAISE(ABORT, 'signed payout reservation version is immutable');
END;
