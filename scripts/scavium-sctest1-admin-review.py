#!/usr/bin/env python3
"""SCTEST1: read-only two-RPC + registration validation; optional supervised approval.

No keys/secrets are persisted. Python 3 standard library only.
This is a supervised TESTNET acceptance helper, not a general token approval tool.
"""
import argparse
import getpass
import hashlib
import json
import sys
import urllib.error
import urllib.request
import uuid
from urllib.parse import quote

CHAIN_ID = 1987374788
CONTRACT = '0xe8169c2f1285302629a0a99cb852a9f9829047e9'
OWNER = '0x22d35d752a4204cc58e3fa93e944a8cced35c310'
RUNTIME_SHA256 = 'c20616e0acc329e5cb25fcae8da70a4fc7b03fd43467b75e79b458b2cb740240'
REGISTRATION_TOKEN_ID = 'sctest1'
TOKEN_NAME = 'SCAVIUM Test Token 1'
TOKEN_SYMBOL = 'SCTEST1'
TOKEN_DECIMALS = 18
AMOUNT_WEI = 10**18
DAILY_BUDGET_WEI = 10 * 10**18  # 10 SCTEST1/day, per existing pending registration
RPC_URLS = ('https://r01.testnet.scavium.network', 'https://r02.testnet.scavium.network')
API_ROOT = 'http://127.0.0.1:18080'

class CheckError(Exception):
    pass

def require(condition, detail):
    if not condition:
        raise CheckError(detail)

def json_http(url, *, data=None, headers=None, timeout=15):
    req = urllib.request.Request(
        url,
        data=json.dumps(data).encode('utf-8') if data is not None else None,
        headers={'Accept': 'application/json', **({'Content-Type': 'application/json'} if data is not None else {}), **(headers or {})},
        method='POST' if data is not None else 'GET',
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout) as response:
            raw = response.read(2_000_000)
            status = response.status
    except urllib.error.HTTPError as ex:
        # Never echo any credentials, request headers, or response internals.
        raise CheckError(f'HTTP {ex.code} en {url}: revisar credencial, rol o capacidad del backend') from None
    except (urllib.error.URLError, TimeoutError, OSError) as ex:
        raise CheckError(f'Fallo de conectividad en {url}: {type(ex).__name__}') from None
    try:
        return status, json.loads(raw)
    except (ValueError, UnicodeDecodeError):
        raise CheckError(f'Respuesta no JSON en {url}') from None

def rpc(url, method, params):
    status, obj = json_http(url, data={'jsonrpc': '2.0', 'id': 1, 'method': method, 'params': params})
    require(status == 200 and isinstance(obj, dict), f'{url}: respuesta JSON-RPC inválida')
    require('error' not in obj and isinstance(obj.get('result'), str), f'{url}: {method} no respondió un valor válido')
    return obj['result']

def contract_call(url, selector):
    return rpc(url, 'eth_call', [{'to': CONTRACT, 'data': selector}, 'latest'])

def abi_number(result):
    require(isinstance(result, str) and result.startswith('0x') and len(result) >= 66, 'ABI numérico inválido')
    return int(result[2:66], 16)

def abi_string(result):
    require(isinstance(result, str) and result.startswith('0x'), 'ABI string inválido')
    raw = bytes.fromhex(result[2:])
    require(len(raw) >= 96, 'ABI string demasiado corto')
    offset = int.from_bytes(raw[:32], 'big')
    require(0 <= offset <= len(raw)-32 and offset % 32 == 0, 'Offset ABI string inválido')
    length = int.from_bytes(raw[offset:offset+32], 'big')
    require(0 <= length <= 2048 and offset + 32 + length <= len(raw), 'Largo ABI string inválido')
    return raw[offset+32:offset+32+length].decode('utf-8')

