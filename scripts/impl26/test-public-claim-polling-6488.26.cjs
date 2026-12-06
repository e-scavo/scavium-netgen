'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const src = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const ADDRESS = '0x1111111111111111111111111111111111111111';
const TX = '0x' + 'a'.repeat(64);
const response = (data, status=200) => ({ok:status>=200 && status<300, status, json:async()=>data});
function browser() {
  const nodes = new Map(), events = {}, pending = [], timers = new Map(), storage = new Map();
  const posts = [];
  let tickId = 0;
  function node(id) {
    if (!nodes.has(id)) nodes.set(id, {id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
      innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},
      addEventListener(event, callback){this.handlers[event]=callback},
      appendChild(v){if(!this.value)this.value=v.value},setAttribute(){},removeAttribute(){},focus(){}});
    return nodes.get(id);
  }
  node('address').value = ADDRESS;
  const fetch = async (url, opts={}) => {
    if (url === '/api/v1/config') return response({chain_id:123,captcha_provider:'disabled',
      explorer_tx_url:'https://example.invalid/tx/{txHash}'});
    if (url === '/api/v1/tokens') return response({tokens:[]});
    if (url === '/api/v1/status') return response({status:'active'});
    if (url === '/api/v1/claim') {
      posts.push(opts);
      return response({id:'claim-'+posts.length,status:'sent',address:ADDRESS}, 202);
    }
    if (url.startsWith('/api/v1/claim/')) {
      const id=url.substring('/api/v1/claim/'.length);
      return new Promise((resolve,reject) => pending.push({id,
        respond(status='sent',http=200){resolve(response({id,status,tx_hash:TX,address:ADDRESS},http))},
        fail(){reject(Error('temporary transport failure'))}}));
    }
    throw Error('unexpected network request '+url);
  };
  const window = {sessionStorage:{getItem(k){return storage.get(k)||null},setItem(k,v){storage.set(k,v)},removeItem(k){storage.delete(k)}},
    crypto:{randomUUID(){return 'key-'+String(posts.length+1)}},addEventListener(e,fn){events[e]=fn}};
  const context=vm.createContext({window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,
    URL,BigInt,console,setInterval(fn){const id=++tickId;timers.set(id,fn);return id},clearInterval(id){timers.delete(id)}});
  vm.runInContext(src,context);
  return {node,posts,pending,timers,storage,
    async init(){await events.DOMContentLoaded()},
    async submit(){await node('claim-form').handlers.submit({preventDefault(){}})},
    tick(){for(const callback of [...timers.values()])callback()}};
}
const flush = async()=>{for(let i=0;i<8;i++)await Promise.resolve()};
(async()=>{
  // Immediate terminal response: poll interval is created before the first GET.
  const fast=browser();await fast.init();await fast.submit();
  assert.equal(fast.pending.length,1);assert.equal(fast.timers.size,1);
  fast.pending[0].respond('confirmed');await flush();
  assert.equal(fast.timers.size,0,'confirmed GET must stop timer even when immediate');
  assert.equal(fast.storage.has('scavium-faucet-last-claim-v1'),false);
  assert.match(fast.node('claim-kv').innerHTML,/Tx Hash/);
  assert.match(fast.node('explorer-link').innerHTML,/https:\/\/example\.invalid\/tx\//);
  fast.tick();assert.equal(fast.pending.length,1,'terminal claim must not be re-polled');

  // A stale old response cannot erase newer claim storage or override its UI.
  const stale=browser();await stale.init();await stale.submit();await stale.submit();
  assert.equal(stale.pending.length,2);
  assert.equal(stale.timers.size,1);
  stale.pending[0].respond('confirmed');await flush();
  assert.equal(stale.timers.size,1,'old terminal response cannot stop current timer');
  assert.equal(JSON.parse(stale.storage.get('scavium-faucet-last-claim-v1')).id,'claim-2');
  assert.doesNotMatch(stale.node('claim-kv').innerHTML,/confirmed/);
  stale.pending[1].respond('sent');await flush();
  stale.tick();assert.equal(stale.pending.length,3);
  stale.tick();assert.equal(stale.pending.length,3,'while a poll is in flight no overlapping GET');
  stale.pending[2].respond('confirmed');await flush();
  assert.equal(stale.timers.size,0);

  // Definitive 404 stops polling and removes a stale resume handle.
  const missing=browser();await missing.init();await missing.submit();
  missing.pending[0].respond('unknown',404);await flush();
  assert.equal(missing.timers.size,0);
  assert.equal(missing.storage.has('scavium-faucet-last-claim-v1'),false);

  // A transient transport error keeps the same id without a new POST.
  const retry=browser();await retry.init();await retry.submit();
  retry.pending[0].fail();await flush();
  assert.equal(retry.timers.size,1);
  retry.tick();assert.equal(retry.pending.length,2);
  retry.pending[1].respond('confirmed');await flush();
  assert.equal(retry.timers.size,0);
  assert.equal(retry.posts.length,1,'polling must never submit a new payment');
  console.log('6488.26 public claim polling: terminal, stale, overlap, 404, transport and tx explorer PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
