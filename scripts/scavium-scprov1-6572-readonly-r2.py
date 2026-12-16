#!/usr/bin/env python3
"""Independent read-only evidence: SCAVIUM Faucet 6572 / SCPROV1, r2.
Exit 0: complete; 1: failure; 2: current evidence passes, historical state pending.
"""
import argparse
import hashlib
import json
import re
import sqlite3
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

TOKEN = "sctest-provisional-1"
CAMPAIGN = "scprov1-pilot-1"
OWNER = "0x22d35d752a4204cc58e3fa93e944a8cced35c310"
CONTRACT = "0x5bd9c106c62c47c19b61613e03e38ab952ef765e"
DISTRIBUTOR = "0x5fa808ad3c53c8b7554bcc033f0e10c2b039bbd4"
REGISTRATION = "tokreg_3207f1a783d9bbc0367e100e1594dcb4"
CHAIN = 1987374788
CREATE_KEY = "wallet-1e72644089405ae5b796487ca8533882"
ENABLE_KEY = "wallet-ee8f5e0eff9ca7f422ea4d1d29ddaee9"
DEPOSITS = {
    "0x277bfe95d34d1925eb81f8d9c723e160fdb63335621fb544cefd163b0052d8b8": (
        "erc20", 10**18, 9414811,
        "0xe90cb5b873268942a1b97aa5d6cc20e6be9b11b5c0e175462aecd20e99210122"),
    "0x3a9cf1d64306634ef3f5cd8d54397818a976ef3ffb500dfcbb06ced333c0fc22": (
        "scv", 600000000, 9417938,
        "0xcf7948a7346829a5a23dc7f98b1112379733ea53fe888faa7ce575bcedb5667a"),
}
AUTH_BLOCK = 9419950
AUTH_HASH = "0xa17c6b8ff456d4c613746ef8123ebb528b13cb5a92ce9eef7a006dc4e36211e7"
BAL_BLOCK = 9419951
BAL_HASH = "0x1e6593a59e954a675e19a85f8b7dd32e1fae17707edb0ea1fd3dbf43a5ec71f1"
PRE_REV = "sha256:ee26b08458bf75de3b6c22e00c21b131e7cb75af1bda6e28adf44d308121b684"
POST_REV = "sha256:68543ef90cfddf64d2bcad8acbd05de25cc890a26785cb72d2b3b52f51fe3d8d"
BASE_FIELDS = "protocol audience chain_id owner_address operation resource_type resource_id request_key token_id registration_id token_contract token_type decimals amount_wei daily_budget_wei".split()
TRANSFER_TOPIC = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
CHECKS = 0

def check(ok, label):
    global CHECKS
    if not ok:
        raise RuntimeError(label)
    CHECKS += 1
    print(label + ": PASS", flush=True)

def lp1(fields):
    out = bytearray(b"SCAVIUM-FAUCET-INTENT-LP1\n")
    for k in sorted(fields):
        for v in (k, fields[k]):
            if not isinstance(v, str):
                raise ValueError("LP1 non-string field")
            b = v.encode("utf-8")
            out.extend(str(len(b)).encode("ascii") + b":" + b)
    return bytes(out)

def digest(fields):
    return hashlib.sha256(lp1(fields)).hexdigest()

