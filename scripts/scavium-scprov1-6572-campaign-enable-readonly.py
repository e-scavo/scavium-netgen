#!/usr/bin/env python3
"""Focused acceptance, SCPROV1 managed campaign activation, Faucet 6572 r2.
Only SELECT in SQLite mode=ro/query_only, HTTPS GET and allowlisted read RPC.
No claims, owner proofs, policy issuance, transactions, updates or restarts.
"""
import argparse
import hashlib
import json
import re
import sqlite3
import urllib.parse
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
ORIGIN = "https://faucet.testnet.scavium.network"
NODES = ("https://r01.testnet.scavium.network", "https://r02.testnet.scavium.network")
CREATE_KEY = "wallet-1e72644089405ae5b796487ca8533882"
TOKEN_KEY = "wallet-ee8f5e0eff9ca7f422ea4d1d29ddaee9"
KEY = "wallet-ee95934c5e4bd414a6b730ba85c98e23"
TOKEN_RESULT = "sha256:8825850f327d05dbdf6d4571d61c01b153d5ca1771f8b69d21121e013fba585e"
DEPOSITS = {
    "0x277bfe95d34d1925eb81f8d9c723e160fdb63335621fb544cefd163b0052d8b8": (
        "erc20", 10**18, 9414811, "0xe90cb5b873268942a1b97aa5d6cc20e6be9b11b5c0e175462aecd20e99210122"),
    "0x3a9cf1d64306634ef3f5cd8d54397818a976ef3ffb500dfcbb06ced333c0fc22": (
        "scv", 600000000, 9417938, "0xcf7948a7346829a5a23dc7f98b1112379733ea53fe888faa7ce575bcedb5667a"),
}
AMOUNT, BUDGET, GAS_CREDIT = 10**18, 2*10**18, 600000000
BASE_FIELDS = set("protocol audience chain_id owner_address operation resource_type resource_id request_key token_id registration_id token_contract token_type decimals amount_wei daily_budget_wei".split())
VERSION = re.compile(r"sha256:[0-9a-f]{64}")
HASH = re.compile(r"0x[0-9a-f]{64}")
CHECKS = 0


def check(ok, label, verbose=True):
    global CHECKS
    if not ok:
        raise RuntimeError(label)
    if verbose:
        CHECKS += 1
        print(label + ": PASS", flush=True)


def decimal(v):
    if not isinstance(v, str) or re.fullmatch(r"0|[1-9][0-9]*", v) is None:
        raise RuntimeError("invalid decimal amount")
    n = int(v)
    if n.bit_length() > 256:
        raise RuntimeError("amount exceeds uint256")
    return n


