'use strict';
// Iter6501: fail-closed public status/config gating and out-of-order refreshes.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const src = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const A = '0x' + '1'.repeat(40);
function response(data, status=200) { return {ok:status>=200 && status<300,status,json:async()=>data}; }
function deferred(){let resolve;const promise=new Promise(r=>resolve=r);return {resolve,promise};}
function browser(config=response({chain_id:123,captcha_provider:'disabled'}), statuses=[response({status:'active'})]) {
  const nodes=new Map(),events={},posts=[];
  function node(id) {
    if (!nodes.has(id)) nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
      innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
      appendChild(v){if(!this.value)this.value=v.value},setAttribute(){},removeAttribute(){}});
    return nodes.get(id);
  }
  node('address').value=A;
  const fetch=async (url, opts={})=>{
    if(url==='/api/v1/config')return config;
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/status'){
      assert.ok(statuses.length, 'unexpected status probe');
      return statuses.shift();
    }
    if(url==='/api/v1/claim'){
      posts.push(opts);
      return response({id:'claim-test',address:A,status:'confirmed'},201);
    }
    if(url.startsWith('/api/v1/claim/')) return response({id:'claim-test',status:'confirmed',address:A});
    throw Error('unexpected URL '+url);
  };
  const window={crypto:{randomUUID(){return 'key-6501'}},addEventListener(e,fn){events[e]=fn}};
  vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,
    URL,BigInt,console,setInterval(){return 1},clearInterval(){}});
  return {node,posts,async init(){await events.DOMContentLoaded()},
    submit(){return node('claim-form').handlers.submit({preventDefault(){}})},
    refresh(){node('btn-refresh').handlers.click()}};
}
async function tick(){for(let i=0;i<15;i++)await Promise.resolve();}
(async()=>{
  let b=browser(response({chain_id:123,captcha_provider:'disabled'}),[response({status:'active'})]);
  await b.init(); assert.equal(b.node('btn-send').disabled,false);
  await b.submit();assert.equal(b.posts.length,1);
  for(const [conf,stat] of [
    [response({code:'failure'},500),response({status:'active'})],
    [response({chain_id:0,captcha_provider:'disabled'}),response({status:'active'})],
    [response({chain_id:123,captcha_provider:'unsupported'}),response({status:'active'})],
    [response({chain_id:123,captcha_provider:'disabled'}),response({code:'failure'},503)],
    [response({chain_id:123,captcha_provider:'disabled'}),response({status:'unexpected'})],
    [response({chain_id:123,captcha_provider:'disabled'}),response({})],
  ]) {
    b=browser(conf,[stat]);await b.init();assert.equal(b.node('btn-send').disabled,true);
    await b.submit();assert.equal(b.posts.length,0,'invalid config/status must not initiate POST');
  }
  b=browser(response({chain_id:123,captcha_provider:'disabled'}),
    [response({status:'paused'}),response({status:'active'})]);
  await b.init(); assert.equal(b.node('btn-send').disabled,true);
  await b.submit(); assert.equal(b.posts.length,0);
  b.refresh();await tick();assert.equal(b.node('btn-send').disabled,false);
  await b.submit();assert.equal(b.posts.length,1,'fresh active status allows one POST');

  const slow=deferred(),fast=deferred();
  b=browser(response({chain_id:123,captcha_provider:'disabled'}),[response({status:'active'}),slow.promise,fast.promise]);
  await b.init();b.refresh();await tick();b.refresh();await tick();
  fast.resolve(response({status:'active'}));await tick();assert.equal(b.node('btn-send').disabled,false);
  slow.resolve(response({status:'paused'}));await tick();assert.equal(b.node('btn-send').disabled,false,
    'stale paused status must not replace the newer public status');
  console.log('6501 public config/status: fail-closed HTTP, invalid payload, pause and stale refresh PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
