#!/usr/bin/env python3
"""Read-only inspection of a specific campaign in the active TESTNET SQLite DB.

No network, no mutations, no signatures, no challenge IDs and no WAL cleanup.
Run on the actual Faucet VPS; never infer a missing campaign from Wallet UI alone.
"""
import argparse
import json
import os
from pathlib import Path
import sqlite3
import sys


def inspect(db_path, pid, campaign_id, token_id):
    path = Path(db_path).resolve(strict=True)
    if not path.is_file() or path.is_symlink():
        raise RuntimeError("database is not a regular file")
    process = Path("/proc") / str(pid)
    if not process.is_dir():
        raise RuntimeError("service process not found")
    targets = []
    fd_dir = process / "fd"
    for fd in fd_dir.iterdir():
        try:
            target = Path(os.readlink(fd))
        except (OSError, ValueError):
            continue
        if str(target).endswith(" (deleted)"):
            continue
        if target in (path, Path(str(path) + "-wal"), Path(str(path) + "-shm")):
            targets.append(str(target))
    if not targets:
        raise RuntimeError("SQLite path not confirmed in active service file descriptors")
    # mode=ro reads the current WAL snapshot; immutable=1 would silently skip
    # uncheckpointed WAL and is forbidden for this operational check.
    uri = path.as_uri() + "?mode=ro"
    conn = sqlite3.connect(uri, uri=True, timeout=5.0, isolation_level=None)
    try:
        conn.execute("PRAGMA query_only=ON")
        if conn.execute("PRAGMA query_only").fetchone()[0] != 1:
            raise RuntimeError("query_only was not enabled")
        conn.execute("BEGIN")
        try:
            tables = {r[0] for r in conn.execute("SELECT name FROM sqlite_master WHERE type='table'")}
            required = {"campaigns", "faucet_tokens", "admin_audit_logs", "owner_campaign_request_results"}
            if not required.issubset(tables):
                raise RuntimeError("campaign/audit/receipt tables missing: " + ",".join(sorted(required-tables)))
            # Never include owner address, signed proof, request key or stored
            # receipt JSON in printed output.
            campaign = conn.execute(
                "SELECT id,token_id,scope,budget_wei,enabled,created_at,updated_at "
                "FROM campaigns WHERE id=? LIMIT 2", (campaign_id,)
            ).fetchall()
            token = conn.execute(
                "SELECT id,enabled,owner_address FROM faucet_tokens WHERE id=? LIMIT 2", (token_id,)
            ).fetchall()
            audit = conn.execute(
                "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target=?", (campaign_id,)
            ).fetchone()[0]
            # The receipt is correlated by the canonical campaign ID inside
            # its sealed result JSON, not by inspecting any secret request key.
            try:
                receipt = conn.execute(
                    "SELECT COUNT(*) FROM owner_campaign_request_results "
                    "WHERE json_valid(result_json)=1 AND "
                    "(json_extract(result_json,'$.id')=? OR json_extract(result_json,'$.ID')=?)",
                    (campaign_id,campaign_id)
                ).fetchone()[0]
            except sqlite3.DatabaseError:
                receipt = None  # inconclusive, never read this as zero
            result = {
                "status": "READ_ONLY_PASS", "active_db_verified": True,
                "mode": "read_only_wal_aware", "active_process_pid": pid,
                "campaign_id": campaign_id, "campaign_count": len(campaign),
                "campaign": [{"id": row[0], "token_id": row[1], "scope": row[2],
                              "budget_wei": str(row[3]), "enabled": bool(row[4]),
                              "created_at":row[5], "updated_at":row[6]} for row in campaign],
                "token_id": token_id, "token_count": len(token),
                "token_enabled": bool(token[0][1]) if len(token)==1 else None,
                "token_has_owner": bool(token[0][2]) if len(token)==1 else None,
                "campaign_create_audit_count": audit,
                "campaign_receipt_count": receipt,
                "definitively_absent_in_snapshot": len(campaign)==0 and audit==0 and receipt==0,
            }
        finally:
            conn.execute("ROLLBACK")  # read-only snapshot end, no writes
        return result
    finally:
        conn.close()


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--db", required=True)
    ap.add_argument("--pid", required=True, type=int)
    ap.add_argument("--campaign-id", default="sctest1-pilot-01")
    ap.add_argument("--token-id", default="sctest1")
    a = ap.parse_args(argv)
    try:
        print(json.dumps(inspect(a.db,a.pid,a.campaign_id,a.token_id), sort_keys=True, indent=2))
        return 0
    except (OSError,sqlite3.Error,RuntimeError,ValueError) as e:
        print(json.dumps({"status":"INCONCLUSIVE", "reason": str(e), "remote_writes": False}, indent=2))
        return 2


if __name__ == "__main__":
    sys.exit(main())
