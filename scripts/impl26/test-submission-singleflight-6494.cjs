'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40);
function fixture(){const nodes=new Map(),events={},pending=[],keys=[];let serial=0;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
 innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
 appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});return nodes.get(id);}
 node('address').value=A;
 const response=(data,code=200)=>({ok:code<400,status:code,json:async()=>data});
 const fetch=async (url, opts={})=>{
 if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
 if(url==='/api/v1/status')return response({status:'active'});
 if(url==='/api/v1/tokens')return response({tokens:[]});
 if(url==='/api/v1/claim')return new Promise((resolve,reject)=>{
 keys.push(opts.headers['Idempotency-Key']); pending.push({resolve(data,code=201){resolve(response(data,code))},reject(){reject(Error('ambiguous'))}});
 });
 if(url.startsWith('/api/v1/claim/'))return response({id:'c',status:'confirmed'});
 throw Error('unrecognized network URL '+url);
 };
 vm.runInNewContext(src,{window:{crypto:{randomUUID(){return 'key-'+(++serial)}},addEventListener(e,fn){events[e]=fn}},
 document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,setInterval(){return 1},clearInterval(){}});
 return{node,pending,keys,async init(){await events.DOMContentLoaded()},submit(){return node('claim-form').handlers.submit({preventDefault(){}})}};
}
(async()=>{
 let b=fixture();await b.init();
 let first=b.submit(); await Promise.resolve();
 await b.submit();await b.submit();
 assert.equal(b.pending.length,1,'no parallel POST when submit handler called again');
 assert.equal(b.node('btn-send').disabled,true);
 b.pending[0].reject();await first;
 assert.equal(b.node('btn-send').disabled,false);
 let retry=b.submit();await Promise.resolve();assert.equal(b.pending.length,2);
 assert.equal(b.keys[0],b.keys[1], 'ambiguous POST must reuse same idempotency key');
 b.pending[1].resolve({id:'claim-1',status:'confirmed'});await retry;
 assert.equal(b.node('btn-send').disabled,false);
 let later=b.submit();await Promise.resolve();assert.equal(b.pending.length,3);
 assert.notEqual(b.keys[2],b.keys[1]);
 b.pending[2].resolve({id:'claim-2',status:'confirmed'});await later;
 console.log('6494 singleflight claim: duplicate event suppressed, ambiguous retry key stable, next claim independent PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
