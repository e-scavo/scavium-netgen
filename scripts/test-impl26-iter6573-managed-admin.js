'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const {TextEncoder} = require('node:util');
const source = fs.readFileSync('cmd/scavium-faucet/internal/frontend/admin/managed-lifecycle-6573.js', 'utf8');
const storage = new Map([['scaviumAdminToken','admin-fixture']]);
const key = 'scaviumManagedAdminPending6573';
const version = 'sha256:' + 'a'.repeat(64);
const requests = [];
let response, confirmation = true, seq = 0;
function makePage() {
  const elements = {};
  for (const id of ['managedKind','managedId','managedReason','managedRead','managedHold','managedRelease','managedResolve','managedState','saveToken']) {
    elements[id] = {value:'', disabled:false, hidden:false, textContent:'', addEventListener(name,fn){this.listener=fn;}};
  }
  elements.managedKind.value = 'token'; elements.managedId.value = 'fixture-token'; elements.managedReason.value = 'test reason';
  vm.runInNewContext(source, {
    document:{getElementById:id=>elements[id]},
    sessionStorage:{getItem:k=>storage.get(k)??null,setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)},
    crypto:{randomUUID:()=>`fixture-${++seq}`}, TextEncoder,
    window:{confirm:()=>confirmation},
    fetch:async(path,opts)=>{requests.push({path,opts}); if (opts.method==='PUT') assert.ok(storage.has(key), 'persist before write'); return response(path,opts);}
  });
  return elements;
}
const state = (held=false, id='fixture-token') => ({kind:'token',id,held,requires_reactivation:held,resource_version:version});
const reply = (result,status=200) => ({ok:status<300,status,json:async()=>result});
(async()=>{
  let p = makePage();
  assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  response=async()=>reply(state()); await p.managedRead.onclick();
  assert.equal(p.managedHold.disabled,false); assert.equal(p.managedRelease.disabled,true);
  confirmation=false; await p.managedHold.onclick(); assert.equal(requests.length,1);
  confirmation=true;
  p.managedId.value='other'; p.managedId.oninput(); await p.managedHold.onclick(); assert.equal(requests.length,1);
  p.managedId.value='fixture-token'; await p.managedRead.onclick();
  storage.set('scaviumAdminToken','changed'); await p.managedHold.onclick(); assert.equal(requests.length,2);
  storage.set('scaviumAdminToken','admin-fixture'); await p.managedRead.onclick();
  response=async(path,opts)=>{const body=JSON.parse(opts.body); assert.equal(body.expected_version,version); assert.equal(body.action,'hold'); assert.equal(body.reason,'test reason'); assert.equal(opts.headers.Authorization,'Bearer admin-fixture'); return reply({...state(true),request_key:body.request_key,audit_id:'17'});};
  await p.managedHold.onclick(); assert.equal(storage.has(key),false); assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  response=async()=>reply(state(true)); await p.managedRead.onclick(); assert.equal(p.managedRelease.disabled,false);
  response=async()=>{throw new Error('lost response');}; await p.managedRelease.onclick();
  assert.ok(storage.has(key)); assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  const before=requests.length; await p.managedRelease.onclick(); assert.equal(requests.length,before);
  p=makePage(); assert.ok(p.managedHold.disabled && p.managedRelease.disabled); assert.equal(p.managedResolve.hidden,false);
  response=async()=>reply({...state(false),requires_reactivation:true}); await p.managedRead.onclick();
  assert.ok(p.managedHold.disabled && p.managedRelease.disabled); assert.equal(p.managedResolve.disabled,false);
  confirmation=false; p.managedResolve.onclick(); assert.ok(storage.has(key));
  confirmation=true; p.managedResolve.onclick(); assert.equal(storage.has(key),false); assert.ok(p.managedHold.disabled);
  await p.managedRead.onclick(); response=async()=>reply({code:'version_conflict'},409); await p.managedHold.onclick();
  assert.ok(storage.has(key)); assert.ok(p.managedHold.disabled);
  console.log('PASS: managed admin UI, explicit CAS, auth change, cancellation, session recovery marker, no replay, reconciliation, conflict');
  // Complete the prior fixture reconciliation, then moderate a publication.
  response=async()=>reply(state()); await p.managedRead.onclick(); p.managedResolve.onclick();
  p.managedKind.value='publication'; p.managedKind.onchange();
  const publication=(curation_status, distribution_enabled=false, updated_at='2026-12-16T00:00:00Z')=>({id:'fixture-token',curation_status,distribution_enabled,updated_at,published:curation_status!=='suspended'});
  response=async()=>reply(publication('provisional',true)); await p.managedRead.onclick();
  assert.equal(p.managedReason.disabled,true); assert.equal(p.managedHold.textContent,'Curate / restore publication');
  assert.equal(p.managedRelease.disabled,true); assert.equal(requests.at(-1).path,'/api/v1/admin/publication?token_id=fixture-token');
  response=async(path,opts)=>{
    assert.equal(path,'/api/v1/admin/publication'); assert.equal(opts.redirect,'error');
    const body=JSON.parse(opts.body); assert.deepEqual(body,{token_id:'fixture-token',action:'curate',expected_updated_at:'2026-12-16T00:00:00Z'});
    const saved=JSON.parse(storage.get(key)); assert.ok(saved.local_operation_id); assert.equal(saved.request_key,undefined);
    return reply(publication('curated',true,'2026-12-16T00:00:01Z'));
  };
  await p.managedHold.onclick(); assert.equal(storage.has(key),false);
  response=async()=>reply(publication('curated')); await p.managedRead.onclick(); assert.equal(p.managedRelease.disabled,false);
  response=async(path,opts)=>{assert.equal(JSON.parse(opts.body).action,'suspend'); return reply(publication('suspended',false,'2026-12-16T00:00:02Z'));};
  await p.managedRelease.onclick(); assert.equal(storage.has(key),false);
  response=async()=>reply(publication('suspended')); await p.managedRead.onclick(); assert.equal(p.managedHold.disabled,false); assert.equal(p.managedRelease.disabled,true);
  response=async()=>reply(publication('provisional')); await p.managedHold.onclick(); // mismatching 200 must not clear marker
  assert.ok(storage.has(key)); assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  p=makePage(); p.managedKind.value='publication'; p.managedKind.onchange();
  response=async()=>reply(publication('suspended')); await p.managedRead.onclick(); p.managedResolve.onclick(); assert.equal(storage.has(key),false);
  console.log('PASS: distinct publication moderation, correct CAS wire, active suspension blocked, restoration, mismatched response recovery');
  p.managedKind.value='campaign'; p.managedKind.onchange();
  response=async()=>reply({...state(true),kind:'campaign'}); await p.managedRead.onclick();
  assert.equal(p.managedHold.disabled,false,'effective inherited hold must not prevent explicit child hold');
  assert.equal(p.managedRelease.disabled,false);
  response=async()=>reply({code:'forbidden'},403); await p.managedRead.onclick(); assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  storage.set(key,'invalid'); p=makePage(); response=async()=>reply(state()); await p.managedRead.onclick(); assert.ok(p.managedHold.disabled && p.managedRelease.disabled);
  console.log('PASS: inherited hold, authorization refusal and corrupt recovery storage fail closed');
})().catch(e=>{console.error(e);process.exitCode=1;});
