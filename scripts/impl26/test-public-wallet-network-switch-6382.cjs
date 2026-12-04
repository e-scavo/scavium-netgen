'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const a = '0x1111111111111111111111111111111111111111';
const b = '0x2222222222222222222222222222222222222222';
const root = path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web');
const html = fs.readFileSync(path.join(root, 'index.html'), 'utf8');
assert.match(html, /id="btn-wallet-connect"/);
assert.match(html, /id="wallet-proof-enabled"/);
assert.ok(html.indexOf('/static/wallet-adapter.js') < html.indexOf('/static/faucet.js'));
const adapterCode = fs.readFileSync(path.join(root, 'static/wallet-adapter.js'), 'utf8');
const appCode = fs.readFileSync(path.join(root, 'static/faucet.js'), 'utf8');
function fixture(opts={}) {
  const elements = new Map(), windowEvents = {}, httpCalls = [], rpcCalls = [], events = new Map();
  let selected = a;
  let walletChain = opts.chain || '0x7b';
  const node = id => {
    if (!elements.has(id)) elements.set(id, {
      id, value:'', checked:false, disabled:false, textContent:'', className:'', innerHTML:'', dataset:{},
      handlers:{}, classList:{add(){},remove(){}},
      addEventListener(event, handler) {this.handlers[event]=handler},
      appendChild(v){ if(!this.value)this.value=v.value; },
      setAttribute(){},removeAttribute(){}, focus(){},
    });
    return elements.get(id);
  };
  const provider = {
    on(k,fn){events.set(k,fn)}, removeListener(k){events.delete(k)},
    async request({method,params}) {
      rpcCalls.push({method,params});
      if (method==='eth_requestAccounts' || method==='eth_accounts')return [selected];
      if (method==='eth_chainId')return walletChain;
      if (method==='wallet_switchEthereumChain') { if(opts.declineSwitch) throw Error('rejected'); walletChain=params[0].chainId; events.get('chainChanged')?.(walletChain); return null; }
      if (method==='personal_sign') {
        if(opts.changeDuringSign){selected=b;events.get('accountsChanged')([b]);}
        return '0x'+'ab'.repeat(65);
      }
      throw Error('unsupported RPC');
    },
  };
  const response = data => ({ok:true, json:async()=>data});
  const fetch = async (url,options={}) => {
    httpCalls.push({url,options});
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled',network_name:'Synthetic'});
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/wallet/challenge')return response({id:'challenge-6356',message:'One-time faucet authorization',address:opts.challengeAddress || a});
    if(url==='/api/v1/claim')return response({status:'queued',address:a});
    throw Error('unexpected URL '+url);
  };
  node('btn-wallet-connect').textContent = 'Connect Wallet';
  const window = {
    ethereum:provider,
    crypto:{randomUUID(){return 'idempotent-6356'}},
    addEventListener(name,fn){windowEvents[name]=fn},
  };
  const context = vm.createContext({window,document:{getElementById:node,createElement:()=>node('option-'+Math.random())},fetch,URL,BigInt,console,setInterval(){return 1},clearInterval(){}});
  vm.runInContext(adapterCode,context);
  vm.runInContext(appCode,context);
  return {node,windowEvents,httpCalls,rpcCalls,provider,events,async init(){await windowEvents.DOMContentLoaded()},setChain(c){walletChain=c}};
}
(async()=>{
 const f=fixture(); await f.init();
 await f.node('btn-wallet-connect').handlers.click();
 assert.equal(f.node('address').value,a);
 assert.equal(f.node('btn-wallet-connect').textContent, 'Change Wallet Account');
 f.node('wallet-proof-enabled').checked=true;
 await f.node('claim-form').handlers.submit({preventDefault(){}});
 const challenges=f.httpCalls.filter(c=>c.url==='/api/v1/wallet/challenge');
 assert.equal(challenges.length,1);
 const claims=f.httpCalls.filter(c=>c.url==='/api/v1/claim');
 assert.equal(claims.length,1);
 assert.equal(JSON.parse(claims[0].options.body).wallet_challenge_id,'challenge-6356');
 assert.equal(JSON.parse(claims[0].options.body).wallet_signature,'0x'+'ab'.repeat(65));
 assert.equal(JSON.parse(claims[0].options.body).address,a);
 assert.equal(claims[0].options.headers['Idempotency-Key'],'idempotent-6356');
 assert.ok(f.rpcCalls.some(c=>c.method==='personal_sign'));
 f.node('btn-wallet-disconnect').handlers.click();
 f.node('address').value=b; f.node('wallet-proof-enabled').checked=false;
 await f.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(f.httpCalls.filter(c=>c.url==='/api/v1/claim').length,2);
 assert.equal(JSON.parse(f.httpCalls.filter(c=>c.url==='/api/v1/claim')[1].options.body).wallet_signature,undefined);
 const wrong=fixture({chain:'0x7c'});await wrong.init();await wrong.node('btn-wallet-connect').handlers.click();
 wrong.node('wallet-proof-enabled').checked=true;
 await wrong.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(wrong.httpCalls.filter(c=>c.url==='/api/v1/wallet/challenge').length,0);
 assert.equal(wrong.httpCalls.filter(c=>c.url==='/api/v1/claim').length,0);
 await wrong.node('btn-wallet-switch-network').handlers.click();
 assert.ok(wrong.rpcCalls.some(c=>c.method==='wallet_switchEthereumChain'));
 await wrong.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(wrong.httpCalls.filter(c=>c.url==='/api/v1/claim').length,1);
 const changed=fixture({changeDuringSign:true});await changed.init();await changed.node('btn-wallet-connect').handlers.click();
 changed.node('wallet-proof-enabled').checked=true;
 await changed.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(changed.httpCalls.filter(c=>c.url==='/api/v1/claim').length,0);
 const altered=fixture({challengeAddress:b});await altered.init();await altered.node('btn-wallet-connect').handlers.click();
 altered.node('wallet-proof-enabled').checked=true;
 await altered.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(altered.rpcCalls.filter(c=>c.method==='personal_sign').length,0);
 assert.equal(altered.httpCalls.filter(c=>c.url==='/api/v1/claim').length,0);
 console.log('wallet switch browser/API synthetic E2E: network switch and subsequent signed claim PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