def rpc_snapshot(url):
    chain = int(rpc(url, 'eth_chainId', []), 16)
    require(chain == CHAIN_ID, f'{url}: chainId incorrecto ({chain})')
    code = rpc(url, 'eth_getCode', [CONTRACT, 'latest'])
    require(code.startswith('0x') and len(code) > 2 and len(code) % 2 == 0, f'{url}: contrato sin código')
    codehash = hashlib.sha256(bytes.fromhex(code[2:])).hexdigest()
    require(codehash == RUNTIME_SHA256, f'{url}: SHA256 del bytecode no coincide con Wallet')
    owner_hex = contract_call(url, '0x8da5cb5b')  # owner()
    require(owner_hex.startswith('0x') and len(owner_hex) >= 66, f'{url}: owner() inválido')
    owner = '0x' + owner_hex[-40:].lower()
    require(owner == OWNER, f'{url}: owner() no coincide')
    name = abi_string(contract_call(url, '0x06fdde03'))  # name()
    symbol = abi_string(contract_call(url, '0x95d89b41'))  # symbol()
    decimals = abi_number(contract_call(url, '0x313ce567'))  # decimals()
    require(name == TOKEN_NAME, f'{url}: name() no coincide')
    require(symbol == TOKEN_SYMBOL, f'{url}: symbol() no coincide')
    require(decimals == TOKEN_DECIMALS, f'{url}: decimals() no coincide')
    return dict(chain=chain, sha256=codehash, owner=owner, name=name, symbol=symbol, decimals=decimals)

def reg_field(record, key):
    # The current API emits Go-exported JSON field names.
    return record.get(key, record.get(key[0].lower()+key[1:]))

