#!/usr/bin/env python3
"""SCAVIUM Faucet 6563: read-only TESTNET distributor snapshot.

Run on the Faucet VPS as root. No RPC writes, no token transfers, no DB edits.
Reads the live service's admin credential from /proc/<pid>/environ but NEVER prints it.
"""

import argparse
import hashlib
import re
import json
import subprocess
import sys
import urllib.error
import urllib.request
from decimal import Decimal, localcontext
from pathlib import Path

SERVICE = "scavium-faucet"
ADMIN_URL = "http://127.0.0.1:18080/api/v1/admin/wallet"
RPC_URL = "https://rpc.testnet.scavium.network"
EXPECTED_CHAIN_ID = 1987374788
TOKEN_ID = "sctest1"
DEFAULT_BINARY_SHA256 = "56c1793477814d4100582fcb2b5224895375453df700b868e839ab9b8f97ceda"
EXPECTED_SCTEST1_CONTRACT = "0xe8169c2f1285302629a0a99cb852a9f9829047e9"
GAS_LIMIT_ERC20 = 100_000  # current EthSender constant, not an actual estimate


class AuditError(Exception):
    pass


def fetch_json(url, payload=None, bearer=None):
    headers = {"Accept": "application/json"}
    data = None
    if payload is not None:
        data = json.dumps(payload, separators=(",", ":")).encode("utf-8")
        headers["Content-Type"] = "application/json"
    if bearer:
        headers["Authorization"] = "Bearer " + bearer
    req = urllib.request.Request(url, data=data, headers=headers,
                                 method="POST" if payload is not None else "GET")
    try:
        with urllib.request.urlopen(req, timeout=12) as res:
            if res.status != 200:
                raise AuditError("unexpected HTTP status")
            raw = res.read(100_000)
            if len(raw) >= 100_000:
                raise AuditError("response unexpectedly large")
            obj = json.loads(raw)
            if not isinstance(obj, dict):
                raise AuditError("response is not an object")
            return obj
    except urllib.error.HTTPError as ex:
        raise AuditError("HTTP " + str(ex.code) + " from read-only endpoint") from None
    except (urllib.error.URLError, TimeoutError, ValueError, json.JSONDecodeError):
        raise AuditError("read-only endpoint unavailable or returned invalid JSON") from None


def rpc(method, params):
    obj = fetch_json(RPC_URL, {"jsonrpc": "2.0", "id": 1,
                               "method": method, "params": params})
    if "error" in obj or not isinstance(obj.get("result"), str):
        raise AuditError("RPC " + method + " returned an error")
    value = obj["result"]
    if not value.startswith("0x"):
        raise AuditError("RPC " + method + " returned malformed hex")
    try:
        return int(value, 16)
    except ValueError:
        raise AuditError("RPC " + method + " returned invalid hexadecimal") from None


def native(wei):
    with localcontext() as ctx:
        ctx.prec = 78
        return format(Decimal(wei) / Decimal(10**18), "f")


