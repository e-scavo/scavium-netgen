#!/usr/bin/env python3
"""Offline DOCUMENTATION fixture verifier for 6572, not production crypto or a Faucet implementation."""
import hashlib
import json
import re
import sys
from pathlib import Path
from datetime import datetime

PROTOCOL="scavium-faucet-owner-intent/6572"
COMMON=set("protocol audience chain_id owner_address operation resource_type resource_id request_key token_id registration_id token_contract token_type decimals amount_wei daily_budget_wei".split())
EXTRA={
    "campaign_create": "name scope budget_wei enabled starts_at ends_at expected_token_version",
    "campaign_update": "name scope budget_wei enabled starts_at ends_at expected_updated_at expected_version expected_token_version",
    "campaign_disable": "expected_version expected_token_version",
    "token_enable_verified": "expected_version campaign_id expected_campaign_version",
    "campaign_enable_verified": "expected_version expected_token_version",
    "token_disable": "expected_version",
    "funding_deposit": "asset tx_hash origin_policy_id policy_id policy_revision policy_expires_at erc20_recipient scv_recipient min_canonical_confirmations",
}
ADDR=r"0x[0-9a-f]{40}"
HASH=r"0x[0-9a-f]{64}"
VER=r"sha256:[0-9a-f]{64}"
DEC=r"0|[1-9][0-9]*"
ID=r"[A-Za-z0-9][A-Za-z0-9_.-]{0,95}"
KEY=r"[A-Za-z0-9][A-Za-z0-9._~-]{0,127}"
TS=r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d{0,8}[1-9])?Z"
def match(pattern,value):
    return isinstance(value,str) and re.fullmatch(pattern,value) is not None
def check_timestamp(v):
    assert match(TS,v), v
    datetime.fromisoformat(v.replace("Z","+00:00"))
def check_intent(i):
    assert isinstance(i,dict) and all(isinstance(k,str) and isinstance(v,str) for k,v in i.items())
    op=i["operation"]; assert op in EXTRA
    assert set(i)==COMMON|set(EXTRA[op].split()), (op,set(i)^(COMMON|set(EXTRA[op].split())))
    assert i["protocol"]==PROTOCOL and i["token_type"]=="erc20"
    assert re.fullmatch(r"https://[a-z0-9.-]+(?::[0-9]+)?",i["audience"])
    assert i["resource_type"]==("token" if op.startswith("token_") else "campaign")
    if i["resource_type"]=="token": assert i["resource_id"]==i["token_id"]
    for k in ("owner_address","token_contract","erc20_recipient","scv_recipient"):
        if k in i: assert match(ADDR,i[k]) and int(i[k],16)>0,k
    for k in ("token_id","registration_id","resource_id","campaign_id"):
        if k in i: assert match(ID,i[k]),k
    for k in ("chain_id","decimals","amount_wei","daily_budget_wei","budget_wei","min_canonical_confirmations"):
        if k in i: assert match(DEC,i[k]) and int(i[k])<2**256,k
    assert int(i["chain_id"])>0 and int(i["amount_wei"])>0 and 0<=int(i["decimals"])<=255
    for k in ("expected_version","expected_campaign_version","expected_token_version","policy_revision"):
        if k in i: assert match(VER,i[k]),k
    for k in ("expected_updated_at","policy_expires_at","starts_at","ends_at"):
        if k in i and (i[k] or k not in ("starts_at","ends_at")): check_timestamp(i[k])
    for v in i.values():
        v.encode("utf-8","strict")
        assert not any(ord(c)<32 or 127<=ord(c)<=159 for c in v)
    if op in ("campaign_create","campaign_update"):
        assert i["name"] and i["name"].strip()==i["name"]
        assert i["scope"] in ("public","invite","allowlist")
        assert i["enabled"]=="false" and int(i["budget_wei"])>0
    if op=="funding_deposit":
        assert i["asset"] in ("erc20","scv") and match(HASH,i["tx_hash"])
        assert i["request_key"]=="deposit:"+i["tx_hash"]
        for k in ("origin_policy_id","policy_id"): assert match(r"pol_[0-9a-f]{32}",i[k]),k
        assert 1<=int(i["min_canonical_confirmations"])<=2**53-1
    else:
        assert match(KEY,i["request_key"])
