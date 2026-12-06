#!/usr/bin/env python3
"""Read-only PX5.1 role credential check on the Faucet VPS. Never prints secrets."""
import http.client
import secrets
import sys
from pathlib import Path

ENV = Path('/etc/scavium-faucet/scavium-faucet.env')
ROLE_KEYS = {
    'admin': 'SCAVIUM_FAUCET_ADMIN_TOKEN',
    'operator': 'SCAVIUM_FAUCET_ADMIN_OPERATOR_TOKEN',
    'viewer': 'SCAVIUM_FAUCET_ADMIN_VIEWER_TOKEN',
}
values = {}
for line in ENV.read_text(encoding='utf-8').splitlines():
    line = line.strip()
    if not line or line.startswith('#') or '=' not in line:
        continue
    key, value = line.split('=', 1)
    key, value = key.strip(), value.strip()
    if key in ROLE_KEYS.values():
        if len(value) >= 2 and value[0] == value[-1] and value[0] in ("'", '"'):
            value = value[1:-1]
        values[key] = value

def get_code(token=None):
    connection = http.client.HTTPConnection('127.0.0.1', 18080, timeout=10)
    headers = {'Host': 'faucet.testnet.scavium.network'}
    if token is not None:
        headers['Authorization'] = 'Bearer ' + token
    try:
        connection.request('GET', '/api/v1/admin/runtime', headers=headers)
        response = connection.getresponse()
        response.read(1024)
        return response.status
    finally:
        connection.close()

configured = {role: values.get(key, '') for role, key in ROLE_KEYS.items()}
for role in ROLE_KEYS:
    print(f'{role}: {"CONFIGURADO" if configured[role] else "NO CONFIGURADO"}')

present = [value for value in configured.values() if value]
if len(present) != len(set(present)):
    sys.exit('FAIL: credenciales duplicadas entre roles')

checks = [("sin credenciales", None, 401)]
if configured['admin']:
    checks.append(('admin GET', configured['admin'], 200))
else:
    sys.exit('PENDIENTE: falta credencial administrativa')

bad = secrets.token_hex(32)
while bad in present:
    bad = secrets.token_hex(32)
checks.append(('credencial incorrecta', bad, 401))
for role in ('operator', 'viewer'):
    if configured[role]:
        checks.append((role + ' GET', configured[role], 200))

for name, token, expected in checks:
    actual = get_code(token)
    print(f'{name}: HTTP {actual} (esperado {expected})')
    if actual != expected:
        sys.exit('FAIL: autenticacion/lectura de roles no coincide')

if not configured['operator'] or not configured['viewer']:
    print('PASS parcial: autenticacion comprobada; separacion operativa de roles PENDIENTE')
else:
    print('PASS lecturas: tres roles autenticados; permisos de escritura requieren prueba focal sin mutaciones')
