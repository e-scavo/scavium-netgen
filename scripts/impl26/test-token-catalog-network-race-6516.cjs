'use strict';
// 6516: stale rejected transport/JSON errors cannot erase a newer accepted catalog.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const src = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const A = '0x' + '1'.repeat(40);
function response(data, status=200) { return {ok:status<400, status, json:async()=>data}; }
function deferred(){let resolve,reject;const promise=new Promise((yes,no)=>{resolve=yes;reject=no;});return {promise,resolve,reject};}
function fixture(answers){
  const nodes=new Map(),events={},posts=[];
  function node(id){if(!nodes.has(id)){
    const n={id,checked:false,disabled:false,textContent:'',className:'hidden',dataset:{},handlers:{},children:[],
      classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
      appendChild(o){this.children.push(o);if(this.id==='token-id'&&this._value===''&&this.children.length===1)this._value=o.value;},
      setAttribute(){},removeAttribute(){},focus(){}};
    let value='';Object.defineProperty(n,'value',{get(){return value},set(v){value=String(v)}});
    let html='';Object.defineProperty(n,'innerHTML',{get(){return html},set(v){html=v;if(this.id==='token-id'){this.children=[];value='';}}});
    nodes.set(id,n);
  }return nodes.get(id);}
  node('address').value=A;
  const fetch=async (url, opts={})=>{
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/tokens'){assert.ok(answers.length);return answers.shift();}
    if(url==='/api/v1/claim'){posts.push(opts);return response({id:'claim-test',address:A,status:'queued'},201);}
    if(url.startsWith('/api/v1/claim/'))return response({id:'claim-test',address:A,status:'confirmed'});
    throw Error('unrecognized URL '+url);
  };
  vm.runInNewContext(src,{window:{crypto:{randomUUID(){return 'key-6516'}},addEventListener(e,fn){events[e]=fn}},
    document:{getElementById:node,createElement:()=>({value:'',textContent:''})},fetch,URL,BigInt,console,
    setInterval(){return 1},clearInterval(){}});
  return {node,posts,async init(){await events.DOMContentLoaded()},refresh(){node('btn-refresh').handlers.click()},
    select(v){node('token-id').value=v;node('token-id').handlers.change()},
    submit(){return node('claim-form').handlers.submit({preventDefault(){}})}};
}
async function tick(){for(let i=0;i<30;i++)await Promise.resolve();}
(async()=>{
  const tokens=[{id:'native',symbol:'SCAV'}, {id:'asset2',symbol:'TEST'}];
  for(const mode of ['transport', 'json']){
    const old=deferred(),latest=deferred();
    const b=fixture([response({tokens}),old.promise,latest.promise]);
    await b.init(); b.select('asset2'); b.refresh();await tick(); b.refresh();await tick();
    latest.resolve(response({tokens}));await tick();
    assert.equal(b.node('btn-send').disabled,false);
    if(mode==='transport')old.reject(new Error('old network refused'));
    else old.resolve({ok:true,status:200,json:async()=>{throw Error('invalid JSON');}});
    await tick();
    assert.equal(b.node('token-id').value,'asset2', mode + ' must not replace selected asset');
    assert.equal(b.node('btn-send').disabled,false, mode + ' must not block healthy new result');
    await b.submit();
    assert.equal(JSON.parse(b.posts[0].body).token_id,'asset2');
  }
  const failing=deferred();
  const b=fixture([response({tokens}),failing.promise,response({tokens})]);
  await b.init();b.select('asset2');b.refresh();await tick();
  failing.reject(Error('latest lookup failed'));await tick();
  assert.equal(b.node('btn-send').disabled,true,'current network failure must remain fail-closed');
  b.refresh();await tick();
  assert.equal(b.node('btn-send').disabled,false,'explicit fresh catalog may restore selected token');
  console.log('6516: stale network/JSON failures cannot replace newer token catalog PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
