from pathlib import Path
import zipfile,hashlib,json
work=Path('/mnt/data/impl26-5919-work')
repo=work
base=Path('/mnt/data/scavium-netgen-phaseX.impl26.iter5581-5822(1).zip')
previous=Path('/mnt/data/scavium-netgen-phaseX.impl26.iter5823-5918.zip')
output=Path('/mnt/data/scavium-netgen-phaseX.impl26.iter5823-5930.zip')
sha_file=Path(str(output)+'.sha256')
manifest_path='scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_MANIFEST_Corte5930.sha256'
audit='scavium-netgen/docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
root='scavium-netgen/docs/scavium-faucet/'
continuity=[root+f'SCAVIUM_Faucet_Impl26_{name}_Corte5930.md' for name in ['HANDOFF','PROMPT_MAESTRO','PROXIMA_TAREA']]
with zipfile.ZipFile(base) as z:
 assert z.testzip() is None
 original={i.filename:z.read(i) for i in z.infolist() if not i.is_dir()}
with zipfile.ZipFile(previous) as z:
 assert z.testzip() is None
 prior={i.filename:z.read(i) for i in z.infolist() if not i.is_dir()}
current={('scavium-netgen/'+f.relative_to(repo).as_posix()):f.read_bytes() for f in repo.rglob('*') if f.is_file()}
# Files written by build tooling outside the repository don't enter current.
changed=sorted(p for p,b in current.items() if original.get(p)!=b and p!=manifest_path)
deleted=sorted(set(original)-set(current))
assert not deleted, f'Unrecorded deletion of base file(s): {deleted[:10]}'
assert set(prior).issubset(set(changed)), f'Previous cumulative paths lost: {sorted(set(prior)-set(changed))[:10]}'
assert current[audit].startswith(prior[audit]) and len(current[audit])>len(prior[audit])
assert current[audit].startswith(original[audit])
assert all(c in changed for c in continuity)
assert root+'api.md' in changed
for name in ['069_claim_address_nocase_index.sql','070_admin_allowlist_receipt_origin_index.sql']:
 assert f'scavium-netgen/cmd/scavium-faucet/migrations/{name}' in changed
for name in ['admin_receipt_audit_iter5922.go','admin_keyed_audit_iter5919_test.go','admin_keyed_reopen_iter5924_test.go','campaign_disable_audit_iter5925_test.go']:
 assert any(p.endswith('/'+name) for p in changed),f'Missing {name}'
assert current['scavium-netgen/go.mod']==original['scavium-netgen/go.mod']
assert current['scavium-netgen/go.sum']==original['scavium-netgen/go.sum']
manifest=repo/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_MANIFEST_Corte5930.sha256'
manifest.write_text(''.join(f'{hashlib.sha256(current[x]).hexdigest()}  {x}\n' for x in changed),encoding='utf-8')
current[manifest_path]=manifest.read_bytes()
changed.append(manifest_path)
changed.sort()
with zipfile.ZipFile(output,'w',compression=zipfile.ZIP_DEFLATED,compresslevel=7) as z:
 for p in changed:
  info=zipfile.ZipInfo(p,date_time=(2026,12,2,12,0,0))
  info.compress_type=zipfile.ZIP_DEFLATED
  info.external_attr=(0o644 & 0xffff)<<16
  z.writestr(info,current[p],compress_type=zipfile.ZIP_DEFLATED,compresslevel=7)
ziphash=hashlib.sha256(output.read_bytes()).hexdigest()
sha_file.write_text(f'{ziphash}  {output.name}\n',encoding='utf-8')
with zipfile.ZipFile(output) as z:
 assert z.testzip() is None
 packed={i.filename:z.read(i) for i in z.infolist() if not i.is_dir()}
 assert set(packed)==set(changed)
 assert all(packed[k]==current[k] for k in packed)
 assert all(k in packed for k in continuity)
 for line in packed[manifest_path].decode('utf-8').splitlines():
  hash_expected,p=line.split('  ',1)
  assert hashlib.sha256(packed[p]).hexdigest()==hash_expected,p
 reconstructed=dict(original)
 reconstructed.update(packed)
 assert reconstructed==current,'Incremental fails complete reconstruction'
 assert set(prior).issubset(packed)
 assert packed[audit].startswith(prior[audit])
results={
 'zip':str(output),'sha_file':str(sha_file),'sha256':ziphash,'size_bytes':output.stat().st_size,
 'files_in_zip':len(changed),'modified_vs_5822':len([p for p in changed if p in original]),
 'new_vs_5822':len([p for p in changed if p not in original]),'deleted':len(deleted),
 'base_files':len(original),'final_reconstructed_files':len(current),
 'previous_cumulative_paths_preserved':len(prior),'continuity_docs_present':len(continuity),
 'audit_prefix_5918_preserved':True,'audit_prefix_5822_preserved':True,'crc':'PASS','reconstruction':'PASS',
 'changed_paths':changed
}
(work/'packaging_5930_result.json').write_text(json.dumps(results,indent=2),encoding='utf-8')
print(json.dumps({k:v for k,v in results.items() if k!='changed_paths'},indent=2))
