'use strict';
// Iter6503: any attempted POST consumes the current captcha token, including
// transport ambiguity or 2xx missing claim ID. Idempotency key stays fixed.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40);
const response=(data,status=200)=>({ok:status>=200&&status<300,status,json:async()=>data});
function browser(provider){
 const nodes=new Map(),events={},posts=[],answers=[],store=new Map();let seq=0,resetCount=0,widget;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
 innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
 appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});return nodes.get(id);}
 node('address').value=A;
 const fetch=async (url,opts={})=>{
 if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:provider,captcha_site_key:'public-key'});
 if(url==='/api/v1/tokens')return response({tokens:[]});
 if(url==='/api/v1/status')return response({status:'active'});
 if(url==='/api/v1/claim'){posts.push({key:opts.headers['Idempotency-Key'],body:JSON.parse(opts.body)});
   return new Promise((resolve,reject)=>answers.push({resolve(data,status=201){resolve(response(data,status))},reject}));}
 if(url.startsWith('/api/v1/claim/'))return response({id:'claim-ok',status:'confirmed',address:A});
 throw Error('unexpected URL '+url);
 };
 const document={getElementById:node,createElement:()=>({set id(v){this._id=v},set src(v){this._src=v}}),
 head:{appendChild(n){Promise.resolve().then(()=>{if(n.onload)n.onload()})}}};
 const window={crypto:{randomUUID(){return 'key-'+(++seq)}},
 sessionStorage:{getItem(k){return store.get(k)||null},setItem(k,v){store.set(k,v)},removeItem(k){store.delete(k)}},
 hcaptcha:{render(w,opts){widget=opts;return 7},reset(){resetCount++}},addEventListener(e,fn){events[e]=fn}};
 vm.runInNewContext(src,{window,document,fetch,URL,BigInt,console,setInterval(){return 1},clearInterval(){}});
 return{node,posts,answers,provider,get resets(){return resetCount},solve(token){if(widget)widget.callback(token)},
 async init(){await events.DOMContentLoaded()},submit(){return node('claim-form').handlers.submit({preventDefault(){}})}};
}
async function tick(){for(let i=0;i<15;i++)await Promise.resolve();}
(async()=>{
 let b=browser('hcaptcha');await b.init();b.solve('single-use-1');
 let first=b.submit();await tick();assert.equal(b.posts.length,1);
 b.answers[0].resolve({status:'queued'});await first;
 assert.equal(b.node('captcha-token').value,'','ambiguous POST must consume captcha token');
 assert.equal(b.resets,1);
 await b.submit();assert.equal(b.posts.length,1,'no retry POST without new captcha');
 b.solve('single-use-2');let second=b.submit();await tick();assert.equal(b.posts.length,2);
 assert.equal(b.posts[0].key,b.posts[1].key,'captcha renewal must not rotate uncertain idempotency handle');
 assert.equal(b.posts[1].body.captcha_token,'single-use-2');
 b.answers[1].resolve({id:'claim-ok',status:'confirmed',address:A});await second;
 assert.equal(b.resets,2);
 b=browser('dev');await b.init();assert.equal(b.node('captcha-token').value,'dev-bypass');
 first=b.submit();await tick();b.answers[0].reject(Error('response dropped'));await first;
 assert.equal(b.node('captcha-token').value,'dev-bypass','explicit dev mode should regenerate its test token');
 second=b.submit();await tick();assert.equal(b.posts.length,2);
 assert.equal(b.posts[0].key,b.posts[1].key);
 b.answers[1].resolve({id:'claim-ok',status:'confirmed',address:A});await second;
 assert.equal(b.node('captcha-token').value,'dev-bypass');
 console.log('6503 CAPTCHA: 2xx ambiguity, transport failure, renewed token and stable idempotency PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
