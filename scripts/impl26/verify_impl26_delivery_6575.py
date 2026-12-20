#!/usr/bin/env python3
"""Read-only documentary cut verifier. SHA256 integrity, not runtime acceptance."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import sys
import zipfile

ROOT = Path(__file__).resolve().parents[2 if __file__.replace("\\", "/").endswith("scripts/impl26/verify_impl26_delivery_6575.py") else 1]
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6575.json"
REPO = "scavium-netgen"
BASE_SHA = "69222ab71abd8561416ead050501cb98f9b4917ad872ead18801f7fa42a24e58"
REGISTER = "docs/scavium_coordination_register.md"
CONTRACT = "docs/scavium-faucet/contrato-6572/SCAVIUM_Faucet_Impl26_CONTRATO_OWNER_ECONOMICO_Corte6572.md"
CONTRACT_SHA = "9e292cfa66df0207ecba84963f674a98275126c023fac66905d2a7119b7df973"
CUT = "6575"
REGISTER_SHA = "157e213c8e48d59dddf5c6d5c81226582657495fef1b9fc4850ad068f849e9fd"
EXPECTED = ['cmd/scavium-faucet/.agent/commands.md', 'cmd/scavium-faucet/.agent/current-prompt.md', 'cmd/scavium-faucet/.agent/roadmap.md', 'cmd/scavium-faucet/.agent/rules.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_DOCUMENTAL_Corte6575.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6575.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6575.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6575.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6575.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6575.md', 'docs/scavium-faucet/historical-cuts/6575/cmd/scavium-faucet/.agent/commands.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/cmd/scavium-faucet/.agent/current-prompt.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/cmd/scavium-faucet/.agent/roadmap.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/cmd/scavium-faucet/.agent/rules.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/docs/scavium-faucet/index.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/docs/scavium-faucet/phasex-extensions-roadmap.md.original.txt', 'docs/scavium-faucet/historical-cuts/6575/docs/scavium-faucet/phasex-impl26-static-implementation-audit.md.original.txt', 'docs/scavium-faucet/index.md', 'docs/scavium-faucet/phasex-extensions-roadmap.md', 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md', 'docs/scavium_coordination_register.md', 'scripts/impl26/verify_impl26_delivery_6575.py']
HEX = re.compile(r"[0-9a-f]{64}")
IDS = ['F-01', 'F-02', 'F-03', 'F-04', 'F-05', 'F-06', 'F-07', 'F-08', 'F-09', 'F-10', 'F-11', 'F-12', 'F-13', 'F-14', 'F-15', 'F-16', 'F-17', 'F-18', 'F-19', 'F-20', 'F-21', 'F-22', 'F-23', 'F-24', 'F-25', 'F-26', 'F-27', 'W-01', 'W-02', 'W-03', 'W-04', 'W-05', 'W-06', 'W-07', 'W-08', 'W-09', 'W-10', 'W-11', 'W-12', 'W-13', 'W-14', 'W-15', 'W-16', 'W-17', 'W-18', 'W-19', 'W-20', 'J-01', 'J-02', 'J-03', 'J-04', 'J-05', 'J-06', 'J-07', 'J-08', 'J-09']

def sha(data):
    return hashlib.sha256(data).hexdigest()

def norm(data):
    data.decode("utf-8")
    if b"\0" in data or b"\r" in data.replace(b"\r\n", b"\n"):
        raise ValueError("invalid text")
    return data.replace(b"\r\n", b"\n")

def need(condition, message):
    if not condition:
        raise ValueError(message)

def path(root, name):
    p = PurePosixPath(name)
    need(bool(p.parts) and not p.is_absolute() and ".." not in p.parts and str(p)==name and ":" not in name and "\\" not in name, "unsafe path: "+name)
    need(not any(root.joinpath(*p.parts[:i]).is_symlink() for i in range(1,len(p.parts)+1)), "symlink: "+name)
    return root.joinpath(*p.parts)

def matches(data, entry, strict):
    if len(data)==entry["size"] and sha(data)==entry["sha256"]:
        return True
    return not strict and entry["kind"]=="text" and sha(norm(data))==entry["normalized_sha256"] and len(norm(data))==entry["normalized_size"]

def verify(root, strict=False, base_zip=None, delta_zip=None, peer_root=None):
    raw = path(root, MANIFEST).read_bytes()
    m = json.loads(raw)
    need(m["project"]==REPO and m["cut"]==CUT and m["base_sha256"]==BASE_SHA and m["frozen_owner_contract"]=="6572 r2", "wrong manifest identity")
    rows = m["files"]
    names = [e["path"] for e in rows]
    need(len(names)==len(set(names)) and set(names)==set(EXPECTED), "manifest inventory mismatch")
    entries = {e["path"]:e for e in rows}
    for e in rows:
        n=e["path"]
        need(e["kind"] in ("text","binary") and e["action"] in ("added","modified") and HEX.fullmatch(e["sha256"]), "invalid entry "+n)
        need(matches(path(root,n).read_bytes(),e,strict), "digest mismatch "+n)
        if e["action"]=="modified":
            old=e["preimage"]
            need(old in entries and entries[old]["action"]=="added" and sha(path(root,old).read_bytes())==e["previous_sha256"],"bad preimage "+n)
            need(sha(path(root,n).read_bytes())!=e["previous_sha256"],"unchanged modified "+n)
        print("PASS",n)
    data=norm(path(root,REGISTER).read_bytes())
    need(sha(data)==REGISTER_SHA, "shared register identity mismatch")
    text=data.decode()
    found=re.findall(r"^\| ((?:F|W|J)-\d\d) \|",text,re.M)
    need(len(found)==len(set(found)) and set(found)==set(IDS), "pending IDs mismatch")
    need(sha(path(root,CONTRACT).read_bytes())==CONTRACT_SHA,"frozen contract mismatch")
    # Local references are real files, not invented source aliases.
    for line in text.splitlines():
        prefix="Faucet: " if REPO=="scavium-netgen" else "Wallet: "
        if "| "+prefix in line:
            ref=line.split("| "+prefix,1)[1].split(" |",1)[0]
            need(path(root,ref).is_file(),"missing evidence "+ref)
    print("PASS shared register ID inventory, local sources and frozen contract")
    if peer_root:
        peer=Path(peer_root).resolve()
        need(norm(path(peer,REGISTER).read_bytes())==data,"peer register mismatch")
        print("PASS peer register byte-equivalent (LF)")
    if delta_zip:
        with zipfile.ZipFile(delta_zip) as z:
            files=[i.filename for i in z.infolist() if not i.is_dir()]
            need(len(files)==len(set(files)) and set(files)=={REPO+"/"+n for n in names+[MANIFEST]},"delta ZIP inventory mismatch")
            for n in names+[MANIFEST]:
                need(z.read(REPO+"/"+n)==path(root,n).read_bytes(),"ZIP replay mismatch "+n)
        print("PASS exact incremental ZIP")
    if base_zip:
        need(sha(Path(base_zip).read_bytes())==BASE_SHA,"wrong base ZIP")
        with zipfile.ZipFile(base_zip) as b:
            original={}
            for i in b.infolist():
                if i.is_dir(): continue
                need(i.filename.startswith(REPO+"/"),"wrong base prefix")
                n=i.filename[len(REPO)+1:]
                need(n not in original,"duplicate base path")
                original[n]=b.read(i)
            for n,data0 in original.items():
                p=path(root,n)
                need(p.is_file(),"deleted base "+n)
                if n in entries:
                    e=entries[n]
                    need(e["action"]=="modified" and path(root,e["preimage"]).read_bytes()==data0,"preimage unequal to base "+n)
                else:
                    need(p.read_bytes()==data0,"unlisted change "+n)
            actual={p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file()}
            need(actual==set(original)|set(names)|{MANIFEST},"unexpected files in replay tree")
            for n,e in entries.items():
                need((n in original)==(e["action"]=="modified"),"action mismatch "+n)
        print("PASS full base comparison: no deletions or unlisted changes")
    print("DOCUMENTARY DELIVERY PASS",len(rows),"entries; no runtime certification")

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root",type=Path,default=ROOT)
    parser.add_argument("--strict",action="store_true")
    parser.add_argument("--base-zip",type=Path)
    parser.add_argument("--delta-zip",type=Path)
    parser.add_argument("--peer-root",type=Path)
    args=parser.parse_args()
    try:
        verify(args.root.resolve(),args.strict,args.base_zip,args.delta_zip,args.peer_root)
    except (OSError,ValueError,TypeError,KeyError,zipfile.BadZipFile) as e:
        print("FAIL:",e,file=sys.stderr)
        return 1
    return 0
if __name__=="__main__":
    sys.exit(main())
