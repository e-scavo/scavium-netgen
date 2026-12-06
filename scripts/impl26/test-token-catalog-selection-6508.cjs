'use strict';
// 6508: no silently switched asset after failed/changed catalog refresh.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40), token1={id:'native',symbol:'SCAV'}, token2={id:'asset2',symbol:'TEST'};
const response=(data,code=200)=>({ok:code>=200&&code<300,status:code,json:async()=>data});
function deferred(){let resolve;const promise=new Promise(r=>resolve=r);return {promise,resolve};}
function fixture(answers){const nodes=new Map(),events={},posts=[];
 function node(id){if(!nodes.has(id)){
  const n={id,checked:false,disabled:false,textContent:'',className:'hidden',dataset:{},handlers:{},children:[],
   classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
   appendChild(o){this.children.push(o);if(this.id==='token-id'&&this._value===''&&this.children.length===1)this._value=o.value;},
   setAttribute(){},removeAttribute(){},focus(){}};
  let value='';Object.defineProperty(n,'value',{get(){return value},set(v){value=String(v)}});
  let markup='';Object.defineProperty(n,'innerHTML',{get(){return markup},set(v){markup=v;if(this.id==='token-id'){this.children=[];value=''}}});
  nodes.set(id,n);
 }return nodes.get(id)}
 node('address').value=A;
 const fetch=async (url,opts={})=>{
  if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
  if(url==='/api/v1/status')return response({status:'active'});
  if(url==='/api/v1/tokens'){assert.ok(answers.length);return answers.shift()}
  if(url==='/api/v1/claim'){posts.push(opts);return response({id:'claim-test',address:A,status:'queued'},202)}
  if(url.startsWith('/api/v1/claim/'))return response({id:'claim-test',address:A,status:'confirmed'});
  throw Error('unrecognized URL '+url);
 };
 vm.runInNewContext(src,{window:{crypto:{randomUUID(){return 'claim-key'}},addEventListener(e,f){events[e]=f}},
  document:{getElementById:node,createElement:()=>({value:'',textContent:''})},fetch,URL,BigInt,console,
  setInterval(){return 1},clearInterval(){}});
 return{node,posts,async init(){await events.DOMContentLoaded()},
  refresh(){node('btn-refresh').handlers.click()},async submit(){await node('claim-form').handlers.submit({preventDefault(){}})},
  select(v){node('token-id').value=v;node('token-id').handlers.change()}};
}
async function tick(){for(let i=0;i<30;i++)await Promise.resolve()}
(async()=>{
 let b=fixture([response({tokens:[token1,token2]}),response({},503),
  response({tokens:[token1,token2]})]);await b.init();
 b.select('asset2');assert.equal(b.node('btn-send').disabled,false);
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,true);
 await b.submit();assert.equal(b.posts.length,0,'failed catalog cannot replace selected token');
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,false,'same selected token restored');
 await b.submit();assert.equal(b.posts.length,1);
 assert.equal(JSON.parse(b.posts[0].body).token_id,'asset2');
 b=fixture([response({tokens:[token1,token2]}),response({tokens:[token1]}),
  response({tokens:[token1]})]);await b.init();b.select('asset2');
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,true,'vanished selection blocks');
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,true,'refresh cannot silently bypass re-selection');
 b.select('native');assert.equal(b.node('btn-send').disabled,false);
 await b.submit();assert.equal(JSON.parse(b.posts[0].body).token_id,'native');
 // Iter6509: older in-flight response must not replace a more recent catalog.
 const old=deferred(),newer=deferred();
 b=fixture([response({tokens:[token1,token2]}),old.promise,newer.promise]);await b.init();
 b.select('asset2');b.refresh();await tick();b.refresh();await tick();
 newer.resolve(response({tokens:[token1,token2]}));await tick();
 assert.equal(b.node('btn-send').disabled,false);
 old.resolve(response({tokens:[token1]}));await tick();
 assert.equal(b.node('token-id').value,'asset2','stale catalog cannot switch current token');
 assert.equal(b.node('btn-send').disabled,false,'stale catalog cannot close healthy new result');
 const staleFail=deferred(),latest=deferred();
 b=fixture([response({tokens:[token1,token2]}),staleFail.promise,latest.promise]);await b.init();
 b.select('asset2');b.refresh();await tick();b.refresh();await tick();
 latest.resolve(response({tokens:[token1,token2]}));await tick();
 staleFail.resolve(response({},503));await tick();
 assert.equal(b.node('token-id').value,'asset2','older failed response cannot reset fresh catalog');
 assert.equal(b.node('btn-send').disabled,false);
 console.log('6508-6509 token catalog: no silent asset substitution, explicit re-selection, stale reads PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
