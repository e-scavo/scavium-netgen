#!/usr/bin/env python3
"""Consolidated RC1/RC2 read-only evidence, Faucet 6573, after restore.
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
HASH = re.compile(r"0x[0-9a-f]{64}")
CHECKS=0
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


def rpc(url, method, params):
    if url not in NODES or method not in {"eth_chainId","eth_blockNumber","eth_getBlockByNumber",
                                     "eth_getBalance","eth_call","eth_getLogs","eth_getTransactionByHash","eth_getTransactionReceipt"}:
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


CLAIM="claim_978235982be99396dc00d6da826329f1"
RECIPIENT="0x3c6ac9a74f72b467b5cab7c8c81a6dba6b102a9e"
TX="0x99ed17037a6dace8e3a94919229d1e2572274a9c1a5c66d242a4e53efc82ca42"
HEIGHT=9447071
BEFORE=9446577
TRANSFER="0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
TOPICS=[TRANSFER,"0x"+DISTRIBUTOR[2:].rjust(64,"0"),"0x"+RECIPIENT[2:].rjust(64,"0")]
DATA="0xa9059cbb"+RECIPIENT[2:].rjust(64,"0")+format(AMOUNT,"064x")
VALUE="0x"+format(AMOUNT,"064x")
OTHER="0xe8169c2f1285302629a0a99cb852a9f9829047e9"
NEW="0x48997ab81abd44ddf015d547c8421a18d3cb2e3fb788650be520ea8b460fc619"
PENDING=[]

def snapshot(db, verbose=True):
    con=sqlite3.connect(Path(db).resolve().as_uri()+"?mode=ro",uri=True,timeout=10)
    con.row_factory=sqlite3.Row
    con.execute("PRAGMA query_only=ON")
    con.execute("BEGIN")
    def rows(q,p=()):
        return [dict(x) for x in con.execute(q,p)]
    def one(q,p=()):
        r=rows(q,p)
        if len(r)!=1:
            raise RuntimeError("expected exactly one durable row")
        return r[0]
    def ck(ok,label):
        check(ok,label,verbose)
    try:
        # Local and focused: no full integrity scan while live worker runs.
        t=one("SELECT enabled,token_address,owner_address FROM faucet_tokens WHERE id=?",(TOKEN,))
        c=one("SELECT enabled,scope,token_id,budget_wei FROM campaigns WHERE id=?",(CAMPAIGN,))
        mt=one("SELECT state,generation FROM owner_lifecycle_tokens_6572 WHERE token_id=?",(TOKEN,))
        mc=one("SELECT state,generation,token_authorization_generation FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?",(CAMPAIGN,))
        rt=one("SELECT active,chain_id,audience,distributor,confirmations FROM owner_lifecycle_runtime_6572 WHERE id=1")
        pub=one("SELECT listed,curation_status,owner_address,token_address FROM wallet_token_publication_6569 WHERE token_id=?",(TOKEN,))
        holds=one("SELECT held FROM owner_lifecycle_tokens_6572 WHERE token_id=?",(TOKEN,))
        holdc=one("SELECT held FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?",(CAMPAIGN,))
        ck(t["enabled"]==c["enabled"]==0 and rt["active"]==1 and t["token_address"].lower()==CONTRACT
           and t["owner_address"].lower()==OWNER and c["scope"]=="public" and c["token_id"]==TOKEN
           and decimal(c["budget_wei"])==BUDGET and mt["generation"]>2 and mc["generation"]>2
           and mt["state"] in ("owner_disabled","resume_required") and mc["state"] in ("owner_disabled","resume_required")
           and mc["token_authorization_generation"]==0 and holds["held"]==holdc["held"]==0
           and rt["chain_id"]==str(CHAIN) and rt["audience"]==ORIGIN and rt["distributor"]==DISTRIBUTOR
           and decimal(rt["confirmations"])>=1,"Managed resources disabled, no hold, no campaign authorization")
        ck(pub["listed"]==1 and pub["curation_status"]=="curated" and pub["owner_address"].lower()==OWNER and pub["token_address"].lower()==CONTRACT,"Restored curated publication, distribution remains disabled")
        admin=rows("""SELECT a.id,a.action,a.target,a.detail,a.created_at,r.kind,r.request_key,r.result_version,r.request_sha256,a.actor AS audit_actor,r.actor AS receipt_actor,r.created_at AS receipt_at
          FROM owner_lifecycle_admin_receipts_6572 r JOIN admin_audit_logs a ON a.id=r.audit_id
          WHERE r.resource_id IN (?,?) AND a.id>18 ORDER BY a.id""",(TOKEN,CAMPAIGN))
        ck([(x["action"],x["target"]) for x in admin]==[("admin_owner_lifecycle_hold_6572",CAMPAIGN),("admin_owner_lifecycle_hold_6572",TOKEN),("admin_owner_lifecycle_release_6572",CAMPAIGN),("admin_owner_lifecycle_release_6572",TOKEN)] and [x["id"] for x in admin[:2]]==[19,20] and admin[0]["request_key"]=="admin-web-1109c6ac-e52e-4a5c-9fc4-98fb92a23556" and admin[1]["request_key"]=="admin-web-daf7d006-7128-441c-b72e-6128f816afa7" and len({x["request_key"] for x in admin})==4 and all(x["request_key"] in x["detail"] and x["request_sha256"] in x["detail"] and re.fullmatch(r"sha256:[0-9a-f]{64}",x["result_version"]) and x["audit_actor"]==x["receipt_actor"] and x["created_at"]==x["receipt_at"] and ";reason=" in x["detail"] for x in admin),"Four unique administrative hold/release receipts")
        moderation=rows("SELECT id,action,actor,target,detail,created_at FROM admin_audit_logs WHERE target=? AND id>18 AND action IN ('token_publication_curate','token_publication_suspend') ORDER BY id",(TOKEN,))
        ck([(x["action"],x["detail"]) for x in moderation]==[("token_publication_curate","curated"),("token_publication_suspend","suspended"),("token_publication_curate","curated")],"Curate, suspend and restore audit sequence")
        print(json.dumps({"administrative_audit":admin,"moderation_audit":moderation},indent=2)) if verbose else None
        rs=rows("SELECT * FROM requests WHERE lower(token_id)=? OR lower(campaign_id)=?",(TOKEN,CAMPAIGN))
        ck(len(rs)==1 and rs[0]["id"]==CLAIM,"Exactly one SCPROV1 claim, all statuses and recipients")
        r=rs[0]
        ck(r["address"].lower()==RECIPIENT and r["address"].lower()!=OWNER and r["token_id"]==TOKEN
           and r["campaign_id"]==CAMPAIGN and r["token_type"]=="erc20" and r["token_address"].lower()==CONTRACT
           and r["token_decimals"]==18 and decimal(r["amount_wei"])==AMOUNT
           and r["status"]=="confirmed" and r["signed_payout_reservation_version"]==1
           and not r["invitation_code"],"Original durable claim confirmed, exact economic identity")
        key=r["idempotency_key"]
        ck(isinstance(key,str) and bool(key) and key==key.strip()
           and one("SELECT id FROM requests WHERE idempotency_key=?",(key,))["id"]==CLAIM,
           "Unique durable original idempotency key (not printed)")
        tx=one("SELECT * FROM transactions WHERE request_id=? OR lower(tx_hash)=?",(CLAIM,TX))
        ck(tx["request_id"]==CLAIM and tx["tx_hash"].lower()==TX and tx["status"]=="confirmed"
           and tx["from_address"].lower()==DISTRIBUTOR and tx["to_address"].lower()==RECIPIENT
           and tx["token_id"]==TOKEN and tx["token_type"]=="erc20" and tx["token_address"].lower()==CONTRACT
           and tx["token_decimals"]==18 and decimal(tx["value_wei"])==AMOUNT and tx["block_number"]==HEIGHT
           and tx["gas_used"]>=21000,"Unique confirmed transaction journal")
        a=one("""SELECT claim_id,tx_hash,nonce,sender_address,chain_id,prepared_at,resolved_at,
                   length(signed_tx) AS signed_length,typeof(signed_tx) AS signed_type
                   FROM signed_transaction_attempts WHERE claim_id=? OR lower(tx_hash)=?""",(CLAIM,TX))
        ck(a["claim_id"]==CLAIM and a["tx_hash"].lower()==TX and a["chain_id"]==CHAIN
           and a["sender_address"].lower()==DISTRIBUTOR and a["nonce"]>=0 and a["signed_length"]>0
           and a["signed_type"]=="blob" and bool(a["resolved_at"]),
           "Unique resolved signed journal, no unresolved payout for original claim")
        f=one("SELECT * FROM owner_campaign_funding_claims_6562 WHERE lower(campaign_id)=? OR lower(token_id)=? OR claim_id=?",(CAMPAIGN,TOKEN,CLAIM))
        spent=decimal(f["gas_spent_wei"]); ceiling=decimal(f["reserved_gas_wei"])
        ck(f["claim_id"]==CLAIM and f["campaign_id"]==CAMPAIGN and f["token_id"]==TOKEN
           and decimal(f["reserved_token_wei"])==AMOUNT and f["gas_settled"]==1
           and spent==46727000 and tx["gas_used"]==46727 and 0<spent<=ceiling<=GAS_CREDIT,"Gas settled, zero active token/gas reservations; historical ceilings retained")
        ds=rows("SELECT * FROM owner_campaign_funding_deposits_6562 WHERE lower(campaign_id)=? OR lower(token_id)=? ORDER BY tx_hash",(CAMPAIGN,TOKEN))
        ck(len(ds)==3 and {d["tx_hash"] for d in ds}==set(DEPOSITS)|{NEW},"Exactly three deposits, including new refill")
        for d in ds:
            asset,n,h,bh=DEPOSITS.get(d["tx_hash"],("erc20",AMOUNT,d["block_number"],d["block_hash"].lower()))
            ck(d["asset"]==asset and decimal(d["amount_wei"])==n and d["block_number"]==h and d["block_hash"].lower()==bh
               and d["campaign_id"]==CAMPAIGN and d["token_id"]==TOKEN and d["chain_id"]==CHAIN
               and d["source_address"].lower()==OWNER and d["distributor_address"].lower()==DISTRIBUTOR,
               "Preserved "+asset+" credit")
        receipts=rows("""SELECT r.request_key,r.audit_id,r.result_version,r.deposit_hash,a.state,a.operation
          FROM owner_intent_receipts_6572 r JOIN owner_intent_attempts_6572 a
          ON a.owner_address=r.owner_address AND a.request_key=r.request_key AND a.generation=r.generation
          WHERE a.token_id=? AND a.owner_address=? ORDER BY r.request_key""",(TOKEN,OWNER))
        ck(len(receipts)==9 and {CREATE_KEY,TOKEN_KEY,KEY,*("deposit:"+h for h in DEPOSITS),"deposit:"+NEW}.issubset({x["request_key"] for x in receipts})
           and sorted(x["operation"] for x in receipts)==sorted(["campaign_create","token_enable_verified","campaign_enable_verified","funding_deposit","funding_deposit","funding_deposit","token_enable_verified","campaign_enable_verified","token_disable"])
           and all(x["state"]=="committed" for x in receipts)
           and any(x["request_key"]==KEY and x["audit_id"]==18 and x["result_version"]=="sha256:76eddc0e24fe17e2a8e1b9a3d53cd2bb05b255d653baccaf5ad6e89eed29921d" for x in receipts),
           "Nine managed receipts preserved including refill and reactivations")
        ck(all(x["deposit_hash"]==x["request_key"][8:] for x in receipts if x["operation"]=="funding_deposit"),"Deposit receipts bind exact credited hashes")
        ck(not rows("SELECT request_key FROM owner_intent_attempts_6572 WHERE token_id=? AND state IN ('issued','running')",(TOKEN,)),"No active owner intent for SCPROV1")
        owner_audit=rows("SELECT id,action,actor,target,created_at FROM admin_audit_logs WHERE id>18 AND target IN (?,?) AND action IN ('owner_token_enable_verified_6572','owner_campaign_enable_verified_6572','owner_token_disable_6572') ORDER BY id",(TOKEN,CAMPAIGN))
        ck([(x["action"],x["target"]) for x in owner_audit]==[("owner_token_enable_verified_6572",TOKEN),("owner_campaign_enable_verified_6572",CAMPAIGN),("owner_token_disable_6572",TOKEN)] and all(x["actor"].lower()==OWNER for x in owner_audit) and {x["id"] for x in owner_audit}=={x["audit_id"] for x in receipts if x["audit_id"] is not None and x["audit_id"]>18},"Three owner transition audits linked to receipts")
        ck(admin[-1]["id"]<owner_audit[0]["id"]<owner_audit[1]["id"]<moderation[0]["id"]<owner_audit[2]["id"]<moderation[1]["id"]<moderation[2]["id"],"Observed cross-role transition order")
        repair=rows("SELECT claim_id,tx_hash FROM claim_accounting_audit_6568 WHERE claim_id=?",(CLAIM,))
        recon=rows("SELECT tx_hash,block_hash,block_number,gas_used FROM reconciliation_confirmations WHERE claim_id=?",(CLAIM,))
        ck(not repair,"No post-confirmation accounting repair")
        ck(not recon or (len(recon)==1 and recon[0]["tx_hash"].lower()==TX and recon[0]["block_number"]==HEIGHT and recon[0]["gas_used"]==tx["gas_used"]),
           "Any durable reconciliation evidence agrees")
        gas=sum(decimal(x["amount_wei"]) for x in rows("SELECT amount_wei FROM owner_campaign_funding_deposits_6562 WHERE asset='scv'"))
        gas-=sum(decimal(x["gas_spent_wei"]) for x in rows("SELECT gas_spent_wei FROM owner_campaign_funding_claims_6562 WHERE gas_settled=1"))
        contracts=rows("""SELECT DISTINCT lower(t.token_address) AS addr FROM owner_campaign_funding_deposits_6562 d
             LEFT JOIN faucet_tokens t ON t.id=d.token_id WHERE d.asset='erc20' ORDER BY addr""")
        due={}
        for x in contracts:
            addr=x["addr"]
            ck(isinstance(addr,str) and re.fullmatch(r"0x[0-9a-f]{40}",addr) is not None,"Valid protected ERC20 contract")
            due[addr]=sum(decimal(y["amount_wei"]) for y in rows("""SELECT d.amount_wei FROM owner_campaign_funding_deposits_6562 d JOIN faucet_tokens t ON t.id=d.token_id WHERE d.asset='erc20' AND lower(t.token_address)=?""",(addr,)))-sum(decimal(y["reserved_token_wei"]) for y in rows("""SELECT f.reserved_token_wei FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id JOIN faucet_tokens t ON t.id=f.token_id WHERE r.status='confirmed' AND lower(t.token_address)=?""",(addr,)))
        ck(gas>=GAS_CREDIT-spent and CONTRACT in due and OTHER in due and all(v>=0 for v in due.values()),"Shared outstanding obligations recomputed")
        ck(due[CONTRACT]==AMOUNT and due[OTHER]>=AMOUNT,"SCPROV1 refill outstanding and prior other-contract credit protected")
        state={"claim_id":CLAIM,"tx_hash":TX,"nonce":a["nonce"],"gas_used":tx["gas_used"],
               "erc20_credited_wei":2*AMOUNT,"erc20_spent_wei":AMOUNT,"erc20_available_wei":AMOUNT,"credited_token_capacity":1,
               "gas_credited_wei":GAS_CREDIT,"gas_reserved_ceiling_wei":ceiling,"gas_spent_wei":spent,
               "gas_available_wei":GAS_CREDIT-spent,"active_token_reserve_wei":0,"active_gas_reserve_wei":0,
               "shared_native_due_wei":gas,"shared_token_due_wei":due,"confirmations":int(rt["confirmations"]),
               "new_deposit":next({k:d[k] for k in ("tx_hash","block_number","block_hash")} for d in ds if d["tx_hash"]==NEW),"reconciliation_hash":recon[0]["block_hash"].lower() if recon else None,
               "idempotency_key_present":True}
        fp=hashlib.sha256(json.dumps([t,c,mt,mc,rt,pub,holds,holdc,admin,moderation,owner_audit,r,tx,a,f,ds,receipts,repair,recon,state],sort_keys=True).encode()).hexdigest()
        return state,fp,key
    finally:
        con.rollback(); con.close()

def validate_transfer(l,bh):
    return (l["address"].lower()==CONTRACT and [x.lower() for x in l["topics"]]==TOPICS
            and l["data"].lower()==VALUE and l["transactionHash"].lower()==TX
            and l["blockHash"].lower()==bh and quantity(l["blockNumber"])==HEIGHT
            and l.get("removed",False) is False)

def chain_checks(s):
    common=min(quantity(rpc(u,"eth_blockNumber",[])) for u in NODES)-s["confirmations"]
    check(common>=HEIGHT,"Common confirmed block includes original payment")
    evidence=[]
    for i,u in enumerate(NODES,1):
        name=f"R0{i}"
        check(quantity(rpc(u,"eth_chainId",[]))==CHAIN,name+" chain")
        bh=block(u,HEIGHT); cb=block(u,common)
        tx=rpc(u,"eth_getTransactionByHash",[TX])
        rec=rpc(u,"eth_getTransactionReceipt",[TX])
        check(tx["hash"].lower()==TX and tx["blockHash"].lower()==bh and quantity(tx["blockNumber"])==HEIGHT
              and quantity(tx["chainId"])==CHAIN and tx["from"].lower()==DISTRIBUTOR
              and tx["to"].lower()==CONTRACT and quantity(tx["value"])==0 and tx["input"].lower()==DATA
              and quantity(tx["nonce"])==s["nonce"],name+" canonical direct ERC20 transfer calldata and nonce")
        check(rec["transactionHash"].lower()==TX and rec["blockHash"].lower()==bh and quantity(rec["blockNumber"])==HEIGHT
              and quantity(rec["status"])==1 and rec["from"].lower()==DISTRIBUTOR and rec["to"].lower()==CONTRACT
              and (s["reconciliation_hash"] is None or s["reconciliation_hash"]==bh),name+" successful canonical receipt")
        d=s["new_deposit"]; dh=d["block_number"]; dbh=block(u,dh)
        dt=rpc(u,"eth_getTransactionByHash",[NEW]); dr=rpc(u,"eth_getTransactionReceipt",[NEW])
        dtopics=[TRANSFER,"0x"+OWNER[2:].rjust(64,"0"),"0x"+DISTRIBUTOR[2:].rjust(64,"0")]
        dl=[l for l in dr["logs"] if l["address"].lower()==CONTRACT and l["topics"] and l["topics"][0].lower()==TRANSFER]
        check(common>=dh and dbh==d["block_hash"].lower() and dt["hash"].lower()==NEW and dt["blockHash"].lower()==dbh and quantity(dt["blockNumber"])==dh and quantity(dt["chainId"])==CHAIN and dt["from"].lower()==OWNER and dt["to"].lower()==CONTRACT and quantity(dt["value"])==0 and dt["input"].lower()=="0xa9059cbb"+DISTRIBUTOR[2:].rjust(64,"0")+format(AMOUNT,"064x") and dr["transactionHash"].lower()==NEW and dr["blockHash"].lower()==dbh and quantity(dr["blockNumber"])==dh and quantity(dr["status"])==1 and len(dl)==1 and [x.lower() for x in dl[0]["topics"]]==dtopics and dl[0]["data"].lower()==VALUE and dl[0]["transactionHash"].lower()==NEW and dl[0]["blockHash"].lower()==dbh and quantity(dl[0]["blockNumber"])==dh and not dl[0].get("removed",False),name+" canonical refill exact transfer")
        transfers=[l for l in rec["logs"] if l["address"].lower()==CONTRACT and l["topics"] and l["topics"][0].lower()==TRANSFER]
        check(len(transfers)==1 and validate_transfer(transfers[0],bh),name+" exact single Transfer event")
        gas=quantity(rec["gasUsed"]); price=quantity(rec["effectiveGasPrice"])
        check(gas==s["gas_used"] and price>0 and gas*price==s["gas_spent_wei"],name+" exact receipt gas settlement")
        balances={}
        for addr,due in s["shared_token_due_wei"].items():
            raw=rpc(u,"eth_call",[{"to":addr,"data":"0x70a08231"+DISTRIBUTOR[2:].rjust(64,"0")},hex(common)])
            check(isinstance(raw,str) and re.fullmatch(r"0x[0-9a-fA-F]{64}",raw) is not None and int(raw,16)>=due,name+" shared ERC20 solvency "+addr)
            balances[addr]=int(raw,16)
        native=quantity(rpc(u,"eth_getBalance",[DISTRIBUTOR,hex(common)]))
        check(native>=s["shared_native_due_wei"],name+" shared native solvency")
        evidence.append((bh,cb,gas,price,balances,native,quantity(transfers[0]["logIndex"])))
        # A bounded, exact-topic scan of the controlled acceptance window;
        # if the RPC does not expose logs, no independent duplicate-free assertion.
        if common-BEFORE>100000:
            PENDING.append(name+" duplicate scan window exceeds 100000 blocks")
        else:
            logs=[]
            try:
                for start in range(BEFORE+1,common+1,2000):
                    result=rpc(u,"eth_getLogs",[{"address":CONTRACT,"topics":TOPICS,"fromBlock":hex(start),"toBlock":hex(min(start+1999,common))}])
                    if not isinstance(result,list):
                        raise RuntimeError("invalid log list")
                    logs.extend(result)
            except Exception:
                PENDING.append(name+" duplicate scan RPC unavailable")
            else:
                check(len(logs)==1 and validate_transfer(logs[0],bh) and quantity(logs[0]["logIndex"])==evidence[-1][-1],
                      name+" exactly one distributor-to-recipient Transfer in acceptance window")
    check(evidence[0]==evidence[1],"Dual RPC receipt, gas and common balances agree")
    for i,u in enumerate(NODES,1):
        check(quantity(rpc(u,"eth_chainId",[]))==CHAIN
              and quantity(rpc(u,"eth_blockNumber",[]))-common>=s["confirmations"]
              and block(u,s["new_deposit"]["block_number"])==s["new_deposit"]["block_hash"].lower() and block(u,HEIGHT)==evidence[0][0] and block(u,common)==evidence[0][1],f"R0{i} final canonical reread")
    print(json.dumps({"claim_block_hash":evidence[0][0],"common_height":common,"common_hash":evidence[0][1],
          "gas_used":evidence[0][2],"effective_gas_price_wei":evidence[0][3],"distributor_token_balances_wei":evidence[0][4],
          "distributor_native_balance_wei":evidence[0][5],"log_index":evidence[0][6],"duplicate_scan_from":BEFORE+1},indent=2))

def public_get(path,params=None,key=None):
    if path not in {"/api/v1/claim/"+CLAIM,"/api/v1/claim-result","/api/v1/campaigns/compatibility"}:
        raise RuntimeError("non-read route")
    url=ORIGIN+path+("?" + urllib.parse.urlencode(params) if params else "")
    headers={"Accept":"application/json","Cache-Control":"no-cache"}
    if key is not None:
        headers["Idempotency-Key"]=key
    req=urllib.request.Request(url,headers=headers,method="GET")
    with urllib.request.build_opener(RejectRedirect()).open(req,timeout=15) as resp:
        if resp.status!=200: raise RuntimeError("unexpected HTTP status")
        raw=resp.read(1024*1024+1)
        if len(raw)>1024*1024: raise RuntimeError("HTTP evidence too large")
        return json.loads(raw)

def recovery(key):
    for path,params,k in [("/api/v1/claim/"+CLAIM,None,None),
         ("/api/v1/claim-result",{"address":RECIPIENT,"token_id":TOKEN,"campaign_id":CAMPAIGN},key)]:
        try:
            r=public_get(path,params,k)
        except Exception as exc:
            PENDING.append(path+" read-only recovery unavailable ("+type(exc).__name__+")")
            continue
        check(r["id"]==CLAIM and r["address"].lower()==RECIPIENT and r["token_id"]==TOKEN
              and r["campaign_id"]==CAMPAIGN and r["tx_hash"].lower()==TX and r["status"]=="confirmed"
              and decimal(r["amount_wei"])==AMOUNT,path+" original result recovered, no submission")

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db",default="/var/lib/scavium-faucet/scavium-faucet.db")
    args=parser.parse_args()
    state,fp,key=snapshot(args.db)
    print(json.dumps(state,indent=2))
    chain_checks(state)
    recovery(key)
    check(snapshot(args.db,False)==(state,fp,key),"Final relevant SQLite snapshot unchanged")
    print("SCPROV1 ORIGINAL CLAIM SQLITE, DUAL RPC RECEIPT, ECONOMICS: PASS",CHECKS,"checks")
    if PENDING:
        print("FULL READ-ONLY ACCEPTANCE PENDING:",json.dumps(PENDING))
        return 2
    print("SCPROV1 RC1/RC2 SCOPED READ-ONLY ACCEPTANCE: PASS")
    print("Scope: tested SCPROV1 transitions and accounting only; not full RC1/RC2, role matrix or multiplatform acceptance.")
    print("Publication moderation has no free-text reason in this API; separate documented limitation.")
    return 0

if __name__=="__main__":
    try:
        raise SystemExit(main())
    except Exception as exc:
        print("SCPROV1 RC1/RC2 READ-ONLY ACCEPTANCE: FAIL",type(exc).__name__,
              str(exc) if type(exc) is RuntimeError else "unavailable or invalid evidence",flush=True)
        raise SystemExit(1)
