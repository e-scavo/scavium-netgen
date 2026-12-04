'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const source = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const addressA='0x1111111111111111111111111111111111111111';
const addressB='0x2222222222222222222222222222222222222222';
const backing=new Map();let sequence=0;
const storage={getItem(k){return backing.get(k)||null},setItem(k,v){backing.set(k,v)},removeItem(k){backing.delete(k)}};
function browser(addr, respond=false){
 const elements=new Map(),events={},keys=[];
 function node(id){if(!elements.has(id))elements.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'',innerHTML:'',dataset:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},handlers:{},appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});return elements.get(id)}
 node('address').value=addr;
 const response=(data,status=200)=>({ok:status<400,status,json:async()=>data});
 const fetch=async (url,options={})=>{
  if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
  if(url==='/api/v1/tokens')return response({tokens:[]});
  if(url==='/api/v1/status')return response({status:'active'});
  if(url==='/api/v1/claim'){keys.push(options.headers['Idempotency-Key']);if(!respond)throw Error('response lost');return response({id:'claim-6403',status:'queued'},202)}
  throw Error('unexpected URL '+url)
 };
 const ctx=vm.createContext({window:{crypto:{randomUUID(){return 'fresh-key-'+(++sequence)}},sessionStorage:storage,addEventListener(e,f){events[e]=f}},document:{getElementById:node,createElement:()=>node('dynamic-'+Math.random())},fetch,URL,BigInt,setInterval(){return 1},clearInterval(){},console});
 vm.runInContext(source,ctx);
 return {node,keys,async start(){await events.DOMContentLoaded()},async submit(){await node('claim-form').handlers.submit({preventDefault(){}})}};
}
(async()=>{
 let a=browser(addressA);await a.start();await a.submit();const original=a.keys[0];assert(original);
 let b=browser(addressA,true);await b.start();await b.submit();assert.equal(b.keys[0],original,'reload after lost response must reuse same key');
 let c=browser(addressA,true);await c.start();await c.submit();assert.notEqual(c.keys[0],original,'definitive result must clear session attempt');
 let d=browser(addressA);await d.start();await d.submit();
 let e=browser(addressB,true);await e.start();await e.submit();assert.notEqual(e.keys[0],d.keys[0],'different wallet address must never reuse key');
 backing.set('scavium-faucet-claim-attempt-v1',JSON.stringify({identity:addressA.toLowerCase()+'||false',key:'expired-key',at:Date.now()-3600000}));
 let f=browser(addressA,true);await f.start();await f.submit();assert.notEqual(f.keys[0],'expired-key','expired attempt must be ignored');
 console.log('session idempotency 6403 PASS');
})().catch(err=>{console.error(err);process.exitCode=1});
