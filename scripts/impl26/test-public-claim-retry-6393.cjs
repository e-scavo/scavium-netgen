'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const root = path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static');
const source = fs.readFileSync(path.join(root, 'faucet.js'), 'utf8');
const addressA = '0x1111111111111111111111111111111111111111';
const addressB = '0x2222222222222222222222222222222222222222';
function fixture(opts={}) {
 const elements = new Map(), events={}, calls=[], keys=[];
 let keyN=0, fail=true;
 function node(id){
  if(!elements.has(id))elements.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'',innerHTML:'',dataset:{},
   classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},handlers:{},appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});
  return elements.get(id);
 }
 const response=(data,status=200)=>({ok:status<400,status,json:async()=>data});
 const fetch=async (url,options={})=>{
  calls.push({url,options});
  if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
  if(url==='/api/v1/tokens')return response({tokens:[]});
  if(url==='/api/v1/status')return response({status:'active'});
  if(url==='/api/v1/claim'){
   keys.push(options.headers['Idempotency-Key']);
   if(fail){fail=false;throw Error('response lost after server accepted');}
   return response({id:'claim-6393',status:'queued'} ,202);
  }
  throw Error('unexpected URL '+url);
 };
 node('address').value=addressA;
 const context=vm.createContext({window:{crypto:{randomUUID(){return 'claim-key-'+(++keyN)}},addEventListener(e,fn){events[e]=fn}},document:{getElementById:node,createElement:()=>node('dynamic-'+Math.random())},fetch,URL,BigInt,setInterval(){return 1},clearInterval(){},console});
 vm.runInContext(source,context);
 return {node,events,calls,keys,setFail(v){fail=v}};
}
(async()=>{
 const f=fixture();await f.events.DOMContentLoaded();
 const submit=()=>f.node('claim-form').handlers.submit({preventDefault(){}});
 await submit(); await submit();
 assert.equal(f.keys.length,2);
 assert.equal(f.keys[0],f.keys[1], 'ambiguous network response must retry same key');
 await submit();
 assert.notEqual(f.keys[2],f.keys[1], 'successful response must clear key');
 f.setFail(true); await submit();
 f.node('address').value=addressB;await submit();
 assert.notEqual(f.keys[3],f.keys[4], 'changing address must not reuse an old claim identity');
 console.log('public claim retry: ambiguous result same key, accepted new key, changed identity new key PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
