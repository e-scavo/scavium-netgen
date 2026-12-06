'use strict';
// 6497: ambiguous 2xx must preserve the idempotency handle.
// 6498: a completed prior claim must remain resumable without replacing a
// different address's UI. All responses are synthetic; no live POST/RPC.
const assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40),B='0x'+'2'.repeat(40);
function fixture(){const nodes=new Map(),events={},pending=[],keys=[],memory=new Map();let seq=0,polls=0;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
 innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
 appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){}});return nodes.get(id);}
 node('address').value=A;
 const response=(data,code=200)=>({ok:code<400,status:code,json:async()=>data});
 const fetch=async (url, opts={})=>{
 if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled',explorer_tx_url:'https://example.invalid/tx/{txHash}'});
 if(url==='/api/v1/status')return response({status:'active'});
 if(url==='/api/v1/tokens')return response({tokens:[]});
 if(url==='/api/v1/claim'){keys.push(opts.headers['Idempotency-Key']);return new Promise(resolve=>pending.push({resolve(data,code=201){resolve(response(data,code));}}));}
 if(url.startsWith('/api/v1/claim/')){polls++;return response({id:'claim-prev',status:'confirmed',address:A,tx_hash:'0x'+'c'.repeat(64)});}
 throw Error('unexpected URL '+url);
 };
 const window={sessionStorage:{getItem(k){return memory.get(k)||null},setItem(k,v){memory.set(k,v)},removeItem(k){memory.delete(k)}},
 crypto:{randomUUID(){return 'claim-key-'+(++seq)}},addEventListener(e,fn){events[e]=fn}};
 vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
 setInterval(){return 1},clearInterval(){}});
 return{node,pending,keys,memory,get polls(){return polls},async init(){await events.DOMContentLoaded()},
 submit(){return node('claim-form').handlers.submit({preventDefault(){}})},
 edit(addr){node('address').value=addr;node('address').handlers.input()},
 resume(){return node('btn-resume-claim').handlers.click()}};
}
async function tick(){for(let i=0;i<8;i++)await Promise.resolve()}
(async()=>{
 let b=fixture();await b.init();
 let first=b.submit();await tick();b.pending[0].resolve({status:'queued'});await first;
 assert.match(b.node('msg').textContent,/may have been accepted/i);
 let second=b.submit();await tick();assert.equal(b.keys[0],b.keys[1], '2xx missing claim ID must not consume idempotency key');
 b.pending[1].resolve({id:'claim-prev',address:A,status:'confirmed'});await second;
 let third=b.submit();await tick();assert.notEqual(b.keys[2],b.keys[1], 'verified claim ID clears retry key');
 b.pending[2].resolve({id:'claim-prev',address:B,status:'confirmed'});await third;
 let fourth=b.submit();await tick();assert.equal(b.keys[3],b.keys[2], 'mismatched recipient in 2xx must retain key');
 b.pending[3].resolve({id:'claim-prev',address:A,status:'confirmed'});await fourth;

 b=fixture();await b.init();first=b.submit();await tick();b.edit(B);
 b.pending[0].resolve({id:'claim-prev',address:A,status:'confirmed',tx_hash:'0x'+'c'.repeat(64)});await first;
 assert.match(b.node('msg').textContent,/previous claim accepted/i);
 assert.equal(b.node('claim-kv').innerHTML,'','old claim must not render for new address');
 assert.equal(b.polls,0,'old claim should not automatically poll after address change');
 assert.ok([...b.memory.values()].some(v=>v.includes('claim-prev')),'accepted handle retained for explicit resume');
 await b.resume();await tick();assert.equal(b.polls,1,'user can explicitly resume, never re-submit');
 assert.equal(b.keys.length,1);
 b.edit(A);
 assert.equal(b.node('explorer-link').innerHTML,'','address change hides previous explorer URL');
 console.log('6497/6498 claim reconciliation: malformed 2xx, recipient mismatch, changed form, explicit resume PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
