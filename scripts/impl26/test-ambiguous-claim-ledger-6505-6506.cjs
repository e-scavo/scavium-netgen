'use strict';
// 6505/6506: isolate unresolved idempotency attempts per public identity.
// Real browser source, synthetic HTTP only. Never submits to real services.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const src = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const A = '0x' + '1'.repeat(40), B = '0x' + '2'.repeat(40), C = '0x' + '3'.repeat(40);
const store = new Map();
const storage = {getItem(k){return store.get(k)||null},setItem(k,v){store.set(k,v)},removeItem(k){store.delete(k)}};
let counter = 0;
const response = (data, status=200) => ({ok: status>=200 && status<300, status, json:async()=>data});
function browser(addr, outcomes) {
  const nodes = new Map(), events = {}, keys=[];
  function node(id) {
    if (!nodes.has(id)) nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
      innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
      appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});
    return nodes.get(id);
  }
  node('address').value = addr;
  const fetch = async (url, opts={}) => {
    if (url==='/api/v1/config') return response({chain_id:123,captcha_provider:'disabled'});
    if (url==='/api/v1/tokens') return response({tokens:[]});
    if (url==='/api/v1/status') return response({status:'active'});
    if (url==='/api/v1/claim') {
      keys.push({key:opts.headers['Idempotency-Key'],addr:JSON.parse(opts.body).address});
      const next = outcomes.shift();
      if (!next) throw Error('ambiguous delivery');
      return next;
    }
    if (url.startsWith('/api/v1/claim/')) return response({id:'claim-test',status:'queued',address:addr});
    throw Error('unexpected URL '+url);
  };
  vm.runInNewContext(src,{window:{crypto:{randomUUID(){return 'secure-key-'+(++counter)}},sessionStorage:storage,
    addEventListener(e,fn){events[e]=fn}},document:{getElementById:node,createElement:()=>node('dynamic')},
    fetch,URL,BigInt,console,setInterval(){return 1},clearInterval(){}});
  return {keys,node,async start(){await events.DOMContentLoaded()},async submit(){await node('claim-form').handlers.submit({preventDefault(){}})},
    edit(addr){node('address').value=addr;node('address').handlers.input()}};
}
(async()=>{
  store.clear();
  let first=browser(A,[]);await first.start();await first.submit();
  const keyA=first.keys[0].key;
  first.edit(B);first.edit(A);
  assert.match(first.node('msg').textContent,/earlier request.*may have been accepted/i,
    'return to unresolved identity must offer explicit safe reconciliation');
  let second=browser(B,[]);await second.start();await second.submit();
  const keyB=second.keys[0].key;assert.notEqual(keyA,keyB);
  let reloadA=browser(A,[response({id:'claim-A',status:'queued',address:A},202)]);
  await reloadA.start();await reloadA.submit();
  assert.equal(reloadA.keys[0].key,keyA,'A must recover its own uncertain attempt after B');
  let reloadB=browser(B,[response({id:'claim-B',status:'queued',address:B},202)]);
  await reloadB.start();await reloadB.submit();
  assert.equal(reloadB.keys[0].key,keyB,'A completion must not erase B uncertain attempt');
  let fresh=browser(A,[response({id:'claim-A2',status:'queued',address:A},202)]);
  await fresh.start();await fresh.submit();
  assert.notEqual(fresh.keys[0].key,keyA,'completed A must be retired');

  store.clear();
  const oldKey='old-recoverable-key';
  store.set('scavium-faucet-claim-attempt-v1',JSON.stringify({identity:A.toLowerCase()+'||false',key:oldKey,at:Date.now()}));
  first=browser(A,[]);await first.start();await first.submit();
  assert.equal(first.keys[0].key,oldKey,'v1 persisted attempt must still be recoverable');
  assert.equal(store.has('scavium-faucet-claim-attempt-v1'),false,'v1 must be migrated');
  assert.equal(store.has('scavium-faucet-claim-attempts-v2'),true);

  store.clear();
  first=browser(C,[response({code:'claim_rejected',details:{reason:'idempotency_key_conflict'}},403)]);
  await first.start();await first.submit();
  let conflictKey=first.keys[0].key;
  second=browser(C,[]);await second.start();await second.submit();
  assert.equal(second.keys[0].key,conflictKey,'ambiguous existing key conflict must not mint another key');
  // Expiry remains bounded and does not resurrect stale keys.
  const items=JSON.parse(store.get('scavium-faucet-claim-attempts-v2'));
  for(const item of items)item.at=Date.now()-60*60*1000;
  store.set('scavium-faucet-claim-attempts-v2',JSON.stringify(items));
  let expired=browser(C,[]);await expired.start();await expired.submit();
  assert.notEqual(expired.keys[0].key,conflictKey,'expired key cannot survive its safety window');
  console.log('6505-6506 ambiguous ledger: multiple identities, release isolation, legacy migration, conflict and expiry PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
