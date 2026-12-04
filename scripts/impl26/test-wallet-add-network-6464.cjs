'use strict';
const assert = require('node:assert/strict');
const wallet = require('../../cmd/scavium-faucet/internal/frontend/web/static/wallet-adapter.js');
const address = '0x1111111111111111111111111111111111111111';
const next = '0x2222222222222222222222222222222222';
const metadata = {chainName:'SCAVIUM Testnet', symbol:'SCAV',rpcURL:'https://public-rpc.scavium.example/'};
function setup(opts={}) {
 const calls=[], events=new Map();let chain='0x1', account=address;
 const provider={
  on(name,cb){events.set(name,cb)},removeListener(name){events.delete(name)},
  async request({method,params}) {
   calls.push({method,params});
   if (method==='eth_requestAccounts'||method==='eth_accounts') return [account];
   if (method==='eth_chainId') return chain;
   if (method==='wallet_switchEthereumChain') {
    if (!calls.some(c=>c.method==='wallet_addEthereumChain')) {
     const error = new Error('Unrecognized chain'); error.code=opts.rejection?4001:4902;
     if(opts.nested) { delete error.code;error.data={originalError:{code:4902}}; }
     throw error;
    }
    if(!opts.stale){chain=params[0].chainId;events.get('chainChanged')?.(chain)}
    return null;
   }
   if (method==='wallet_addEthereumChain') {
    if(opts.addRejected) throw Object.assign(new Error('user rejected add'),{code:4001});
    if(opts.changeAccount){account=next;events.get('accountsChanged')?.([next]);}
    return null;
   }
   throw Error('unexpected '+method);
  }
 };
 return {calls, wallet:wallet.create({provider})};
}
(async()=>{
 for(const nested of [false,true]){
  const {calls,wallet:w}=setup({nested});await w.connect();
  assert.equal(await w.switchChain(31337n,metadata),31337n);
  assert.deepEqual(calls.filter(c=>c.method==='wallet_addEthereumChain').map(c=>c.params[0]),[{chainId:'0x7a69',chainName:metadata.chainName,nativeCurrency:{name:'SCAV',symbol:'SCAV',decimals:18},rpcUrls:[metadata.rpcURL]}]);
  assert.equal(calls.filter(c=>c.method==='wallet_switchEthereumChain').length,2);
  w.dispose();
 }
 for(const [name,opts,meta,error] of [
  ['no public URL',{},undefined,/Unrecognized chain/],
  ['user rejects switch',{rejection:true},metadata,/Unrecognized chain/],
  ['wrong scheme',{}, {...metadata,rpcURL:'http://localhost:8545'},/metadata/],
  ['embedded credentials',{}, {...metadata,rpcURL:'https://x:y@public-rpc.example/'},/metadata/],
  ['URL fragment',{}, {...metadata,rpcURL:'https://public-rpc.example/#foo'},/metadata/],
  ['wrong symbol',{}, {...metadata,symbol:'SCAV*'},/metadata/],
  ['user rejects add',{addRejected:true},metadata,/user rejected/],
  ['account changes during add',{changeAccount:true},metadata,/account changed/],
  ['chain unchanged after add',{stale:true},metadata,/network did not switch/],
 ]) {
  const {calls,wallet:w}=setup(opts);await w.connect();
  await assert.rejects(()=>w.switchChain(31337n,meta),error,name);
  if(name==='no public URL'||name==='user rejects switch') assert.equal(calls.filter(c=>c.method==='wallet_addEthereumChain').length,0,name);
  if(name==='account changes during add') assert.equal(calls.filter(c=>c.method==='wallet_switchEthereumChain').length,1,name);
  w.dispose();
 }
 console.log('PX5.2 unknown chain optional wallet registration: PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
