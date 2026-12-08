#!/usr/bin/env python3
"""SCAVIUM Faucet: owner campaigns HTTP 503 triage, read-only, no credentials.

Designed for the 6558 source / 6524 live-binary split. Does not use signed
Wallet challenges, modify SQLite or send requests to mutating endpoints.
"""
import argparse
import datetime as dt
import json
import re
import sqlite3
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

OWNER = "0x22D35D752A4204CC58E3FA93E944A8cceD35c310"
REQUIRED_CAMPAIGN = {
    "id", "name", "token_id", "scope", "budget_wei", "enabled",
    "starts_at", "ends_at", "owner_address", "created_at", "updated_at"
}
REQUIRED_TOKEN = {"id", "owner_address"}


def inspect_http(api):
    api = api.rstrip("/")
    print("=== HTTP: endpoints locales SIN bearer ni wallet proof ===")
    for path in ("/health", "/api/v1/version", "/api/v1/wallet/campaigns"):
        req = urllib.request.Request(api + path, method="GET")
        try:
            with urllib.request.urlopen(req, timeout=7) as res:
                status, raw = res.status, res.read(8192)
        except urllib.error.HTTPError as ex:
            status, raw = ex.code, ex.read(8192)
        except Exception as ex:
            print("{} -> CONEXION FALLIDA: {}".format(path, type(ex).__name__))
            continue
        try:
            body = json.loads(raw)
        except (ValueError, UnicodeDecodeError):
            body = {}
        code = ""
        if isinstance(body, dict):
            if isinstance(body.get("error"), dict):
                code = body["error"].get("code", "")
            elif isinstance(body.get("body"), dict):
                if isinstance(body["body"].get("error"), dict):
                    code = body["body"]["error"].get("code", "")
            if not code:
                code = body.get("code", "")
        print("{} -> HTTP {}{}".format(path, status, " | codigo=" + str(code) if code else ""))
        if path.endswith("/wallet/campaigns"):
            if status == 400:
                print("  RAMA: servicio owner-campaign presente; sin prueba firmada corresponde 400. El 503 real podria venir de proof o SQLite.")
            elif status == 503:
                print("  RAMA: 503 ANTES de procesar owner/proof; probable capacidad no disponible o fallo anterior a validar parametros.")
            elif status == 401:
                print("  RAMA: autenticacion anticipada en binario desplegado (revisar version), sin enviar credenciales.")
            else:
                print("  RAMA: respuesta no esperada en el codigo fuente 6558; verificar version del binario desplegado.")


def parse_time(value):
    if not isinstance(value, str) or not value:
        raise ValueError("empty datetime")
    text = value.replace("Z", "+00:00")
    obj = dt.datetime.fromisoformat(text)
    if obj.tzinfo is None:
        raise ValueError("datetime without timezone")
    return obj


def inspect_db(file, owner):
    print("=== SQLite: esquema y SELECT de owner, sin modificar datos ===")
    path = Path(file).expanduser().resolve()
    if not path.is_file():
        print("ERROR: SQLite indicada no existe o no es un archivo")
        return False
    uri = "file:" + urllib.parse.quote(str(path), safe="/") + "?mode=ro"
    try:
        db = sqlite3.connect(uri, uri=True, timeout=2)
        db.execute("PRAGMA query_only=ON")
        db.execute("PRAGMA busy_timeout=1000")
        try:
            result = {}
            for table, wanted in (("campaigns", REQUIRED_CAMPAIGN), ("faucet_tokens", REQUIRED_TOKEN)):
                columns = {row[1] for row in db.execute('PRAGMA table_info("' + table + '")')}
                missing = sorted(wanted - columns)
                result[table] = not missing
                print("{}: {}".format(table, "columnas requeridas PRESENTES" if not missing else "FALTAN " + ", ".join(missing)))
            if not all(result.values()):
                print("RAMa: esquema incompleto o migracion ausente; NO alterar la DB sin plan/backup.")
                return False
            query = """SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at
                FROM campaigns WHERE lower(owner_address) = lower(?)
                AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id
                AND lower(faucet_tokens.owner_address) = lower(?))
                ORDER BY unixepoch(substr(created_at, 1, 19) ||
                CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC,
                CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE
                substr(substr(created_at, instr(created_at, '.') + 1,
                length(created_at) - instr(created_at, '.') -
                CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9)
                END DESC, id ASC LIMIT ? OFFSET ?"""
            rows = db.execute(query, (owner, owner, 100, 0)).fetchall()
            print("SELECT equivalente al handler: PASS | campanas visibles para owner: {}".format(len(rows)))
            issues = 0
            for row in rows:
                _, _, _, scope, budget, enabled, starts, ends, address, created, updated = row
                try:
                    start = parse_time(starts) if starts is not None else None
                    end = parse_time(ends) if ends is not None else None
                    created = parse_time(created)
                    updated = parse_time(updated)
                    if created > updated or enabled not in (0, 1):
                        raise ValueError("lifecycle")
                    if scope not in ("public", "invite", "allowlist"):
                        raise ValueError("scope")
                    if enabled == 1 and start and end and start >= end:
                        raise ValueError("campaign window")
                    if budget not in ("", None) and (not re.fullmatch(r"0|[1-9][0-9]*", str(budget))):
                        raise ValueError("budget")
                    if address and not re.fullmatch(r"0x[0-9a-fA-F]{40}", address):
                        raise ValueError("owner")
                except (ValueError, TypeError):
                    issues += 1
            print("Validacion estructural basica de filas: {}".format("PASS" if not issues else str(issues) + " fila(s) sospechosas"))
            if issues:
                print("AVISO: no imprimir ni editar registros; revisar con backup y auditoria.")
            return issues == 0
        finally:
            db.close()
    except sqlite3.Error as ex:
        print("SQLITE ERROR: {}".format(str(ex).replace(str(path), "<DB>")))
        return False


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--api", default="http://127.0.0.1:18080", help="API localhost")
    ap.add_argument("--db", help="Ruta a SQLite para SELECT read-only (opcional)")
    ap.add_argument("--owner", default=OWNER, help="Direccion publica para filtrar campanas")
    args = ap.parse_args(argv)
    if not re.fullmatch(r"0x[0-9a-fA-F]{40}", args.owner):
        ap.error("--owner requiere direccion 0x de 40 digitos")
    parsed = urllib.parse.urlsplit(args.api)
    if parsed.scheme != "http" or parsed.hostname not in ("127.0.0.1", "localhost") or parsed.username or parsed.password or parsed.query or parsed.fragment:
        ap.error("--api debe ser http://127.0.0.1:<puerto> (solo localhost)")
    print("SCAVIUM 6559 diagnostico seguro - solo GET/SELECT; sin firma ni credenciales")
    inspect_http(args.api)
    if args.db:
        inspect_db(args.db, args.owner)
    else:
        print("SQLite OMITIDA: pasar --db /ruta/privada/faucet.sqlite para evaluar almacenamiento local sin revelar su contenido")
    print("FIN: ninguna solicitud de aprobacion, challenge o mutacion ejecutada")
    return 0

if __name__ == "__main__":
    sys.exit(main())
