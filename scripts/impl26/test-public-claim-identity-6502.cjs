'use strict';
// Iter6502: cross-claim polling/history isolation plus paused review semantics.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40),B='0x'+'2'.repeat(40);
const response=(data,status=200)=>({ok:status>=200&&status<300,status,json:async()=>data});
function browser(){
 const nodes=new Map(),events={},polls=[],history=[],timers=new Map(),store=new Map();let seq=0,postCount=0;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
 innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
 appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});return nodes.get(id);}
 node('address').value=A;
 const fetch=async url=>{
 if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
 if(url==='/api/v1/tokens')return response({tokens:[]});
 if(url==='/api/v1/status')return response({status:'active'});
 if(url==='/api/v1/claim'){postCount++;return response({id:'claim-current',address:A,status:'sent'},201)}
 if(url.startsWith('/api/v1/claim/'))return new Promise(resolve=>polls.push({resolve(data,code=200){resolve(response(data,code))}}));
 if(url.includes('/history?'))return new Promise(resolve=>history.push({resolve(data){resolve(response(data))}}));
 throw Error('unexpected URL '+url);
 };
 const window={sessionStorage:{getItem(k){return store.get(k)||null},setItem(k,v){store.set(k,v)},removeItem(k){store.delete(k)}},
 crypto:{randomUUID(){return 'key-new'}},addEventListener(e,fn){events[e]=fn}};
 vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
 setInterval(fn){const id=++seq;timers.set(id,fn);return id},clearInterval(id){timers.delete(id)}});
 return{node,polls,history,timers,store,get posts(){return postCount},async init(){await events.DOMContentLoaded()},
 submit(){return node('claim-form').handlers.submit({preventDefault(){}})},
 getHistory(){return node('btn-address-history').handlers.click()},
 tick(){for(const fn of timers.values())fn()}};
}
async function tick(){for(let i=0;i<15;i++)await Promise.resolve();}
(async()=>{
 let b=browser();await b.init();await b.submit();assert.equal(b.polls.length,1);
 b.polls[0].resolve({id:'claim-foreign',address:B,status:'confirmed',tx_hash:'0x'+'f'.repeat(64)});
 await tick();assert.equal(b.timers.size,1,'wrong claim cannot stop timer');
 assert.doesNotMatch(b.node('claim-kv').innerHTML,/claim-foreign/);
 assert.match(b.node('msg').textContent,/did not match/i);
 b.tick();assert.equal(b.polls.length,2);
 b.polls[1].resolve({id:'claim-current',address:A,status:'validated'});await tick();
 assert.equal(b.timers.size,1,'validated is a legitimate nonterminal state');
 b.tick();b.polls[2].resolve({id:'claim-current',address:A,status:'paused'});await tick();
 assert.equal(b.timers.size,0,'paused claims should not be polled indefinitely');
 assert.equal(b.store.has('scavium-faucet-last-claim-v1'),true,'paused handle retained for explicit review');
 assert.match(b.node('msg').textContent,/operator review/i);

 b=browser();await b.init();let pending=b.getHistory();assert.equal(b.history.length,1);
 b.history[0].resolve({address:A,claims:[{id:'foreign',address:B,status:'confirmed'}]});await tick();
 assert.doesNotMatch(b.node('address-history-list').innerHTML,/foreign/);
 assert.match(b.node('address-history-status').textContent,/mismatch/i);
 pending=b.getHistory();b.history[1].resolve({address:A,claims:[{id:'mine',address:A,status:'confirmed'}]});await tick();
 assert.match(b.node('address-history-list').innerHTML,/mine/);
 assert.equal(b.posts,0,'public history/claim checks must never submit a payment');
 console.log('6502 identity: foreign claim/history rejected, validated allowed, paused review preserved PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