def time_ns(t):
    m = re.fullmatch(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?Z", t or "")
    if not m:
        raise RuntimeError("invalid RFC3339Nano UTC timestamp")
    sec = int(datetime.strptime(m[1], "%Y-%m-%dT%H:%M:%S").replace(tzinfo=timezone.utc).timestamp())
    return sec*10**9 + int((m[2] or "").ljust(9,"0"))


def go_time(t):
    time_ns(t)
    return t[:-1].rstrip("0").rstrip(".")+"Z" if "." in t else t


def go_json(obj):
    # Go encoding/json compact UTF-8, HTML escaping, and declared struct order.
    return json.dumps(obj, ensure_ascii=False, separators=(",", ":"), allow_nan=False).replace(
        "&", "\\u0026").replace("<", "\\u003c").replace(">", "\\u003e").replace(
        "\u2028", "\\u2028").replace("\u2029", "\\u2029").encode("utf-8")


def lifecycle_digest(*values):
    return hashlib.sha256(go_json(values)).hexdigest()


def lp1(fields):
    out = bytearray(b"SCAVIUM-FAUCET-INTENT-LP1\n")
    for k in sorted(fields):
        for v in (k, fields[k]):
            if not isinstance(v, str):
                raise RuntimeError("LP1 non-string member")
            b = v.encode("utf-8")
            out.extend(str(len(b)).encode("ascii") + b":" + b)
    return bytes(out)


def campaign_version(c, token_version, generation, auth_generation, state, stamp, enabled):
    # domain.Campaign field order, *big.Int as integer, common.Address as 0x lowercase.
    row = {
        "ID":c["id"], "Name":c["name"], "TokenID":c["token_id"], "Scope":c["scope"],
        "BudgetWei":decimal(c["budget_wei"]), "Enabled":enabled,
        "StartsAt":go_time(c["starts_at"]) if c["starts_at"] is not None else None,
        "EndsAt":go_time(c["ends_at"]) if c["ends_at"] is not None else None,
        "OwnerAddress":c["owner_address"].lower(), "CreatedAt":go_time(c["created_at"]),
        "UpdatedAt":go_time(stamp),
    }
    return "sha256:"+lifecycle_digest("owner-campaign-version/6572",token_version,row,
                   generation,auth_generation,state,False,stamp)


def audit_detail(raw):
    parts = raw.split(";")
    if parts[0] != "owner_authorized":
        raise RuntimeError("owner audit marker absent")
    out = {}
    for pair in parts[1:]:
        k, sep, v = pair.partition("=")
        if not sep or not k or not v or k in out:
            raise RuntimeError("invalid or duplicate audit field")
        out[k]=v
    return out


def read_snapshot(db, verbose=True):
    con=sqlite3.connect(Path(db).resolve().as_uri()+"?mode=ro",uri=True,timeout=10)
    con.row_factory=sqlite3.Row
    con.execute("PRAGMA query_only=ON")
    con.execute("BEGIN")
    def rows(q,p=()):
        return [dict(x) for x in con.execute(q,p)]
    def one(q,p=()):
        r=rows(q,p)
        if len(r)!=1:
            raise RuntimeError("expected one durable row")
        return r[0]
    def require(ok,label):
        check(ok,label,verbose)
    try:
        t=one("SELECT * FROM faucet_tokens WHERE id=?",(TOKEN,))
        c=one("SELECT * FROM campaigns WHERE id=?",(CAMPAIGN,))
        mt=one("SELECT * FROM owner_lifecycle_tokens_6572 WHERE token_id=?",(TOKEN,))
        mc=one("SELECT * FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?",(CAMPAIGN,))
        reg=one("SELECT * FROM token_registrations WHERE id=?",(REGISTRATION,))
        pub=one("SELECT * FROM wallet_token_publication_6569 WHERE token_id=?",(TOKEN,))
        rt=one("SELECT * FROM owner_lifecycle_runtime_6572 WHERE id=1")
        require(rt["active"]==1 and rt["chain_id"]==str(CHAIN) and rt["audience"]==ORIGIN
                and rt["distributor"]==DISTRIBUTOR and decimal(rt["confirmations"])>=1,
                "Durable managed runtime bound")
        require(t["enabled"]==1 and t["token_address"].lower()==CONTRACT
                and t["owner_address"].lower()==OWNER and t["token_type"]=="erc20"
                and t["source"]=="wallet_registration" and t["decimals"]==18
                and decimal(t["amount_wei"])==AMOUNT and decimal(t["daily_budget_wei"])==AMOUNT
                and mt["state"]=="enabled" and mt["generation"]==2 and mt["held"]==0
                and mt["registration_id"]==REGISTRATION and mt["owner_address"]==OWNER
                and mt["token_contract"]==CONTRACT and mt["chain_id"]==str(CHAIN)
                and mt["authority_mechanism"]=="owner()" and mt["approval_audit_id"]==15,
                "Token enabled, managed generation 2 unchanged")
        require(pub["listed"]==1 and pub["curation_status"]=="provisional"
                and pub["owner_address"].lower()==OWNER and pub["token_address"].lower()==CONTRACT,
                "Publication remains provisional and listed")
        require(c["enabled"]==1 and c["scope"]=="public" and c["token_id"]==TOKEN
                and c["owner_address"].lower()==OWNER and decimal(c["budget_wei"])==BUDGET
                and mc["state"]=="enabled" and mc["generation"]==2 and mc["held"]==0
                and mc["token_id"]==TOKEN and mc["owner_address"]==OWNER
                and mc["token_authorization_generation"]==mt["generation"]
                and mc["updated_at"]==c["updated_at"],
                "Campaign enabled, generation 2, token authorization generation 2")
        require(time_ns(c["created_at"])<time_ns(c["updated_at"]), "Campaign transition timestamp")
        require(not rows("SELECT id FROM requests WHERE lower(token_id)=lower(?) OR lower(campaign_id)=lower(?)",(TOKEN,CAMPAIGN)),
                "Zero SCPROV1 requests, all statuses and all claimants")
        require(not rows("SELECT claim_id FROM owner_campaign_funding_claims_6562 WHERE lower(campaign_id)=lower(?) OR lower(token_id)=lower(?)",(CAMPAIGN,TOKEN)),
                "Zero SCPROV1 funding reservations or spend")
        expected_keys={CREATE_KEY,TOKEN_KEY,KEY,*("deposit:"+h for h in DEPOSITS)}
        attempts=rows("SELECT * FROM owner_intent_attempts_6572 WHERE token_id=? ORDER BY request_key,generation",(TOKEN,))
        committed=[a for a in attempts if a["state"]=="committed"]
        require(len(committed)==5 and {a["request_key"] for a in committed}==expected_keys
                and all(a["owner_address"]==OWNER for a in committed)
                and not any(a["state"] in ("issued","running") for a in attempts),
                "Exactly five managed commits and no active attempts")
        receipts=rows("""SELECT r.* FROM owner_intent_receipts_6572 r
            JOIN owner_intent_attempts_6572 a ON a.owner_address=r.owner_address
            AND a.request_key=r.request_key AND a.generation=r.generation WHERE a.token_id=?
            ORDER BY r.request_key""",(TOKEN,))
        require(len(receipts)==5 and {r["request_key"] for r in receipts}==expected_keys
                and all(r["owner_address"]==OWNER for r in receipts)
                and {(r["request_key"],r["generation"],r["committed_at"]) for r in receipts}
                    =={(a["request_key"],a["generation"],a["terminal_at"]) for a in committed},
                "Five durable receipts linked to the committed attempts")
        by_key={r["request_key"]:r for r in receipts}
        a=next(x for x in committed if x["request_key"]==KEY)
        r=by_key[KEY]
        require(a["operation"]=="campaign_enable_verified" and a["resource_id"]==CAMPAIGN
                and a["generation"]==r["generation"] and a["terminal_at"]==r["committed_at"]
                and type(r["audit_id"]) is int and r["audit_id"]>17 and r["deposit_hash"] is None
                and VERSION.fullmatch(r["result_version"] or "") is not None,
                "Unique campaign_enable_verified durable receipt")
        ch=json.loads(a["challenge_json"]); i=ch["intent"]
        expected={"protocol":"scavium-faucet-owner-intent/6572","audience":ORIGIN,
                  "chain_id":str(CHAIN),"owner_address":OWNER,"operation":"campaign_enable_verified",
                  "resource_type":"campaign","resource_id":CAMPAIGN,"request_key":KEY,
                  "token_id":TOKEN,"registration_id":REGISTRATION,"token_contract":CONTRACT,
                  "token_type":"erc20","decimals":str(t["decimals"]),"amount_wei":str(AMOUNT),
                  "daily_budget_wei":str(AMOUNT)}
        require(set(i)==BASE_FIELDS|{"expected_version","expected_token_version"}
                and all(i.get(k)==v for k,v in expected.items())
                and all(VERSION.fullmatch(i[k]) is not None for k in ("expected_version","expected_token_version")),
                "Frozen r2 campaign intent exact schema and identity")
        dig=hashlib.sha256(lp1(i)).hexdigest()
        require(dig==a["request_sha256"]==a["intent_sha256"]==ch["request_sha256"]==ch["intent_sha256"]
                and ch["challenge_id"]==a["challenge_id"] and ch["nonce"]==a["nonce"]
                and re.fullmatch(r"wch_int_[0-9a-f]{32}",a["challenge_id"]) is not None
                and re.fullmatch(r"[0-9a-f]{64}",a["nonce"]) is not None
                and ch["attempt_generation"]==str(a["generation"])
                and ch["previous_generation_fenced"] is (a["generation"]>1)
                and ch["proof_type"]=="owner_intent_eip191_6572"
                and ch["issued_at"]==a["issued_at"] and ch["expires_at"]==a["expires_at"],
                "Exact LP1 digests, challenge and attempt fence")
        msg="\n".join(["SCAVIUM Faucet owner intent v6572","Audience: "+i["audience"],
            "Chain ID: "+i["chain_id"],"Owner: "+i["owner_address"],"Operation: "+i["operation"],
            "Resource: "+i["resource_type"]+":"+i["resource_id"],"Request key: "+i["request_key"],
            "Request SHA256: "+dig,"Intent SHA256: "+dig,"Attempt: "+ch["attempt_generation"],
            "Challenge ID: "+ch["challenge_id"],"Nonce: "+ch["nonce"],"Issued at: "+ch["issued_at"],
            "Expires at: "+ch["expires_at"]])
        require(ch["message"]==msg, "EIP-191 signed message reconstructed (signature not stored)")
        issued, admitted, expiry, deadline, committed_at=map(time_ns,
            [a["issued_at"],a["admitted_at"],a["expires_at"],a["deadline_at"],r["committed_at"]])
        require(issued<=admitted<=time_ns(mc["updated_at"])<=committed_at<deadline<=expiry
                and 0<expiry-issued<=120*10**9 and deadline==min(expiry,admitted+25*10**9),
                "Intent TTL, admission, writer deadline and transition ordering")
        au=one("SELECT * FROM admin_audit_logs WHERE id=?",(r["audit_id"],))
        d=audit_detail(au["detail"])
        require(au["action"]=="owner_campaign_enable_verified_6572" and au["actor"].lower()==OWNER
                and au["target"]==CAMPAIGN and time_ns(mc["updated_at"])<=time_ns(au["created_at"])<=committed_at
                and set(d)=={"request_key","request_sha256","intent_sha256","chain","block","block_hash",
                            "mechanism","balance_block","balance_hash","affordable_claims"}
                and d["request_key"]==KEY and d["request_sha256"]==d["intent_sha256"]==dig
                and d["chain"]==str(CHAIN) and d["mechanism"]=="owner()"
                and d["affordable_claims"]=="1"
                and HASH.fullmatch(d["block_hash"]) is not None and HASH.fullmatch(d["balance_hash"]) is not None
                and decimal(d["block"])>0 and decimal(d["balance_block"])>=decimal(d["block"]),
                "Owner-authorized audit, authority and one affordable claim at commit")
        require(by_key[CREATE_KEY]["audit_id"]==16 and by_key[TOKEN_KEY]["audit_id"]==17
                and by_key[TOKEN_KEY]["result_version"]==TOKEN_RESULT
                and time_ns(by_key[CREATE_KEY]["committed_at"])>=time_ns(c["created_at"])
                and time_ns(by_key[TOKEN_KEY]["committed_at"])<admitted,
                "Earlier create and token-enable receipts preserved")
        # Recompute the immutable registration identity and current token version.
        require(reg["status"]=="approved" and reg["token_id"]==TOKEN
                and reg["owner_address"].lower()==OWNER and reg["token_address"].lower()==CONTRACT
                and reg["token_type"]=="erc20" and reg["symbol"]==t["symbol"] and reg["name"]==t["name"]
                and reg["decimals"]==t["decimals"] and decimal(reg["amount_wei"])==AMOUNT
                and decimal(reg["daily_budget_wei"])==AMOUNT and bool(reg["wallet_challenge_id"]),
                "Registration identity unchanged")
        identity=lifecycle_digest("owner-lifecycle-identity/6572",str(CHAIN),TOKEN,REGISTRATION,
                    OWNER,CONTRACT,t["name"],t["symbol"],t["decimals"],str(AMOUNT),str(AMOUNT),
                    t["source"],reg["reason"],reg["wallet_challenge_id"],go_time(reg["created_at"]),
                    go_time(reg["updated_at"]),mt["authority_mechanism"],mt["approval_audit_id"])
        require(identity==mt["identity_sha256"],"Recomputed immutable managed identity")
        tv="sha256:"+lifecycle_digest("owner-token-version/6572",identity,identity,2,"enabled",False,
                    True,True,"provisional","enabled",go_time(t["updated_at"]),mt["updated_at"])
        require(tv==TOKEN_RESULT==i["expected_token_version"],"CAS token version exact")
        # Five commits and generation 2 prove campaign_create -> campaign_enable only.
        # The draft row is reconstructed using its creation timestamp (create stamped both).
        draft=campaign_version(c,tv,1,0,"draft",c["created_at"],False)
        live=campaign_version(c,tv,2,2,"enabled",c["updated_at"],True)
        require(draft==i["expected_version"],"CAS expected draft version independently reconstructed")
        require(live==r["result_version"] and live!=draft,"Receipt result version equals current enabled version")
        ds=rows("SELECT * FROM owner_campaign_funding_deposits_6562 WHERE lower(campaign_id)=lower(?) OR lower(token_id)=lower(?) ORDER BY tx_hash",(CAMPAIGN,TOKEN))
        require(len(ds)==2 and {x["tx_hash"] for x in ds}==set(DEPOSITS),"Two previously accepted deposits only")
        for dep in ds:
            h=dep["tx_hash"]; asset, amount, height, bh=DEPOSITS[h]
            require(dep["campaign_id"]==CAMPAIGN and dep["token_id"]==TOKEN and dep["asset"]==asset
                    and decimal(dep["amount_wei"])==amount and dep["block_number"]==height
                    and dep["block_hash"].lower()==bh and dep["source_address"].lower()==OWNER
                    and dep["distributor_address"].lower()==DISTRIBUTOR and dep["chain_id"]==CHAIN
                    and time_ns(dep["credited_at"])<admitted
                    and by_key["deposit:"+h]["deposit_hash"]==h
                    and time_ns(by_key["deposit:"+h]["committed_at"])<admitted,
                    "Preserved "+asset+" deposit and credit predating activation")
        require(not rows("SELECT id FROM owner_lifecycle_write_permit_6572"),"No outstanding lifecycle write permit")
        # Exact production outstanding arithmetic for gas across all campaigns and token
        # across all campaigns sharing this ERC-20 contract, no SQLite REAL/SUM.
        gas=sum(decimal(x["amount_wei"]) for x in rows("SELECT amount_wei FROM owner_campaign_funding_deposits_6562 WHERE asset='scv'"))
        gas-=sum(decimal(x["gas_spent_wei"]) for x in rows("SELECT gas_spent_wei FROM owner_campaign_funding_claims_6562 WHERE gas_settled=1"))
        token=sum(decimal(x["amount_wei"]) for x in rows("""SELECT d.amount_wei FROM owner_campaign_funding_deposits_6562 d
             JOIN faucet_tokens t ON t.id=d.token_id WHERE d.asset='erc20' AND lower(t.token_address)=?""",(CONTRACT,)))
        token-=sum(decimal(x["reserved_token_wei"]) for x in rows("""SELECT f.reserved_token_wei FROM owner_campaign_funding_claims_6562 f
             JOIN requests r ON r.id=f.claim_id JOIN faucet_tokens t ON t.id=f.token_id
             WHERE r.status='confirmed' AND lower(t.token_address)=?""",(CONTRACT,)))
        require(gas>=GAS_CREDIT and token>=AMOUNT,"Protected shared obligations recomputed")
        state={"audit_id":r["audit_id"],"committed_at":r["committed_at"],"attempt_generation":a["generation"],
               "request_sha256":dig,"expected_version":draft,"expected_token_version":tv,"result_version":live,
               "authority_block":int(d["block"]),"authority_hash":d["block_hash"],
               "balance_block":int(d["balance_block"]),"balance_hash":d["balance_hash"],
               "confirmations":int(rt["confirmations"]),"shared_gas_due_wei":gas,"shared_token_due_wei":token,
               "erc20_available_wei":str(AMOUNT),"scv_available_wei":str(GAS_CREDIT),"claims":0}
        # Only the targeted business rows and relevant shared obligations, not unrelated activity.
        return state,hashlib.sha256(go_json([t,c,mt,mc,reg,pub,rt,attempts,receipts,au,ds,state])).hexdigest()
    finally:
        con.rollback(); con.close()


class RejectRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise RuntimeError("unexpected HTTP redirect")


def json_request(url, data=None):
    req=urllib.request.Request(url,data=data,headers={"Accept":"application/json","Content-Type":"application/json",
        "Cache-Control":"no-cache"},method="POST" if data is not None else "GET")
    with urllib.request.build_opener(RejectRedirect()).open(req,timeout=15) as resp:
        if resp.status!=200:
            raise RuntimeError("unexpected HTTP status")
        raw=resp.read(4*1024*1024+1)
        if len(raw)>4*1024*1024:
            raise RuntimeError("JSON response too large")
        return json.loads(raw)


def public(path, params=None):
    allowed={"/api/v1/config","/api/v1/tokens","/api/v1/catalog/tokens",
             "/api/v1/catalog/campaigns","/api/v1/campaigns/compatibility"}
    if path not in allowed:
        raise RuntimeError("public route not read-only")
    return json_request(ORIGIN+path+("?" + urllib.parse.urlencode(params) if params else ""))


def pick(items, ident):
    if not isinstance(items,list):
        raise RuntimeError("invalid public catalog result")
    found=[x for x in items if x["id"]==ident]
    if len(found)!=1:
        raise RuntimeError("public resource absent or ambiguous")
    return found[0]


def catalog_pick(path, collection, ident, extra=None):
    for offset in range(0,10000,100):
        page=public(path,dict(extra or {},limit=100,offset=offset))[collection]
        if not isinstance(page,list) or len(page)>100:
            raise RuntimeError("invalid catalog page")
        if any(x["id"]==ident for x in page):
            return pick(page,ident)
        if len(page)<100:
            break
    raise RuntimeError("public resource not found within bounded catalog scan")


def public_checks():
    cfg=public("/api/v1/config"); cap=cfg["owner_economic_lifecycle"]
    check(cfg["chain_id"]==CHAIN and cfg["dry_run"] is False
          and cap["enabled"] is True and cap["version"]=="6572"
          and cap["intent_audience"]==ORIGIN and cap["intent_proof"]=="eip191-v1"
          and cap["intent_encoding"]=="SCAVIUM-INTENT-LP1", "Public config live managed r2 capability")
    tok=pick(public("/api/v1/tokens")["tokens"],TOKEN)
    check(tok["type"]=="erc20" and tok["address"].lower()==CONTRACT and tok["decimals"]==18
          and tok["amount_wei"]==str(AMOUNT), "SCPROV1 in actual claim token selector")
    cat=catalog_pick("/api/v1/catalog/tokens","tokens",TOKEN)
    check(cat["published"] is True and cat["distribution_enabled"] is True
          and cat["curation_status"]=="provisional" and cat["address"].lower()==CONTRACT
          and cat["amount_wei"]==str(AMOUNT),"Public catalog published, provisional and distribution enabled")
    camp=catalog_pick("/api/v1/catalog/campaigns","campaigns",CAMPAIGN,{"token_id":TOKEN})
    check(camp["token_id"]==TOKEN and camp["amount_wei"]==str(AMOUNT)
          and camp["public_eligible_now"] is True and camp["reason"]=="eligible"
          and camp["live_admission_required"] is True,"Public campaign discovery eligible now")
    pair=public("/api/v1/campaigns/compatibility",{"token_id":TOKEN,"campaign_id":CAMPAIGN})
    check(pair["chain_id"]==str(CHAIN) and pair["token_id"]==TOKEN and pair["campaign_id"]==CAMPAIGN
          and pair["token_type"]=="erc20" and pair["amount_wei"]==str(AMOUNT)
          and pair["public_eligible_now"] is True and pair["reason"]=="eligible"
          and pair["explicit_campaign_required"] is True,"Public claim compatibility and explicit campaign required")


def rpc(url, method, params):
    if url not in NODES or method not in {"eth_chainId","eth_blockNumber","eth_getBlockByNumber",
                                     "eth_getBalance","eth_call","eth_gasPrice"}:
        raise RuntimeError("RPC not allowlisted")
    obj=json_request(url,json.dumps({"jsonrpc":"2.0","id":1,"method":method,"params":params}).encode())
    if obj.get("jsonrpc")!="2.0" or obj.get("id")!=1 or obj.get("error") is not None or obj.get("result") is None:
        raise RuntimeError(method+" unavailable or invalid")
    return obj["result"]


def quantity(s):
    if not isinstance(s,str) or re.fullmatch(r"0x(?:0|[1-9a-f][0-9a-f]*)",s) is None:
        raise RuntimeError("invalid RPC quantity")
    return int(s,16)


def block(url,height):
    b=rpc(url,"eth_getBlockByNumber",[hex(height),False])
    if quantity(b["number"])!=height or HASH.fullmatch(b["hash"].lower()) is None:
        raise RuntimeError("invalid canonical block")
    return b["hash"].lower()


def rpc_checks(state):
    common=min(quantity(rpc(u,"eth_blockNumber",[])) for u in NODES)-state["confirmations"]
    check(common>=state["balance_block"],"Common confirmed block after campaign activation evidence")
    nodes=[]
    for idx,url in enumerate(NODES,1):
        name="R0"+str(idx)
        check(quantity(rpc(url,"eth_chainId",[]))==CHAIN,name+" chain")
        check(block(url,state["authority_block"])==state["authority_hash"]
              and block(url,state["balance_block"])==state["balance_hash"],name+" campaign activation canonical hashes")
        bh=block(url,common)
        owner=rpc(url,"eth_call",[{"to":CONTRACT,"data":"0x8da5cb5b"},hex(common)])
        check(owner.lower()=="0x"+OWNER[2:].rjust(64,"0"),name+" current owner")
        raw=rpc(url,"eth_call",[{"to":CONTRACT,"data":"0x70a08231"+DISTRIBUTOR[2:].rjust(64,"0")},hex(common)])
        check(isinstance(raw,str) and re.fullmatch(r"0x[0-9a-fA-F]{64}",raw) is not None,name+" balance ABI")
        token=int(raw,16); gas=quantity(rpc(url,"eth_getBalance",[DISTRIBUTOR,hex(common)]))
        price=quantity(rpc(url,"eth_gasPrice",[])); ceiling=price*300000
        # Production funding.NewProcessor specifies nil minimum price; quote=300000*SuggestGasPrice.
        check(token>=state["shared_token_due_wei"] and gas>=state["shared_gas_due_wei"],name+" current shared solvency")
        check(0<ceiling<=GAS_CREDIT,name+" current indicative gas quote fits credit")
        nodes.append((bh,token,gas,ceiling))
    check(nodes[0][:3]==nodes[1][:3],"Dual RPC common block and balances agree")
    for idx,url in enumerate(NODES,1):
        check(quantity(rpc(url,"eth_chainId",[]))==CHAIN
              and quantity(rpc(url,"eth_blockNumber",[]))-common>=state["confirmations"]
              and block(url,common)==nodes[0][0]
              and block(url,state["authority_block"])==state["authority_hash"]
              and block(url,state["balance_block"])==state["balance_hash"],"R0"+str(idx)+" final canonical reread")
    print(json.dumps({"common_height":common,"common_hash":nodes[0][0],
        "distributor_token_wei":str(nodes[0][1]),"distributor_native_wei":str(nodes[0][2]),
        "indicative_gas_ceiling_wei":{"R01":str(nodes[0][3]),"R02":str(nodes[1][3])}},indent=2))


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db",default="/var/lib/scavium-faucet/scavium-faucet.db")
    args=parser.parse_args()
    state,fp=read_snapshot(args.db)
    print(json.dumps(state,indent=2))
    public_checks()
    rpc_checks(state)
    check(read_snapshot(args.db,verbose=False)==(state,fp),
          "Final SQLite snapshot unchanged; still zero claims, no reserves or spend")
    print("SCPROV1 CAMPAIGN ACTIVATION READ-ONLY ACCEPTANCE: PASS",CHECKS,"checks",flush=True)
    print("Historical authority independent and 503 root cause remain deferred; no claim was submitted.",flush=True)
    return 0


if __name__=="__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        # Don't output raw HTTP/RPC responses, serialized challenges, owner signatures or DB rows.
        print("SCPROV1 CAMPAIGN ACTIVATION READ-ONLY ACCEPTANCE: FAIL",type(exc).__name__,
              str(exc) if type(exc) is RuntimeError else "unavailable or invalid evidence",flush=True)
        raise SystemExit(1)
