'use strict';
const assert = require('node:assert/strict');
const adapter = require('../../cmd/scavium-faucet/internal/frontend/web/static/wallet-adapter.js');
const account = '0x1111111111111111111111111111111111111111';
function fixture(opts={}) {
  const listeners = new Map(), calls=[];
  let chain='0x7c', authorized=[account];
  const p={calls, on(k,fn){listeners.set(k,fn)}, removeListener(k,fn){if(listeners.get(k)===fn)listeners.delete(k)},
    async request({method,params}){
      calls.push({method,params});
      if(method==='eth_requestAccounts'||method==='eth_accounts')return authorized;
      if(method==='eth_chainId')return chain;
      if(method==='wallet_switchEthereumChain'){
        if(opts.reject)throw Error('user rejected');
        if(!opts.stale){chain=params[0].chainId; listeners.get('chainChanged')?.(chain)}
        return null;
      }
      if(method==='personal_sign')return '0x'+'11'.repeat(65);
      throw Error('unsupported '+method);
    }};
  return {p, changeAccount(){authorized=[];listeners.get('accountsChanged')?.([])}, changeChain(){chain='0x7d';listeners.get('chainChanged')?.(chain)}};
}
(async()=>{
  const f=fixture(), w=adapter.create({provider:f.p});
  await w.connect();
  assert.equal(await w.switchChain(123n),123n);
  assert.equal(f.p.calls.filter(c=>c.method==='wallet_switchEthereumChain').length,1);
  assert.deepEqual(f.p.calls.find(c=>c.method==='wallet_switchEthereumChain').params,[{chainId:'0x7b'}]);
  assert.equal(await w.chainID(),123n);
  await assert.rejects(()=>w.switchChain(0),/chain/i);
  await assert.rejects(()=>w.switchChain('123'),/chain/i);
  const bad=fixture({reject:true}), wbad=adapter.create({provider:bad.p});await wbad.connect();
  await assert.rejects(()=>wbad.switchChain(123n),/rejected/i);
  const stale=fixture({stale:true}), ws=adapter.create({provider:stale.p});await ws.connect();
  await assert.rejects(()=>ws.switchChain(123n),/network|chain/i);
  f.changeAccount();await assert.rejects(()=>w.switchChain(123n),/connect|account/i);
  const chainChanged=fixture(), networkEvents=[];
  const wc=adapter.create({provider:chainChanged.p,onNetworkChange:()=>networkEvents.push('changed')});
  await wc.connect();chainChanged.changeChain();
  assert.equal(networkEvents.length,1);
  wc.dispose();
  w.dispose();await assert.rejects(()=>w.switchChain(123n),/disposed/i);
  console.log('network switch operational checks PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
