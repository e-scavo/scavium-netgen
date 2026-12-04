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
  let walletChain = opts.chain || '0x1';
  let knownChain = false;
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
      if (method==='wallet_switchEthereumChain') {
        if(opts.declineSwitch) throw Object.assign(Error('rejected'),{code:4001});
        if(!knownChain) throw Object.assign(Error('unknown chain'),{code:4902});
        walletChain=params[0].chainId; events.get('chainChanged')?.(walletChain); return null;
      }
      if(method==='wallet_addEthereumChain') {knownChain=true;return null;}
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
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled',network_name:'SCAVIUM Testnet',symbol:'SCAV',wallet_public_rpc_url: opts.disableOnboarding?'':'https://wallet-rpc.scavium.example/'});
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
 const ready=fixture();await ready.init();await ready.node('btn-wallet-connect').handlers.click();
 ready.node('wallet-proof-enabled').checked=true;
 await ready.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(ready.httpCalls.filter(c=>c.url==='/api/v1/claim').length,0,'wrong network must block ownership proof');
 await ready.node('btn-wallet-switch-network').handlers.click();
 const adds=ready.rpcCalls.filter(c=>c.method==='wallet_addEthereumChain');
 assert.equal(adds.length,1);
 assert.equal(adds[0].params[0].chainId,'0x7b');
 assert.equal(adds[0].params[0].chainName,'SCAVIUM Testnet');
 assert.deepEqual(JSON.parse(JSON.stringify(adds[0].params[0].rpcUrls)), ['https://wallet-rpc.scavium.example/']);
 assert.equal(ready.rpcCalls.filter(c=>c.method==='wallet_switchEthereumChain').length,2);
 await ready.node('claim-form').handlers.submit({preventDefault(){}});
 assert.equal(ready.httpCalls.filter(c=>c.url==='/api/v1/claim').length,1);
 const claim=ready.httpCalls.find(c=>c.url==='/api/v1/claim');
 assert.equal(JSON.parse(claim.options.body).wallet_signature,'0x'+'ab'.repeat(65));
 assert.equal(claim.options.headers['Idempotency-Key'],'idempotent-6356');
 const disabled=fixture({disableOnboarding:true});await disabled.init();await disabled.node('btn-wallet-connect').handlers.click();
 await disabled.node('btn-wallet-switch-network').handlers.click();
 assert.equal(disabled.rpcCalls.filter(c=>c.method==='wallet_addEthereumChain').length,0,'without public RPC do not add');
 assert.equal(disabled.rpcCalls.filter(c=>c.method==='wallet_switchEthereumChain').length,1);
 const refused=fixture({declineSwitch:true});await refused.init();await refused.node('btn-wallet-connect').handlers.click();
 await refused.node('btn-wallet-switch-network').handlers.click();
 assert.equal(refused.rpcCalls.filter(c=>c.method==='wallet_addEthereumChain').length,0,'user declined, no fallback add');
 console.log('PX5.2 new wallet on unregistered EVM network -> add -> sign -> claim: PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
