-- A fresh keyed campaign-disable receipt binds all persisted campaign fields.
-- Historical receipts keep an empty digest and their previous replay guards.
ALTER TABLE admin_campaign_mutation_results ADD COLUMN campaign_snapshot_sha256 TEXT NOT NULL DEFAULT '';