def get_registration(auth_headers):
    status, obj = json_http(API_ROOT+'/api/v1/admin/token-registrations?status=pending', headers=auth_headers)
    require(status == 200 and isinstance(obj, dict), 'Listado administrativo inválido')
    regs = obj.get('registrations')
    require(isinstance(regs, list), 'Listado de registros inválido')
    candidates = [r for r in regs if isinstance(r, dict) and str(reg_field(r, 'TokenID')).lower() == REGISTRATION_TOKEN_ID]
    require(len(candidates) == 1, f'Se esperaba un registro pending de {REGISTRATION_TOKEN_ID}; encontrados: {len(candidates)}')
    reg = candidates[0]
    require(str(reg_field(reg, 'Status')).lower() == 'pending', 'El registro ya no está pending')
    require(str(reg_field(reg, 'Address')).lower() == CONTRACT, 'Contrato del registro no coincide')
    require(str(reg_field(reg, 'OwnerAddress')).lower() == OWNER, 'Owner del registro no coincide')
    require(reg_field(reg, 'Name') == TOKEN_NAME, 'Nombre del registro no coincide')
    require(reg_field(reg, 'Symbol') == TOKEN_SYMBOL, 'Símbolo del registro no coincide')
    require(str(reg_field(reg, 'Type')).lower() == 'erc20', 'Tipo del registro no es erc20')
    require(int(reg_field(reg, 'Decimals')) == TOKEN_DECIMALS, 'Decimales del registro no coinciden')
    require(int(reg_field(reg, 'AmountWei')) == AMOUNT_WEI, 'AmountWei del registro no coincide')
    daily_raw = reg_field(reg, 'DailyBudgetWei')
    require(isinstance(daily_raw, (int, str)) and str(daily_raw).isdigit(),
            'DailyBudgetWei del registro es inválido')
    daily = int(daily_raw)
    require(daily == DAILY_BUDGET_WEI,
            f'DailyBudgetWei distinto: registro={daily} ({daily // 10**TOKEN_DECIMALS} SCTEST1), '
            f'esperado={DAILY_BUDGET_WEI} ({DAILY_BUDGET_WEI // 10**TOKEN_DECIMALS} SCTEST1)')
    print('PASS Presupuesto diario:', daily, 'unidades base =', daily // 10**TOKEN_DECIMALS, 'SCTEST1')
    reg_id = reg_field(reg, 'ID')
    require(isinstance(reg_id, str) and reg_id.startswith('tokreg_') and len(reg_id) < 120, 'ID de registro inesperado')
    return reg_id

def main():
    parser = argparse.ArgumentParser(description='Verificación/aceptación manual SCTEST1 en Testnet')
    parser.add_argument('--approve', action='store_true', help='Habilitar aprobación SOLO tras preflight y confirmación textual')
    args = parser.parse_args()
    print('SCTEST1 | preflight de solo lectura sobre 2 RPC + registro Faucet')
    print('API local:', API_ROOT, '— ejecutar en la VPS Faucet')
    snapshots = []
    for url in RPC_URLS:
        snapshot = rpc_snapshot(url)
        snapshots.append(snapshot)
        print('PASS RPC:', url, '| chainId', snapshot['chain'], '| nombre', snapshot['name'], '| símbolo', snapshot['symbol'])
    require(snapshots[0] == snapshots[1], 'Las respuestas de los RPC no concuerdan')
    print('PASS Código SHA256:', RUNTIME_SHA256)
    print('PASS Propietario declarado por owner():', OWNER)
    print('Nota: owner() concuerda, pero no sustituye la política integral de autorización SCAVIUM.')
    token = getpass.getpass('Pegá el Bearer ADMIN (sin Bearer, no se mostrará): ').strip()
    require(bool(token), 'Bearer vacío')
    headers = {'Authorization': 'Bearer ' + token}
    reg_id = get_registration(headers)
    print('PASS Registro pending:', reg_id, '| token', REGISTRATION_TOKEN_ID)
    print('Límites registrados y comprobados: 1 SCTEST1 por reclamo, 10 SCTEST1 de presupuesto diario.')
    print('PREFLIGHT PASS — no se modificó ningún estado.')
    if not args.approve:
        print('Para aprobar, repetí con --approve. No usar Create token ni registrar de nuevo.')
        return
    print('ATENCIÓN: APROBAR puede PUBLICAR y HABILITAR el token en el Faucet.')
    print('No crea reservas ERC-20 ni transfiere tokens al saldo del Faucet.')
    response = input('Escribí exactamente APROBAR SCTEST1 PRESUPUESTO 10 para continuar: ').strip()
    require(response == 'APROBAR SCTEST1 PRESUPUESTO 10', 'Confirmación cancelada; ningún cambio realizado')
    idem = 'sctest1-manual-review-' + uuid.uuid4().hex
    print('Idempotency-Key (conservar si hay respuesta incierta):', idem)
    body = {'status': 'approved', 'reason': 'Revision administrativa supervisada de SCTEST1 en SCAVIUM Testnet, con preflight on-chain'}
    status, obj = json_http(API_ROOT+'/api/v1/admin/token-registrations/'+quote(reg_id, safe='')+'/review', data=body, headers={**headers, 'Idempotency-Key': idem})
    require(status == 200 and isinstance(obj, dict), 'Aprobación sin respuesta 200 JSON')
    require(str(reg_field(obj, 'Status')).lower() == 'approved', 'El backend no devolvió estado approved')
    print('APROBADO:', reg_id, '|', str(reg_field(obj, 'Status')))
    status, data = json_http(API_ROOT+'/api/v1/tokens')
    require(status == 200 and isinstance(data, dict), 'GET /api/v1/tokens no devolvió 200 JSON')
    entries = data.get('tokens', [])
    require(isinstance(entries, list), 'Formato de catálogo inesperado')
    found = [item for item in entries if isinstance(item, dict) and str(item.get('token_id', item.get('id', item.get('ID', '')))).lower() == REGISTRATION_TOKEN_ID]
    if found:
        print('PUBLICACIÓN VERIFICADA en catálogo:', REGISTRATION_TOKEN_ID)
    else:
        print('AVISO: revisión approved, pero todavía no se observó SCTEST1 en el catálogo público.')
        print('No repetir la aprobación. Investigar sincronización/habilitación antes de campañas.')

if __name__ == '__main__':
    try:
        main()
    except (CheckError, ValueError, UnicodeError) as err:
        print('DETENIDO:', err, file=sys.stderr)
        print('Sin reintentos automáticos ni peticiones de aprobación adicionales.', file=sys.stderr)
        sys.exit(1)
    except KeyboardInterrupt:
        print('\nCancelado por operador', file=sys.stderr)
        sys.exit(130)