def time_ns(t):
    m = re.fullmatch(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?Z", t)
    if not m:
        raise ValueError("invalid RFC3339Nano timestamp")
    sec = int(datetime.strptime(m[1], "%Y-%m-%dT%H:%M:%S").replace(tzinfo=timezone.utc).timestamp())
    return sec * 10**9 + int((m[2] or "").ljust(9, "0"))

def read_db(db, verbose=True):
    con = sqlite3.connect(Path(db).resolve().as_uri() + "?mode=ro", uri=True, timeout=15)
    con.row_factory = sqlite3.Row
    con.execute("PRAGMA query_only=ON")
    con.execute("BEGIN")
    def rows(q, p=()):
        return [dict(x) for x in con.execute(q, p)]
    def one(q, p=()):
        r = rows(q, p)
        if len(r) != 1:
            raise RuntimeError("expected exactly one row")
        return r[0]
    def require(ok, label):
        if verbose:
            check(ok, label)
        elif not ok:
            raise RuntimeError(label)
    try:
        require(con.execute("PRAGMA integrity_check").fetchall()[0][0] == "ok", "SQLite integrity")
        t = one("SELECT * FROM faucet_tokens WHERE id=?", (TOKEN,))
        c = one("SELECT * FROM campaigns WHERE id=?", (CAMPAIGN,))
        mt = one("SELECT * FROM owner_lifecycle_tokens_6572 WHERE token_id=?", (TOKEN,))
        mc = one("SELECT * FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?", (CAMPAIGN,))
        require(t["enabled"] == 1 and t["token_address"].lower() == CONTRACT
                and t["owner_address"].lower() == OWNER and int(t["amount_wei"]) == 10**18
                and int(t["daily_budget_wei"]) == 10**18
                and mt["state"] == "enabled" and mt["generation"] == 2 and mt["held"] == 0
                and mt["approval_audit_id"] == 15 and mt["registration_id"] == REGISTRATION
                and mt["authority_mechanism"] == "owner()" and mt["chain_id"] == str(CHAIN),
                "Token enabled and generation 2")
        require(c["enabled"] == 0 and c["token_id"] == TOKEN
                and c["owner_address"].lower() == OWNER and int(c["budget_wei"]) == 2*10**18
                and mc["state"] == "draft" and mc["generation"] == 1 and mc["held"] == 0
                and mc["token_id"] == TOKEN and mc["owner_address"] == OWNER,
                "Campaign draft, disabled, generation 1")
        require(not rows("SELECT id FROM requests WHERE token_id=? OR campaign_id=?", (TOKEN, CAMPAIGN)),
                "No SCPROV1 claims")
        require(not rows("SELECT claim_id FROM owner_campaign_funding_claims_6562 WHERE campaign_id=?", (CAMPAIGN,)),
                "No SCPROV1 reserves or spend")
        ds = rows("SELECT * FROM owner_campaign_funding_deposits_6562 WHERE campaign_id=? ORDER BY tx_hash", (CAMPAIGN,))
        require({d["tx_hash"] for d in ds} == set(DEPOSITS) and len(ds) == 2, "Two expected deposits only")
        intents = {}
        for key in [CREATE_KEY, *("deposit:"+h for h in DEPOSITS), ENABLE_KEY]:
            a = one("SELECT * FROM owner_intent_attempts_6572 WHERE owner_address=? AND request_key=? AND state='committed'", (OWNER,key))
            r = one("SELECT * FROM owner_intent_receipts_6572 WHERE owner_address=? AND request_key=?", (OWNER,key))
            ch = json.loads(a["challenge_json"])
            i = ch["intent"]
            logical = {k:i[k] for k in BASE_FIELDS+["asset","tx_hash","origin_policy_id"]} if i["operation"] == "funding_deposit" else i
            require(i["request_key"] == key and i["owner_address"] == OWNER
                    and i["chain_id"] == str(CHAIN) and i["token_id"] == TOKEN
                    and i["registration_id"] == REGISTRATION and i["token_contract"] == CONTRACT
                    and digest(i) == a["intent_sha256"] == ch["intent_sha256"]
                    and digest(logical) == a["request_sha256"] == ch["request_sha256"]
                    and a["generation"] == r["generation"] == int(ch["attempt_generation"]) == 1
                    and a["challenge_id"] == ch["challenge_id"]
                    and a["terminal_at"] == r["committed_at"]
                    and time_ns(a["issued_at"]) <= time_ns(a["admitted_at"]) <= time_ns(a["terminal_at"])
                    < min(time_ns(a["expires_at"]), time_ns(a["deadline_at"])),
                    "Committed intent and receipt " + key)
            if key.startswith("deposit:"):
                require(i["operation"] == "funding_deposit" and r["deposit_hash"] == key[8:]
                        and i["tx_hash"] == key[8:] and i["resource_id"] == CAMPAIGN,
                        "Deposit receipt attribution " + key[8:])
                intents[key[8:]] = i
            else:
                audit_id = 16 if key == CREATE_KEY else 17
                au = one("SELECT * FROM admin_audit_logs WHERE id=?", (audit_id,))
                expected_op = "campaign_create" if key == CREATE_KEY else "token_enable_verified"
                expected_action = "campaign_create" if key == CREATE_KEY else "owner_token_enable_verified_6572"
                expected_target = CAMPAIGN if key == CREATE_KEY else TOKEN
                require(r["audit_id"] == audit_id and au["action"] == expected_action
                        and i["operation"] == expected_op and i["resource_id"] == expected_target
                        and au["target"] == expected_target and au["actor"].lower() == OWNER
                        and ("request_key="+key) in au["detail"]
                        and ("request_sha256="+a["request_sha256"]) in au["detail"]
                        and ("intent_sha256="+a["intent_sha256"]) in au["detail"],
                        "Audit linkage " + str(audit_id))
                if key == ENABLE_KEY:
                    require(r["result_version"] == "sha256:8825850f327d05dbdf6d4571d61c01b153d5ca1771f8b69d21121e013fba585e"
                            and "block=9419950" in au["detail"] and ("block_hash="+AUTH_HASH) in au["detail"]
                            and "balance_block=9419951" in au["detail"] and ("balance_hash="+BAL_HASH) in au["detail"]
                            and "affordable_claims=1" in au["detail"], "Activation evidence linkage")
        for d in ds:
            h = d["tx_hash"]
            asset, amount, height, block_hash = DEPOSITS[h]
            require(d["asset"] == asset and int(d["amount_wei"]) == amount
                    and d["block_number"] == height and d["block_hash"].lower() == block_hash
                    and d["source_address"].lower() == OWNER and d["distributor_address"].lower() == DISTRIBUTOR
                    and int(d["chain_id"]) == CHAIN and d["token_id"] == TOKEN,
                    "Deposit ledger identity " + asset)
            i = intents[h]
            require(i["asset"] == asset, "Signed deposit asset " + asset)
            for field in ("origin_policy_id", "policy_id"):
                p = one("SELECT * FROM owner_funding_policies_6572 WHERE policy_id=?", (i[field],))
                record = json.loads(p["record_json"])
                ident, wire = record["identity"], record["policy"]
                fields = {k:ident[k] for k in ("chain_id","owner_address","token_id","registration_id","token_contract","token_type","decimals","amount_wei","daily_budget_wei","campaign_id","erc20_recipient","scv_recipient","token_generation","campaign_generation")}
                fields.update(protocol="scavium-faucet-managed-deposit-policy/6572",
                              confirmations=str(ident["min_canonical_confirmations"]),
                              eligible=str(ident["eligible"]).lower())
                require(p["revision"] == wire["revision"] == "sha256:"+digest(fields)
                        and p["policy_id"] == wire["policy_id"] == i[field]
                        and ident["owner_address"] == OWNER and ident["token_contract"] == CONTRACT
                        and ident["token_id"] == TOKEN and ident["campaign_id"] == CAMPAIGN
                        and ident["registration_id"] == REGISTRATION and ident["chain_id"] == str(CHAIN)
                        and ident["erc20_recipient"] == ident["scv_recipient"] == DISTRIBUTOR
                        and ident["eligible"] and wire["can_credit_erc20"] and wire["can_credit_scv"]
                        and wire["direct_transfers_only"] and int(ident["min_canonical_confirmations"]) == 1
                        and time_ns(p["expires_at"])-time_ns(p["issued_at"]) == 120*10**9,
                        "Durable " + field + " " + asset)
                if field == "policy_id":
                    require(i["policy_revision"] == p["revision"] and i["policy_expires_at"] == p["expires_at"]
                            and time_ns(p["issued_at"]) <= time_ns(d["credited_at"]) < time_ns(p["expires_at"]),
                            "Current policy valid at credit " + asset)
        pols = rows("SELECT policy_id, revision, issued_at, record_json FROM owner_funding_policies_6572 WHERE campaign_id=? ORDER BY issued_at", (CAMPAIGN,))
        before = [p for p in pols if p["revision"] == PRE_REV]
        after = [p for p in pols if p["revision"] == POST_REV]
        require(bool(before and after)
                and all(json.loads(p["record_json"])["identity"]["token_generation"] == "1" for p in before)
                and all(json.loads(p["record_json"])["identity"]["token_generation"] == "2" for p in after)
                and all(time_ns(p["issued_at"]) < time_ns("2026-12-16T00:16:12.892942003Z") for p in before)
                and all(time_ns(p["issued_at"]) > time_ns("2026-12-16T00:16:12.892942003Z") for p in after),
                "Policy revision follows token generation")
        # Same shared-liability arithmetic as 6572, not only this campaign.
        all_ds = rows("SELECT * FROM owner_campaign_funding_deposits_6562 ORDER BY tx_hash")
        all_f = rows("SELECT f.*, r.status AS request_status FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id ORDER BY f.claim_id")
        tokens = rows("SELECT id,token_address FROM faucet_tokens ORDER BY id")
        addr = {x["id"]:(x["token_address"] or "").lower() for x in tokens}
        require(all(d["distributor_address"].lower() == DISTRIBUTOR for d in all_ds),
                "Shared distributor unchanged for credited deposits")
        gas_due = sum(int(d["amount_wei"]) for d in all_ds if d["asset"] == "scv") - sum(int(f["gas_spent_wei"]) for f in all_f if f["gas_settled"] == 1)
        token_due = {}
        for d in all_ds:
            if d["asset"] == "erc20":
                a = addr[d["token_id"]]
                token_due[a] = token_due.get(a,0) + int(d["amount_wei"])
        for f in all_f:
            if f["request_status"] == "confirmed":
                a = addr[f["token_id"]]
                token_due[a] -= int(f["reserved_token_wei"])
        require(gas_due >= 600000000 and token_due.get(CONTRACT,0) == 10**18
                and all(v >= 0 for v in token_due.values()), "Protected shared ledger arithmetic")
        fingerprint = hashlib.sha256(json.dumps([t,c,mt,mc,all_ds,all_f,tokens], sort_keys=True, default=str).encode()).hexdigest()
        if verbose:
            print(json.dumps({"shared_gas_obligation_wei":str(gas_due),
                              "shared_token_obligations_wei":{k:str(v) for k,v in token_due.items()},
                              "SCPROV1_available_wei":str(10**18),"SCPROV1_gas_available_wei":"600000000"}, indent=2))
        return fingerprint, gas_due, token_due
    finally:
        con.rollback()
        con.close()

class RPCUnavailable(RuntimeError):
    def __init__(self, method, kind, code=None):
        self.method, self.kind, self.code = method, kind, code
        super().__init__(f"{method} unavailable ({kind}, code={code})")

    def historical_candidate(self):
        # A null result or Besu's generic internal error is inconclusive,
        # not proof of pruning. Never suppress other JSON-RPC errors.
        return self.kind == "null_result" or self.code == -32603


def rpc(url, method, params):
    # No broadcast, wallet, admin or signing RPC methods.
    allowed = {"eth_chainId","eth_blockNumber","eth_getBlockByNumber","eth_getTransactionByHash",
               "eth_getTransactionReceipt","eth_getBalance","eth_call","eth_gasPrice","eth_getCode"}
    if method not in allowed:
        raise RuntimeError("RPC method not read-only")
    req = urllib.request.Request(url, data=json.dumps({"jsonrpc":"2.0","id":1,"method":method,"params":params}).encode(),
                                 headers={"Content-Type":"application/json"})
    with urllib.request.urlopen(req,timeout=15) as resp:
        obj=json.load(resp)
    if not isinstance(obj, dict) or obj.get("jsonrpc") != "2.0" or obj.get("id") != 1:
        raise RuntimeError(method + " invalid JSON-RPC response")
    if obj.get("error") is not None:
        err = obj["error"]
        code = err.get("code") if isinstance(err, dict) else None
        if type(code) is not int:
            raise RuntimeError(method + " malformed JSON-RPC error")
        raise RPCUnavailable(method, "rpc_error", code)
    if "result" not in obj:
        raise RuntimeError(method + " missing JSON-RPC result")
    if obj["result"] is None:
        raise RPCUnavailable(method, "null_result")
    return obj["result"]

def word(addr):
    return addr[2:].rjust(64,"0")

def block(r, height):
    b = r("eth_getBlockByNumber",[hex(height),False])
    if int(b["number"],16) != height or not re.fullmatch(r"0x[0-9a-fA-F]{64}",b["hash"]):
        raise RuntimeError("invalid published block")
    return b["hash"].lower()

def code_digest(raw):
    if not isinstance(raw, str) or re.fullmatch(r"0x(?:[0-9a-fA-F]{2})+", raw) is None:
        raise RuntimeError("invalid or empty contract runtime code")
    return hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest()


def historical_authority(name, r):
    # The historic and recent checks are separate. A missing historical
    # state is never accepted as positive authority at the activation block.
    code_error = None
    try:
        code_digest(r("eth_getCode", [CONTRACT, hex(AUTH_BLOCK)]))
    except RPCUnavailable as exc:
        if not exc.historical_candidate():
            raise
        code_error = exc
    try:
        owner_at = r("eth_call", [{"to":CONTRACT,"data":"0x8da5cb5b"}, hex(AUTH_BLOCK)])
    except RPCUnavailable as exc:
        if code_error is None or not exc.historical_candidate():
            raise
        print(f"{name} historical owner(): NOT VERIFIED "
              f"(code={code_error.kind}/{code_error.code}; "
              f"call={exc.kind}/{exc.code}); historical state unavailable or inconclusive",
              flush=True)
        return False
    check(owner_at.lower()=="0x"+word(OWNER), name+" owner() at activation block")
    check(code_error is None, name+" historical contract code available")
    return True


def verify_rpc(name, r, common, gas_due, token_due):
    check(int(r("eth_chainId",[]),16) == CHAIN,name+" chain")
    head = int(r("eth_blockNumber",[]),16)
    check(head-common>=1,name+" common block confirmation")
    for h,(asset,amount,height,bh) in DEPOSITS.items():
        tx = r("eth_getTransactionByHash",[h])
        rc = r("eth_getTransactionReceipt",[h])
        check(tx["hash"].lower()==h and rc["transactionHash"].lower()==h
              and tx["from"].lower()==OWNER and int(tx["blockNumber"],16)==height
              and tx["blockHash"].lower()==bh and int(rc["status"],16)==1
              and int(rc["blockNumber"],16)==height and rc["blockHash"].lower()==bh
              and head-height>=1 and block(r,height)==bh,
              name+" canonical receipt "+asset)
        if tx.get("chainId") is not None:
            check(int(tx["chainId"],16)==CHAIN,name+" transaction chain "+asset)
        if asset=="scv":
            check(tx["to"].lower()==DISTRIBUTOR and int(tx["value"],16)==amount
                  and tx["input"].lower()=="0x",name+" direct SCV transfer")
        else:
            expected="0xa9059cbb"+word(DISTRIBUTOR)+format(amount,"064x")
            check(tx["to"].lower()==CONTRACT and int(tx["value"],16)==0
                  and tx["input"].lower()==expected,name+" direct ERC20 transfer")
            matches=[log for log in rc["logs"] if log["address"].lower()==CONTRACT
                     and log["topics"] and log["topics"][0].lower()==TRANSFER_TOPIC]
            check(len(matches)==1 and [x.lower() for x in matches[0]["topics"]]==
                  [TRANSFER_TOPIC,"0x"+word(OWNER),"0x"+word(DISTRIBUTOR)]
                  and int(matches[0]["data"],16)==amount and not matches[0].get("removed",False),
                  name+" exact ERC20 Transfer")
        check(block(r,height)==bh,name+" canonical reread "+asset)
    check(block(r,AUTH_BLOCK)==AUTH_HASH and block(r,BAL_BLOCK)==BAL_HASH,
          name+" activation authority and balance blocks")
    historical_verified=historical_authority(name,r)
    check(block(r,AUTH_BLOCK)==AUTH_HASH,name+" activation block reread")
    common_hash=block(r,common)
    current_code=code_digest(r("eth_getCode",[CONTRACT,hex(common)]))
    check(bool(current_code),name+" common contract code")
    current_owner=r("eth_call",[{"to":CONTRACT,"data":"0x8da5cb5b"},hex(common)])
    check(isinstance(current_owner,str) and current_owner.lower()=="0x"+word(OWNER),
          name+" owner() at common block")
    native=int(r("eth_getBalance",[DISTRIBUTOR,hex(common)]),16)
    balances={}
    for contract,owed in sorted(token_due.items()):
        raw=r("eth_call",[{"to":contract,"data":"0x70a08231"+word(DISTRIBUTOR)},hex(common)])
        check(re.fullmatch(r"0x[0-9a-fA-F]{64}",raw) is not None,name+" balanceOf ABI "+contract)
        bal=int(raw,16)
        check(bal>=owed,name+" protected token balance "+contract)
        balances[contract]=str(bal)
    check(native>=gas_due,name+" protected shared native balance")
    check(block(r,common)==common_hash,name+" common block reread")
    result={"height":common,"hash":common_hash,"native_balance_wei":str(native),
            "token_balances_wei":balances,"owner":current_owner.lower(),
            "contract_code_sha256":current_code}
    print(json.dumps({name:result,"historical_owner_verified":historical_verified},indent=2))
    return result,historical_verified

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db",default="/var/lib/scavium-faucet/scavium-faucet.db")
    parser.add_argument("--rpc-primary",default="https://r01.testnet.scavium.network")
    parser.add_argument("--rpc-secondary",default="https://r02.testnet.scavium.network")
    args=parser.parse_args()
    from urllib.parse import urlsplit
    check(urlsplit(args.rpc_primary).hostname != urlsplit(args.rpc_secondary).hostname,
          "Distinct RPC hosts")
    first=read_db(args.db)
    r1=lambda method,params:rpc(args.rpc_primary,method,params)
    r2=lambda method,params:rpc(args.rpc_secondary,method,params)
    common=min(int(r1("eth_blockNumber",[]),16),int(r2("eth_blockNumber",[]),16))-1
    check(common>=BAL_BLOCK,"Common height after activation")
    a,ha=verify_rpc("R01",r1,common,first[1],first[2])
    b,hb=verify_rpc("R02",r2,common,first[1],first[2])
    check(a==b,"R01/R02 exact common-block balance, code and owner agreement")
    for name,r in (("R01",r1),("R02",r2)):
        check(int(r("eth_chainId",[]),16)==CHAIN,name+" final chain")
        check(int(r("eth_blockNumber",[]),16)-common>=1,name+" final confirmation")
        check(block(r,common)==a["hash"],name+" final common block")
        check(block(r,AUTH_BLOCK)==AUTH_HASH and block(r,BAL_BLOCK)==BAL_HASH,
              name+" final activation canonical blocks")
        for h,(asset,amount,height,bh) in DEPOSITS.items():
            check(block(r,height)==bh,name+" final deposit canonical block "+asset)
    check(read_db(args.db,verbose=False)==first,"Economic SQLite snapshot unchanged during audit")
    print("READ-ONLY RECEIPTS, CURRENT RPC AUTHORITY AND SOLVENCY SCPROV1: PASS",
          CHECKS,"checks")
    if not (ha and hb):
        print("FULL READ-ONLY ACCEPTANCE SCPROV1: PENDING HISTORICAL AUTHORITY",
              json.dumps({"R01":ha,"R02":hb}),flush=True)
        return 2
    print("FULL READ-ONLY ACCEPTANCE SCPROV1: PASS",flush=True)
    return 0

if __name__=="__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        # Never output raw RPC bodies, credentials, proofs or configuration.
        print("READ-ONLY ACCEPTANCE SCPROV1: FAIL:",type(exc).__name__,
              str(exc) if isinstance(exc,RuntimeError) else "unavailable or invalid evidence")
        raise SystemExit(1)
