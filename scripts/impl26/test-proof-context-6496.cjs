'use strict';
// A wallet challenge/signature must not cause a POST after the form or wallet
// changes. Synthetic browser only; never contacts an RPC or submits a claim.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const source = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const A = '0x' + '1'.repeat(40), B = '0x' + '2'.repeat(40);
function deferred() {let resolve;const promise=new Promise(r=>{resolve=r});return {promise,resolve};}
function browser() {
  const nodes=new Map(),events={},signatures=[],posts=[];
  const node=id=>{
    if(!nodes.has(id)) nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
      innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
      appendChild(x){if(!this.value)this.value=x.value},setAttribute(){},removeAttribute(){}});
    return nodes.get(id);
  };
  node('address').value=A;
  node('wallet-proof-enabled').checked=true;
  let walletAccount=A, onWalletChange, onNetworkChange;
  const adapter={
    account(){return walletAccount},async chainID(){return 123n},async connect(){onWalletChange(A)},
    async sign(){const call=deferred();signatures.push(call);return call.promise},
    disconnect(){walletAccount='';onWalletChange('')},dispose(){this.disconnect()},
  };
  const response=(data,code=200)=>({ok:code<400,status:code,json:async()=>data});
  const fetch=async (url, opts={})=>{
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/wallet/challenge')return response({id:'challenge',message:'sign once',address:A});
    if(url==='/api/v1/claim'){posts.push(opts);return response({id:'claim-test',address:A,status:'confirmed'},201);}
    if(url.startsWith('/api/v1/claim/'))return response({id:'claim-test',status:'confirmed'});
    throw Error('unexpected URL '+url);
  };
  const window={crypto:{randomUUID(){return 'fresh-key'}},ethereum:{},
    ScaviumWalletAdapter:{create(o){onWalletChange=o.onChange;onNetworkChange=o.onNetworkChange;return adapter}},
    addEventListener(e,fn){events[e]=fn}};
  vm.runInNewContext(source,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
    setInterval(){return 1},clearInterval(){}});
  return {node,posts,signatures,async init(){await events.DOMContentLoaded();await node('btn-wallet-connect').handlers.click()},
    submit(){return node('claim-form').handlers.submit({preventDefault(){}})},
    address(value){node('address').value=value;node('address').handlers.input()},
    network(){onNetworkChange()},
    changeToken(){node('token-id').value='other';node('token-id').handlers.change()},
  };
}
async function flush(){for(let i=0;i<12;i++)await Promise.resolve()}
(async()=>{
  let b=browser();await b.init();let pending=b.submit();await flush();assert.equal(b.signatures.length,1);
  b.address(B);b.signatures[0].resolve('0x'+'a'.repeat(130));await pending;
  assert.equal(b.posts.length,0,'changed address must not be submitted after wallet signing');
  assert.match(b.node('msg').textContent,/changed|retry/i);

  b=browser();await b.init();pending=b.submit();await flush();b.changeToken();
  b.signatures[0].resolve('0x'+'a'.repeat(130));await pending;
  assert.equal(b.posts.length,0,'changed token must not be submitted after signing');

  b=browser();await b.init();pending=b.submit();await flush();b.network();
  b.signatures[0].resolve('0x'+'a'.repeat(130));await pending;
  assert.equal(b.posts.length,0,'wallet chain event must invalidate in-flight proof');

  b=browser();await b.init();pending=b.submit();await flush();
  b.signatures[0].resolve('0x'+'a'.repeat(130));await pending;
  assert.equal(b.posts.length,1,'unchanged wallet proof must submit exactly once');
  assert.equal(b.node('btn-send').disabled,false);
  console.log('6496 wallet proof context: address/token/network edits abort before POST; stable proof submits PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
