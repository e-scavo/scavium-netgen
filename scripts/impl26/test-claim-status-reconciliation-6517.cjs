'use strict';
// 6517: malformed 2xx claim statuses must preserve the original retry identity.
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40);
const response=(data,code=200)=>({ok:code<400,status:code,json:async()=>data});
function fixture(){
 const nodes=new Map(),events={},pending=[],keys=[],memory=new Map();let seq=0,polls=0;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',innerHTML:'',
   dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
   appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){}});return nodes.get(id);}
 node('address').value=A;
 const fetch=async (url,opts={})=>{
   if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
   if(url==='/api/v1/status')return response({status:'active'});
   if(url==='/api/v1/tokens')return response({tokens:[]});
   if(url==='/api/v1/claim'){keys.push(opts.headers['Idempotency-Key']);return new Promise(resolve=>pending.push({resolve(data,code=201){resolve(response(data,code));}}));}
   if(url.startsWith('/api/v1/claim/')){polls++;return response({id:'claim-good',address:A,status:'confirmed'});}
   throw Error('unexpected URL '+url);
 };
 const window={sessionStorage:{getItem(k){return memory.get(k)||null},setItem(k,v){memory.set(k,v)},removeItem(k){memory.delete(k)}},
   crypto:{randomUUID(){return 'key-6517-'+(++seq)}},addEventListener(e,fn){events[e]=fn}};
 vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
   setInterval(){return 1},clearInterval(){}});
 return{node,pending,keys,memory,get polls(){return polls},async init(){await events.DOMContentLoaded()},
   submit(){return node('claim-form').handlers.submit({preventDefault(){}})}};
}
async function tick(){for(let i=0;i<12;i++)await Promise.resolve();}
(async()=>{
 const b=fixture();await b.init();
 let first=b.submit();await tick();b.pending[0].resolve({id:'claim-good',address:A,status:'unknown-state'});await first;
 assert.match(b.node('msg').textContent,/may have been accepted/i);
 assert.equal(b.polls,0,'invalid lifecycle cannot start a status poll');
 let second=b.submit();await tick();assert.equal(b.keys[1],b.keys[0]);
 b.pending[1].resolve({id:'claim-good',address:A});await second;
 assert.equal(b.polls,0,'missing status cannot start a status poll');
 let third=b.submit();await tick();assert.equal(b.keys[2],b.keys[0]);
 b.pending[2].resolve({id:'claim-good',address:A,status:'received'});await third;
 assert.equal(b.polls,1,'real received status starts read-only polling');
 let fourth=b.submit();await tick();assert.notEqual(b.keys[3],b.keys[0],'valid 2xx clears retry identity');
 b.pending[3].resolve({id:'claim-good',address:A,status:'confirmed'});await fourth;
 console.log('6517: unknown/missing 2xx status preserves idempotency; valid received/confirmed accepted PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