def lp1(obj):
    out=bytearray(b"SCAVIUM-FAUCET-INTENT-LP1\n")
    for key in sorted(obj):
        k=key.encode("ascii"); v=obj[key].encode("utf-8")
        out.extend(str(len(k)).encode("ascii")+b":"+k+str(len(v)).encode("ascii")+b":"+v)
    return bytes(out)
def hashes(i):
    check_intent(i)
    full=lp1(i)
    stable=lp1({k:i[k] for k in COMMON|{"asset","tx_hash","origin_policy_id"}}) if i["operation"]=="funding_deposit" else full
    return hashlib.sha256(stable).hexdigest(),hashlib.sha256(full).hexdigest()
def message(c):
    i=c["intent"]
    return "\n".join(("SCAVIUM Faucet owner intent v6572",
        "Audience: "+i["audience"],"Chain ID: "+i["chain_id"],"Owner: "+i["owner_address"],
        "Operation: "+i["operation"],"Resource: "+i["resource_type"]+":"+i["resource_id"],
        "Request key: "+i["request_key"],"Request SHA256: "+c["request_sha256"],
        "Intent SHA256: "+c["intent_sha256"],"Attempt: "+c["attempt_generation"],
        "Challenge ID: "+c["challenge_id"],"Nonce: "+c["nonce"],
        "Issued at: "+c["issued_at"],"Expires at: "+c["expires_at"]))
# Minimal Keccak-256 and secp256k1 reference for STATIC PUBLIC TEST VECTORS ONLY.
# Use audited crypto libraries, not this code, for production signing/verification.
MASK=(1<<64)-1
RC=[0x0000000000000001,0x0000000000008082,0x800000000000808a,0x8000000080008000,
    0x000000000000808b,0x0000000080000001,0x8000000080008081,0x8000000000008009,
    0x000000000000008a,0x0000000000000088,0x0000000080008009,0x000000008000000a,
    0x000000008000808b,0x800000000000008b,0x8000000000008089,0x8000000000008003,
    0x8000000000008002,0x8000000000000080,0x000000000000800a,0x800000008000000a,
    0x8000000080008081,0x8000000000008080,0x0000000080000001,0x8000000080008008]