def run(expected_binary_sha256):
    state = subprocess.check_output(
        ["systemctl", "show", SERVICE, "-p", "ActiveState", "--value"],
        text=True, timeout=8).strip()
    pid_text = subprocess.check_output(
        ["systemctl", "show", SERVICE, "-p", "MainPID", "--value"],
        text=True, timeout=8).strip()
    if state != "active" or not pid_text.isdecimal() or int(pid_text) < 2:
        raise AuditError("Faucet service not active")
    pid = int(pid_text)
    proc_exe = str(Path(f"/proc/{pid}/exe").resolve())
    if not proc_exe.startswith("/opt/scavium-faucet/"):
        raise AuditError("service process executable path unexpected")
    with Path(f"/proc/{pid}/exe").open("rb") as handle:
        digest = hashlib.file_digest(handle, "sha256").hexdigest()
    if digest != expected_binary_sha256:
        raise AuditError("running binary SHA256 does not match requested deployed cut")
    raw_env = Path(f"/proc/{pid}/environ").read_bytes()
    env = {}
    for item in raw_env.split(b"\0"):
        if b"=" in item:
            k, val = item.split(b"=", 1)
            if k in (b"SCAVIUM_FAUCET_ADMIN_TOKEN", b"SCAVIUM_FAUCET_CHAIN_ID", b"SCAVIUM_FAUCET_DRY_RUN"):
                env[k] = val
    secret = env.get(b"SCAVIUM_FAUCET_ADMIN_TOKEN", b"").decode("utf-8", "strict")
    if not secret:
        raise AuditError("admin token not present in live process environment; do not print credentials")
    wallet = fetch_json(ADMIN_URL, bearer=secret)
    # Drop secret references immediately after authenticated read.
    del secret, raw_env, env

    if not wallet.get("enabled") or wallet.get("status") != "ok":
        raise AuditError("admin wallet is disabled or degraded")
    address = wallet.get("address", "")
    if not isinstance(address, str) or len(address) != 42 or not address.startswith("0x"):
        raise AuditError("admin wallet returned invalid distributor address")
    try:
        int(address[2:], 16)
    except ValueError:
        raise AuditError("admin wallet returned non-hex address") from None

    native_balance_str = wallet.get("native_balance_wei")
    if not isinstance(native_balance_str, str) or not native_balance_str.isdecimal():
        raise AuditError("admin wallet returned invalid native balance")
    native_balance = int(native_balance_str)

    tokens = wallet.get("tokens", [])
    found = [t for t in tokens if isinstance(t, dict) and t.get("token_id") == TOKEN_ID]
    if len(found) != 1:
        raise AuditError("SCTEST1 missing or duplicated in admin wallet runtime")
    token = found[0]
    if token.get("type") != "erc20" or token.get("status") != "ok":
        raise AuditError("SCTEST1 is not a healthy ERC20 in wallet runtime")
    contract = token.get("address", "")
    erc_balance_str = token.get("balance_wei")
    if not isinstance(contract, str) or len(contract) != 42 or not contract.startswith("0x"):
        raise AuditError("invalid SCTEST1 contract address")
    if not isinstance(erc_balance_str, str) or not erc_balance_str.isdecimal():
        raise AuditError("SCTEST1 balance unavailable")
    try:
        int(contract[2:], 16)
    except ValueError:
        raise AuditError("invalid SCTEST1 contract hex") from None
    erc_balance = int(erc_balance_str)
    if contract.lower() != EXPECTED_SCTEST1_CONTRACT:
        raise AuditError("SCTEST1 contract differs from previously verified TESTNET contract")

    chain_id = rpc("eth_chainId", [])
    gas_price = rpc("eth_gasPrice", [])
    rpc_native_balance = rpc("eth_getBalance", [address, "latest"])
    data = "0x70a08231" + address[2:].lower().rjust(64, "0")
    rpc_erc_balance = rpc("eth_call", [{"to": contract, "data": data}, "latest"])
    if chain_id != EXPECTED_CHAIN_ID:
        raise AuditError("RPC chain ID differs from SCAVIUM TESTNET")

    balances_consistent = (
        native_balance == rpc_native_balance and erc_balance == rpc_erc_balance)
    return {
        "status": "READ_ONLY_PASS" if balances_consistent else "INCONCLUSIVE_RPC_BALANCE_DISAGREEMENT",
        "service_active": True, "pid": pid,
        "running_binary_sha256": digest,
        "chain_id": chain_id, "expected_chain_id": EXPECTED_CHAIN_ID,
        "distributor_address": address,
        "native_balance_wei": str(native_balance),
        "native_balance_scv_assuming_18_decimals": native(native_balance),
        "sctest1_contract": contract,
        "sctest1_balance_raw": str(erc_balance),
        "sctest1_balance_18_decimals": native(erc_balance),
        "balances_match_independent_rpc": balances_consistent,
        "suggested_legacy_gas_price_wei": str(gas_price),
        "erc20_sender_gas_limit": GAS_LIMIT_ERC20,
        "one_claim_gas_ceiling_at_suggested_price_wei": str(gas_price * GAS_LIMIT_ERC20),
        "two_claims_gas_ceiling_at_suggested_price_wei": str(gas_price * GAS_LIMIT_ERC20 * 2),
        "two_claims_three_times_buffer_scv_assuming_18_decimals": native(gas_price * GAS_LIMIT_ERC20 * 2 * 3),
        "gas_estimate_disclaimer": "illustrative; gas price may change; no deposit recommendation; not a gas reservation",
        "operations": ["GET admin wallet (loopback)", "eth_chainId", "eth_gasPrice", "eth_getBalance", "eth_call balanceOf"],
        "remote_side_effects": False,
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expected-sha256", default=DEFAULT_BINARY_SHA256,
                        help="expected SHA256 of active Faucet process (default: deployed TESTNET 6562)")
    args = parser.parse_args()
    if not re.fullmatch(r"[0-9a-f]{64}", args.expected_sha256):
        print(json.dumps({"status": "INCONCLUSIVE", "reason": "invalid expected SHA256",
                          "remote_side_effects": False}, indent=2))
        sys.exit(1)
    try:
        print(json.dumps(run(args.expected_sha256), indent=2, sort_keys=True))
    except (AuditError, OSError, subprocess.SubprocessError, UnicodeError) as err:
        # Never render env/HTTP bodies/headers or exception traces.
        if isinstance(err, AuditError):
            reason = str(err)
        else:
            reason = "local service or process inspection unavailable"
        print(json.dumps({"status": "INCONCLUSIVE", "reason": reason,
                          "remote_side_effects": False}, indent=2))
        sys.exit(1)
