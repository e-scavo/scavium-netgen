#!/usr/bin/env python3
"""SCAVIUM Faucet Impl26 cut 6564: strict SHA256, historical shadow and EXDEV safety.
Only byte copies; never call os.link. Source is the *operator's* full 6563.1 ZIP.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6562 as core
from scripts.impl26 import verify_impl26_delivery_6562_1 as old2
from scripts.impl26 import verify_impl26_delivery_6563 as old3
from scripts.impl26 import verify_impl26_delivery_6563_1 as old

CUT='6564'
MANIFEST='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6564.txt'
DELTA='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6564.json'
AUDIT=core.AUDIT
OLD_MANIFEST='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563_1.txt'
OLD_MANIFEST_SHA='ccf46b665d9f3a76d24b899db89eb5b2a745ba74cf16a49ea74ddd6f6b7b0d33'
OLD_AUDIT_BYTES=2766205
OLD_AUDIT_SHA='bd31d521681f6b4ac21f78240dd79de2343497a1c63b6be6f5fe3f8c621cd48f'
MODIFIED=('cmd/scavium-faucet/internal/funding/models.go', 'cmd/scavium-faucet/internal/funding/service.go', 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go', 'cmd/scavium-faucet/internal/httpapi/handler.go', 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go')
EXPECTED_ORIGINAL_SHA={'cmd/scavium-faucet/internal/funding/models.go': '7619f33f192791f2f809279a20fe5315fc5229f9b2063910d04f8fdf9e920a07', 'cmd/scavium-faucet/internal/funding/service.go': 'b679991f062f53b7e627cba63964ed1f27c7b7de05605fd4aecc47da095f897c', 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go': 'f3276a78017a8f759524dc54717a4071344198b124a9723a554b105a55726781', 'cmd/scavium-faucet/internal/httpapi/handler.go': '3565ca7df127202256bee39d4801dabbc80c8dc721efad932632fd60bd126177', 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go': 'df619d48ac990c9953fddf670aceac4a10ad8df288dfdce974f4b738ac3d4c8c'}
NEW_GO=('cmd/scavium-faucet/internal/faucet/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/funding/deposit_policy_iter6564.go', 'cmd/scavium-faucet/internal/funding/models.go', 'cmd/scavium-faucet/internal/funding/service.go', 'cmd/scavium-faucet/internal/httpapi/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go', 'cmd/scavium-faucet/internal/httpapi/campaign_guidance_iter6564_test.go', 'cmd/scavium-faucet/internal/httpapi/handler.go', 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go')
REQUIRED=set(('cmd/scavium-faucet/internal/faucet/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/funding/deposit_policy_iter6564.go', 'cmd/scavium-faucet/internal/funding/models.go', 'cmd/scavium-faucet/internal/funding/service.go', 'cmd/scavium-faucet/internal/httpapi/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go', 'cmd/scavium-faucet/internal/httpapi/campaign_guidance_iter6564_test.go', 'cmd/scavium-faucet/internal/httpapi/handler.go', 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6564.json', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6564.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6564.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6564.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6564.log', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md', 'docs/scavium-faucet/historical-cuts/6564/cmd/scavium-faucet/internal/funding/models.go.original.txt', 'docs/scavium-faucet/historical-cuts/6564/cmd/scavium-faucet/internal/funding/service.go.original.txt', 'docs/scavium-faucet/historical-cuts/6564/cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go.original.txt', 'docs/scavium-faucet/historical-cuts/6564/cmd/scavium-faucet/internal/httpapi/handler.go.original.txt', 'docs/scavium-faucet/historical-cuts/6564/cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go.original.txt', 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md', 'scripts/check-impl26-functional-6564.sh', 'scripts/impl26/test_verify_impl26_delivery_6564.py', 'scripts/impl26/verify_impl26_delivery_6564.py'))

def require(ok):
    core.require(ok)

def safe(root, rel):
    return core.secure_path(root, rel)

def digest(blob):
    return hashlib.sha256(blob).hexdigest()

def archive_name(name):
    return 'docs/scavium-faucet/historical-cuts/6564/' + name + '.original.txt'

def verify(root):
    # New sealed cut 6564.1 accepts the operator's timeout-only adjustment.
    # In a reconstructed 6564 historical shadow this marker is absent;
    # the original 6564 verifier runs unchanged below.
    root = Path(root).resolve()
    if (root / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6564_1.txt').is_file():
        from scripts.impl26 import verify_impl26_delivery_6564_1 as next_cut
        return next_cut.verify(root)
    root=Path(root).resolve()
    require(root.is_dir())
    values=core.read_manifest(root, MANIFEST)
    require(set(values)=={core.ROOT_PART+n for n in REQUIRED})
    # This loop fails on any tampered, missing, symlinked or unsealed current file.
    for name, expected in values.items():
        require(core.sha_file(safe(root, name.removeprefix(core.ROOT_PART)))==expected)
    require(core.sha_file(safe(root,OLD_MANIFEST))==OLD_MANIFEST_SHA)
    delta=json.loads(safe(root,DELTA).read_text('utf-8'))
    require(delta['cut']==CUT and delta['base']=='6563.1')
    require(delta['base_manifest_sha256']==OLD_MANIFEST_SHA)
    require(delta['base_audit_bytes']==OLD_AUDIT_BYTES)
    require(delta['base_audit_sha256']==OLD_AUDIT_SHA)
    require(set(delta['changed'])==set(MODIFIED))
    require(set(delta['new_sources'])==set(('cmd/scavium-faucet/internal/faucet/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/funding/deposit_policy_iter6564.go', 'cmd/scavium-faucet/internal/httpapi/campaign_compatibility_iter6564.go', 'cmd/scavium-faucet/internal/httpapi/campaign_guidance_iter6564_test.go')))
    for name in MODIFIED:
        prev=safe(root,archive_name(name))
        require(core.sha_file(prev)==EXPECTED_ORIGINAL_SHA[name])
        require(delta['changed'][name] == {
            'archive':archive_name(name),
            'previous':EXPECTED_ORIGINAL_SHA[name],
            'current':core.sha_file(safe(root,name))
        })
        require(prev.read_bytes()!=safe(root,name).read_bytes())
    with safe(root,AUDIT).open('rb') as f:
        prefix=f.read(OLD_AUDIT_BYTES)
        suffix=f.read()
    require(digest(prefix)==OLD_AUDIT_SHA and b'Corte 6564' in suffix)
    # A complete old cut is reconstructed from exact archived bytes and
    # original audit prefix. It must pass the OLD verifier unmodified.
    names=(core.historical_filenames(root) | core.REQUIRED | old2.REQUIRED
           | old3.REQUIRED | old.REQUIRED
           | {core.MANIFEST,old2.MANIFEST,old3.MANIFEST,old.MANIFEST,
               AUDIT,OLD_MANIFEST})
    overrides={name:archive_name(name) for name in MODIFIED}
    with tempfile.TemporaryDirectory(prefix='scavium-6564-old-') as temp:
        shadow=Path(temp)/'scavium-netgen'
        shadow.mkdir()
        core.copy_tree(root,shadow,names,overrides,OLD_AUDIT_BYTES)
        require(old.verify(shadow)['status']=='PASS')
    return {
        'cut':CUT,'status':'PASS','verified_files':len(values),
        'reconstructed_6563_1':'PASS','historical_6563_chain':'PASS',
        'audit_append_only':'PASS','cross_filesystem_safe':True,
        'remote_side_effects':False,
    }

def main(argv=None):
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check-cut-6564',action='store_true',required=True)
    p.add_argument('--repo',default=str(ROOT))
    args=p.parse_args(argv)
    try:
        result=verify(args.repo)
        print(json.dumps(result,indent=2,sort_keys=True))
        return 0
    except (OSError,ValueError,UnicodeError,KeyError,TypeError,
            core.IntegrityError,AssertionError) as exc:
        print(json.dumps({'cut':CUT,'status':'FAIL','reason':'strict 6564 audit/hash/history verification failed'},
                         indent=2,sort_keys=True))
        return 1

if __name__=='__main__':
    raise SystemExit(main())