ROT=[[0,36,3,41,18],[1,44,10,45,2],[62,6,43,15,61],[28,55,25,21,56],[27,20,39,8,14]]
def rol(x,n): return ((x<<n)|(x>>(64-n)))&MASK
def keccak256(data):
    rate=136
    buf=bytearray(data); buf.append(1)
    buf.extend(b"\0"*((-len(buf))%rate)); buf[-1]|=128
    a=[0]*25
    for off in range(0,len(buf),rate):
        for j in range(rate//8): a[j]^=int.from_bytes(buf[off+8*j:off+8*j+8],"little")
        for rc in RC:
            c=[a[x]^a[x+5]^a[x+10]^a[x+15]^a[x+20] for x in range(5)]
            d=[c[(x-1)%5]^rol(c[(x+1)%5],1) for x in range(5)]
            for y in range(5):
                for x in range(5): a[x+5*y]^=d[x]
            b=[0]*25
            for y in range(5):
                for x in range(5): b[y+5*((2*x+3*y)%5)]=rol(a[x+5*y],ROT[x][y])
            for y in range(5):
                for x in range(5): a[x+5*y]=b[x+5*y]^((~b[(x+1)%5+5*y])&b[(x+2)%5+5*y])
            a[0]^=rc
    return b"".join(v.to_bytes(8,"little") for v in a)[:32]
def personal_digest(m):
    b=m.encode("utf-8")
    return keccak256(b"\x19Ethereum Signed Message:\n"+str(len(b)).encode("ascii")+b)
P=0xfffffffffffffffffffffffffffffffffffffffffffffffffffffffefffffc2f
N=0xfffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141
G=(0x79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798,
   0x483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8)
def ec_add(a,b):
    if a is None:return b
    if b is None:return a
    x,y=a; u,v=b
    if x==u and (y+v)%P==0:return None
    slope=((3*x*x)*pow(2*y,-1,P) if a==b else (v-y)*pow(u-x,-1,P))%P
    t=(slope*slope-x-u)%P
    return t,(slope*(x-t)-y)%P
def ec_mul(k,a=G):
    k%=N; r=None
    while k:
        if k&1:r=ec_add(r,a)
        a=ec_add(a,a); k>>=1
    return r
def address(pub):
    assert pub is not None
    return "0x"+keccak256(b"".join(v.to_bytes(32,"big") for v in pub))[-20:].hex()
def recover(digest,sig):
    raw=bytes.fromhex(sig[2:]); assert sig.startswith("0x") and len(raw)==65
    r=int.from_bytes(raw[:32],"big"); s=int.from_bytes(raw[32:64],"big")
    v=raw[64]-(27 if raw[64]>=27 else 0)
    assert 0<r<N and 0<s<=N//2 and v in (0,1)
    x=r; y=pow((x*x*x+7)%P,(P+1)//4,P)
    assert (y*y-x*x*x-7)%P==0
    if y%2!=v:y=P-y
    z=int.from_bytes(digest,"big")
    q=ec_mul(pow(r,-1,N),ec_add(ec_mul(s,(x,y)),ec_mul(-z,G)))
    return address(q)
def no_duplicates(pairs):
    out={}
    for k,v in pairs:
        assert k not in out, "duplicate JSON key: "+k
        out[k]=v
    return out

def verify(data):
    assert __debug__, "Run without Python -O"
    assert keccak256(b"").hex()=="c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470"
    assert keccak256(b"abc").hex()=="4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45"
    assert address(G)=="0x7e5f4552091a69125d5dfcb7b8c2659029395bdf"
    assert data["schema"]=="scavium-faucet-owner-economic-contract-fixtures/6572-r2"
    cases=data["http_cases"]; vectors=data["intent_vectors"]; negatives=data["negative_vectors"]
    ctx=data["fixture_context"]
    seen_challenge=set(); seen_nonce=set()
    op_set=set()
    for name,v in vectors.items():
        c=v["challenge"]; i=c["intent"]; op=i["operation"]; op_set.add(op)
        assert i["owner_address"]==ctx["owner_address"]==address(G)
        assert i["chain_id"]==ctx["chain_id"] and i["audience"]==ctx["audience"]
        assert c["proof_type"]=="owner_intent_eip191_6572"
        assert match(r"wch_int_[0-9a-f]{32}",c["challenge_id"])
        assert match(r"[0-9a-f]{64}",c["nonce"])
        assert c["challenge_id"] not in seen_challenge and c["nonce"] not in seen_nonce
        seen_challenge.add(c["challenge_id"]);seen_nonce.add(c["nonce"])
        assert match(DEC,c["attempt_generation"]) and int(c["attempt_generation"])>=1
        assert c["previous_generation_fenced"]==(int(c["attempt_generation"])>1)
        check_timestamp(c["issued_at"]);check_timestamp(c["expires_at"])
        def epoch_ns(t):
            from datetime import timezone
            head,sep,frac=t[:-1].partition(".")
            seconds=int(datetime.fromisoformat(head).replace(tzinfo=timezone.utc).timestamp())
            return seconds*10**9+(int(frac.ljust(9,"0")) if sep else 0)
        ttl=epoch_ns(c["expires_at"])-epoch_ns(c["issued_at"])
        assert 0<ttl<=120*10**9
        if op=="funding_deposit":
            assert epoch_ns(c["expires_at"])<=epoch_ns(i["policy_expires_at"])
        r,h=hashes(i)
        assert r==c["request_sha256"] and h==c["intent_sha256"],name
        assert bytes.fromhex(v["canonical_intent_hex"])==lp1(i)
        logical={k:i[k] for k in COMMON|{"asset","tx_hash","origin_policy_id"}} if op=="funding_deposit" else i
        assert bytes.fromhex(v["canonical_request_hex"])==lp1(logical)
        assert hashlib.sha256(bytes.fromhex(v["canonical_request_hex"])).hexdigest()==r
        assert c["message"]==message(c) and not c["message"].endswith("\n")
        d=personal_digest(c["message"])
        assert v["eip191_digest"]=="0x"+d.hex()
        assert recover(d,v["signature"])==v["recovered_address"]==ctx["owner_address"]
        # Reordering input fields cannot change LP1.
        assert lp1(dict(reversed(list(i.items()))))==lp1(i)
        generic=v["generic_proof_setup"]
        assert recover(personal_digest(generic["message"]),generic["signature"])==ctx["owner_address"]
        issue=cases["issue_"+name]
        assert issue["method"]=="POST" and issue["path"]=="/api/v1/wallet/intent-challenge" and issue["http_status"]==201
        assert issue["body"]==c
        assert issue["request_body"]=={"owner_address":ctx["owner_address"],"wallet_challenge_id":generic["challenge_id"],"wallet_signature":generic["signature"],"intent":i}
    assert op_set==set(EXTRA)
    # Every signed mutation fixture matches the actual HTTP body, CAS and receipt.
    mutation_ops=set()
    for name,h in cases.items():
        if "intent_vector" not in h:continue
        v=vectors[h["intent_vector"]]; c=v["challenge"];i=c["intent"];op=i["operation"];mutation_ops.add(op)
        expect={"owner_address":i["owner_address"],"wallet_challenge_id":c["challenge_id"],"wallet_signature":v["signature"],"request_key":i["request_key"]}
        if op in ("campaign_create","campaign_update"):
            expect.update(id=i["resource_id"],name=i["name"],token_id=i["token_id"],scope=i["scope"],budget_wei=i["budget_wei"],
                          enabled=False,starts_at=i["starts_at"],ends_at=i["ends_at"],expected_token_version=i["expected_token_version"])
            if op=="campaign_update":expect.update(expected_updated_at=i["expected_updated_at"],expected_version=i["expected_version"])
        elif op=="funding_deposit":
            expect.update({k:i[k] for k in ("asset","tx_hash","origin_policy_id","policy_id","policy_revision","policy_expires_at")})
        else:expect.update({k:i[k] for k in EXTRA[op].split()})
        assert h["request_body"]==expect,name
        body=h["body"]
        assert h["http_status"]==(201 if op in ("campaign_create","funding_deposit") else 200)
        if op=="funding_deposit":
            assert h["path"].endswith("/funding/deposits")
        else:
            rec=body.get("operation_receipt",body)
            for k in ("request_sha256","intent_sha256","attempt_generation"):assert rec[k]==c[k],(name,k)
            for k in ("request_key","operation","resource_type","resource_id"):assert rec[k]==i[k],(name,k)
            assert rec["status"]=="committed" and rec["applied"] is True and rec["replayed"] is False
            assert rec["resource_version"]==body["owner_lifecycle"]["resource_version"]
    assert mutation_ops==set(EXTRA)
    # Legacy wire types and full managed states.
    legacy=cases["config_legacy"]["body"]; managed=cases["config_managed"]["body"]
    assert "owner_economic_lifecycle" not in legacy
    assert {k:v for k,v in managed.items() if k!="owner_economic_lifecycle"}==legacy
    assert isinstance(legacy["chain_id"],int)
    assert managed["owner_economic_lifecycle"]["intent_encoding"]=="SCAVIUM-INTENT-LP1"
    assert managed["owner_economic_lifecycle"]["intent_audience"]==ctx["audience"]
    assert cases["config_capability_disabled"]["body"]["owner_economic_lifecycle"]["enabled"] is False
    for st in ("preparation","enabled","owner_disabled","admin_hold","resume_required","blocked"):
        t=cases["token_"+st]["body"]["tokens"][0];lc=t["owner_lifecycle"]
        assert lc["state"]==st and lc["mode"]=="managed"
        assert t["distribution_enabled"]==lc["distribution_enabled"]==(st=="enabled")
        assert isinstance(lc["amount_wei"],str) and isinstance(lc["daily_budget_wei"],str)
        if st in ("admin_hold","blocked"):
            assert not lc["can_create_draft"] and not lc["can_request_enable"]
    for st in ("draft","enabled","owner_disabled","admin_hold","resume_required","blocked"):
        c=cases["campaign_"+st]["body"]["campaigns"][0];lc=c["owner_lifecycle"]
        assert set(c)==set("ID Name TokenID Scope BudgetWei Enabled StartsAt EndsAt OwnerAddress CreatedAt UpdatedAt owner_lifecycle".split())
        assert lc["state"]==st and c["Enabled"]==lc["campaign_authorized"]
        assert c["BudgetWei"]==int(lc["budget_wei"]) and c["BudgetWei"]>2**53
        assert lc["campaign_enabled"]==(st=="enabled")
        if st in ("admin_hold","blocked"):assert not lc["can_fund"]
        check_timestamp(c["UpdatedAt"])
    for name in ("token_legacy","campaign_legacy"):
        for o in cases[name]["body"]["tokens" if name=="token_legacy" else "campaigns"]:
            assert o["owner_lifecycle"]=={"version":"6572","mode":"legacy","state":"legacy","reason":"legacy_policy"}
    # Funding arithmetic and no premature enablement, including postcommit partial response.
    f=cases["funding_disabled_positive"]["body"]
    assert not f["enabled"] and not f["owner_lifecycle"]["distribution_enabled"] and f["owner_lifecycle"]["can_fund"]
    assert f["deposit_policy"]["can_credit_erc20"] and f["deposit_policy"]["can_credit_scv"]
    for name,h in cases.items():
        if not (name.startswith("funding_") or name.startswith("mutation_deposit_")):continue
        b=h["body"]
        if b["status"]=="credited_chain_snapshot_pending":
            assert h["http_status"]==201 and b["solvent"] is False and b["affordable_claims"]=="0"
            assert "deposit_policy" not in b
            continue
        for a in ("token","gas"):
            c,s,p,d=(int(b[a+"_"+k+"_wei"]) for k in ("credited","spent","pending","available"))
            assert d==max(0,c-s-p)
        expected=min(int(b["token_available_wei"])//int(b["per_claim_wei"]),
                     int(b["gas_available_wei"])//int(b["next_claim_gas_ceiling_wei"]),
                     max(0,int(b["budget_wei"])-int(b["token_spent_wei"])-int(b["token_pending_wei"]))//int(b["per_claim_wei"]))
        assert b["affordable_claims"]==str(expected if b["solvent"] else 0)
        for k in ("budget_wei","per_claim_wei","gas_available_wei","distributor_native_balance_wei","distributor_token_balance_wei","affordable_claims"):
            assert isinstance(b[k],str) and match(DEC,b[k])
    neg=cases["funding_hold_negative"]["body"]["deposit_policy"]
    assert not neg["can_credit_erc20"] and not neg["can_credit_scv"] and "policy_id" not in neg and "issued_at" not in neg
    old=cases["funding_policy_origin"]["body"]["deposit_policy"]
    cur=cases["funding_policy_renewed"]["body"]["deposit_policy"]
    rot=cases["funding_policy_rotated"]["body"]["deposit_policy"]
    assert old["expires_at"]<cases["funding_policy_expired"]["as_of"]
    assert old["policy_id"]!=cur["policy_id"] and old["revision"]!=cur["revision"]
    for k in ("chain_id","campaign_id","token_id","token_contract","erc20_recipient","scv_recipient"):
        assert old[k]==cur[k],k
    assert old["erc20_recipient"]!=rot["erc20_recipient"]
    assert old["scv_recipient"]!=rot["scv_recipient"]
    a=vectors["deposit_erc20_original"]["challenge"]; b=vectors["deposit_erc20_renewed"]["challenge"]
    assert a["request_sha256"]==b["request_sha256"] and a["intent_sha256"]!=b["intent_sha256"]
    assert b["previous_generation_fenced"] and b["attempt_generation"]=="2"
    assert a["intent"]["origin_policy_id"]==b["intent"]["origin_policy_id"]==old["policy_id"]
    assert a["intent"]["request_key"]==b["intent"]["request_key"]
    assert a["intent"]["tx_hash"]==b["intent"]["tx_hash"]
    assert b["intent"]["policy_id"]==cur["policy_id"]
    a=vectors["token_enable_verified"]["challenge"];b=vectors["token_enable_reissued"]["challenge"]
    assert a["intent"]==b["intent"] and a["request_sha256"]==b["request_sha256"]
    assert a["intent_sha256"]==b["intent_sha256"] and b["previous_generation_fenced"] and b["attempt_generation"]=="2"
    assert a["message"]!=b["message"]
    for st in ("never_issued","issued","in_flight","aborted","expired"):
        body=cases["recovery_"+st]["body"]
        assert body["status"]=="not_committed" and body["execution_state"]==st
        assert body["retry_eligible"]==(st in ("never_issued","aborted","expired"))
    for name,h in cases.items():
        if name.startswith("recovery_committed_"):
            assert h["body"]["status"]=="committed" and h["body"]["current_matches"] is True
        if name.startswith("recovery_superseded_"):
            assert h["body"]["status"]=="superseded" and h["body"]["current_matches"] is False
    rec=cases["recovery_committed_token_enable"]["body"]
    original=cases["mutation_token_enable_verified"]["body"]
    assert rec["request_sha256"]==original["request_sha256"] and rec["audit_id"]==original["audit_id"]
    dr=cases["recovery_deposit_committed"]["body"]; rh=cases["reconcile_erc20_credited"]["body"]
    assert dr["tx_hash"]==rh["tx_hash"] and dr["credited_amount_wei"]==rh["credited_amount_wei"] and dr["reconciliation_required"] is True
    assert cases["reconcile_not_credited"]["body"]["credited_amount_wei"]=="0"
    assert cases["admin_release_put"]["body"]["requires_reactivation"] is True and not cases["admin_release_put"]["body"]["held"]
    codes={h["http_status"] for n,h in cases.items() if n.startswith("error_")}
    assert {400,401,404,409,422,503}<=codes
    for n,h in cases.items():
        if n.startswith("error_"):
            assert set(h["body"])=={"code","message","details","request_id"} and isinstance(h["body"]["details"],dict)
    for n in negatives:
        v=vectors[n["base_vector"]];c=v["challenge"]
        if "change_intent" in n:
            changed={**c["intent"],**n["change_intent"]}
            if n["expected_http"]==400:
                try:check_intent(changed)
                except (AssertionError,ValueError,TypeError):pass
                else:raise AssertionError(n["name"])
            else:
                assert hashlib.sha256(lp1(changed)).hexdigest()!=c["intent_sha256"],n["name"]
        elif "change_challenge" in n:
            modified={**c,**n["change_challenge"]}
            assert personal_digest(message(modified))!=personal_digest(c["message"])
        elif "signature_override" in n:
            try:recover(personal_digest(c["message"]),n["signature_override"])
            except (AssertionError,ValueError):pass
            else:raise AssertionError(n["name"])
        elif "as_of" in n: assert n["as_of"]>c["expires_at"]
        elif n.get("use_generic_proof"): assert v["generic_proof_setup"]["challenge_id"]!=c["challenge_id"]
        elif n.get("duplicate_member"):
            try:json.loads('{"operation":"a","operation":"b"}',object_pairs_hook=no_duplicates)
            except AssertionError:pass
            else:raise AssertionError("duplicate key accepted")
        else:assert n.get("proof_consumed") is True
        assert n["expected_http"] in (400,401)
    for name,seq in data["recovery_sequences"].items():
        for h in seq.get("followup",[]):assert h in cases,(name,h)
        for k in ("mutation_case","issue_case","original_policy_case","new_policy_case"):
            if k in seq:assert seq[k] in cases
    print("DOCUMENTARY FIXTURES: PASS")
    print("HTTP examples:",len(cases))
    print("Signed intent vectors:",len(vectors))
    print("Negative vectors:",len(negatives))
    print("Recovery sequences:",len(data["recovery_sequences"]))
    print("Scope: static offline reference only; no backend, Flutter, SQLite or TESTNET executed.")
if __name__=="__main__":
    path=Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).with_name("SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json")
    verify(json.loads(path.read_text(encoding="utf-8"),object_pairs_hook=no_duplicates))
