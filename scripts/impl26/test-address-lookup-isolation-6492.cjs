'use strict';
// Regression for an address switch while asynchronous status/history HTTP GETs
// are in flight. No real network, claim POST, wallet signing or funds.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const source = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const A = '0x' + '1'.repeat(40), B = '0x' + '2'.repeat(40);
function response(data, status=200) {return {ok:status>=200&&status<300,status,json:async()=>data};}
function browser() {
  const nodes = new Map(), events={}, pending=[], posts=[];
  function node(id) {
    if (!nodes.has(id)) nodes.set(id, {id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
      innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},
      addEventListener(event, callback){this.handlers[event]=callback},
      appendChild(v){if(!this.value)this.value=v.value},setAttribute(){},removeAttribute(){},focus(){}});
    return nodes.get(id);
  }
  node('address').value = A;
  const fetch=async(url, opts={})=>{
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled',explorer_tx_url:'https://example.invalid/tx/{txHash}'});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/claim'){posts.push(opts);throw Error('Claim POST must not be used by lookup');}
    if(url.startsWith('/api/v1/address/')) return new Promise((resolve,reject)=>{
      pending.push({url, resolve(data,code=200){resolve(response(data,code))},reject(){reject(Error('network'))}});
    });
    throw Error('unexpected URL '+url);
  };
  const window={sessionStorage:{getItem(){return null},setItem(){},removeItem(){}},crypto:{randomUUID(){return 'key'}} ,addEventListener(e,fn){events[e]=fn}};
  const context=vm.createContext({window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
    setInterval(){return 1},clearInterval(){}});
  vm.runInContext(source,context);
  return {node,pending,posts,async init(){await events.DOMContentLoaded()},
    status(){return node('btn-address-status').handlers.click()},
    history(){return node('btn-address-history').handlers.click()},
    change(address){node('address').value=address;node('address').handlers.input()},
  };
}
async function flush(){for(let i=0;i<8;i++)await Promise.resolve();}
(async()=>{
  const b=browser(); await b.init();
  b.status(); b.history(); assert.equal(b.pending.length,2);
  b.change(B);
  assert.equal(b.node('btn-address-status').disabled,false);
  assert.equal(b.node('btn-address-history').disabled,false);
  assert.equal(b.node('address-history-list').innerHTML,'');
  b.pending[0].resolve({address:A,eligible:true});b.pending[1].resolve({address:A,claims:[{id:'secret-A'}]}); await flush();
  assert.doesNotMatch(b.node('address-status-summary').innerHTML,/Eligible to claim/);
  assert.doesNotMatch(b.node('address-history-list').innerHTML,/secret-A/);
  b.status();b.history();assert.equal(b.pending.length,4);
  // Newer request on the same address wins, even when the earlier one finishes later.
  b.status();b.history();assert.equal(b.pending.length,6);
  b.pending[2].resolve({address:B,eligible:false,reason:'stale'});
  b.pending[3].resolve({address:B,claims:[{id:'old-B'}]});await flush();
  assert.equal(b.node('btn-address-status').disabled,true);
  assert.equal(b.node('btn-address-history').disabled,true);
  assert.doesNotMatch(b.node('address-history-list').innerHTML,/old-B/);
  b.pending[4].resolve({address:B,eligible:true});
  b.pending[5].resolve({address:B,claims:[{id:'new-B'}]});await flush();
  assert.match(b.node('address-status-summary').innerHTML,/Eligible to claim/);
  assert.match(b.node('address-history-list').innerHTML,/new-B/);
  assert.equal(b.node('btn-address-status').disabled,false);
  assert.equal(b.node('btn-address-history').disabled,false);
  // Response content that falsely claims another address must not be rendered.
  b.status();b.history();b.pending[6].resolve({address:A,eligible:true});b.pending[7].resolve({address:A,claims:[{id:'leak-A'}]});await flush();
  assert.doesNotMatch(b.node('address-history-list').innerHTML,/leak-A/);
  assert.match(b.node('msg').textContent,/mismatch/);
  // Failures from old sessions must not overwrite the current address.
  b.status();b.change(A);b.pending[8].reject();await flush();
  assert.equal(b.node('btn-address-status').disabled,false);
  assert.equal(b.posts.length,0);
  console.log('6492 address status/history isolation: stale, overlap, wallet/manual change, mismatch, errors PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
