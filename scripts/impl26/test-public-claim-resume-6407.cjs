'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const html = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/index.html'), 'utf8');
const source = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const addr = '0x1111111111111111111111111111111111111111';
const claimID = 'claim-6407';
const storageData = new Map();
const storage = { getItem(k) { return storageData.get(k) || null; }, setItem(k,v) { storageData.set(k,v); }, removeItem(k) { storageData.delete(k); } };
const response = (data,status=200) => ({ ok:status>=200 && status<300, status, json:async()=>data });
let submitted=0, polled=0, claimStatus='sent';
function browser() {
  const elements=new Map(), listeners={};
  function node(id) {
    if (!elements.has(id)) elements.set(id,{value:'',checked:false,disabled:false,textContent:'',className:'hidden',innerHTML:'',dataset:{},classList:{add(){},remove(){}},handlers:{},addEventListener(e,fn){this.handlers[e]=fn;},appendChild(o){if(!this.value)this.value=o.value;},setAttribute(){},removeAttribute(){},focus(){}});
    return elements.get(id);
  }
  node('address').value=addr;
  const fetch=async (url, opts={})=>{
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/claim'){submitted++; return response({id:claimID,status:'sent'},202);}
    if(url==='/api/v1/claim/'+claimID){polled++;return response({id:claimID,status:claimStatus});}
    throw Error('unexpected '+url);
  };
  const context=vm.createContext({window:{sessionStorage:storage,crypto:{randomUUID(){return 'key-resume-6407'}},addEventListener(e,f){listeners[e]=f;}},document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,setInterval(){return 1},clearInterval(){},console});
  vm.runInContext(source,context);
  return {node, async start(){await listeners.DOMContentLoaded();}, async submit(){await node('claim-form').handlers.submit({preventDefault(){}});}, async resume(){assert.equal(typeof node('btn-resume-claim').handlers.click,'function');await node('btn-resume-claim').handlers.click();}};
}
(async()=>{
  assert.match(html,/id="btn-resume-claim"/, 'resume action must exist in the Web UI');
  let first=browser(); await first.start();await first.submit();assert.equal(submitted,1);
  await Promise.resolve();
  let reload=browser();await reload.start();
  assert.equal(submitted,1,'reload never resubmits claim');
  await reload.resume();await Promise.resolve();
  assert.equal(polled>=2,true,'resume must poll the saved claim without posting');
  assert.equal(submitted,1);
  claimStatus='confirmed';await reload.resume();await Promise.resolve();
  let terminal=browser();await terminal.start();
  assert.equal(storageData.has('scavium-faucet-last-claim-v1'), false,'terminal claim clears stored handle');
  // Malformed IDs and expired entries cannot initiate an arbitrary lookup.
  storageData.set('scavium-faucet-last-claim-v1', JSON.stringify({id:'../../admin',at:Date.now()}));
  let unsafe=browser();await unsafe.start();
  assert.equal(typeof unsafe.node('btn-resume-claim').handlers.click, 'function');
  const before=polled;await unsafe.resume();assert.equal(polled,before);
  storageData.set('scavium-faucet-last-claim-v1',JSON.stringify({id:claimID,at:Date.now()-3*86400000}));
  let old=browser();await old.start();await old.resume();assert.equal(polled,before);
  console.log('claim resume 6407 PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
